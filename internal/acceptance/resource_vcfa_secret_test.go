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

// TestAccVcfaSecret exercises vcfa_secret and the ephemeral vcfa_secret: create, rotate the data by
// raising data_wo_version, copy it through the ephemeral resource into a second Secret, import.
// Written against the specification; not run, as no lab exists yet. The values are generated per
// run and are not credentials.
func TestAccVcfaSecret(t *testing.T) {
	testutils.SkipIfSysAdmin(t)
	params := vmTestParams(t)

	params["Value"] = "first-" + params["Name"].(string)
	params["Version"] = "1"
	params["FuncName"] = t.Name()
	configText1 := testutils.TemplateFill(t, testAccVcfaSecretConfig, params)
	params["Value"] = "second-" + params["Name"].(string)
	params["Version"] = "2"
	params["FuncName"] = t.Name() + "-rotate"
	configText2 := testutils.TemplateFill(t, testAccVcfaSecretConfig, params)
	params["FuncName"] = t.Name() + "-ephemeral"
	configText3 := testutils.TemplateFill(t, testAccVcfaSecretConfig+testAccVcfaSecretEphemeralConfig, params)

	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step1: %s\n", configText1)
	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step2: %s\n", configText2)
	testutils.DebugPrintf("#[DEBUG] CONFIGURATION step3: %s\n", configText3)

	secret := "vcfa_secret.test"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: providertest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: configText1,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(secret, "uid"),
					resource.TestCheckNoResourceAttr(secret, "data_wo"),
				),
			},
			{
				Config: configText2,
				Check:  resource.TestCheckResourceAttr(secret, "data_wo_version", "2"),
			},
			{
				Config: configText3,
				Check:  resource.TestCheckResourceAttrSet("vcfa_secret.copy", "uid"),
			},
			{
				ResourceName:            secret,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"data_wo", "data_wo_version"},
				ImportStateId: strings.Join([]string{params["Project"].(string), params["Namespace"].(string), params["Name"].(string)},
					vcfa.ImportSeparator),
			},
		},
	})
}

// #nosec G101 -- a Terraform configuration template, not a credential.
const testAccVcfaSecretConfig = `
resource "vcfa_secret" "test" {
  context = {
    project   = "{{.Project}}"
    namespace = "{{.Namespace}}"
  }
  name            = "{{.Name}}"
  data_wo         = { value = "{{.Value}}" }
  data_wo_version = {{.Version}}
}
`

const testAccVcfaSecretEphemeralConfig = `
ephemeral "vcfa_secret" "test" {
  context = {
    project   = "{{.Project}}"
    namespace = "{{.Namespace}}"
  }
  name = vcfa_secret.test.name
}

resource "vcfa_secret" "copy" {
  context = {
    project   = "{{.Project}}"
    namespace = "{{.Namespace}}"
  }
  name            = "{{.Name}}-copy"
  data_wo         = ephemeral.vcfa_secret.test.data
  data_wo_version = 1
}
`
