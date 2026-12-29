//go:build mock || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package secret

import "time"

// SetDeleteTiming shortens the delete poll for fake-backed tests and returns a function that
// restores it.
func SetDeleteTiming(timeout, interval time.Duration) (restore func()) {
	oldTimeout, oldInterval := deleteTimeout, deletePollInterval
	deleteTimeout, deletePollInterval = timeout, interval
	return func() { deleteTimeout, deletePollInterval = oldTimeout, oldInterval }
}
