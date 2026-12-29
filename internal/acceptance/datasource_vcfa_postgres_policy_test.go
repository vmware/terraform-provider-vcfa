//go:build dsm || ALL || functional

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package acceptance

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/vmware/terraform-provider-vcfa/internal/testutils"
	"github.com/vmware/terraform-provider-vcfa/internal/testutils/providertest"
	"github.com/vmware/terraform-provider-vcfa/vcfa"
)

// TestAccVcfaPostgresPolicy reads the Effective policy for PostgreSQL clusters in the Supervisor
// Namespace of the "dsm" block of the test configuration. It asserts no specific values, only that
// the attributes are set and that every VM class has a positive cpu and memory_gib. Written
// against the specification; not run, as no lab exists yet.
func TestAccVcfaPostgresPolicy(t *testing.T) {
	testutils.SkipIfSysAdmin(t)
	cfg := testutils.GetTestConfig(t)
	params := testutils.StringMap{
		"Project":   cfg.Dsm.Project,
		"Namespace": cfg.Dsm.Namespace,
		"FuncName":  t.Name(),
	}
	testutils.TestParamsNotEmpty(t, params)
	configText := testutils.TemplateFill(t, testAccVcfaPostgresPolicyConfig, params)
	testutils.DebugPrintf("#[DEBUG] CONFIGURATION: %s\n", configText)

	ds := "data.vcfa_postgres_policy.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: providertest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: configText,
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(ds, "id", params["Project"].(string)+vcfa.ImportSeparator+params["Namespace"].(string)),
				resource.TestCheckResourceAttrSet(ds, "versions.#"),
				resource.TestCheckResourceAttrSet(ds, "allowed_version_prefixes.#"),
				resource.TestCheckResourceAttrSet(ds, "infrastructure_policies.#"),
				resource.TestCheckResourceAttrSet(ds, "allowed_replicas.#"),
				resource.TestCheckResourceAttrSet(ds, "any_backup_location"),
				resource.TestCheckResourceAttrSet(ds, "backups"),
				resource.TestCheckResourceAttrSet(ds, "maintenance_window"),
				checkVMClassSizesPositive(ds),
			),
		}},
	})
}

// checkVMClassSizesPositive checks that every infrastructure_policies.*.vm_classes.* entry has a
// cpu and memory_gib above zero.
func checkVMClassSizesPositive(address string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[address]
		if !ok {
			return fmt.Errorf("%s not found in state", address)
		}
		for key, value := range rs.Primary.Attributes {
			if !strings.Contains(key, ".vm_classes.") || (!strings.HasSuffix(key, ".cpu") && !strings.HasSuffix(key, ".memory_gib")) {
				continue
			}
			n, err := strconv.ParseInt(value, 10, 64)
			if err != nil || n <= 0 {
				return fmt.Errorf("%s = %q, want a positive integer", key, value)
			}
		}
		return nil
	}
}

const testAccVcfaPostgresPolicyConfig = `
data "vcfa_postgres_policy" "test" {
  context = {
    project   = "{{.Project}}"
    namespace = "{{.Namespace}}"
  }
}
`
