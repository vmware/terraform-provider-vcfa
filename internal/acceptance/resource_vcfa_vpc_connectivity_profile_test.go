//go:build tm || ALL || functional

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
)

// TestAccVcfaVpcConnectivityProfile exercises the lifecycle of the vcfa_vpc_connectivity_profile
// resource and data source against a live environment: create, update, read with the data source
// and import. The Region is assigned to a new Org, which manages the profile.
func TestAccVcfaVpcConnectivityProfile(t *testing.T) {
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
		"Name":      strings.ReplaceAll(strings.ToLower(t.Name()), "_", "-"),
		"Region":    cfg.Tm.Region,
		"ServiceGw": "true",
		// NSX rejects the default SNAT without external IP blocks, so it stays disabled.
		"DefaultNat": "false",
		"Provider":   "provider = " + tenantRef,
	}
	testutils.TestParamsNotEmpty(t, params)

	prerequisites := vCenterHcl + nsxManagerHcl + regionHcl + ipSpaceHcl + providerGatewayHcl + edgeClusterHcl + orgHcl

	// The Region creation fails if it is spawned right after adding the vCenter, so they go first.
	params["FuncName"] = t.Name() + "-vcenter"
	configText00 := testutils.TemplateFill(t, vCenterHcl+nsxManagerHcl, params)

	params["FuncName"] = t.Name() + "-prerequisites"
	configText0 := testutils.TemplateFill(t, prerequisites, params)

	params["FuncName"] = t.Name() + "-create"
	configText1 := testutils.TemplateFill(t, prerequisites+tenantHcl+testAccProfileResource, params)

	params["FuncName"] = t.Name() + "-update"
	params["ServiceGw"] = "false"
	configText2 := testutils.TemplateFill(t, prerequisites+tenantHcl+testAccProfileResource, params)

	params["FuncName"] = t.Name() + "-ds"
	configText3 := testutils.TemplateFill(t, prerequisites+tenantHcl+testAccProfileResource+testAccProfileData, params)

	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step1: %s\n", configText1)
	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step2: %s\n", configText2)
	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step3: %s\n", configText3)

	const res = "vcfa_vpc_connectivity_profile.test"
	const ds = "data.vcfa_vpc_connectivity_profile.test"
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
				Config: configText1,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "id", name),
					resource.TestCheckResourceAttr(res, "realized", "true"),
					resource.TestCheckResourceAttr(res, "wait_for_realized", "true"),
					resource.TestCheckResourceAttr(res, "name", name),
					resource.TestCheckResourceAttr(res, "region_name", cfg.Tm.Region),
					resource.TestCheckResourceAttr(res, "is_default", "false"),
					resource.TestCheckResourceAttr(res, "service_gateway_enabled", "true"),
					resource.TestCheckResourceAttr(res, "default_snat_enabled", "false"),
					resource.TestCheckResourceAttrSet(res, "transit_gateway_name"),
				),
			},
			{
				Config: configText2,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "service_gateway_enabled", "false"),
					resource.TestCheckResourceAttr(res, "default_snat_enabled", "false"),
				),
			},
			{
				Config: configText3,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(ds, "id", res, "id"),
					resource.TestCheckResourceAttrPair(ds, "region_name", res, "region_name"),
					resource.TestCheckResourceAttrPair(ds, "transit_gateway_name", res, "transit_gateway_name"),
					resource.TestCheckResourceAttrPair(ds, "service_gateway_enabled", res, "service_gateway_enabled"),
					resource.TestCheckResourceAttrPair(ds, "default_snat_enabled", res, "default_snat_enabled"),
				),
			},
			{
				ResourceName:      res,
				ImportState:       true,
				ImportStateId:     name,
				ImportStateVerify: true,
			},
		},
	})
}

const testAccProfileResource = `
resource "vcfa_vpc_connectivity_profile" "test" {
  {{.Provider}}
  name                    = "{{.Name}}"
  region_name             = "{{.Region}}"
  service_gateway_enabled = {{.ServiceGw}}
  default_snat_enabled    = {{.DefaultNat}}

  depends_on = [vcfa_org_regional_networking.test]
}
`

const testAccProfileData = `
data "vcfa_vpc_connectivity_profile" "test" {
  {{.Provider}}
  name = vcfa_vpc_connectivity_profile.test.name
}
`
