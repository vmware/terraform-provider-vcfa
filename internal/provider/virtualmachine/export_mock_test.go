//go:build mock || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachine

import "time"

// Fake-backed tests poll fast: the Fake VCFA answers at once.
func init() { pollInterval = 20 * time.Millisecond }
