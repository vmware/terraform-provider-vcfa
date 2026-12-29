//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package kubernetes

import (
	"context"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vmware/terraform-provider-vcfa/internal/testing/fakevcfa"
	"github.com/vmware/terraform-provider-vcfa/vcfa"
)

func fakeLogin(t *testing.T, s *fakevcfa.Server, config vcfa.Config) *vcfa.VCDClient {
	t.Helper()
	config.Href, config.SysOrg, config.Org, config.InsecureFlag = s.URL(), s.Org, s.Org, true
	tmClient, err := config.Client()
	if err != nil {
		t.Fatalf("login: %s", err)
	}
	return tmClient
}

func fakeNamespaceClient(t *testing.T, tmClient *vcfa.VCDClient) *Client {
	t.Helper()
	k, err := NewClient(tmClient, fakevcfa.DefaultProject, fakevcfa.DefaultSupervisorNamespace)
	if err != nil {
		t.Fatalf("NewClient: %s", err)
	}
	return k
}

func readSecretStep(k *Client, name string) func() error {
	return func() error {
		_, err := k.ReadSecret(context.Background(), fakevcfa.DefaultSupervisorNamespace, name)
		return err
	}
}

func TestRunReauthenticatingRecoversFromOne401(t *testing.T) {
	for name, config := range map[string]func(s *fakevcfa.Server) vcfa.Config{
		"user and password": func(s *fakevcfa.Server) vcfa.Config { return vcfa.Config{User: s.User, Password: s.Password} },
		"api_token":         func(s *fakevcfa.Server) vcfa.Config { return vcfa.Config{ApiToken: s.APIToken} },
	} {
		t.Run(name, func(t *testing.T) {
			s := fakevcfa.New(t)
			s.SeedSecret(fakevcfa.DefaultSupervisorNamespace, "x", nil)
			k := fakeNamespaceClient(t, fakeLogin(t, s, config(s)))

			s.ExpireTokensAfter(1)
			if err := k.RunReauthenticating(readSecretStep(k, "x")); err != nil {
				t.Fatalf("one 401 should recover: %s", err)
			}
			if got := s.Logins(); got != 2 {
				t.Fatalf("logins: got %d, want 2 (the first and one re-login)", got)
			}
			// The same client keeps working with the new token.
			if err := readSecretStep(k, "x")(); err != nil {
				t.Fatalf("read after re-login: %s", err)
			}
		})
	}
}

func TestRunReauthenticatingFailsOnTwo401sInARow(t *testing.T) {
	s := fakevcfa.New(t)
	s.SeedSecret(fakevcfa.DefaultSupervisorNamespace, "x", nil)
	k := fakeNamespaceClient(t, fakeLogin(t, s, vcfa.Config{User: s.User, Password: s.Password}))

	s.RejectEveryToken()
	err := k.RunReauthenticating(readSecretStep(k, "x"))
	if err == nil || !strings.Contains(err.Error(), "twice in a row") || !apierrors.IsUnauthorized(err) {
		t.Fatalf("two 401s in a row: got %v", err)
	}
	if got := s.Logins(); got != 2 {
		t.Fatalf("logins: got %d, want 2 (exactly one re-login)", got)
	}
}

func TestRunReauthenticatingWithPreIssuedTokenFailsAtOnce(t *testing.T) {
	s := fakevcfa.New(t)
	s.SeedSecret(fakevcfa.DefaultSupervisorNamespace, "x", nil)
	first := fakeLogin(t, s, vcfa.Config{User: s.User, Password: s.Password})
	tmClient := fakeLogin(t, s, vcfa.Config{Token: first.Client.VCDToken})
	if tmClient.LoginType != vcfa.LoginToken {
		t.Fatalf("login type: got %q, want %q", tmClient.LoginType, vcfa.LoginToken)
	}
	k := fakeNamespaceClient(t, tmClient)
	logins := s.Logins()

	s.ExpireTokensAfter(1)
	err := k.RunReauthenticating(readSecretStep(k, "x"))
	if err == nil || !strings.Contains(err.Error(), "pre-issued token cannot be renewed") || !strings.Contains(err.Error(), vcfa.RenewableLoginTypes) {
		t.Fatalf("pre-issued token: got %v", err)
	}
	if s.Logins() != logins {
		t.Fatal("a pre-issued token must not log in again")
	}
}

func TestRunReauthenticatingPassesOtherErrorsThrough(t *testing.T) {
	s := fakevcfa.New(t)
	k := fakeNamespaceClient(t, fakeLogin(t, s, vcfa.Config{User: s.User, Password: s.Password}))
	if err := k.RunReauthenticating(readSecretStep(k, "missing")); !apierrors.IsNotFound(err) {
		t.Fatalf("got %v, want NotFound", err)
	}
	if s.Logins() != 1 {
		t.Fatal("a non-401 error must not log in again")
	}
}

func TestCheckKubernetesLogin(t *testing.T) {
	for _, tc := range []struct {
		loginType vcfa.LoginType
		wantErr   bool
	}{
		{vcfa.LoginUserPassword, false},
		{vcfa.LoginApiToken, false},
		{vcfa.LoginApiTokenFile, false},
		{vcfa.LoginServiceAccountTokenFile, false},
		{vcfa.LoginToken, false},
		{vcfa.LoginLegacyToken, true},
	} {
		err := CheckKubernetesLogin(&vcfa.VCDClient{LoginType: tc.loginType})
		if (err != nil) != tc.wantErr {
			t.Errorf("%s: got %v, want error %t", tc.loginType, err, tc.wantErr)
		}
		if err != nil && !strings.Contains(err.Error(), vcfa.RenewableLoginTypes) {
			t.Errorf("%s: the error should name the login types that work: %s", tc.loginType, err)
		}
	}
}

func TestTypedSecretWrites(t *testing.T) {
	s := fakevcfa.New(t)
	k := fakeNamespaceClient(t, fakeLogin(t, s, vcfa.Config{User: s.User, Password: s.Password}))
	ctx := context.Background()
	ns := fakevcfa.DefaultSupervisorNamespace

	created, err := k.CreateSecret(ctx, ns, &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "boot"},
		Data:       map[string][]byte{"user-data": []byte("one"), "stale": []byte("x")},
	})
	if err != nil {
		t.Fatalf("CreateSecret: %s", err)
	}
	if created.UID == "" {
		t.Fatal("created Secret has no uid")
	}
	if _, err := k.CreateSecret(ctx, ns, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "boot"}}); !apierrors.IsAlreadyExists(err) {
		t.Fatalf("second CreateSecret: got %v, want AlreadyExists", err)
	}

	patched, err := k.PatchSecret(ctx, ns, "boot", []byte(`{"data":{"user-data":"dHdv","stale":null}}`))
	if err != nil {
		t.Fatalf("PatchSecret: %s", err)
	}
	if string(patched.Data["user-data"]) != "two" || patched.Data["stale"] != nil {
		t.Fatalf("patched data: %v", patched.Data)
	}

	if err := k.DeleteSecret(ctx, ns, "boot"); err != nil {
		t.Fatalf("DeleteSecret: %s", err)
	}
	if _, err := k.ReadSecret(ctx, ns, "boot"); !apierrors.IsNotFound(err) {
		t.Fatalf("read after delete: got %v, want NotFound", err)
	}
}
