//go:build api || cci || functional || tm || contentlibrary || org || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vcfa

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/vmware/go-vcloud-director/v3/govcd"

	"github.com/vmware/terraform-provider-vcfa/internal/testutils"
)

// getVCenterHcl gets a vCenter data source as first returned parameter and its HCL reference as second one,
// only if a vCenter is already configured in VCFA. Otherwise, it returns a vCenter resource HCL as first returned parameter
// and its HCL reference as second one, only if "createVCenter=true" in the testing configuration
func getVCenterHcl(t *testing.T, nsxManagerHclRef string) (string, string) {
	return testutils.VCenterHcl(t, createTemporaryVCFAConnection(false).VCDClient, nsxManagerHclRef)
}

// getNsxManagerHcl gets a NSX Manager data source as first returned parameter and its HCL reference as second one,
// only if a NSX Manager is already configured in VCFA. Otherwise, it returns a NSX Manager resource HCL as first returned parameter
// and its HCL reference as second one, only if "createNsxManager=true" in the testing configuration
func getNsxManagerHcl(t *testing.T) (string, string) {
	return testutils.NsxManagerHcl(t, createTemporaryVCFAConnection(false).VCDClient)
}

// getRegionHcl gets a Region data source as first returned parameter and its HCL reference as second one,
// only if a Region is already configured in VCFA. Otherwise, it returns a Region resource HCL as first returned parameter
// and its HCL reference as second one, only if "createRegion=true" in the testing configuration
func getRegionHcl(t *testing.T, vCenterHclRef, nsxManagerHclRef string) (string, string) {
	hcl, ref := testutils.RegionHcl(t, createTemporaryVCFAConnection(false).VCDClient, vCenterHclRef, nsxManagerHclRef)
	if ref == "vcfa_region.region" && sharedSetupFailed {
		// Parallel tests would race to create the same Region on the same NSX Manager
		t.Fatalf("not creating Region %s: the setup of the shared vCenter and NSX Manager failed", testConfig.Tm.Region)
	}
	return hcl, ref
}

// getRegionVmClassesHcl gets HCL code to fetch Region VM Classes given by the testing config
func getRegionVmClassesHcl(t *testing.T, regionRef string) (string, []string) {
	return testutils.RegionVmClassesHcl(t, regionRef)
}

// getContentLibraryHcl gets a Content Library data source as first returned parameter and its HCL reference as second one,
// only if a Content Library is already configured in TM. Otherwise, it returns a Content Library resource HCL as first returned parameter
// and its HCL reference as second one
func getContentLibraryHcl(t *testing.T, regionHclRef, orgIdRef string) (string, string) {
	if testConfig.Tm.ContentLibrary == "" {
		t.Fatalf("the property tm.contentLibrary is required but it is not present in testing JSON")
	}
	if testConfig.Tm.StorageClass == "" {
		t.Fatalf("the property tm.storageClass is required but it is not present in testing JSON")
	}

	orgDataSource := ""
	if orgIdRef == "" {
		orgDataSource = `
data "vcfa_org" "system" {
  name = "System"
}
`
		orgIdRef = "data.vcfa_org.system.id"
	}

	tmClient := createTemporaryVCFAConnection(false)
	cl, err := tmClient.GetContentLibraryByName(testConfig.Tm.ContentLibrary, nil)
	if err == nil {
		return orgDataSource + `
data "vcfa_content_library" "content_library" {
  org_id = ` + orgIdRef + `
  name   = "` + cl.ContentLibrary.Name + `"
}
`, "data.vcfa_content_library.content_library"
	}
	if !govcd.ContainsNotFound(err) {
		t.Fatal(err)
		return "", ""
	}
	return orgDataSource + `
data "vcfa_storage_class" "storage_class" {
  region_id = ` + regionHclRef + `.id
  name      = "` + testConfig.Tm.StorageClass + `"
}

resource "vcfa_content_library" "content_library" {
  org_id            = ` + orgIdRef + `
  name              = "` + testConfig.Tm.ContentLibrary + `"
  description       = "` + testConfig.Tm.ContentLibrary + `"
  storage_class_ids = [data.vcfa_storage_class.storage_class.id]
  delete_recursive  = true
}
`, "vcfa_content_library.content_library"
}

func getIpSpaceHcl(t *testing.T, regionHclRef, nameSuffix, octet3 string) (string, string) {
	return testutils.IpSpaceHcl(t, regionHclRef, nameSuffix, octet3)
}

func getProviderGatewayHcl(t *testing.T, regionHclRef, ipSpaceHclRef string) (string, string) {
	return testutils.ProviderGatewayHcl(t, createTemporaryVCFAConnection(false).VCDClient, regionHclRef, ipSpaceHclRef)
}

func getEdgeClusterHcl(t *testing.T, nsxManagerHclRef string, regionHclRef string) (string, string) {
	return testutils.EdgeClusterHcl(t, nsxManagerHclRef, regionHclRef)
}

// getVnaClusterHcl returns the HCL that creates a Virtual Network Appliance Cluster in NSX with the NSX-T Terraform
// provider, and a Virtual Network Appliance Cluster data source that imports it into VCFA. It returns the HCL as first
// returned parameter and the data source HCL reference as second one. The test using it must also set the external
// providers returned by getNsxtExternalProviders. The test is skipped if "createNsxManager=false" in the testing
// configuration, as the NSX Manager credentials are then not guaranteed to be available.
func getVnaClusterHcl(t *testing.T, regionHclRef string) (string, string) {
	if !testConfig.Tm.CreateNsxManager {
		t.Skip("Skipping Virtual Network Appliance Cluster creation: NSX Manager configuration is not allowed in config file")
		return "", ""
	}

	return `
provider "nsxt" {
  host                 = "` + testConfig.Tm.NsxManagerUrl + `"
  username             = "` + testConfig.Tm.NsxManagerUsername + `"
  password             = "` + testConfig.Tm.NsxManagerPassword + `"
  allow_unverified_ssl = true
}

data "nsxt_policy_transport_zone" "overlay" {
  transport_type = "OVERLAY_STANDARD"
  is_default     = true
}

resource "nsxt_policy_virtual_network_appliance_cluster" "test" {
  display_name          = "` + t.Name() + `"
  description           = "` + t.Name() + `"
  appliance_form_factor = "MEDIUM"
  service_type          = "VPC_SERVICES"

  advanced_configuration {
    overlay_transport_zone_path = data.nsxt_policy_transport_zone.overlay.path
  }
}

data "vcfa_virtual_network_appliance_cluster" "test" {
  name             = nsxt_policy_virtual_network_appliance_cluster.test.display_name
  region_id        = ` + regionHclRef + `.id
  sync_before_read = true
}
	`, "data.vcfa_virtual_network_appliance_cluster.test"
}

// getNsxtExternalProviders returns the external providers required by the HCL returned by getVnaClusterHcl
func getNsxtExternalProviders() map[string]resource.ExternalProvider {
	return map[string]resource.ExternalProvider{
		"nsxt": {
			VersionConstraint: nsxtProviderVersion,
			Source:            "vmware/nsxt",
		},
	}
}

func testAccCheckOrgDestroy(orgName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		tmClient := testAccProvider.Meta().(ClientContainer).tmClient
		org, err := tmClient.GetTmOrgByName(orgName)
		if org != nil {
			return fmt.Errorf("%s %s was found", labelVcfaOrg, orgName)
		}
		if !govcd.ContainsNotFound(err) {
			return fmt.Errorf("%s %s was not destroyed: %s", labelVcfaOrg, orgName, err)
		}
		return nil
	}
}

func testAccCheckVcfaOrgExists(orgResource string) resource.TestCheckFunc {
	return func(s *terraform.State) error {

		rs, ok := s.RootModule().Resources[orgResource]
		if !ok {
			return fmt.Errorf("not found: %s", orgResource)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("no %s ID is set", labelVcfaOrg)
		}

		conn := testAccProvider.Meta().(ClientContainer).tmClient
		orgName := rs.Primary.Attributes["name"]
		_, err := conn.VCDClient.GetTmOrgByName(orgName)
		if err != nil {
			return err
		}

		return nil
	}
}

// testOrgName returns an Org name unique to the test, built from the Org in the testing configuration and
// the test name. Tests that create their own Org must not share a name, so they can run in parallel
func testOrgName(t *testing.T) string {
	return testConfig.Tm.Org + "-" + t.Name()
}
