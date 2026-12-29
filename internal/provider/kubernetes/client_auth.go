// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package kubernetes

import (
	"fmt"
	"net/http"

	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/vmware/terraform-provider-vcfa/vcfa"
)

// sessionTokenRoundTripper sends the VCF Automation client's current session token as the bearer
// token of every Kubernetes request, so that a new login replaces the token of a client already
// built.
type sessionTokenRoundTripper struct {
	wrapped  http.RoundTripper
	tmClient *vcfa.VCDClient
}

func (rt *sessionTokenRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	token := rt.tmClient.Client.VCDToken
	if token == "" {
		return rt.wrapped.RoundTrip(req)
	}
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+token)
	return rt.wrapped.RoundTrip(req)
}

// CheckKubernetesLogin returns an error when the client's login cannot authenticate to the
// Kubernetes endpoints. A legacy token of 32 characters or fewer is not a JWT, so it is never sent.
func CheckKubernetesLogin(tmClient *vcfa.VCDClient) error {
	if tmClient != nil && tmClient.LoginType == vcfa.LoginLegacyToken {
		return fmt.Errorf("the configured token is a legacy VCF Automation token of 32 characters or fewer, which is not a JWT "+
			"and cannot be used with the Kubernetes API: log in with %s, or with a token longer than 32 characters", vcfa.RenewableLoginTypes)
	}
	return nil
}

// RunReauthenticating runs one step of a waiter, such as one read while waiting for a condition.
// When the step fails with 401 Unauthorized, the session token has expired during the wait: the
// client logs in again once and runs the step again. A second 401 in a row fails with an
// authentication error. A pre-issued token cannot be renewed, so its 401 fails at once.
//
// This is the only re-login. Nothing else retries authentication.
func (k *Client) RunReauthenticating(step func() error) error {
	err := step()
	if !apierrors.IsUnauthorized(err) {
		return err
	}
	if !k.tmClient.CanReauthenticate() {
		return fmt.Errorf("the VCF Automation token expired during the wait, and a pre-issued token cannot be renewed: "+
			"log in with %s to let the Terraform provider log in again: %w", vcfa.RenewableLoginTypes, err)
	}
	if reauthErr := k.tmClient.Reauthenticate(); reauthErr != nil {
		return fmt.Errorf("the VCF Automation token expired during the wait, and logging in again failed: %w", reauthErr)
	}
	err = step()
	if apierrors.IsUnauthorized(err) {
		return fmt.Errorf("authentication failed twice in a row during the wait: VCF Automation rejected the new session token too: %w", err)
	}
	return err
}
