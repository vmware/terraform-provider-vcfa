//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vcfa

import (
	"strings"
	"testing"
)

func TestLoginTypeOf(t *testing.T) {
	long := strings.Repeat("t", 33)
	short := strings.Repeat("t", 32)
	for _, tc := range []struct {
		name                                       string
		token, apiToken, apiTokenFile, saTokenFile string
		want                                       LoginType
	}{
		{name: "user and password", want: LoginUserPassword},
		{name: "api_token", apiToken: "a", want: LoginApiToken},
		{name: "api_token_file", apiTokenFile: "f", want: LoginApiTokenFile},
		{name: "service account wins", saTokenFile: "s", apiTokenFile: "f", apiToken: "a", want: LoginServiceAccountTokenFile},
		{name: "long token", token: long, want: LoginToken},
		{name: "32-character token is legacy", token: short, want: LoginLegacyToken},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := loginTypeOf(tc.token, tc.apiToken, tc.apiTokenFile, tc.saTokenFile); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestReauthenticateWithoutCredentials(t *testing.T) {
	client := &VCDClient{LoginType: LoginToken}
	if client.CanReauthenticate() {
		t.Fatal("a pre-issued token must not be renewable")
	}
	if err := client.Reauthenticate(); err == nil || !strings.Contains(err.Error(), RenewableLoginTypes) {
		t.Fatalf("got %v", err)
	}
	var nilClient *VCDClient
	if nilClient.CanReauthenticate() {
		t.Fatal("a nil client cannot re-authenticate")
	}
}
