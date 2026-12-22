//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package testutils

import "testing"

// TestSetupSharedInfrastructureInShortMode checks that the shared infrastructure is not set up, and VCFA is not
// contacted, in a short run, whatever the configuration and TF_ACC say.
func TestSetupSharedInfrastructureInShortMode(t *testing.T) {
	t.Setenv("TF_ACC", "1")
	defer func(previous bool) { VcfaShortTest = previous }(VcfaShortTest)
	VcfaShortTest = true
	cleanup, err := SetupSharedInfrastructure()
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if err := cleanup(); err != nil {
		t.Fatalf("unexpected cleanup error: %s", err)
	}
}
