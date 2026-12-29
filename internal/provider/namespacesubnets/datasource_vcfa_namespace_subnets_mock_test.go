//go:build mock || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package namespacesubnets_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/vmware/terraform-provider-vcfa/internal/testing/fakevcfa"
	"github.com/vmware/terraform-provider-vcfa/internal/testing/mocktest"
)

func TestMain(m *testing.M) { mocktest.Main(m) }

func TestNamespaceSubnetsReadsSeededObjects(t *testing.T) {
	s := fakevcfa.New(t)
	config := s.ProviderConfig() + fmt.Sprintf(`
data "vcfa_namespace_subnets" "all" {
  context = { project = %q, namespace = %q }
}
`, fakevcfa.DefaultProject, fakevcfa.DefaultSupervisorNamespace)
	address := "data.vcfa_namespace_subnets.all"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: mocktest.ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "id", fakevcfa.DefaultProject+"."+fakevcfa.DefaultSupervisorNamespace),
					resource.TestCheckResourceAttr(address, "subnets.#", "3"),
					// Sorted by kind, then name: the Subnet first, then the SubnetSets.
					resource.TestCheckResourceAttr(address, "subnets.0.name", fakevcfa.SeedSharedSubnet),
					resource.TestCheckResourceAttr(address, "subnets.0.kind", "Subnet"),
					resource.TestCheckResourceAttr(address, "subnets.0.shared", "true"),
					resource.TestCheckResourceAttr(address, "subnets.0.access_mode", "Public"),
					resource.TestCheckResourceAttr(address, "subnets.0.network_addresses.0", "192.168.100.0/24"),
					resource.TestCheckResourceAttr(address, "subnets.0.ready", "true"),
					resource.TestCheckResourceAttr(address, "subnets.1.name", fakevcfa.SeedPodSubnetSet),
					resource.TestCheckResourceAttr(address, "subnets.2.name", fakevcfa.SeedVMSubnetSet),
					resource.TestCheckResourceAttr(address, "subnets.2.kind", "SubnetSet"),
					resource.TestCheckResourceAttr(address, "subnets.2.shared", "false"),
					resource.TestCheckResourceAttr(address, "subnets.2.network_addresses.0", "10.244.0.0/28"),
				),
			},
			{Config: config, PlanOnly: true},
		},
	})
}
