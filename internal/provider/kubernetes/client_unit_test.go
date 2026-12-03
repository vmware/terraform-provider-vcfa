//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package kubernetes

import (
	"errors"
	"testing"
)

func TestIsMarkedForDeletionError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"other", errors.New("forbidden"), false},
		{"marked", errors.New("failed to create VPCConnectivityProfile in NSX: An object with the same path=[/orgs/default/x/custom] is marked for deletion. Either use another path or wait for the purge cycle"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsMarkedForDeletionError(tt.err); got != tt.want {
				t.Errorf("IsMarkedForDeletionError() = %v, want %v", got, tt.want)
			}
		})
	}
}
