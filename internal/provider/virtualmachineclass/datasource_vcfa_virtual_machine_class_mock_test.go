//go:build mock || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachineclass_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/vmware/terraform-provider-vcfa/internal/testing/fakevcfa"
	"github.com/vmware/terraform-provider-vcfa/internal/testing/mocktest"
)

func TestMain(m *testing.M) { mocktest.Main(m) }

func classConfig(s *fakevcfa.Server, name string) string {
	return s.ProviderConfig() + fmt.Sprintf(`
data "vcfa_virtual_machine_class" "c" {
  context = { project = %q, namespace = %q }
  name    = %q
}
`, fakevcfa.DefaultProject, fakevcfa.DefaultSupervisorNamespace, name)
}

func TestVirtualMachineClassReadsSeededClass(t *testing.T) {
	s := fakevcfa.New(t)
	address := "data.vcfa_virtual_machine_class.c"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: mocktest.ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: classConfig(s, fakevcfa.SeedVMClass),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "id", fakevcfa.DefaultProject+"."+fakevcfa.DefaultSupervisorNamespace+"."+fakevcfa.SeedVMClass),
					resource.TestCheckResourceAttr(address, "cpus", "2"),
					resource.TestCheckResourceAttr(address, "memory", "4Gi"),
					resource.TestCheckResourceAttrSet(address, "description"),
				),
			},
			{Config: classConfig(s, fakevcfa.SeedVMClass), PlanOnly: true},
		},
	})
}

func TestVirtualMachineClassNotAvailable(t *testing.T) {
	s := fakevcfa.New(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: mocktest.ProviderFactories(),
		Steps: []resource.TestStep{{
			Config:      classConfig(s, "no-such-class"),
			ExpectError: regexp.MustCompile(`VM class no-such-class is not available in Supervisor Namespace`),
		}},
	})
}
