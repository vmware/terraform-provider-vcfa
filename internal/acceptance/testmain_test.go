//go:build org || tm || vks || vm || dsm || ALL || functional

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

// Package acceptance has the acceptance tests of the resources and data sources of the provider, which run
// against a VCFA. They share the vCenter, NSX Manager and Region that TestMain creates once for all of them.
package acceptance

import (
	"testing"

	"github.com/vmware/terraform-provider-vcfa/internal/testutils"
)

func TestMain(m *testing.M) { testutils.RunTestMain(m) }
