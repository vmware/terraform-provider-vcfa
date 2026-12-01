// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package testutils

import (
	"strconv"
	"strings"
	"testing"

	"github.com/vmware/go-vcloud-director/v3/govcd"
)

// The functions below build the HCL of the infrastructure that tenant tests need, and are
// the framework-test counterparts of the helpers of the `vcfa` package tests. Each one reuses
// the entity (as a data source) when it is already configured in VCFA, and otherwise creates it
// if the testing configuration allows so. They return the HCL and its reference.

// VCenterHcl returns the HCL of the vCenter Server of the testing configuration.
func VCenterHcl(t *testing.T, client *govcd.VCDClient, nsxManagerHclRef string) (string, string) {
	t.Helper()
	cfg := GetTestConfig(t)
	vc, err := client.GetVCenterByUrl(cfg.Tm.VcenterUrl)
	if err == nil {
		PrintfVerbose("# Re-using existing vCenter Server %s\n", cfg.Tm.VcenterUrl)
		return `
data "vcfa_vcenter" "vc" {
  name = "` + vc.VSphereVCenter.Name + `"
}
`, "data.vcfa_vcenter.vc"
	}
	if !govcd.ContainsNotFound(err) {
		t.Fatal(err)
	}
	if !cfg.Tm.CreateVcenter {
		t.Skip("vCenter is not configured and configuration is not allowed in config file")
	}
	return `
resource "vcfa_vcenter" "vc" {
  name                       = "` + t.Name() + `"
  url                        = "` + cfg.Tm.VcenterUrl + `"
  auto_trust_certificate     = true
  refresh_vcenter_on_create  = true
  refresh_policies_on_create = true
  username                   = "` + cfg.Tm.VcenterUsername + `"
  password                   = "` + cfg.Tm.VcenterPassword + `"
  is_enabled                 = true
  nsx_manager_id             = ` + nsxManagerHclRef + `.id
}
`, "vcfa_vcenter.vc"
}

// NsxManagerHcl returns the HCL of the NSX Manager of the testing configuration.
func NsxManagerHcl(t *testing.T, client *govcd.VCDClient) (string, string) {
	t.Helper()
	cfg := GetTestConfig(t)
	nsxtManager, err := client.GetNsxtManagerOpenApiByUrl(cfg.Tm.NsxManagerUrl)
	if err == nil {
		PrintfVerbose("# Re-using existing NSX Manager %s\n", cfg.Tm.NsxManagerUrl)
		return `
data "vcfa_nsx_manager" "nsx_manager" {
  name = "` + nsxtManager.NsxtManagerOpenApi.Name + `"
}
`, "data.vcfa_nsx_manager.nsx_manager"
	}
	if !govcd.ContainsNotFound(err) {
		t.Fatal(err)
	}
	if !cfg.Tm.CreateNsxManager {
		t.Skip("NSX Manager is not configured and configuration is not allowed in config file")
	}
	return `
resource "vcfa_nsx_manager" "nsx_manager" {
  name                   = "` + t.Name() + `"
  description            = "` + t.Name() + `"
  username               = "` + cfg.Tm.NsxManagerUsername + `"
  password               = "` + cfg.Tm.NsxManagerPassword + `"
  url                    = "` + cfg.Tm.NsxManagerUrl + `"
  auto_trust_certificate = true
}
`, "vcfa_nsx_manager.nsx_manager"
}

// RegionHcl returns the HCL of the Region of the testing configuration.
func RegionHcl(t *testing.T, client *govcd.VCDClient, vCenterHclRef, nsxManagerHclRef string) (string, string) {
	t.Helper()
	cfg := GetTestConfig(t)
	if cfg.Tm.Region == "" {
		t.Fatalf("the property tm.region is required but it is not present in testing JSON")
	}
	region, err := client.GetRegionByName(cfg.Tm.Region)
	if err == nil {
		return `
data "vcfa_region" "region" {
  name = "` + region.Region.Name + `"
}
`, "data.vcfa_region.region"
	}
	if !govcd.ContainsNotFound(err) {
		t.Fatal(err)
	}
	if !cfg.Tm.CreateRegion {
		t.Skip("Region is not configured and configuration is not allowed in config file")
	}
	return `
data "vcfa_supervisor" "supervisor" {
  name       = "` + cfg.Tm.VcenterSupervisor + `"
  vcenter_id = ` + vCenterHclRef + `.id
  depends_on = [` + vCenterHclRef + `]
}

resource "vcfa_region" "region" {
  name                 = "` + cfg.Tm.Region + `"
  description          = "` + cfg.Tm.Region + `"
  nsx_manager_id       = ` + nsxManagerHclRef + `.id
  supervisor_ids       = [data.vcfa_supervisor.supervisor.id]
  storage_policy_names = ["` + cfg.Tm.VcenterStorageProfile + `"]
}
`, "vcfa_region.region"
}

// IpSpaceHcl returns the HCL of an IP Space in the given Region.
func IpSpaceHcl(t *testing.T, regionHclRef, nameSuffix, octet3 string) (string, string) {
	t.Helper()
	name := strings.ReplaceAll(strings.ToLower(t.Name()), "_", "-")
	return `
resource "vcfa_ip_space" "test-` + nameSuffix + `" {
  name                          = "` + name + nameSuffix + `"
  description                   = "Made using Terraform"
  region_id                     = ` + regionHclRef + `.id
  default_quota_max_subnet_size = 24
  default_quota_max_cidr_count  = 1
  default_quota_max_ip_count    = 1
  cidr_blocks {
    cidr = "32.0.` + octet3 + `.0/24"
  }
}
`, "vcfa_ip_space.test-" + nameSuffix
}

// ProviderGatewayHcl returns the HCL of the Provider Gateway of the testing configuration.
func ProviderGatewayHcl(t *testing.T, client *govcd.VCDClient, regionHclRef, ipSpaceHclRef string) (string, string) {
	t.Helper()
	cfg := GetTestConfig(t)
	if cfg.Tm.ProviderGateway == "" {
		t.Fatalf("the property tm.providerGateway is required but it is not present in testing JSON")
	}
	pg, err := client.GetTmProviderGatewayByName(cfg.Tm.ProviderGateway)
	if err == nil {
		return `
data "vcfa_provider_gateway" "test" {
  name      = "` + pg.TmProviderGateway.Name + `"
  region_id = ` + regionHclRef + `.id
}
`, "data.vcfa_provider_gateway.test"
	}
	if !govcd.ContainsNotFound(err) {
		t.Fatal(err)
	}
	return `
data "vcfa_tier0_gateway" "test" {
  region_id = ` + regionHclRef + `.id
  name      = "` + cfg.Tm.NsxTier0Gateway + `"
}

resource "vcfa_provider_gateway" "test" {
  name                    = "` + cfg.Tm.ProviderGateway + `"
  description             = "ProviderGatewayHcl"
  region_id               = ` + regionHclRef + `.id
  tier0_gateway_id        = data.vcfa_tier0_gateway.test.id
  ip_space_ids            = [` + ipSpaceHclRef + `.id]
  inbound_remote_networks = ["43.12.0.0/30"]
}
`, "vcfa_provider_gateway.test"
}

// EdgeClusterHcl returns the HCL of the NSX Edge Cluster of the testing configuration.
func EdgeClusterHcl(t *testing.T, nsxManagerHclRef, regionHclRef string) (string, string) {
	t.Helper()
	cfg := GetTestConfig(t)
	if cfg.Tm.NsxEdgeCluster == "" {
		t.Fatalf("the property tm.nsxEdgeCluster is required but it is not present in testing JSON")
	}
	name := `"` + cfg.Tm.NsxEdgeCluster + `"`
	if cfg.Tm.NsxEdgeClusterSuffixRequired {
		name = `format("%s-%s", "` + cfg.Tm.NsxEdgeCluster + `", element(split("-", ` + nsxManagerHclRef + `.id), 4))`
	}
	// The Edge Clusters of a Region that is created by the test must be synchronized before they are found. The ones
	// of an existing Region (a data source) already are.
	sync := !strings.HasPrefix(regionHclRef, "data.")
	return `
data "vcfa_edge_cluster" "test" {
  name             = ` + name + `
  region_id        = ` + regionHclRef + `.id
  sync_before_read = ` + strconv.FormatBool(sync) + `
}
`, "data.vcfa_edge_cluster.test"
}

// RegionVmClassesHcl returns the HCL of the Region VM Classes of the testing configuration, and their references.
func RegionVmClassesHcl(t *testing.T, regionHclRef string) (string, []string) {
	t.Helper()
	cfg := GetTestConfig(t)
	if len(cfg.Tm.RegionVmClasses) == 0 {
		t.Fatalf("at least one Region VM Class is needed in the slice tm.regionVmClasses")
	}
	hcl := ``
	refs := make([]string, len(cfg.Tm.RegionVmClasses))
	for i, class := range cfg.Tm.RegionVmClasses {
		refs[i] = "data.vcfa_region_vm_class.region_vm_class" + strconv.Itoa(i)
		hcl += `
data "vcfa_region_vm_class" "region_vm_class` + strconv.Itoa(i) + `" {
  region_id = ` + regionHclRef + `.id
  name      = "` + class + `"
}
`
	}
	return hcl, refs
}

// OrgWithRegionHcl returns the HCL of an Org with a local Org Administrator, and the Region assigned to it with a Region
// Quota and the regional networking settings, so that the user of the Org can use the Region.
func OrgWithRegionHcl(t *testing.T, org, orgUser, orgPassword, vCenterHclRef, regionHclRef, providerGatewayHclRef, edgeClusterHclRef string) (string, string) {
	t.Helper()
	cfg := GetTestConfig(t)
	vmClassesHcl, vmClassesRefs := RegionVmClassesHcl(t, regionHclRef)
	vmClassIds := make([]string, len(vmClassesRefs))
	for i, ref := range vmClassesRefs {
		vmClassIds[i] = ref + ".id"
	}
	return vmClassesHcl + `
data "vcfa_region_zone" "test" {
  region_id = ` + regionHclRef + `.id
  name      = "` + cfg.Tm.VcenterSupervisorZone + `"
}

data "vcfa_region_storage_policy" "sp" {
  name      = "` + cfg.Tm.StorageClass + `"
  region_id = ` + regionHclRef + `.id
}

data "vcfa_supervisor" "ns_supervisor" {
  name       = "` + cfg.Tm.VcenterSupervisor + `"
  vcenter_id = ` + vCenterHclRef + `.id
}

resource "vcfa_org" "test" {
  name         = "` + org + `"
  display_name = "` + org + `"
  description  = "terraform test"
  is_enabled   = true
}

resource "vcfa_org_region_quota" "test" {
  org_id         = vcfa_org.test.id
  region_id      = ` + regionHclRef + `.id
  supervisor_ids = [data.vcfa_supervisor.ns_supervisor.id]
  zone_resource_allocations {
    region_zone_id         = data.vcfa_region_zone.test.id
    cpu_limit_mhz          = 2000
    cpu_reservation_mhz    = 1000
    memory_limit_mib       = 1024
    memory_reservation_mib = 512
  }
  region_vm_class_ids = [` + strings.Join(vmClassIds, ", ") + `]
  region_storage_policy {
    region_storage_policy_id = data.vcfa_region_storage_policy.sp.id
    storage_limit_mib        = 100
  }
}

data "vcfa_role" "org-admin" {
  org_id = vcfa_org.test.id
  name   = "Organization Administrator"
}

resource "vcfa_org_local_user" "test" {
  org_id   = vcfa_org.test.id
  role_ids = [data.vcfa_role.org-admin.id]
  username = "` + orgUser + `"
  password = "` + orgPassword + `"
}

resource "vcfa_org_networking" "test" {
  org_id   = vcfa_org.test.id
  log_name = "tftsttn"
}

resource "vcfa_org_regional_networking" "test" {
  name                = "` + t.Name() + `"
  org_id              = vcfa_org.test.id
  provider_gateway_id = ` + providerGatewayHclRef + `.id
  region_id           = ` + regionHclRef + `.id
  edge_cluster_id     = ` + edgeClusterHclRef + `.id

  # The explicit dependency for vcfa_org_region_quota prevents removing
  # the region quota before the regional networking settings
  depends_on = [vcfa_org_networking.test, vcfa_org_region_quota.test]
}
`, "vcfa_org.test"
}

// OrgTenantProviderHcl returns the HCL of a provider logged in as the local user of the Org, and its alias.
func OrgTenantProviderHcl(t *testing.T, org, orgUser, orgPassword string) (string, string) {
	t.Helper()
	cfg := GetTestConfig(t)
	return `
provider "vcfatenant" {
  user                 = "` + orgUser + `"
  password             = "` + orgPassword + `"
  auth_type            = "integrated"
  url                  = "` + cfg.Provider.Url + `"
  org                  = "` + org + `"
  allow_unverified_ssl = ` + strconv.FormatBool(cfg.Provider.AllowInsecure) + `
}
`, "vcfatenant"
}
