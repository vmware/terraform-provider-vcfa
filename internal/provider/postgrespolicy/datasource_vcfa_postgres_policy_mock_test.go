//go:build mock || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package postgrespolicy_test

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/vmware/terraform-provider-vcfa/internal/testing/fakevcfa"
	"github.com/vmware/terraform-provider-vcfa/internal/testing/mocktest"
)

func TestMain(m *testing.M) { mocktest.Main(m) }

const address = "data.vcfa_postgres_policy.p"

func policyConfig(providerConfig string) string {
	return providerConfig + fmt.Sprintf(`
data "vcfa_postgres_policy" "p" {
  context = { project = %q, namespace = %q }
}
`, fakevcfa.DefaultProject, fakevcfa.DefaultSupervisorNamespace)
}

// docsExampleConfig is the example in docs/data-sources/postgres_policy.md, with the context from
// the fake.
func docsExampleConfig(s *fakevcfa.Server) string {
	return s.ProviderConfig() + fmt.Sprintf(`
locals {
  team_a_ns = { project = %q, namespace = %q }
}

data "vcfa_postgres_policy" "team_a" {
  context = local.team_a_ns

  lifecycle {
    postcondition {
      condition     = self.backups != "not_permitted" && self.maintenance_window != "not_permitted"
      error_message = "The Effective policy permits no PostgreSQL clusters in this Supervisor namespace."
    }
  }
}

output "postgres_versions" {
  value = data.vcfa_postgres_policy.team_a.versions
}
`, fakevcfa.DefaultProject, fakevcfa.DefaultSupervisorNamespace)
}

// wrapped matches a message however Terraform or OpenTofu wraps its lines.
func wrapped(message string) *regexp.Regexp {
	return regexp.MustCompile(strings.Join(strings.Fields(regexp.QuoteMeta(message)), `\s+`))
}

func attrs(pairs ...string) resource.TestCheckFunc {
	checks := make([]resource.TestCheckFunc, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		checks = append(checks, resource.TestCheckResourceAttr(address, pairs[i], pairs[i+1]))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func noAttrs(names ...string) resource.TestCheckFunc {
	checks := make([]resource.TestCheckFunc, 0, len(names))
	for _, n := range names {
		checks = append(checks, resource.TestCheckNoResourceAttr(address, n))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

// seededChecks are the attributes of the seeded binding, fakevcfa.PolicyStatusSeed.
var seededChecks = resource.ComposeAggregateTestCheckFunc(
	attrs(
		"id", fakevcfa.DefaultProject+"."+fakevcfa.DefaultSupervisorNamespace,
		"versions.#", "2",
		"versions.0", fakevcfa.SeedPostgresVersion,
		"versions.1", "16.11+vmware.v9.0.2.0",
		"allowed_version_prefixes.#", "1",
		"allowed_version_prefixes.0", "*",
		"infrastructure_policies.#", "2",
		"infrastructure_policies.0.name", fakevcfa.SeedInfrastructurePolicy,
		"infrastructure_policies.0.status", "Ready",
		"infrastructure_policies.0.zone_count", "1",
		"infrastructure_policies.0.storage_policies.#", "1",
		"infrastructure_policies.0.storage_policies.0", fakevcfa.SeedStoragePolicy,
		"infrastructure_policies.0.vm_classes.#", "1",
		"infrastructure_policies.0.vm_classes.0.name", fakevcfa.SeedDSMVMClass,
		"infrastructure_policies.0.vm_classes.0.cpu", "2",
		"infrastructure_policies.0.vm_classes.0.memory_gib", "8",
		"infrastructure_policies.1.name", fakevcfa.SeedInfrastructurePolicyB,
		"infrastructure_policies.1.status", "Ready",
		"infrastructure_policies.1.zone_count", "3",
		"infrastructure_policies.1.storage_policies.#", "1",
		"infrastructure_policies.1.storage_policies.0", fakevcfa.SeedStoragePolicy,
		"infrastructure_policies.1.vm_classes.#", "1",
		"infrastructure_policies.1.vm_classes.0.name", fakevcfa.SeedDSMVMClass,
		"infrastructure_policies.1.vm_classes.0.cpu", "4",
		"infrastructure_policies.1.vm_classes.0.memory_gib", "16",
		"allowed_replicas.#", "2",
		"allowed_replicas.0", "0",
		"allowed_replicas.1", "1",
		"backup_locations.#", "0",
		"any_backup_location", "true",
		"backups", "optional",
		"maintenance_window", "optional",
		"required_backup_schedules.#", "0",
	),
	noAttrs("storage_space_min", "storage_space_max", "backup_retention_days_min", "backup_retention_days_max"),
)

func TestPostgresPolicyReadsSeededBinding(t *testing.T) {
	s := fakevcfa.New(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: mocktest.ProviderFactories(),
		Steps: []resource.TestStep{
			{Config: policyConfig(s.ProviderConfig()), Check: seededChecks},
			{Config: policyConfig(s.ProviderConfig()), PlanOnly: true},
		},
	})
	// One GET of the fixed path, never a list or discovery.
	for _, r := range s.Requests() {
		if strings.Contains(r, "dataservicepolicybindings") && !strings.HasSuffix(r, "/namespaces/"+fakevcfa.DefaultSupervisorNamespace+"/dataservicepolicybindings/binding") {
			t.Errorf("unexpected request %s", r)
		}
	}
}

func TestPostgresPolicyWithAPIToken(t *testing.T) {
	s := fakevcfa.New(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: mocktest.ProviderFactories(),
		Steps:                    []resource.TestStep{{Config: policyConfig(s.ProviderConfigAPIToken()), Check: seededChecks}},
	})
	if got := s.DSMRequestsWithAPIToken(); got == 0 {
		t.Errorf("no DSM request carried a token from the API-token exchange")
	}
}

func TestPostgresPolicyNotReadable(t *testing.T) {
	for _, code := range []int{http.StatusForbidden, http.StatusNotFound} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			s := fakevcfa.New(t)
			s.MakePolicyBindingUnreadable(fakevcfa.DefaultSupervisorNamespace, code)
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: mocktest.ProviderFactories(),
				Steps: []resource.TestStep{{
					Config: policyConfig(s.ProviderConfig()),
					ExpectError: regexp.MustCompile(fmt.Sprintf(`(?s)The Effective policy for PostgreSQL clusters is not readable in\s+Supervisor\s+namespace\s+.%s.\s+of\s+Project\s+.%s.\s+\(HTTP\s+%d\).*no\s+Provider\s+admin\s+fallback`,
						fakevcfa.DefaultSupervisorNamespace, fakevcfa.DefaultProject, code)),
				}},
			})
		})
	}
}

func TestPostgresPolicyRetries429(t *testing.T) {
	s := fakevcfa.New(t)
	s.InjectStatus(fakevcfa.Match{Resource: fakevcfa.DataServicePolicyBindingsGVR}, fakevcfa.VerbGet, http.StatusTooManyRequests, 1)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: mocktest.ProviderFactories(),
		Steps:                    []resource.TestStep{{Config: policyConfig(s.ProviderConfig()), Check: seededChecks}},
	})
	// The first GET got the 429, so the read succeeded only on a retry. Every refresh that follows
	// adds one GET, so there is at least one more than the number of reads without a retry.
	gets := 0
	for _, r := range s.Requests() {
		if strings.HasPrefix(r, "GET ") && strings.HasSuffix(r, "/dataservicepolicybindings/binding") {
			gets++
		}
	}
	if gets < 2 {
		t.Errorf("binding GETs = %d, want a retry after the 429", gets)
	}
}

func TestPostgresPolicyDSMNotServed(t *testing.T) {
	s := fakevcfa.New(t)
	s.Enable(fakevcfa.BehaviourDSMNotServed)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: mocktest.ProviderFactories(),
		Steps: []resource.TestStep{{
			Config:      policyConfig(s.ProviderConfig()),
			ExpectError: regexp.MustCompile(`(?s)does\s+not\s+serve\s+infrastructure.dataservices.vmware.com/v1alpha1.*Data\s+Services\s+Manager\s+may\s+not\s+be\s+enabled`),
		}},
	})
}

func TestPostgresPolicyFixtures(t *testing.T) {
	for name, tc := range map[string]struct {
		status map[string]any
		check  resource.TestCheckFunc
	}{
		"absent rules take the defaults": {fakevcfa.PolicyStatusAbsentRules(), resource.ComposeAggregateTestCheckFunc(
			attrs(
				"allowed_version_prefixes.#", "1", "allowed_version_prefixes.0", "*",
				"infrastructure_policies.#", "2",
				"allowed_replicas.#", "2", "allowed_replicas.0", "0", "allowed_replicas.1", "1",
				"backup_locations.#", "0", "any_backup_location", "true",
				"backups", "optional", "maintenance_window", "optional",
			),
			noAttrs("storage_space_min", "storage_space_max", "backup_retention_days_min", "backup_retention_days_max"),
		)},
		"explicit lists": {fakevcfa.PolicyStatusExplicit(), attrs(
			"allowed_version_prefixes.#", "2", "allowed_version_prefixes.0", "17.", "allowed_version_prefixes.1", "16.11",
			"infrastructure_policies.#", "1", "infrastructure_policies.0.name", fakevcfa.SeedInfrastructurePolicyB,
			"allowed_replicas.#", "2", "allowed_replicas.0", "0", "allowed_replicas.1", "1",
			"backup_locations.#", "1", "backup_locations.0", "fake-backup-location", "any_backup_location", "false",
			"storage_space_min", "20Gi", "storage_space_max", "1Ti",
			"backups", "required", "maintenance_window", "required",
			"backup_retention_days_min", "7", "backup_retention_days_max", "30",
			"required_backup_schedules.#", "2",
			"required_backup_schedules.0.name", "nightly", "required_backup_schedules.0.type", "full", "required_backup_schedules.0.cron", "0 1 * * *",
			"required_backup_schedules.1.name", "hourly", "required_backup_schedules.1.type", "incremental",
		)},
		"empty lists permit nothing": {fakevcfa.PolicyStatusEmptyLists(), attrs(
			"versions.#", "0",
			"allowed_version_prefixes.#", "0",
			"infrastructure_policies.#", "0",
			"allowed_replicas.#", "0",
			"backup_locations.#", "0", "any_backup_location", "false",
			"backups", "not_permitted", "maintenance_window", "not_permitted",
		)},
		"no matching policy": {fakevcfa.PolicyStatusNoMatchingPolicy(), attrs(
			"versions.#", "0",
			"allowed_version_prefixes.0", "*",
			"infrastructure_policies.#", "0",
			"allowed_replicas.#", "2",
			"any_backup_location", "true",
			"backups", "optional", "maintenance_window", "optional",
		)},
	} {
		t.Run(name, func(t *testing.T) {
			s := fakevcfa.New(t)
			s.SetPolicyBindingStatus(fakevcfa.DefaultSupervisorNamespace, tc.status)
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: mocktest.ProviderFactories(),
				Steps: []resource.TestStep{
					{Config: policyConfig(s.ProviderConfig()), Check: tc.check},
					{Config: policyConfig(s.ProviderConfig()), PlanOnly: true},
				},
			})
		})
	}
}

func TestPostgresPolicyNonIntegerCPU(t *testing.T) {
	s := fakevcfa.New(t)
	s.SetPolicyBindingStatus(fakevcfa.DefaultSupervisorNamespace, fakevcfa.PolicyStatusNonIntegerCPU())
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: mocktest.ProviderFactories(),
		Steps: []resource.TestStep{{
			Config:      policyConfig(s.ProviderConfig()),
			ExpectError: wrapped(fmt.Sprintf("Infrastructure policy `%s`, VM class `%s`: `cpu` is `2.5`, expected an integer.", fakevcfa.SeedInfrastructurePolicy, fakevcfa.SeedDSMVMClass)),
		}},
	})
}

func TestPostgresPolicyDocsExample(t *testing.T) {
	t.Run("permissive policy plans", func(t *testing.T) {
		s := fakevcfa.New(t)
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: mocktest.ProviderFactories(),
			Steps: []resource.TestStep{{
				Config: docsExampleConfig(s),
				Check:  resource.TestCheckResourceAttr("data.vcfa_postgres_policy.team_a", "versions.#", "2"),
			}},
		})
	})
	t.Run("not_permitted fails the plan", func(t *testing.T) {
		s := fakevcfa.New(t)
		s.SetPolicyBindingStatus(fakevcfa.DefaultSupervisorNamespace, fakevcfa.PolicyStatusEmptyLists())
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: mocktest.ProviderFactories(),
			Steps: []resource.TestStep{{
				Config:      docsExampleConfig(s),
				PlanOnly:    true,
				ExpectError: wrapped("The Effective policy permits no PostgreSQL clusters in this Supervisor namespace."),
			}},
		})
	})
}
