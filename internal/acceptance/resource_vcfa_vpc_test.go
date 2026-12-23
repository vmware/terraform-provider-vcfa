//go:build tm || ALL || functional

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package acceptance

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/vmware/terraform-provider-vcfa/internal/testutils"
	"github.com/vmware/terraform-provider-vcfa/internal/testutils/providertest"
)

// TestAccVcfaVpc exercises the lifecycle of the vcfa_vpc resource and data source against a
// live environment: create, update, read with the data source and import.
func TestAccVcfaVpc(t *testing.T) {
	testutils.SkipIfShort(t)
	testutils.SkipIfNotSysAdmin(t)

	cfg := testutils.GetTestConfig(t)
	client := testutils.NewClient(t)

	// The Region is created, if needed, and assigned to the Org through a Region Quota and the
	// regional networking settings, so that the Org user can create VPCs in it.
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
		"Name":        strings.ReplaceAll(strings.ToLower(t.Name()), "_", "-"),
		"Description": "Created by " + t.Name(),
		"Region":      cfg.Tm.Region,
		"PrivateIp":   "10.20.0.0/24",
		"LbEnabled":   "false",
		"Provider":    "provider = " + tenantRef,
	}
	testutils.TestParamsNotEmpty(t, params)

	prerequisites := vCenterHcl + nsxManagerHcl + regionHcl + ipSpaceHcl + providerGatewayHcl + edgeClusterHcl + orgHcl

	// The Region creation fails if it is spawned right after adding the vCenter, so they go first.
	params["FuncName"] = t.Name() + "-vcenter"
	configText00 := testutils.TemplateFill(t, vCenterHcl+nsxManagerHcl, params)

	params["FuncName"] = t.Name() + "-prerequisites"
	configText0 := testutils.TemplateFill(t, prerequisites, params)

	// The VPC is created detached, then attached to a VPC Connectivity Profile, moved to another one,
	// and detached again.
	vpcConfig := func(funcName, profile string) string {
		params["FuncName"] = t.Name() + funcName
		params["ProfileLine"] = ""
		if profile != "" {
			params["ProfileLine"] = fmt.Sprintf("vpc_connectivity_profile_name = vcfa_vpc_connectivity_profile.%s.name", profile)
		}
		return testutils.TemplateFill(t, prerequisites+tenantHcl+testAccVpcProfiles+testAccVpcResource, params)
	}

	configText1 := vpcConfig("-create", "")

	params["Description"] = "Updated by " + t.Name()
	params["PrivateIp"] = "10.30.0.0/24"
	configText2 := vpcConfig("-update", "")
	configAttach := vpcConfig("-attach", "a")
	configSwitch := vpcConfig("-switch", "b")

	params["FuncName"] = t.Name() + "-ds"
	configText3 := testutils.TemplateFill(t, prerequisites+tenantHcl+testAccVpcProfiles+testAccVpcResource+testAccVpcData, params)

	configDetach := vpcConfig("-detach", "")

	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step1: %s\n", configText1)
	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step2: %s\n", configText2)
	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step3: %s\n", configText3)

	const res = "vcfa_vpc.test"
	const ds = "data.vcfa_vpc.test"
	name := params["Name"].(string)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: providertest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// The tenant provider logs in when Terraform plans, so it can only be used once the Org
			// and its local user exist: the first step creates just the infrastructure, the Org,
			// and the assignment of the Region to the Org.
			{
				Config: configText00,
			},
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
					resource.TestCheckResourceAttr(res, "description", "Created by "+t.Name()),
					resource.TestCheckResourceAttr(res, "private_ips.#", "1"),
					resource.TestCheckResourceAttr(res, "private_ips.0", "10.20.0.0/24"),
					resource.TestCheckResourceAttr(res, "load_balancer_enabled", "false"),
					resource.TestCheckResourceAttrSet(res, "ip_quota_usage.#"),
					resource.TestCheckResourceAttrWith(res, "ip_block_usage.#", func(v string) error {
						if v == "0" {
							return fmt.Errorf("expected IP address usage, as the VPC has private IPs")
						}
						return nil
					}),
				),
			},
			{
				Config: configText2,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "description", "Updated by "+t.Name()),
					resource.TestCheckResourceAttr(res, "private_ips.0", "10.30.0.0/24"),
					resource.TestCheckResourceAttr(res, "load_balancer_enabled", "false"),
				),
			},
			{
				Config: configAttach,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "vpc_connectivity_profile_name", name+"-a"),
					resource.TestCheckResourceAttr(res, "realized", "true"),
				),
			},
			{
				Config: configSwitch,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "vpc_connectivity_profile_name", name+"-b"),
					resource.TestCheckResourceAttr(res, "realized", "true"),
				),
			},
			{
				Config: configText3,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(ds, "id", res, "id"),
					resource.TestCheckResourceAttrPair(ds, "region_name", res, "region_name"),
					resource.TestCheckResourceAttrPair(ds, "description", res, "description"),
					resource.TestCheckResourceAttrPair(ds, "private_ips.#", res, "private_ips.#"),
					resource.TestCheckResourceAttrPair(ds, "vpc_connectivity_profile_name", res, "vpc_connectivity_profile_name"),
					resource.TestCheckResourceAttrPair(ds, "load_balancer_enabled", res, "load_balancer_enabled"),
					resource.TestCheckResourceAttrPair(ds, "ip_quota_usage.#", res, "ip_quota_usage.#"),
					resource.TestCheckResourceAttrPair(ds, "ip_block_usage.#", res, "ip_block_usage.#"),
				),
			},
			{
				ResourceName:      res,
				ImportState:       true,
				ImportStateId:     name,
				ImportStateVerify: true,
			},
			{
				Config: configDetach,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(res, "vpc_connectivity_profile_name"),
					resource.TestCheckResourceAttr(res, "realized", "true"),
				),
			},
		},
	})
}

const testAccVpcProfiles = `
resource "vcfa_vpc_connectivity_profile" "a" {
  {{.Provider}}
  name                 = "{{.Name}}-a"
  region_name          = "{{.Region}}"
  default_snat_enabled = false

  depends_on = [vcfa_org_regional_networking.test]
}

resource "vcfa_vpc_connectivity_profile" "b" {
  {{.Provider}}
  name                 = "{{.Name}}-b"
  region_name          = "{{.Region}}"
  default_snat_enabled = false

  depends_on = [vcfa_org_regional_networking.test]
}
`

const testAccVpcResource = `
resource "vcfa_vpc" "test" {
  {{.Provider}}
  name                  = "{{.Name}}"
  region_name           = "{{.Region}}"
  description           = "{{.Description}}"
  private_ips           = ["{{.PrivateIp}}"]
  load_balancer_enabled = {{.LbEnabled}}
  {{.ProfileLine}}

  depends_on = [vcfa_org_regional_networking.test]
}
`

const testAccVpcData = `
data "vcfa_vpc" "test" {
  {{.Provider}}
  name = vcfa_vpc.test.name
}
`
