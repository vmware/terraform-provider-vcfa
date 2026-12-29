//go:build mock || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package secret_test

import (
	"fmt"
	"net/http"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"

	"github.com/vmware/terraform-provider-vcfa/internal/testing/fakevcfa"
	"github.com/vmware/terraform-provider-vcfa/internal/testing/mocktest"
)

func ephemeralCopyConfig(s *fakevcfa.Server) string {
	return s.ProviderConfig() + fmt.Sprintf(`
ephemeral "vcfa_secret" "source" {
  context = { project = %[1]q, namespace = %[2]q }
  name    = "source"
}

resource "vcfa_secret" "copy" {
  context         = { project = %[1]q, namespace = %[2]q }
  name            = "copy"
  data_wo         = ephemeral.vcfa_secret.source.data
  data_wo_version = 1
}
`, project, namespace)
}

// TestEphemeralSecretFlowsIntoWriteOnly reads a Secret through the ephemeral resource and writes its
// data into a second Secret's data_wo. The value reaches the second Secret and never the state or
// the plan.
func TestEphemeralSecretFlowsIntoWriteOnly(t *testing.T) {
	s := fakevcfa.New(t)
	value := "ephemeral-value-6d3a"
	s.SeedSecret(namespace, "source", map[string]string{"password": value})
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: mocktest.ProviderFactories(),
		Steps: []resource.TestStep{{
			Config: ephemeralCopyConfig(s),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{noSecretsInPlan{value}},
			},
			ConfigStateChecks: []statecheck.StateCheck{noSecretsInState{value}},
			Check:             checkStoredData(t, s, "copy", map[string]string{"password": value}),
		}},
	})
}

func TestEphemeralSecretErrors(t *testing.T) {
	t.Run("404", func(t *testing.T) {
		s := fakevcfa.New(t)
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: mocktest.ProviderFactories(),
			Steps: []resource.TestStep{{
				Config:      ephemeralCopyConfig(s),
				ExpectError: regexp.MustCompile("Secret `source` not found in Supervisor Namespace `" + namespace + "`"),
			}},
		})
	})
	t.Run("403", func(t *testing.T) {
		s := fakevcfa.New(t)
		s.SeedSecret(namespace, "source", map[string]string{"password": "v"})
		s.InjectStatus(fakevcfa.Match{Resource: fakevcfa.SecretsGVR, Name: "source"}, fakevcfa.VerbGet, http.StatusForbidden, 0)
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: mocktest.ProviderFactories(),
			Steps: []resource.TestStep{{
				Config:      ephemeralCopyConfig(s),
				ExpectError: regexp.MustCompile("Secret `source` in Supervisor Namespace `" + namespace + "` is not readable with\\s+this login"),
			}},
		})
	})
}
