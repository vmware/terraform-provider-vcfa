//go:build mock || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package mocktest

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/vmware/terraform-provider-vcfa/internal/testing/fakevcfa"
)

func TestMain(m *testing.M) { Main(m) }

// TestFakeVCFASmoke checks the whole fake-backed path: Terraform or OpenTofu, the muxed
// Terraform provider, the session login and a CCI read of a seeded object.
func TestFakeVCFASmoke(t *testing.T) {
	for name, config := range map[string]func(*fakevcfa.Server) string{
		"session login": (*fakevcfa.Server).ProviderConfig,
		"api token":     (*fakevcfa.Server).ProviderConfigAPIToken,
	} {
		t.Run(name, func(t *testing.T) {
			s := fakevcfa.New(t)
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: ProviderFactories(),
				Steps: []resource.TestStep{{
					Config: config(s) + `
data "vcfa_project" "seeded" {
  name = "` + fakevcfa.DefaultProject + `"
}
`,
					Check: resource.TestCheckResourceAttr("data.vcfa_project.seeded", "name", fakevcfa.DefaultProject),
				}},
			})
		})
	}
}
