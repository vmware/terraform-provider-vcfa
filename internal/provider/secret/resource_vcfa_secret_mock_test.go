//go:build mock || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package secret_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/secret"
	"github.com/vmware/terraform-provider-vcfa/internal/testing/fakevcfa"
	"github.com/vmware/terraform-provider-vcfa/internal/testing/mocktest"
)

func TestMain(m *testing.M) { mocktest.Main(m) }

const (
	project   = fakevcfa.DefaultProject
	namespace = fakevcfa.DefaultSupervisorNamespace
)

// secretConfig returns a vcfa_secret named "web" with the given data_wo and data_wo_version.
func secretConfig(s *fakevcfa.Server, name string, data map[string]string, version int) string {
	var entries []string
	for k, v := range data {
		entries = append(entries, fmt.Sprintf("    %q = %q", k, v))
	}
	return s.ProviderConfig() + fmt.Sprintf(`
resource "vcfa_secret" "web" {
  context         = { project = %q, namespace = %q }
  name            = %q
  data_wo_version = %d
  data_wo = {
%s
  }
}
`, project, namespace, name, version, strings.Join(entries, "\n"))
}

// storedData returns the decoded data of a Secret in the Fake VCFA, or nil if it does not exist.
func storedData(t *testing.T, s *fakevcfa.Server, name string) map[string]string {
	t.Helper()
	obj := s.Get(fakevcfa.SecretsGVR, namespace, name)
	if obj == nil {
		return nil
	}
	raw, _, _ := unstructured.NestedStringMap(obj.Object, "data")
	out := map[string]string{}
	for k, v := range raw {
		decoded, err := base64.StdEncoding.DecodeString(v)
		if err != nil {
			t.Fatalf("stored data %s is not base64: %s", k, err)
		}
		out[k] = string(decoded)
	}
	return out
}

func checkStoredData(t *testing.T, s *fakevcfa.Server, name string, want map[string]string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got := storedData(t, s, name)
		if len(got) != len(want) {
			return fmt.Errorf("stored data of %s: got %v, want %v", name, got, want)
		}
		for k, v := range want {
			if got[k] != v {
				return fmt.Errorf("stored data of %s: got %v, want %v", name, got, want)
			}
		}
		return nil
	}
}

// noSecretsInState fails if any of the values appears anywhere in the state.
type noSecretsInState []string

func (values noSecretsInState) CheckState(_ context.Context, req statecheck.CheckStateRequest, resp *statecheck.CheckStateResponse) {
	raw, err := json.Marshal(req.State)
	if err != nil {
		resp.Error = err
		return
	}
	for _, v := range values {
		if strings.Contains(string(raw), v) || strings.Contains(string(raw), base64.StdEncoding.EncodeToString([]byte(v))) {
			resp.Error = fmt.Errorf("a supplied secret value was found in the state")
			return
		}
	}
}

// noSecretsInPlan fails if any of the values appears in what the plan computes: planned values,
// resource changes and prior state. The plan's copy of the configuration holds the literals the test
// wrote, so it is left out.
type noSecretsInPlan []string

func (values noSecretsInPlan) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	plan := *req.Plan
	plan.Config = nil
	raw, err := json.Marshal(plan)
	if err != nil {
		resp.Error = err
		return
	}
	for _, v := range values {
		if strings.Contains(string(raw), v) || strings.Contains(string(raw), base64.StdEncoding.EncodeToString([]byte(v))) {
			resp.Error = fmt.Errorf("a supplied secret value was found in the plan")
			return
		}
	}
}

// TestSecretLifecycle covers create with an empty plan after it, the in-place update through
// data_wo_version, replacement on a name change, import with state verification, and the absence
// of every supplied value from plan and state (locally tested items 1, 2, 3 and 8).
func TestSecretLifecycle(t *testing.T) {
	s := fakevcfa.New(t)
	values := []string{"first-value-1f9c", "second-value-77ab", "third-value-a01e", "changed-only-c4d2"}
	address := "vcfa_secret.web"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: mocktest.ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: secretConfig(s, "web", map[string]string{"a": values[0], "b": values[1]}, 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionCreate), noSecretsInPlan(values)},
				},
				ConfigStateChecks: []statecheck.StateCheck{noSecretsInState(values)},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "id", project+"."+namespace+".web"),
					resource.TestCheckResourceAttrSet(address, "uid"),
					resource.TestCheckNoResourceAttr(address, "data_wo"),
					checkStoredData(t, s, "web", map[string]string{"a": values[0], "b": values[1]}),
				),
			},
			{
				// Write-only values cannot be diffed: changing data_wo alone plans no change.
				Config:   secretConfig(s, "web", map[string]string{"a": values[3]}, 1),
				PlanOnly: true,
			},
			{
				// Raising data_wo_version updates in place and removes keys no longer in data_wo.
				Config: secretConfig(s, "web", map[string]string{"a": values[2]}, 2),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate), noSecretsInPlan(values)},
				},
				ConfigStateChecks: []statecheck.StateCheck{noSecretsInState(values)},
				Check:             checkStoredData(t, s, "web", map[string]string{"a": values[2]}),
			},
			{
				ResourceName:            address,
				ImportState:             true,
				ImportStateId:           project + "." + namespace + ".web",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"data_wo", "data_wo_version"},
			},
			{
				// A name change replaces the Secret.
				Config: secretConfig(s, "web-renamed", map[string]string{"a": values[2]}, 2),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionDestroyBeforeCreate)},
				},
				Check: resource.ComposeTestCheckFunc(
					checkStoredData(t, s, "web-renamed", map[string]string{"a": values[2]}),
					func(*terraform.State) error {
						if s.Get(fakevcfa.SecretsGVR, namespace, "web") != nil {
							return fmt.Errorf("the old Secret was not deleted")
						}
						return nil
					},
				),
			},
		},
	})
}

// TestSecretContextChangeReplaces checks that moving a Secret to another Supervisor Namespace
// replaces it.
func TestSecretContextChangeReplaces(t *testing.T) {
	s := fakevcfa.New(t)
	other := "team-a-q9m4z"
	s.SeedSupervisorNamespace(project, other)
	inNamespace := func(ns string) string {
		return s.ProviderConfig() + fmt.Sprintf(`
resource "vcfa_secret" "web" {
  context         = { project = %q, namespace = %q }
  name            = "web"
  data_wo_version = 1
  data_wo         = { a = "v-move-2b8e" }
}
`, project, ns)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: mocktest.ProviderFactories(),
		Steps: []resource.TestStep{
			{Config: inNamespace(namespace)},
			{
				Config: inNamespace(other),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("vcfa_secret.web", plancheck.ResourceActionDestroyBeforeCreate)},
				},
				Check: func(*terraform.State) error {
					if s.Get(fakevcfa.SecretsGVR, namespace, "web") != nil || s.Get(fakevcfa.SecretsGVR, other, "web") == nil {
						return fmt.Errorf("the Secret was not moved to %s", other)
					}
					return nil
				},
			},
		},
	})
}

// TestSecretImportThenRaisedVersion checks that data_wo stays null after import, and the next
// apply with a raised data_wo_version writes the data.
func TestSecretImportThenRaisedVersion(t *testing.T) {
	s := fakevcfa.New(t)
	s.SeedSecret(namespace, "existing", map[string]string{"old": "old-value-3e1d"})
	address := "vcfa_secret.web"
	config := secretConfig(s, "existing", map[string]string{"k": "new-value-9b0f"}, 1)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: mocktest.ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:             config,
				ResourceName:       address,
				ImportState:        true,
				ImportStateId:      project + "." + namespace + ".existing",
				ImportStatePersist: true,
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				ConfigStateChecks: []statecheck.StateCheck{noSecretsInState{"new-value-9b0f", "old-value-3e1d"}},
				Check:             checkStoredData(t, s, "existing", map[string]string{"k": "new-value-9b0f"}),
			},
		},
	})
}

// TestSecretDrift covers locally tested item 4. Out-of-band changes to the data are not detected,
// as documented; a Secret replaced out of band (another UID) is detected and planned again.
func TestSecretDrift(t *testing.T) {
	s := fakevcfa.New(t)
	config := secretConfig(s, "web", map[string]string{"a": "drift-value-51aa"}, 1)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: mocktest.ProviderFactories(),
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() {
					s.Mutate(fakevcfa.SecretsGVR, namespace, "web", func(obj *unstructured.Unstructured) {
						_ = unstructured.SetNestedField(obj.Object, base64.StdEncoding.EncodeToString([]byte("changed")), "data", "a")
					})
				},
				Config:   config,
				PlanOnly: true,
			},
			{
				PreConfig: func() {
					obj := s.Get(fakevcfa.SecretsGVR, namespace, "web")
					obj.SetUID("")
					s.Seed(fakevcfa.SecretsGVR, obj) // same name, new UID
				},
				Config:             config,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// TestSecretDeleteWaitsForFinalizer covers locally tested item 5.
func TestSecretDeleteWaitsForFinalizer(t *testing.T) {
	defer secret.SetDeleteTiming(10*time.Second, 50*time.Millisecond)()
	s := fakevcfa.New(t)
	s.HoldDeletion(fakevcfa.Match{Resource: fakevcfa.SecretsGVR, Name: "web"}, 3)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: mocktest.ProviderFactories(),
		CheckDestroy: func(*terraform.State) error {
			if s.Get(fakevcfa.SecretsGVR, namespace, "web") != nil {
				return fmt.Errorf("the Secret still exists after destroy")
			}
			return nil
		},
		Steps: []resource.TestStep{{Config: secretConfig(s, "web", map[string]string{"a": "v-delete-0c1b"}, 1)}},
	})
}

// TestSecretDeleteTimeoutKeepsState covers locally tested item 7: a delete that does not finish in
// time fails and leaves the Secret in state.
func TestSecretDeleteTimeoutKeepsState(t *testing.T) {
	defer secret.SetDeleteTiming(time.Second, 100*time.Millisecond)()
	s := fakevcfa.New(t)
	s.HoldDeletion(fakevcfa.Match{Resource: fakevcfa.SecretsGVR, Name: "web"}, 25)
	config := secretConfig(s, "web", map[string]string{"a": "v-timeout-7e2f"}, 1)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: mocktest.ProviderFactories(),
		Steps: []resource.TestStep{
			{Config: config},
			{Config: config, Destroy: true, ExpectError: regexp.MustCompile(`was not deleted within`)},
			{
				// The Secret is still in state with its ID: the plan is empty.
				PreConfig: func() { secret.SetDeleteTiming(10*time.Second, 100*time.Millisecond) },
				Config:    config,
				PlanOnly:  true,
				Check:     resource.TestCheckResourceAttr("vcfa_secret.web", "id", project+"."+namespace+".web"),
			},
		},
	})
}

// TestSecretErrors covers locally tested item 6: 403, 404, 409 and 429.
func TestSecretErrors(t *testing.T) {
	t.Run("409 on create asks to import", func(t *testing.T) {
		s := fakevcfa.New(t)
		s.SeedSecret(namespace, "taken", nil)
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: mocktest.ProviderFactories(),
			Steps: []resource.TestStep{{
				Config:      secretConfig(s, "taken", map[string]string{"a": "v"}, 1),
				ExpectError: regexp.MustCompile(`already exists in Supervisor Namespace[\s\S]*import it`),
			}},
		})
	})
	t.Run("403 on create is shown", func(t *testing.T) {
		s := fakevcfa.New(t)
		s.InjectStatus(fakevcfa.Match{Resource: fakevcfa.SecretsGVR}, fakevcfa.VerbCreate, http.StatusForbidden, 0)
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: mocktest.ProviderFactories(),
			Steps: []resource.TestStep{{
				Config:      secretConfig(s, "web", map[string]string{"a": "v"}, 1),
				ExpectError: regexp.MustCompile(`could not create Secret web`),
			}},
		})
	})
	t.Run("429 on create is retried", func(t *testing.T) {
		s := fakevcfa.New(t)
		s.InjectStatus(fakevcfa.Match{Resource: fakevcfa.SecretsGVR}, fakevcfa.VerbCreate, http.StatusTooManyRequests, 1)
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: mocktest.ProviderFactories(),
			Steps: []resource.TestStep{{
				Config: secretConfig(s, "web", map[string]string{"a": "v-429"}, 1),
				Check:  checkStoredData(t, s, "web", map[string]string{"a": "v-429"}),
			}},
		})
	})
	t.Run("403 on refresh is shown", func(t *testing.T) {
		s := fakevcfa.New(t)
		config := secretConfig(s, "web", map[string]string{"a": "v"}, 1)
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: mocktest.ProviderFactories(),
			Steps: []resource.TestStep{
				{Config: config},
				{
					PreConfig: func() {
						s.InjectStatus(fakevcfa.Match{Resource: fakevcfa.SecretsGVR, Name: "web"}, fakevcfa.VerbGet, http.StatusForbidden, 1)
					},
					Config:      config,
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(`could not read Secret web`),
				},
			},
		})
	})
	t.Run("404 on refresh removes it from state", func(t *testing.T) {
		s := fakevcfa.New(t)
		config := secretConfig(s, "web", map[string]string{"a": "v"}, 1)
		resource.Test(t, resource.TestCase{
			ProtoV6ProviderFactories: mocktest.ProviderFactories(),
			Steps: []resource.TestStep{
				{Config: config},
				{
					PreConfig: func() {
						s.InjectStatus(fakevcfa.Match{Resource: fakevcfa.SecretsGVR, Name: "web"}, fakevcfa.VerbGet, http.StatusNotFound, 0)
					},
					Config:             config,
					PlanOnly:           true,
					ExpectNonEmptyPlan: true,
				},
			},
		})
	})
}
