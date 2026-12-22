//go:build tm || contentlibrary || ALL || functional

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vcfa

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccVcfaContentLibraryProvider tests CRUD of a Content Library of type PROVIDER.
// It also tests vcfa_storage_class and vcfa_region_storage_policy data sources
func TestAccVcfaContentLibraryProvider(t *testing.T) {
	preTestChecks(t)
	defer postTestChecks(t)
	skipIfNotSysAdmin(t)

	nsxManagerHcl, nsxManagerHclRef := getNsxManagerHcl(t)
	vCenterHcl, vCenterHclRef := getVCenterHcl(t, nsxManagerHclRef)
	regionHcl, regionHclRef := getRegionHcl(t, vCenterHclRef, nsxManagerHclRef)

	var params = StringMap{
		"Name":                t.Name(),
		"RegionId":            fmt.Sprintf("%s.id", regionHclRef),
		"RegionStoragePolicy": testConfig.Tm.StorageClass,
		"VsphereUsername":     testConfig.Tm.VcenterUsername,
		"VspherePassword":     testConfig.Tm.VcenterPassword,
		"VsphereUrl":          strings.Split(testConfig.Tm.VcenterUrl, "://")[1],
		"VsphereDatacenter":   testConfig.Tm.VcenterDatacenter,
		"VsphereDatastore":    testConfig.Tm.VcenterDatastore,
		"Tags":                "tm contentlibrary",
	}
	testParamsNotEmpty(t, params)

	preRequisites := vCenterHcl + nsxManagerHcl + regionHcl

	// TODO: TM: There shouldn't be a need to create `preRequisites` separately, but region
	// creation fails if it is spawned instantly after adding vCenter, therefore this extra step
	// give time (with additional 'refresh' and 'refresh storage policies' operations on vCenter)
	skipBinaryTest := "# skip-binary-test: prerequisite buildup for acceptance tests"
	configText0 := templateFill(vCenterHcl+nsxManagerHcl+skipBinaryTest, params)
	params["FuncName"] = t.Name() + "-step0"

	configText1 := templateFill(preRequisites+testAccVcfaContentLibraryProviderStep1, params)
	params["FuncName"] = t.Name() + "-step2"
	params["Name"] = t.Name() + "Updated"
	configText2 := templateFill(preRequisites+testAccVcfaContentLibraryProviderStep1, params)
	params["FuncName"] = t.Name() + "-step3"
	configText3 := templateFill(preRequisites+testAccVcfaContentLibraryProviderStep3, params)

	debugPrintf("#[DEBUG] CONFIGURATION step1: %s\n", configText1)
	debugPrintf("#[DEBUG] CONFIGURATION step2: %s\n", configText2)
	debugPrintf("#[DEBUG] CONFIGURATION step3: %s\n", configText3)
	if vcfaShortTest {
		t.Skip(acceptanceTestsSkipped)
		return
	}

	resourceName := "vcfa_content_library.cl"
	resourceNameSubscribed := "vcfa_content_library.cl_subscribed"
	dsRegionStoragePolicy := "data.vcfa_region_storage_policy.sp"
	dsStorageClass := "data.vcfa_storage_class.sc"

	cachedId := &testCachedFieldValue{}

	resource.Test(t, resource.TestCase{
		ProviderFactories: testAccProviders,
		ExternalProviders: map[string]resource.ExternalProvider{
			"vsphere": {
				VersionConstraint: vsphereProviderVersion,
				Source:            "hashicorp/vsphere",
			},
		},
		Steps: []resource.TestStep{
			{
				Config: configText0,
			},
			{
				Config: configText1,
				Check: resource.ComposeAggregateTestCheckFunc(
					// Region Storage Policy
					resource.TestCheckResourceAttr(dsRegionStoragePolicy, "name", testConfig.Tm.StorageClass),
					resource.TestCheckResourceAttrPair(dsRegionStoragePolicy, "region_id", regionHclRef, "id"),
					resource.TestMatchResourceAttr(dsRegionStoragePolicy, "description", regexp.MustCompile(`.*`)),
					resource.TestCheckResourceAttr(dsRegionStoragePolicy, "status", "READY"),
					resource.TestCheckResourceAttrSet(dsRegionStoragePolicy, "storage_capacity_mb"),
					resource.TestCheckResourceAttrSet(dsRegionStoragePolicy, "storage_consumed_mb"),

					// Storage Class
					resource.TestCheckResourceAttr(dsStorageClass, "name", testConfig.Tm.StorageClass),
					resource.TestCheckResourceAttrPair(dsStorageClass, "region_id", regionHclRef, "id"),
					resource.TestCheckResourceAttrSet(dsStorageClass, "storage_capacity_mib"),
					resource.TestCheckResourceAttrSet(dsStorageClass, "storage_consumed_mib"),
					ifVcfaVersionAtLeast("9.1.0",
						resource.TestCheckResourceAttrSet(dsStorageClass, "kubernetes_compliant_name"),
					),
					ifVcfaVersionAtLeast("9.1.2",
						resource.TestCheckResourceAttrSet(dsStorageClass, "is_restricted"),
					),
					resource.TestMatchResourceAttr(dsStorageClass, "zone_ids.#", regexp.MustCompile("[0-9]+")),

					// Content Library
					cachedId.cacheTestResourceFieldValue(resourceName, "id"),
					resource.TestCheckResourceAttr(resourceName, "name", t.Name()),
					resource.TestMatchResourceAttr(resourceName, "org_id", regexp.MustCompile("urn:vcloud:org:")),
					resource.TestCheckResourceAttr(resourceName, "description", t.Name()),
					resource.TestCheckResourceAttr(resourceName, "storage_class_ids.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "auto_attach", "true"), // Always true for PROVIDER libraries
					resource.TestCheckResourceAttrSet(resourceName, "creation_date"),
					resource.TestCheckResourceAttr(resourceName, "is_shared", "true"), // Always true for PROVIDER libraries
					resource.TestCheckResourceAttr(resourceName, "is_subscribed", "false"),
					resource.TestCheckResourceAttr(resourceName, "library_type", "PROVIDER"),
					resource.TestCheckResourceAttr(resourceName, "subscription_config.#", "0"),
					resource.TestMatchResourceAttr(resourceName, "version_number", regexp.MustCompile("[0-9]")),
					resource.TestCheckResourceAttr(resourceName, "is_project_scoped", "false"),
					resource.TestCheckResourceAttr(resourceName, "all_projects_permission", ""),
					resource.TestCheckResourceAttr(resourceName, "project_permissions.#", "0"),
					resource.TestCheckResourceAttrSet(resourceName, "status"),

					// Subscribed Content Library
					resource.TestCheckResourceAttr(resourceNameSubscribed, "name", t.Name()+"Subscribed"),
					resource.TestMatchResourceAttr(resourceNameSubscribed, "org_id", regexp.MustCompile("urn:vcloud:org:")),
					resource.TestMatchResourceAttr(resourceNameSubscribed, "description", regexp.MustCompile(".*")), // Description is taken from publisher library
					resource.TestCheckResourceAttr(resourceNameSubscribed, "storage_class_ids.#", "1"),
					resource.TestCheckResourceAttr(resourceNameSubscribed, "auto_attach", "true"), // Always true for PROVIDER libraries
					resource.TestCheckResourceAttrSet(resourceNameSubscribed, "creation_date"),
					resource.TestCheckResourceAttr(resourceNameSubscribed, "is_shared", "true"), // Always true for PROVIDER libraries
					resource.TestCheckResourceAttr(resourceNameSubscribed, "is_subscribed", "true"),
					resource.TestCheckResourceAttr(resourceNameSubscribed, "library_type", "PROVIDER"),
					resource.TestCheckResourceAttr(resourceNameSubscribed, "subscription_config.#", "1"),
					resource.TestCheckResourceAttrPair(resourceNameSubscribed, "subscription_config.0.subscription_url", "vsphere_content_library.publisher_content_library", "publication.0.publish_url"),
					resource.TestCheckResourceAttr(resourceNameSubscribed, "subscription_config.0.password", "password"),
					resource.TestMatchResourceAttr(resourceNameSubscribed, "version_number", regexp.MustCompile("[0-9]")),
					resource.TestCheckResourceAttr(resourceNameSubscribed, "is_project_scoped", "false"),
					resource.TestCheckResourceAttr(resourceNameSubscribed, "all_projects_permission", ""),
					resource.TestCheckResourceAttr(resourceNameSubscribed, "project_permissions.#", "0"),
					resource.TestCheckResourceAttrSet(resourceNameSubscribed, "status"),
				),
			},
			{
				Config: configText2,
				Check: resource.ComposeAggregateTestCheckFunc(
					cachedId.testCheckCachedResourceFieldValue(resourceName, "id"),
					resource.TestCheckResourceAttr(resourceName, "name", t.Name()+"Updated"),
					resource.TestCheckResourceAttr(resourceName, "description", t.Name()+"Updated"),
					resource.TestCheckResourceAttr(resourceNameSubscribed, "name", t.Name()+"UpdatedSubscribed"),
				),
			},
			{
				Config: configText3,
				Check: resource.ComposeAggregateTestCheckFunc(
					resourceFieldsEqual(resourceName, "data.vcfa_content_library.cl_ds", []string{
						"%", // Does not have delete_recursive, delete_force
						"delete_recursive",
						"delete_force",
						"subscription_config.0.%", // Does not have password
						"subscription_config.0.password",
					}),
					resourceFieldsEqual(resourceNameSubscribed, "data.vcfa_content_library.cl_subscribed_ds", []string{
						"%", // Does not have delete_recursive, delete_force
						"delete_recursive",
						"delete_force",
						"subscription_config.0.%", // Does not have password
						"subscription_config.0.password",
					}),
				),
			},
			{
				ResourceName:      "vcfa_content_library.cl",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateId:     fmt.Sprintf("System%s%s", ImportSeparator, params["Name"]),
				ImportStateVerifyIgnore: []string{
					"delete_recursive",
					"delete_force",
				},
			},
		},
	})
}

const testAccVcfaContentLibraryPrerequisites = `
provider "vsphere" {
  user                 = "{{.VsphereUsername}}"
  password             = "{{.VspherePassword}}"
  vsphere_server       = "{{.VsphereUrl}}"
  allow_unverified_ssl = true
}

data "vsphere_datacenter" "dc" {
  name = "{{.VsphereDatacenter}}"
}

data "vsphere_datastore" "ds" {
  name          = "{{.VsphereDatastore}}"
  datacenter_id = data.vsphere_datacenter.dc.id
}

locals {
  vsphere_content_library_password = "password"
}

resource "vsphere_content_library" "publisher_content_library" {
  name            = "{{.Name}}Publisher"
  description     = "A publishing content library for {{.Name}} Terraform test"
  storage_backing = [data.vsphere_datastore.ds.id]
  publication {
    authentication_method = "NONE"
    username              = "vcsp"
    password              = local.vsphere_content_library_password
    published             = true
  }
}
`

const testAccVcfaContentLibraryProviderStep1 = testAccVcfaContentLibraryPrerequisites + `
data "vcfa_org" "system" {
  name = "System"
}

data "vcfa_region_storage_policy" "sp" {
  region_id = {{.RegionId}}
  name      = "{{.RegionStoragePolicy}}"
}

data "vcfa_storage_class" "sc" {
  region_id = {{.RegionId}}
  name      = "{{.RegionStoragePolicy}}"
}

resource "vcfa_content_library" "cl" {
  org_id      = data.vcfa_org.system.id
  name        = "{{.Name}}"
  description = "{{.Name}}"
  storage_class_ids = [
    data.vcfa_storage_class.sc.id
  ]
  delete_force = true
  delete_recursive = true
}

resource "vcfa_content_library" "cl_subscribed" {
  org_id      = data.vcfa_org.system.id
  name        = "{{.Name}}Subscribed"
  storage_class_ids = [
    data.vcfa_storage_class.sc.id
  ]
  subscription_config {
    password         = local.vsphere_content_library_password
    subscription_url = vsphere_content_library.publisher_content_library.publication[0].publish_url
  }
  delete_force = true
  delete_recursive = true
}
`

const testAccVcfaContentLibraryProviderStep3 = testAccVcfaContentLibraryProviderStep1 + `
data "vcfa_content_library" "cl_ds" {
  org_id = vcfa_content_library.cl.org_id
  name   = vcfa_content_library.cl.name
}

data "vcfa_content_library" "cl_subscribed_ds" {
  org_id = vcfa_content_library.cl_subscribed.org_id
  name   = vcfa_content_library.cl_subscribed.name
}
`

// TestAccVcfaContentLibraryTenant tests CRUD of a Content Library of type TENANT.
func TestAccVcfaContentLibraryTenant(t *testing.T) {
	preTestChecks(t)
	defer postTestChecks(t)
	skipIfNotSysAdmin(t)

	nsxManagerHcl, nsxManagerHclRef := getNsxManagerHcl(t)
	vCenterHcl, vCenterHclRef := getVCenterHcl(t, nsxManagerHclRef)
	regionHcl, regionHclRef := getRegionHcl(t, vCenterHclRef, nsxManagerHclRef)
	vmClassesHcl, vmClassesRefs := getRegionVmClassesHcl(t, regionHclRef)

	var params = StringMap{
		"Org":                 testOrgName(t),
		"Username":            "test-user",
		"Password":            "long-change-ME1",
		"Name":                t.Name(),
		"Name2":               t.Name() + "2",
		"Name3":               t.Name() + "3",
		"RegionId":            fmt.Sprintf("%s.id", regionHclRef),
		"SupervisorName":      testConfig.Tm.VcenterSupervisor,
		"SupervisorZoneName":  testConfig.Tm.VcenterSupervisorZone,
		"StorageClass":        testConfig.Tm.StorageClass,
		"VcenterRef":          vCenterHclRef,
		"VsphereUsername":     testConfig.Tm.VcenterUsername,
		"VspherePassword":     testConfig.Tm.VcenterPassword,
		"VsphereUrl":          strings.Split(testConfig.Tm.VcenterUrl, "://")[1],
		"VsphereDatacenter":   testConfig.Tm.VcenterDatacenter,
		"VsphereDatastore":    testConfig.Tm.VcenterDatastore,
		"RegionStoragePolicy": testConfig.Tm.StorageClass,
		"RegionVmClassRefs":   strings.Join(vmClassesRefs, ".id,\n    ") + ".id",
		"VcfaUrl":             testConfig.Provider.Url,
		"Tags":                "tm contentlibrary",
		"ProjectName":         "tf-project",
	}
	testParamsNotEmpty(t, params)

	preRequisites := vCenterHcl + nsxManagerHcl + regionHcl + vmClassesHcl

	// TODO: TM: There shouldn't be a need to create `preRequisites` separately, but region
	// creation fails if it is spawned instantly after adding vCenter, therefore this extra step
	// give time (with additional 'refresh' and 'refresh storage policies' operations on vCenter)
	skipBinaryTest := "# skip-binary-test: prerequisite buildup for acceptance tests"
	configText0 := templateFill(vCenterHcl+nsxManagerHcl+skipBinaryTest, params)
	params["FuncName"] = t.Name() + "-step0"

	configText1 := templateFill(preRequisites+testAccVcfaContentLibraryTenantStep1, params)
	params["FuncName"] = t.Name() + "-step2"
	params["Name"] = t.Name() + "Updated"
	params["Name2"] = t.Name() + "2Updated"
	configText2 := templateFill(preRequisites+testAccVcfaContentLibraryTenantStep1, params)
	params["FuncName"] = t.Name() + "-step3"
	configText3 := templateFill(preRequisites+testAccVcfaContentLibraryTenantStep3, params)
	params["FuncName"] = t.Name() + "-step4"
	configText4 := templateFill(preRequisites+testAccVcfaContentLibraryTenantStep4, params)

	debugPrintf("#[DEBUG] CONFIGURATION step1: %s\n", configText1)
	debugPrintf("#[DEBUG] CONFIGURATION step2: %s\n", configText2)
	debugPrintf("#[DEBUG] CONFIGURATION step3: %s\n", configText3)
	debugPrintf("#[DEBUG] CONFIGURATION step4: %s\n", configText4)
	if vcfaShortTest {
		t.Skip(acceptanceTestsSkipped)
		return
	}

	cl1 := "vcfa_content_library.cl1"
	cl2 := "vcfa_content_library.cl2"
	cl3 := "vcfa_content_library.cl3"
	clSubscribed := "vcfa_content_library.cl_subscribed"
	clAllProjectsScoped := "vcfa_content_library.cl_all_projects_scoped"
	clProjectScoped := "vcfa_content_library.cl_project_scoped"

	cachedId := &testCachedFieldValue{}

	// This test uses also a provider config block logged in as a Tenant user, so we can not only test that administrators
	// can create tenant libraries, but also tenant users can. This is a function and not a map to be lazy evaluated, as
	// the given user is created after some testing steps.
	multipleFactories := func() map[string]func() (*schema.Provider, error) {
		return map[string]func() (*schema.Provider, error){
			"vcfa": func() (*schema.Provider, error) {
				return testAccProvider, nil
			},
			"vcfatenant": func() (*schema.Provider, error) {
				return testOrgProvider(testOrgName(t), params["Username"].(string), params["Password"].(string)), nil
			},
		}
	}
	externalProviders := map[string]resource.ExternalProvider{
		"vsphere": {
			VersionConstraint: vsphereProviderVersion,
			Source:            "hashicorp/vsphere",
		},
	}

	// Before this test ends we need to clean up the clients cache, because we create an Org user
	// and use it to login with the provider. Using same credentials and org name could lead to errors if this user
	// remains cached.
	defer cachedVCDClients.reset()

	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ProviderFactories: testAccProviders,
				ExternalProviders: externalProviders,
				Config:            configText0,
			},
			{
				ProviderFactories: testAccProviders,
				ExternalProviders: externalProviders,
				Config:            configText1,
				Check: resource.ComposeAggregateTestCheckFunc(
					// First content library
					cachedId.cacheTestResourceFieldValue(cl1, "id"),
					resource.TestCheckResourceAttr(cl1, "name", t.Name()),
					resource.TestCheckResourceAttrPair(cl1, "org_id", "vcfa_org.test", "id"),
					resource.TestCheckResourceAttr(cl1, "description", t.Name()),
					resource.TestCheckResourceAttr(cl1, "storage_class_ids.#", "1"),
					resource.TestCheckResourceAttr(cl1, "auto_attach", "true"), // Defaults to true for TENANT libraries
					resource.TestCheckResourceAttrSet(cl1, "creation_date"),
					resource.TestCheckResourceAttr(cl1, "is_shared", "false"), // Always false for TENANT libraries
					resource.TestCheckResourceAttr(cl1, "is_subscribed", "false"),
					resource.TestCheckResourceAttr(cl1, "library_type", "TENANT"),
					resource.TestCheckResourceAttr(cl1, "subscription_config.#", "0"),
					resource.TestMatchResourceAttr(cl1, "version_number", regexp.MustCompile("[1-9]")),
					resource.TestCheckResourceAttr(cl1, "is_project_scoped", "false"),
					resource.TestCheckResourceAttr(cl1, "all_projects_permission", ""),
					resource.TestCheckResourceAttr(cl1, "project_permissions.#", "0"),
					resource.TestCheckResourceAttrSet(cl1, "status"),

					// Second content library
					resource.TestCheckResourceAttr(cl2, "name", t.Name()+"2"),
					resource.TestCheckResourceAttrPair(cl2, "org_id", "vcfa_org.test", "id"),
					resource.TestCheckResourceAttr(cl2, "description", t.Name()+"2"),
					resource.TestCheckResourceAttr(cl2, "storage_class_ids.#", "1"),
					resource.TestCheckResourceAttr(cl2, "auto_attach", "false"),
					resource.TestCheckResourceAttrSet(cl2, "creation_date"),
					resource.TestCheckResourceAttr(cl2, "is_shared", "false"), // Always false for TENANT libraries
					resource.TestCheckResourceAttr(cl2, "is_subscribed", "false"),
					resource.TestCheckResourceAttr(cl2, "library_type", "TENANT"),
					resource.TestCheckResourceAttr(cl2, "subscription_config.#", "0"),
					resource.TestMatchResourceAttr(cl2, "version_number", regexp.MustCompile("[1-9]")),
					resource.TestCheckResourceAttr(cl2, "is_project_scoped", "false"),
					resource.TestCheckResourceAttr(cl2, "all_projects_permission", ""),
					resource.TestCheckResourceAttr(cl2, "project_permissions.#", "0"),
					resource.TestCheckResourceAttrSet(cl2, "status"),

					// Subscribed Content Library
					resource.TestCheckResourceAttr(clSubscribed, "name", t.Name()+"Subscribed"),
					resource.TestCheckResourceAttrPair(clSubscribed, "org_id", "vcfa_org.test", "id"),
					resource.TestMatchResourceAttr(clSubscribed, "description", regexp.MustCompile(".*")), // Description is taken from publisher library
					resource.TestCheckResourceAttr(clSubscribed, "storage_class_ids.#", "1"),
					resource.TestCheckResourceAttr(clSubscribed, "auto_attach", "true"), // Defaults to true for TENANT librariess
					resource.TestCheckResourceAttrSet(clSubscribed, "creation_date"),
					resource.TestCheckResourceAttr(clSubscribed, "is_shared", "false"), // Always false for TENANT libraries
					resource.TestCheckResourceAttr(clSubscribed, "is_subscribed", "true"),
					resource.TestCheckResourceAttr(clSubscribed, "library_type", "TENANT"),
					resource.TestCheckResourceAttr(clSubscribed, "subscription_config.#", "1"),
					resource.TestCheckResourceAttrPair(clSubscribed, "subscription_config.0.subscription_url", "vsphere_content_library.publisher_content_library", "publication.0.publish_url"),
					resource.TestCheckResourceAttr(clSubscribed, "subscription_config.0.password", "password"),
					resource.TestMatchResourceAttr(clSubscribed, "version_number", regexp.MustCompile("[0-9]")),
					resource.TestCheckResourceAttr(clSubscribed, "is_project_scoped", "false"),
					resource.TestCheckResourceAttr(clSubscribed, "all_projects_permission", ""),
					resource.TestCheckResourceAttr(clSubscribed, "project_permissions.#", "0"),
					resource.TestCheckResourceAttrSet(clSubscribed, "status"),
				),
			},
			{
				ProviderFactories: testAccProviders,
				ExternalProviders: externalProviders,
				Config:            configText2,
				Check: resource.ComposeAggregateTestCheckFunc(
					cachedId.testCheckCachedResourceFieldValue(cl1, "id"),
					resource.TestCheckResourceAttr(cl1, "name", t.Name()+"Updated"),
					resource.TestCheckResourceAttr(cl2, "name", t.Name()+"2Updated"),
					resource.TestCheckResourceAttr(clSubscribed, "name", t.Name()+"UpdatedSubscribed"),
				),
			},
			{
				ProviderFactories: multipleFactories(),
				ExternalProviders: externalProviders,
				PreConfig: func() {
					createProject(t, params["Org"].(string), params["Username"].(string), params["Password"].(string), params["ProjectName"].(string))
				},
				Config: configText3,
				Check: resource.ComposeAggregateTestCheckFunc(
					// Tenant content library
					resource.TestCheckResourceAttr(cl3, "name", t.Name()+"3"),
					resource.TestCheckResourceAttrPair(cl3, "org_id", "vcfa_org.test", "id"),
					resource.TestCheckResourceAttr(cl3, "description", t.Name()+"3"),
					resource.TestCheckResourceAttr(cl3, "storage_class_ids.#", "1"),
					resource.TestCheckResourceAttr(cl3, "auto_attach", "true"),
					resource.TestCheckResourceAttrSet(cl3, "creation_date"),
					resource.TestCheckResourceAttr(cl3, "is_shared", "false"), // Always false for TENANT libraries
					resource.TestCheckResourceAttr(cl3, "is_subscribed", "false"),
					resource.TestCheckResourceAttr(cl3, "library_type", "TENANT"),
					resource.TestCheckResourceAttr(cl3, "subscription_config.#", "0"),
					resource.TestMatchResourceAttr(cl3, "version_number", regexp.MustCompile("[1-9]")),
					resource.TestCheckResourceAttr(cl3, "is_project_scoped", "false"),
					resource.TestCheckResourceAttr(cl3, "all_projects_permission", ""),
					resource.TestCheckResourceAttr(cl3, "project_permissions.#", "0"),
					resource.TestCheckResourceAttrSet(cl3, "status"),

					// Tenant Project Scoped Content Library for all projects in the organization
					resource.TestCheckResourceAttr(clAllProjectsScoped, "name", t.Name()+"3AllProjectsScoped"),
					resource.TestCheckResourceAttrPair(clAllProjectsScoped, "org_id", "vcfa_org.test", "id"),
					resource.TestCheckResourceAttr(clAllProjectsScoped, "storage_class_ids.#", "1"),
					resource.TestCheckResourceAttr(clAllProjectsScoped, "auto_attach", "true"), // Defaults to true for TENANT libraries
					resource.TestCheckResourceAttrSet(clAllProjectsScoped, "creation_date"),
					resource.TestCheckResourceAttr(clAllProjectsScoped, "is_shared", "false"), // Always false for TENANT libraries
					resource.TestCheckResourceAttr(clAllProjectsScoped, "is_subscribed", "false"),
					resource.TestCheckResourceAttr(clAllProjectsScoped, "library_type", "TENANT"),
					resource.TestCheckResourceAttr(clAllProjectsScoped, "subscription_config.#", "0"),
					resource.TestMatchResourceAttr(clAllProjectsScoped, "version_number", regexp.MustCompile("[1-9]")),
					resource.TestCheckResourceAttr(clAllProjectsScoped, "is_project_scoped", "true"),
					resource.TestCheckResourceAttr(clAllProjectsScoped, "all_projects_permission", "READ_ONLY"),
					resource.TestCheckResourceAttr(clAllProjectsScoped, "project_permissions.#", "0"),
					resource.TestCheckResourceAttrSet(clAllProjectsScoped, "status"),

					// Tenant Project Scoped Content Library for a specific project in the organization
					resource.TestCheckResourceAttr(clProjectScoped, "name", t.Name()+"3ProjectScoped"),
					resource.TestCheckResourceAttrPair(clProjectScoped, "org_id", "vcfa_org.test", "id"),
					resource.TestCheckResourceAttr(clProjectScoped, "storage_class_ids.#", "1"),
					resource.TestCheckResourceAttr(clProjectScoped, "auto_attach", "true"), // Defaults to true for TENANT libraries
					resource.TestCheckResourceAttrSet(clProjectScoped, "creation_date"),
					resource.TestCheckResourceAttr(clProjectScoped, "is_shared", "false"), // Always false for TENANT libraries
					resource.TestCheckResourceAttr(clProjectScoped, "is_subscribed", "false"),
					resource.TestCheckResourceAttr(clProjectScoped, "library_type", "TENANT"),
					resource.TestCheckResourceAttr(clProjectScoped, "subscription_config.#", "0"),
					resource.TestMatchResourceAttr(clProjectScoped, "version_number", regexp.MustCompile("[1-9]")),
					resource.TestCheckResourceAttr(clProjectScoped, "is_project_scoped", "true"),
					resource.TestCheckResourceAttr(clProjectScoped, "all_projects_permission", ""),
					resource.TestCheckResourceAttr(clProjectScoped, "project_permissions.#", "1"),
					resource.TestCheckResourceAttr(clProjectScoped, "project_permissions.0.permissions", "READ_WRITE"),
					resource.TestCheckResourceAttr(clProjectScoped, "project_permissions.0.project_name", params["ProjectName"].(string)),
					resource.TestCheckResourceAttrSet(clProjectScoped, "status"),
				),
			},
			{
				ProviderFactories: multipleFactories(),
				ExternalProviders: externalProviders,
				Config:            configText4,
				Check: resource.ComposeAggregateTestCheckFunc(
					resourceFieldsEqual(cl1, "data.vcfa_content_library.cl_ds1", []string{
						"%", // Does not have delete_recursive, delete_force
						"delete_recursive",
						"delete_force",
						"subscription_config.0.%", // Does not have password
						"subscription_config.0.password",
					}),
					resourceFieldsEqual(cl2, "data.vcfa_content_library.cl_ds2", []string{
						"%",
						"delete_recursive",
						"delete_force",
						"subscription_config.0.%", // Does not have password
						"subscription_config.0.password",
					}),
					resourceFieldsEqual(cl3, "data.vcfa_content_library.cl_ds3", []string{
						"%",
						"delete_recursive",
						"delete_force",
						"subscription_config.0.%", // Does not have password
						"subscription_config.0.password",
					}),
					resourceFieldsEqual(cl3, "data.vcfa_content_library.cl_ds3tenant", []string{
						"%",
						"delete_recursive",
						"delete_force",
						"subscription_config.0.%", // Does not have password
						"subscription_config.0.password",
					}),
					resourceFieldsEqual(clSubscribed, "data.vcfa_content_library.cl_subscribed_ds", []string{
						"%",
						"delete_recursive",
						"delete_force",
						"subscription_config.0.%", // Does not have password
						"subscription_config.0.password",
					}),
					resourceFieldsEqual(clAllProjectsScoped, "data.vcfa_content_library.cl_all_projects_scoped_dstenant", []string{
						"%",
						"delete_recursive",
						"delete_force",
						"subscription_config.0.%", // Does not have password
						"subscription_config.0.password",
					}),
					resourceFieldsEqual(clProjectScoped, "data.vcfa_content_library.cl_project_scoped_dstenant", []string{
						"%",
						"delete_recursive",
						"delete_force",
						"subscription_config.0.%", // Does not have password
						"subscription_config.0.password",
					}),
				),
			},
			{
				// Shrink config so Terraform destroys tenant libraries that reference the API-created project
				// (still needed through the datasource step above).
				ProviderFactories: multipleFactories(),
				ExternalProviders: externalProviders,
				Config:            configText2,
				Check:             resource.ComposeTestCheckFunc(),
			},
			{
				// Project-scoped libraries are gone; safe to delete the project before import (import does not use it).
				PreConfig: func() {
					removeProject(t, params["Org"].(string), params["Username"].(string), params["Password"].(string), params["ProjectName"].(string))
				},
				ProviderFactories: multipleFactories(),
				ExternalProviders: externalProviders,
				Config:            configText2,
				Check:             resource.ComposeTestCheckFunc(),
			},
			{
				// Note: Without environment variables, this does not work. It complains about
				// arguments not set in the "vsphere" provider, and could not find a way to fix it.
				// I believe it's some interference with multiple ProviderFactories, as this does not happen
				// in TestAccVcfaContentLibraryProvider test above, which does pretty much the same but doesn't rely
				// on multiple ProviderFactories.
				PreConfig: func() {
					err := os.Setenv("VSPHERE_USER", testConfig.Tm.VcenterUsername)
					if err != nil {
						t.Fatal(err)
					}
					err = os.Setenv("VSPHERE_PASSWORD", testConfig.Tm.VcenterPassword)
					if err != nil {
						t.Fatal(err)
					}
					err = os.Setenv("VSPHERE_SERVER", strings.Split(testConfig.Tm.VcenterUrl, "://")[1])
					if err != nil {
						t.Fatal(err)
					}
					err = os.Setenv("VSPHERE_ALLOW_UNVERIFIED_SSL", "true")
					if err != nil {
						t.Fatal(err)
					}
				},
				ProviderFactories: multipleFactories(),
				ExternalProviders: externalProviders,
				ResourceName:      cl1,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateId:     fmt.Sprintf("%s%s%s", params["Org"].(string), ImportSeparator, params["Name"].(string)),
				ImportStateVerifyIgnore: []string{
					"delete_recursive",
					"delete_force",
				},
			},
		},
	})
}

const testAccVcfaContentLibraryTenantPrerequisites = `
resource "vcfa_org" "test" {
  provider     = vcfa
  name         = "{{.Org}}"
  display_name = "{{.Org}}"
  description  = "{{.Org}}"
}

resource "vcfa_org_settings" "allow" {
  org_id                                 = vcfa_org.test.id
  can_create_subscribed_libraries        = true
  quarantine_content_library_items       = false
  can_subscribe_to_third_party_libraries = true
}

data "vcfa_role" "org-admin" {
  provider = vcfa
  org_id   = vcfa_org.test.id
  name     = "Organization Administrator"
}

resource "vcfa_org_local_user" "user" {
  provider = vcfa
  org_id   = vcfa_org.test.id
  role_ids = [data.vcfa_role.org-admin.id]
  username = "{{.Username}}"
  password = "{{.Password}}"
}

data "vcfa_supervisor" "test" {
  provider   = vcfa
  name       = "{{.SupervisorName}}"
  vcenter_id = {{.VcenterRef}}.id
  depends_on = [{{.VcenterRef}}]
}

data "vcfa_region_zone" "test" {
  provider  = vcfa
  region_id = {{.RegionId}}
  name      = "{{.SupervisorZoneName}}"
}

data "vcfa_region_storage_policy" "sp" {
  provider  = vcfa
  name      = "{{.StorageClass}}"
  region_id = {{.RegionId}}
}

resource "vcfa_org_region_quota" "test" {
  provider       = vcfa
  org_id         = vcfa_org.test.id
  region_id      = {{.RegionId}}
  supervisor_ids = [data.vcfa_supervisor.test.id]
  zone_resource_allocations {
    region_zone_id         = data.vcfa_region_zone.test.id
    cpu_limit_mhz          = 1900
    cpu_reservation_mhz    = 90
    memory_limit_mib       = 500
    memory_reservation_mib = 200
  }
  region_vm_class_ids = [
    {{.RegionVmClassRefs}}
  ]
  region_storage_policy {
    region_storage_policy_id = data.vcfa_region_storage_policy.sp.id
    storage_limit_mib        = 1024
  }

  # This explicit dependency avoids that the user from the org is deleted
  # before any child object from the Region Quota
  depends_on = [vcfa_org_local_user.user]
}
`

const testAccVcfaContentLibraryTenantStep1 = testAccVcfaContentLibraryPrerequisites + testAccVcfaContentLibraryTenantPrerequisites + `
data "vcfa_storage_class" "sc" {
  provider  = vcfa
  region_id = {{.RegionId}}
  name      = data.vcfa_region_storage_policy.sp.name
}

resource "vcfa_content_library" "cl1" {
  provider    = vcfa
  org_id      = vcfa_org_region_quota.test.org_id # Explicit dependency on Region Quota
  name        = "{{.Name}}"
  description = "{{.Name}}"
  storage_class_ids = [
    data.vcfa_storage_class.sc.id
  ]
  delete_recursive = true
}

resource "vcfa_content_library" "cl2" {
  provider    = vcfa
  org_id      = vcfa_org_region_quota.test.org_id # Explicit dependency on Region Quota
  name        = "{{.Name2}}"
  description = "{{.Name2}}"
  auto_attach = false
  storage_class_ids = [
    data.vcfa_storage_class.sc.id
  ]
  delete_force     = true # Should be ignored, otherwise it would fail
  delete_recursive = true
}

resource "vcfa_content_library" "cl_subscribed" {
  provider    = vcfa
  org_id      = vcfa_org_region_quota.test.org_id # Explicit dependency on Region Quota
  name        = "{{.Name}}Subscribed"
  storage_class_ids = [
    data.vcfa_storage_class.sc.id
  ]
  subscription_config {
    password         = local.vsphere_content_library_password
    subscription_url = vsphere_content_library.publisher_content_library.publication[0].publish_url
  }
  delete_force = true
  delete_recursive = true
}
`

const testAccVcfaContentLibraryTenantStep3 = testAccVcfaContentLibraryTenantStep1 + `
# skip-binary-test: Requires an extra provider configuration block with a tenant user

variable "project_id" {
  type = string
}

data "vcfa_storage_class" "sc-tenant" {
  provider  = vcfatenant
  region_id = {{.RegionId}}
  name      = data.vcfa_region_storage_policy.sp.name
}

resource "vcfa_content_library" "cl3" {
  provider    = vcfatenant
  org_id      = vcfa_org.test.id
  name        = "{{.Name3}}"
  description = "{{.Name3}}"
  storage_class_ids = [
    data.vcfa_storage_class.sc-tenant.id
  ]
  delete_force     = true # Should be ignored, otherwise it would fail
  delete_recursive = true

  # Explicit dependency on Region Quota.
  # A real tenant user should not need to do something like this (a Region Quota should be already provisioned),
  # but as we created the Region Quota at same time, we need to guarantee dependencies
  # so they are removed correctly afterwards.
  # Also depends on the logged in user.
  depends_on = [vcfa_org_region_quota.test, vcfa_org_local_user.user]
}

resource "vcfa_content_library" "cl_all_projects_scoped" {
  provider    = vcfatenant
  org_id      = vcfa_org.test.id
  name        = "{{.Name3}}AllProjectsScoped"
  storage_class_ids = [
    data.vcfa_storage_class.sc-tenant.id
  ]
  delete_force      = true # Should be ignored, otherwise it would fail
  delete_recursive  = true
  is_project_scoped = true
  all_projects_permission = "READ_ONLY"

  # Explicit dependency on Region Quota.
  depends_on = [vcfa_org_region_quota.test, vcfa_org_local_user.user]
}

resource "vcfa_content_library" "cl_project_scoped" {
  provider    = vcfatenant
  org_id      = vcfa_org.test.id
  name        = "{{.Name3}}ProjectScoped"
  storage_class_ids = [
    data.vcfa_storage_class.sc-tenant.id
  ]
  delete_force      = true # Should be ignored, otherwise it would fail
  delete_recursive  = true
  is_project_scoped = true
  project_permissions {
    permissions = "READ_WRITE"
    project_id  = var.project_id
  }

  # Explicit dependency on Region Quota.
  depends_on = [vcfa_org_region_quota.test, vcfa_org_local_user.user]
}
`

const testAccVcfaContentLibraryTenantStep4 = testAccVcfaContentLibraryTenantStep3 + `
# skip-binary-test: Requires an extra provider configuration block with a tenant user

data "vcfa_content_library" "cl_ds1" {
  provider = vcfa
  org_id   = vcfa_org.test.id
  name     = vcfa_content_library.cl1.name
}

data "vcfa_content_library" "cl_ds2" {
  provider = vcfa
  org_id   = vcfa_org.test.id
  name     = vcfa_content_library.cl2.name
}

data "vcfa_content_library" "cl_ds3" {
  provider = vcfa
  org_id   = vcfa_org.test.id
  name     = vcfa_content_library.cl3.name
}

data "vcfa_content_library" "cl_ds3tenant" {
  provider = vcfatenant
  org_id   = vcfa_org.test.id
  name     = vcfa_content_library.cl3.name
}

data "vcfa_content_library" "cl_subscribed_ds" {
  provider = vcfa
  org_id   = vcfa_org.test.id
  name     = vcfa_content_library.cl_subscribed.name
}

data "vcfa_content_library" "cl_all_projects_scoped_dstenant" {
  provider = vcfatenant
  org_id   = vcfa_org.test.id
  name     = vcfa_content_library.cl_all_projects_scoped.name
}

data "vcfa_content_library" "cl_project_scoped_dstenant" {
  provider = vcfatenant
  org_id   = vcfa_org.test.id
  name     = vcfa_content_library.cl_project_scoped.name
}
`
