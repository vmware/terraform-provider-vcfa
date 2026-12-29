//go:build vm || ALL || functional

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package acceptance

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/vmware/terraform-provider-vcfa/internal/testutils"
	"github.com/vmware/terraform-provider-vcfa/internal/testutils/providertest"
	"github.com/vmware/terraform-provider-vcfa/vcfa"
)

// vmTestParams returns the parameters shared by the Virtual machine acceptance tests: an existing
// Supervisor Namespace from the "vm" block of the test configuration and a unique name.
func vmTestParams(t *testing.T) testutils.StringMap {
	cfg := testutils.GetTestConfig(t)
	params := testutils.StringMap{
		"Project":          cfg.Vm.Project,
		"Namespace":        cfg.Vm.Namespace,
		"VmClass":          cfg.Vm.VmClass,
		"ImageDisplayName": cfg.Vm.ImageDisplayName,
		"StorageClass":     cfg.Vm.StorageClass,
		// Kubernetes names must be lowercase DNS subdomains.
		"Name": strings.ReplaceAll(strings.ToLower(t.Name()), "_", "-"),
	}
	testutils.TestParamsNotEmpty(t, params)
	return params
}

// TestAccVcfaVirtualMachine exercises the lifecycle of vcfa_virtual_machine with a cloud-init
// vcfa_secret and the lookup data sources: create, power off in place, read with the data source,
// import, destroy. Written against the specification; not run, as no lab exists yet.
func TestAccVcfaVirtualMachine(t *testing.T) {
	testutils.SkipIfSysAdmin(t)
	params := vmTestParams(t)

	params["PowerState"] = "PoweredOn"
	params["FuncName"] = t.Name()
	configText1 := testutils.TemplateFill(t, testAccVcfaVirtualMachineConfig, params)
	params["PowerState"] = "PoweredOff"
	params["FuncName"] = t.Name() + "-off"
	configText2 := testutils.TemplateFill(t, testAccVcfaVirtualMachineConfig, params)
	params["FuncName"] = t.Name() + "-ds"
	configText3 := testutils.TemplateFill(t, testAccVcfaVirtualMachineConfig+testAccVcfaVirtualMachineDataSource, params)

	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step1: %s\n", configText1)
	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step2: %s\n", configText2)
	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step3: %s\n", configText3)

	vm := "vcfa_virtual_machine.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: providertest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: configText1,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(vm, "name", params["Name"].(string)),
					resource.TestCheckResourceAttrSet(vm, "uid"),
					resource.TestCheckResourceAttr(vm, "status_power_state", "PoweredOn"),
					resource.TestCheckResourceAttrSet(vm, "primary_ip4"),
					resource.TestCheckResourceAttrPair(vm, "image", "data.vcfa_virtual_machine_image.test", "resource_name"),
					resource.TestCheckResourceAttrPair(vm, "image_kind", "data.vcfa_virtual_machine_image.test", "kind"),
					resource.TestCheckResourceAttr(vm, "status_network_interfaces.#", "1"),
					resource.TestCheckResourceAttrSet("data.vcfa_virtual_machine_class.test", "cpus"),
					resource.TestCheckResourceAttrSet("data.vcfa_namespace_subnets.test", "subnets.#"),
				),
			},
			{
				Config: configText2,
				Check:  resource.TestCheckResourceAttr(vm, "status_power_state", "PoweredOff"),
			},
			{
				Config: configText3,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("data.vcfa_virtual_machine.test", "uid", vm, "uid"),
					resource.TestCheckResourceAttrPair("data.vcfa_virtual_machine.test", "class", vm, "class"),
					resource.TestCheckResourceAttr("data.vcfa_virtual_machine.test", "network_interfaces.#", "1"),
				),
			},
			{
				ResourceName:            vm,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
				ImportStateId: strings.Join([]string{params["Project"].(string), params["Namespace"].(string), params["Name"].(string)},
					vcfa.ImportSeparator),
			},
		},
	})
}

const testAccVcfaVirtualMachineConfig = `
locals {
  ns = {
    project   = "{{.Project}}"
    namespace = "{{.Namespace}}"
  }
}

data "vcfa_virtual_machine_class" "test" {
  context = local.ns
  name    = "{{.VmClass}}"
}

data "vcfa_virtual_machine_image" "test" {
  context      = local.ns
  display_name = "{{.ImageDisplayName}}"
}

data "vcfa_namespace_subnets" "test" {
  context = local.ns
}

resource "vcfa_secret" "test" {
  context         = local.ns
  name            = "{{.Name}}-init"
  data_wo         = { "user-data" = "#cloud-config\nhostname: {{.Name}}\n" }
  data_wo_version = 1
}

resource "vcfa_virtual_machine" "test" {
  context       = local.ns
  name          = "{{.Name}}"
  class         = data.vcfa_virtual_machine_class.test.name
  image         = data.vcfa_virtual_machine_image.test.resource_name
  storage_class = "{{.StorageClass}}"
  power_state   = "{{.PowerState}}"

  cloud_init_secret = {
    name = vcfa_secret.test.name
    key  = "user-data"
  }
}
`

const testAccVcfaVirtualMachineDataSource = `
data "vcfa_virtual_machine" "test" {
  context = local.ns
  name    = vcfa_virtual_machine.test.name

  depends_on = [vcfa_virtual_machine.test]
}
`
