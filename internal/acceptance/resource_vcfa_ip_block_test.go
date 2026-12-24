//go:build tm || ALL || functional

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package acceptance

import (
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/vmware/terraform-provider-vcfa/internal/testutils"
	"github.com/vmware/terraform-provider-vcfa/internal/testutils/providertest"
)

// TestAccVcfaIpBlock exercises the lifecycle of the vcfa_vpc_connectivity_profile
// resource and data source against a live environment: create, update, read with the data source
// and import. The Region is assigned to a new Org, which manages the profile.
func TestAccVcfaIpBlock(t *testing.T) {
	testutils.SkipIfShort(t)
	testutils.SkipIfNotSysAdmin(t)

	cfg := testutils.GetTestConfig(t)
	client := testutils.NewClient(t)

	nsxManagerHcl, nsxManagerHclRef := testutils.NsxManagerHcl(t, client)
	vCenterHcl, vCenterHclRef := testutils.VCenterHcl(t, client, nsxManagerHclRef)
	regionHcl, regionHclRef := testutils.RegionHcl(t, client, vCenterHclRef, nsxManagerHclRef)
	ipSpaceHcl, ipSpaceHclRef := testutils.IpSpaceHcl(t, regionHclRef, "1", "1")
	providerGatewayHcl, providerGatewayHclRef := testutils.ProviderGatewayHcl(t, client, regionHclRef, ipSpaceHclRef)
	edgeClusterHcl, edgeClusterHclRef := testutils.EdgeClusterHcl(t, nsxManagerHclRef, regionHclRef)

	const orgUser, orgPassword = "tflocal", "long-change-ME1"
	org := strings.ReplaceAll(strings.ToLower(t.Name()), "_", "-")
	orgHcl, _ := testutils.OrgWithRegionHcl(t, org, orgUser, orgPassword, vCenterHclRef, regionHclRef, providerGatewayHclRef, edgeClusterHclRef)
	tenantHcl, tenantRef := testutils.OrgTenantProviderHcl(t, org, orgUser, orgPassword)

	params := testutils.StringMap{
		"Name":     strings.ReplaceAll(strings.ToLower(t.Name()), "_", "-"),
		"Region":   cfg.Tm.Region,
		"Cidr":     "10.60.0.0/24",
		"Excluded": "10.60.0.1",
		"Provider": "provider = " + tenantRef,
	}
	testutils.TestParamsNotEmpty(t, params)

	prerequisites := vCenterHcl + nsxManagerHcl + regionHcl + ipSpaceHcl + providerGatewayHcl + edgeClusterHcl + orgHcl

	// The Region creation fails if it is spawned right after adding the vCenter, so they go first.
	params["FuncName"] = t.Name() + "-vcenter"
	configText00 := testutils.TemplateFill(t, vCenterHcl+nsxManagerHcl, params)

	params["FuncName"] = t.Name() + "-prerequisites"
	configText0 := testutils.TemplateFill(t, prerequisites, params)

	// The excluded IPs must be contained in the CIDRs or the ranges of the IP Block
	params["FuncName"] = t.Name() + "-invalid"
	params["Excluded"] = "10.99.0.1"
	configInvalid := testutils.TemplateFill(t, prerequisites+tenantHcl+testAccIpBlockResource, params)

	params["FuncName"] = t.Name() + "-create"
	params["Excluded"] = "10.60.0.1"
	configText1 := testutils.TemplateFill(t, prerequisites+tenantHcl+testAccIpBlockResource, params)

	params["FuncName"] = t.Name() + "-update"
	params["Cidr"] = "10.61.0.0/24"
	params["Excluded"] = "10.61.0.1"
	configText2 := testutils.TemplateFill(t, prerequisites+tenantHcl+testAccIpBlockResource, params)

	params["FuncName"] = t.Name() + "-ds"
	configText3 := testutils.TemplateFill(t, prerequisites+tenantHcl+testAccIpBlockResource+testAccIpBlockData, params)

	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step1: %s\n", configText1)
	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step2: %s\n", configText2)
	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step3: %s\n", configText3)

	const res = "vcfa_ip_block.test"
	const ds = "data.vcfa_ip_block.test"
	name := params["Name"].(string)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: providertest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: configText00},
			// The tenant provider logs in when Terraform plans, so it can only be used once the Org
			// and its local user exist.
			{
				Config: configText0,
				Check:  resource.TestCheckResourceAttrSet("vcfa_org_local_user.test", "id"),
			},
			{
				Config:      configInvalid,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`IP range not contained`),
			},
			{
				Config: configText1,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "id", name),
					resource.TestCheckResourceAttr(res, "realized", "true"),
					resource.TestCheckResourceAttr(res, "wait_for_realized", "true"),
					resource.TestCheckResourceAttr(res, "name", name),
					resource.TestCheckResourceAttr(res, "region_name", cfg.Tm.Region),
					resource.TestCheckResourceAttr(res, "visibility", "Private"),
					resource.TestCheckResourceAttr(res, "cidrs.#", "1"),
					resource.TestCheckResourceAttr(res, "cidrs.0", "10.60.0.0/24"),
					resource.TestCheckResourceAttr(res, "excluded_ips.#", "1"),
					resource.TestCheckResourceAttr(res, "ip_address_type", "IPv4"),
					resource.TestCheckResourceAttr(res, "system_owned", "false"),
				),
			},
			{
				Config: configText2,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "cidrs.0", "10.61.0.0/24"),
					resource.TestCheckResourceAttr(res, "excluded_ips.0.start", "10.61.0.1"),
					resource.TestCheckResourceAttr(res, "realized", "true"),
				),
			},
			{
				Config: configText3,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(ds, "id", res, "id"),
					resource.TestCheckResourceAttrPair(ds, "region_name", res, "region_name"),
					resource.TestCheckResourceAttrPair(ds, "visibility", res, "visibility"),
					resource.TestCheckResourceAttrPair(ds, "cidrs.#", res, "cidrs.#"),
					resource.TestCheckResourceAttrPair(ds, "excluded_ips.#", res, "excluded_ips.#"),
					resource.TestCheckResourceAttrPair(ds, "ip_address_type", res, "ip_address_type"),
					resource.TestCheckResourceAttrSet(ds, "total_size"),
				),
			},
			{
				ResourceName:            res,
				ImportState:             true,
				ImportStateId:           name,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"wait_for_realized", "timeouts"},
			},
		},
	})
}

const testAccIpBlockResource = `
resource "vcfa_ip_block" "test" {
  {{.Provider}}
  name        = "{{.Name}}"
  region_name = "{{.Region}}"
  visibility  = "Private"
  cidrs       = ["{{.Cidr}}"]

  excluded_ips = [{
    start = "{{.Excluded}}"
    end   = "{{.Excluded}}"
  }]

  depends_on = [vcfa_org_regional_networking.test]
}
`

const testAccIpBlockData = `
data "vcfa_ip_block" "test" {
  {{.Provider}}
  name = vcfa_ip_block.test.name
}
`
