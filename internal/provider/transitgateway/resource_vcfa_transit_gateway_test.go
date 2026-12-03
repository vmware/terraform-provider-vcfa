//go:build tm || ALL || functional

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package transitgateway_test

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/vmware/terraform-provider-vcfa/internal/testutils"
	"github.com/vmware/terraform-provider-vcfa/internal/testutils/providertest"
)

// TestAccVcfaTransitGateway exercises the lifecycle of the vcfa_transit_gateway resource and data
// source against a live environment: create, update, read with the data source and import. The
// Region is assigned to a new Org, which manages the Transit Gateway.
func TestAccVcfaTransitGateway(t *testing.T) {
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
		"Name":        strings.ReplaceAll(strings.ToLower(t.Name()), "_", "-"),
		"Description": "Created by " + t.Name(),
		"Region":      cfg.Tm.Region,
		"Subnet":      "100.80.0.0/21",
		"Connection":  providerGatewayHclRef + ".name",
		"AttachName":  "first",
		"Provider":    "provider = " + tenantRef,
	}
	testutils.TestParamsNotEmpty(t, params)

	prerequisites := vCenterHcl + nsxManagerHcl + regionHcl + ipSpaceHcl + providerGatewayHcl + edgeClusterHcl + orgHcl
	tenant := tenantHcl

	// The Region creation fails if it is spawned right after adding the vCenter, so they go first.
	params["FuncName"] = t.Name() + "-vcenter"
	configText00 := testutils.TemplateFill(t, vCenterHcl+nsxManagerHcl, params)

	params["FuncName"] = t.Name() + "-prerequisites"
	configText0 := testutils.TemplateFill(t, prerequisites, params)

	params["FuncName"] = t.Name() + "-create"
	configText1 := testutils.TemplateFill(t, prerequisites+tenant+testAccTransitGateway, params)

	params["FuncName"] = t.Name() + "-update"
	params["Description"] = "Updated by " + t.Name()
	params["Subnet"] = "100.81.0.0/21"
	configText2 := testutils.TemplateFill(t, prerequisites+tenant+testAccTransitGateway, params)

	params["FuncName"] = t.Name() + "-ds"
	// The Transit Gateway is attached to the connection of the Provider Gateway of the Org, and then the attachment is renamed,
	// which attaches it again. Only the Public routes can be advertised to the connection of a Provider Gateway.
	params["FuncName"] = t.Name() + "-attach"
	configText4 := testutils.TemplateFill(t, prerequisites+tenant+testAccTransitGatewayConnected, params)

	params["FuncName"] = t.Name() + "-attach-update"
	params["AttachName"] = "renamed"
	configText5 := testutils.TemplateFill(t, prerequisites+tenant+testAccTransitGatewayConnected, params)

	params["FuncName"] = t.Name() + "-ds"
	configText3 := testutils.TemplateFill(t, prerequisites+tenant+testAccTransitGatewayConnected+testAccTransitGatewayData, params)

	params["FuncName"] = t.Name() + "-detach"
	configText6 := testutils.TemplateFill(t, prerequisites+tenant+testAccTransitGateway, params)

	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step1: %s\n", configText1)
	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step2: %s\n", configText2)
	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step3: %s\n", configText3)

	const res = "vcfa_transit_gateway.test"
	const ds = "data.vcfa_transit_gateway.test"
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
					resource.TestCheckResourceAttr(res, "description", "Created by "+t.Name()),
					resource.TestCheckResourceAttr(res, "is_default", "false"),
					resource.TestCheckResourceAttr(res, "transit_subnets.#", "1"),
					resource.TestCheckResourceAttr(res, "transit_subnets.0", "100.80.0.0/21"),
				),
			},
			{
				Config: configText2,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "description", "Updated by "+t.Name()),
					resource.TestCheckResourceAttr(res, "transit_subnets.0", "100.81.0.0/21"),
				),
			},
			// Attached to an external connection during an update, and then attached again with another name
			{
				Config: configText4,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "external_connections.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(res, "external_connections.*", map[string]string{
						"name":                        "first",
						"centralized_connection_name": cfg.Tm.ProviderGateway,
						"route_advertisement_types.#": "1",
					}),
				),
			},
			{
				Config: configText5,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "external_connections.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs(res, "external_connections.*", map[string]string{
						"name":                        "renamed",
						"centralized_connection_name": cfg.Tm.ProviderGateway,
					}),
					resource.TestCheckTypeSetElemAttr(res, "external_connections.*.route_advertisement_types.*", "Public"),
				),
			},
			{
				Config: configText3,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(ds, "id", res, "id"),
					resource.TestCheckResourceAttrPair(ds, "region_name", res, "region_name"),
					resource.TestCheckResourceAttrPair(ds, "description", res, "description"),
					resource.TestCheckResourceAttrPair(ds, "transit_subnets.#", res, "transit_subnets.#"),
					resource.TestCheckResourceAttrPair(ds, "external_connections.#", res, "external_connections.#"),
					resource.TestCheckTypeSetElemNestedAttrs(ds, "external_connections.*", map[string]string{
						"name":                        "renamed",
						"centralized_connection_name": cfg.Tm.ProviderGateway,
					}),
				),
			},
			{
				ResourceName:      res,
				ImportState:       true,
				ImportStateId:     name,
				ImportStateVerify: true,
			},
			// Detached
			{
				Config: configText6,
				Check:  resource.TestCheckResourceAttr(res, "external_connections.#", "0"),
			},
		},
	})
}

const testAccTransitGateway = `
resource "vcfa_transit_gateway" "test" {
  {{.Provider}}
  name            = "{{.Name}}"
  region_name     = "{{.Region}}"
  description     = "{{.Description}}"
  transit_subnets = ["{{.Subnet}}"]

  depends_on = [vcfa_org_regional_networking.test]
}
`

const testAccTransitGatewayConnected = `
resource "vcfa_transit_gateway" "test" {
  {{.Provider}}
  name            = "{{.Name}}"
  region_name     = "{{.Region}}"
  description     = "{{.Description}}"
  transit_subnets = ["{{.Subnet}}"]

  external_connections = [{
    name                        = "{{.AttachName}}"
    centralized_connection_name = {{.Connection}}
    route_advertisement_types   = ["Public"]
  }]

  depends_on = [vcfa_org_regional_networking.test]
}
`

const testAccTransitGatewayData = `
data "vcfa_transit_gateway" "test" {
  {{.Provider}}
  name = vcfa_transit_gateway.test.name
}
`
