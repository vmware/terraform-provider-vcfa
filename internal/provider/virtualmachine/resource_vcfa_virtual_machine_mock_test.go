//go:build mock || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachine_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/vmware/terraform-provider-vcfa/internal/testing/fakevcfa"
	"github.com/vmware/terraform-provider-vcfa/internal/testing/mocktest"
)

func TestMain(m *testing.M) { mocktest.Main(m) }

const (
	project      = fakevcfa.DefaultProject
	namespace    = fakevcfa.DefaultSupervisorNamespace
	address      = "vcfa_virtual_machine.web"
	storageClass = "wcpglobal-storage-profile" // the documented procedure's example
)

var vmMatch = fakevcfa.Match{Resource: fakevcfa.VirtualMachinesGVR, Name: "web"}

// vmConfig returns a provider block and a vcfa_virtual_machine "web" with the given extra
// arguments, one per line.
func vmConfig(providerConfig string, extra ...string) string {
	return providerConfig + fmt.Sprintf(`
resource "vcfa_virtual_machine" "web" {
  context       = { project = %q, namespace = %q }
  name          = "web"
  class         = %q
  image         = %q
  storage_class = %q
  %s
}
`, project, namespace, fakevcfa.SeedVMClass, fakevcfa.SeedNamespaceImage, storageClass, strings.Join(extra, "\n  "))
}

func storedSpec(t *testing.T, s *fakevcfa.Server, fields ...string) any {
	t.Helper()
	obj := s.Get(fakevcfa.VirtualMachinesGVR, namespace, "web")
	if obj == nil {
		t.Fatal("the VM does not exist")
	}
	v, _, _ := unstructured.NestedFieldCopy(obj.Object, append([]string{"spec"}, fields...)...)
	return v
}

func checkSpec(t *testing.T, s *fakevcfa.Server, want any, fields ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got := storedSpec(t, s, fields...)
		if fmt.Sprint(got) != fmt.Sprint(want) {
			return fmt.Errorf("spec.%s = %v, want %v", strings.Join(fields, "."), got, want)
		}
		return nil
	}
}

func test(t *testing.T, steps ...resource.TestStep) {
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: mocktest.ProviderFactories(), Steps: steps})
}

// TestVirtualMachineDefaultNetwork: create with no network_interfaces, then an empty plan although
// the server wrote back eth0; status_network_interfaces shows it. Then import with state
// verification, which leaves network_interfaces null. (Checklist items 1 and 3.)
func TestVirtualMachineDefaultNetwork(t *testing.T) {
	s := fakevcfa.New(t)
	config := vmConfig(s.ProviderConfig())
	test(t,
		resource.TestStep{
			Config: config,
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(address, "id", project+"."+namespace+".web"),
				resource.TestCheckResourceAttrSet(address, "uid"),
				resource.TestCheckNoResourceAttr(address, "network_interfaces"),
				resource.TestCheckResourceAttr(address, "status_network_interfaces.#", "1"),
				resource.TestCheckResourceAttr(address, "status_network_interfaces.0.name", "eth0"),
				resource.TestCheckResourceAttr(address, "status_network_interfaces.0.kind", "SubnetSet"),
				resource.TestCheckResourceAttr(address, "status_network_interfaces.0.network_name", ""),
				resource.TestCheckResourceAttr(address, "power_state", "PoweredOn"),
				resource.TestCheckResourceAttr(address, "status_power_state", "PoweredOn"),
				resource.TestCheckResourceAttr(address, "primary_ip4", fakevcfa.VMPrimaryIP4),
				resource.TestCheckResourceAttr(address, "image_kind", "VirtualMachineImage"),
				resource.TestCheckResourceAttr(address, "image_resource_name", fakevcfa.SeedNamespaceImage),
				resource.TestCheckResourceAttrSet(address, "bios_uuid"),
				resource.TestCheckResourceAttrSet(address, "instance_uuid"),
			),
		},
		resource.TestStep{Config: config, PlanOnly: true},
		resource.TestStep{
			ResourceName:            address,
			ImportState:             true,
			ImportStateId:           project + "." + namespace + ".web",
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: []string{"timeouts"},
		},
	)
}

// TestVirtualMachineInterfaces: own interfaces are sent with kind; import reads them back; any
// change replaces the VM. (Checklist items 2 and 3.)
func TestVirtualMachineInterfaces(t *testing.T) {
	s := fakevcfa.New(t)
	two := `network_interfaces = [{ name = "eth0", subnet = "` + fakevcfa.SeedSharedSubnet + `" }, { name = "eth1", subnet_set = "` + fakevcfa.SeedVMSubnetSet + `" }]`
	one := `network_interfaces = [{ name = "eth0", subnet = "` + fakevcfa.SeedSharedSubnet + `" }]`
	test(t,
		resource.TestStep{
			Config: vmConfig(s.ProviderConfig(), two),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(address, "network_interfaces.#", "2"),
				resource.TestCheckResourceAttr(address, "status_network_interfaces.0.kind", "Subnet"),
				resource.TestCheckResourceAttr(address, "status_network_interfaces.1.network_name", fakevcfa.SeedVMSubnetSet),
				func(*terraform.State) error {
					ifs, _ := storedSpec(t, s, "network", "interfaces").([]any)
					first, _ := ifs[0].(map[string]any)
					network, _ := first["network"].(map[string]any)
					if len(ifs) != 2 || network["apiVersion"] != "crd.nsx.vmware.com/v1alpha1" || network["kind"] != "Subnet" {
						return fmt.Errorf("spec.network.interfaces = %v", ifs)
					}
					return nil
				},
			),
		},
		resource.TestStep{
			ResourceName:            address,
			ImportState:             true,
			ImportStateId:           project + "." + namespace + ".web",
			ImportStateVerify:       true,
			ImportStateVerifyIgnore: []string{"timeouts"},
		},
		resource.TestStep{
			Config: vmConfig(s.ProviderConfig(), one),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(address, plancheck.ResourceActionDestroyBeforeCreate),
			}},
		},
		resource.TestStep{
			// Going from set to unset replaces too.
			Config: vmConfig(s.ProviderConfig()),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(address, plancheck.ResourceActionDestroyBeforeCreate),
			}},
		},
	)
}

// TestVirtualMachinePlanTimeChecks: each plan-time check fails the plan naming the argument.
func TestVirtualMachinePlanTimeChecks(t *testing.T) {
	s := fakevcfa.New(t)
	for _, tc := range []struct{ name, extra, want string }{
		{"bad interface name", `network_interfaces = [{ name = "Eth0", subnet = "a" }]`, `must match \^\[a-z0-9\]\{2,\}\$`},
		{"duplicate", `network_interfaces = [{ name = "eth0", subnet = "a" }, { name = "eth0", subnet = "b" }]`, `used more than once`},
		{"neither", `network_interfaces = [{ name = "eth0" }]`, `exactly one of subnet and subnet_set`},
		{"both", `network_interfaces = [{ name = "eth0", subnet = "a", subnet_set = "b" }]`, `exactly one of subnet and subnet_set`},
		{"subnet port", `network_interfaces = [{ name = "eth0", subnet = "Not_Valid" }]`, `SubnetPort name`},
		{"both bootstrap", `cloud_init_secret = { name = "a", key = "k" }` + "\n" + `sysprep_secret = { name = "b", key = "k" }`, `cloud_init_secret and sysprep_secret cannot both be set`},
		{"too many", `network_interfaces = [` + strings.Repeat(`{ name = "ethx", subnet = "a" },`, 11) + `]`, `list must contain at most 10`},
		{"suspended", `power_state = "Suspended"`, `value must be one of`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			test(t, resource.TestStep{Config: vmConfig(s.ProviderConfig(), tc.extra), PlanOnly: true, ExpectError: regexp.MustCompile(tc.want)})
		})
	}
}

// TestVirtualMachineInPlaceAndReplace: class changes in place; image and storage_class replace.
// (Checklist item 2.)
func TestVirtualMachineInPlaceAndReplace(t *testing.T) {
	s := fakevcfa.New(t)
	s.SeedVirtualMachineClass(namespace, "best-effort-large", 4, "16Gi")
	withClass := func(class string) string {
		return strings.Replace(vmConfig(s.ProviderConfig()), `"`+fakevcfa.SeedVMClass+`"`, `"`+class+`"`, 1)
	}
	test(t,
		resource.TestStep{Config: withClass(fakevcfa.SeedVMClass)},
		resource.TestStep{
			Config: withClass("best-effort-large"),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
			}},
			Check: checkSpec(t, s, "best-effort-large", "className"),
		},
		resource.TestStep{
			Config: strings.Replace(withClass("best-effort-large"), storageClass, "other-storage", 1),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(address, plancheck.ResourceActionDestroyBeforeCreate),
			}},
		},
		resource.TestStep{
			Config: strings.Replace(strings.Replace(withClass("best-effort-large"), storageClass, "other-storage", 1), fakevcfa.SeedNamespaceImage, fakevcfa.SeedClusterImage, 1),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(address, plancheck.ResourceActionDestroyBeforeCreate),
			}},
			Check: resource.TestCheckResourceAttr(address, "image_kind", "ClusterVirtualMachineImage"),
		},
	)
}

// TestVirtualMachineClassImmutable: with vm.class-immutable on, a class change fails with the hint.
func TestVirtualMachineClassImmutable(t *testing.T) {
	s := fakevcfa.New(t)
	s.Enable(fakevcfa.BehaviourVMClassImmutable)
	test(t,
		resource.TestStep{Config: vmConfig(s.ProviderConfig())},
		resource.TestStep{
			Config:      strings.Replace(vmConfig(s.ProviderConfig()), `"`+fakevcfa.SeedVMClass+`"`, `"best-effort-large"`, 1),
			ExpectError: regexp.MustCompile(`(?s)className.*field is immutable.*The VM class cannot be changed in place on this\s+Supervisor.*terraform apply\s+-replace=`),
		},
	)
}

// TestVirtualMachinePower: unset power_state makes an out-of-band power-off no drift; set, the same
// change is drift and is patched back. (Checklist items 2 and 4.)
func TestVirtualMachinePower(t *testing.T) {
	powerOff := func(s *fakevcfa.Server) func() {
		return func() {
			s.Mutate(fakevcfa.VirtualMachinesGVR, namespace, "web", func(obj *unstructured.Unstructured) {
				_ = unstructured.SetNestedField(obj.Object, "PoweredOff", "spec", "powerState")
				_ = unstructured.SetNestedField(obj.Object, "PoweredOff", "status", "powerState")
			})
		}
	}
	t.Run("unset", func(t *testing.T) {
		s := fakevcfa.New(t)
		config := vmConfig(s.ProviderConfig())
		test(t,
			resource.TestStep{Config: config},
			resource.TestStep{PreConfig: powerOff(s), Config: config, PlanOnly: true},
		)
	})
	t.Run("set", func(t *testing.T) {
		s := fakevcfa.New(t)
		config := vmConfig(s.ProviderConfig(), `power_state = "PoweredOn"`)
		test(t,
			resource.TestStep{Config: config},
			resource.TestStep{
				PreConfig: powerOff(s),
				Config:    config,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeTestCheckFunc(
					checkSpec(t, s, "PoweredOn", "powerState"),
					resource.TestCheckResourceAttr(address, "status_power_state", "PoweredOn"),
				),
			},
			resource.TestStep{
				// Powering off in place, without waiting for an IP.
				Config: vmConfig(s.ProviderConfig(), `power_state = "PoweredOff"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "status_power_state", "PoweredOff"),
					resource.TestCheckNoResourceAttr(address, "primary_ip4"),
				),
			},
		)
	})
}

// noValuesInState fails if any value appears in the state.
type noValuesInState []string

func (values noValuesInState) CheckState(_ context.Context, req statecheck.CheckStateRequest, resp *statecheck.CheckStateResponse) {
	raw, _ := json.Marshal(req.State)
	for _, v := range values {
		if strings.Contains(string(raw), v) {
			resp.Error = fmt.Errorf("a supplied secret value was found in the state")
		}
	}
}

// TestVirtualMachineBootstrap: switching between cloud_init_secret and sysprep_secret replaces;
// changing the key updates in place. The Secret's data never reaches the state. (Checklist items 2
// and 8.)
func TestVirtualMachineBootstrap(t *testing.T) {
	s := fakevcfa.New(t)
	userData := "#cloud-config\npassword: bootstrap-value-8c1e"
	secretBlock := fmt.Sprintf(`
resource "vcfa_secret" "boot" {
  context         = { project = %q, namespace = %q }
  name            = "web-boot"
  data_wo_version = 1
  data_wo         = { "user-data" = %q, "unattend" = "<xml>sysprep-value-31f0</xml>", "alt" = %q }
}
`, project, namespace, userData, userData)
	cfg := func(extra string) string { return vmConfig(s.ProviderConfig(), extra) + secretBlock }
	values := noValuesInState{"bootstrap-value-8c1e", "sysprep-value-31f0"}
	test(t,
		resource.TestStep{
			Config:            cfg(`cloud_init_secret = { name = vcfa_secret.boot.name, key = "user-data" }`),
			ConfigStateChecks: []statecheck.StateCheck{values},
			Check:             checkSpec(t, s, "user-data", "bootstrap", "cloudInit", "rawCloudConfig", "key"),
		},
		resource.TestStep{
			Config: cfg(`cloud_init_secret = { name = vcfa_secret.boot.name, key = "alt" }`),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
			}},
			Check: checkSpec(t, s, "alt", "bootstrap", "cloudInit", "rawCloudConfig", "key"),
		},
		resource.TestStep{
			Config: cfg(`sysprep_secret = { name = vcfa_secret.boot.name, key = "unattend" }`),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(address, plancheck.ResourceActionDestroyBeforeCreate),
			}},
			ConfigStateChecks: []statecheck.StateCheck{values},
			Check:             checkSpec(t, s, "unattend", "bootstrap", "sysprep", "rawSysprep", "key"),
		},
	)
}

// TestVirtualMachineDrift: a VM deleted and recreated outside Terraform (another UID) is planned
// again. (Checklist item 4.)
func TestVirtualMachineDrift(t *testing.T) {
	s := fakevcfa.New(t)
	config := vmConfig(s.ProviderConfig())
	test(t,
		resource.TestStep{Config: config},
		resource.TestStep{
			PreConfig: func() {
				obj := s.Get(fakevcfa.VirtualMachinesGVR, namespace, "web")
				obj.SetUID("")
				s.Seed(fakevcfa.VirtualMachinesGVR, obj)
			},
			Config:             config,
			PlanOnly:           true,
			ExpectNonEmptyPlan: true,
		},
	)
}

// TestVirtualMachineDeleteWaits: delete waits for the finalizer. (Checklist item 5.)
func TestVirtualMachineDeleteWaits(t *testing.T) {
	s := fakevcfa.New(t)
	s.HoldDeletion(vmMatch, 5)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: mocktest.ProviderFactories(),
		CheckDestroy: func(*terraform.State) error {
			if s.Get(fakevcfa.VirtualMachinesGVR, namespace, "web") != nil {
				return fmt.Errorf("the VM still exists after destroy")
			}
			return nil
		},
		Steps: []resource.TestStep{{Config: vmConfig(s.ProviderConfig())}},
	})
}

// TestVirtualMachineErrors: 403, 404, 409 and 429. (Checklist item 6.)
func TestVirtualMachineErrors(t *testing.T) {
	t.Run("403 on create adds the role hint", func(t *testing.T) {
		s := fakevcfa.New(t)
		s.InjectStatus(fakevcfa.Match{Resource: fakevcfa.VirtualMachinesGVR}, fakevcfa.VerbCreate, http.StatusForbidden, 0)
		test(t, resource.TestStep{
			Config:      vmConfig(s.ProviderConfig()),
			ExpectError: regexp.MustCompile(`(?s)injected 403.*Creating Virtual machines needs a Project role that may use all\s+services`),
		})
	})
	t.Run("409 on create asks to import", func(t *testing.T) {
		s := fakevcfa.New(t)
		s.InjectStatus(fakevcfa.Match{Resource: fakevcfa.VirtualMachinesGVR}, fakevcfa.VerbCreate, http.StatusConflict, 0)
		test(t, resource.TestStep{
			Config:      vmConfig(s.ProviderConfig()),
			ExpectError: regexp.MustCompile("Virtual machine `web` already exists in Supervisor namespace\\s+`" + namespace + "`.\\s+Import\\s+it\\s+with\\s+ID\\s+`" + project + "." + namespace + ".web`"),
		})
	})
	t.Run("404 on refresh removes it from state", func(t *testing.T) {
		s := fakevcfa.New(t)
		config := vmConfig(s.ProviderConfig())
		test(t,
			resource.TestStep{Config: config},
			resource.TestStep{
				PreConfig:          func() { s.InjectStatus(vmMatch, fakevcfa.VerbGet, http.StatusNotFound, 0) },
				Config:             config,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		)
	})
	t.Run("429 is retried", func(t *testing.T) {
		s := fakevcfa.New(t)
		s.InjectStatus(fakevcfa.Match{Resource: fakevcfa.VirtualMachinesGVR}, fakevcfa.VerbCreate, http.StatusTooManyRequests, 1)
		s.InjectStatus(vmMatch, fakevcfa.VerbGet, http.StatusTooManyRequests, 1)
		test(t, resource.TestStep{Config: vmConfig(s.ProviderConfig())})
	})
}

// TestVirtualMachineCreateTimeout: a create that does not finish in time lists the False
// conditions and leaves the VM in state, tainted. (Checklist item 7.)
func TestVirtualMachineCreateTimeout(t *testing.T) {
	s := fakevcfa.New(t)
	release := s.HoldVMCreation(metav1.Condition{Type: "VirtualMachineImageReady", Status: metav1.ConditionFalse, Reason: "NotReady", Message: "image is syncing"})
	config := vmConfig(s.ProviderConfig(), `timeouts = { create = "1s" }`)
	test(t,
		resource.TestStep{
			Config:      config,
			ExpectError: regexp.MustCompile("(?s)Virtual machine `web` was not ready after `1s`:.*VirtualMachineImageReady: NotReady: image is\\s+syncing"),
		},
		resource.TestStep{
			// The VM's ID stayed in state and it is tainted: the next apply replaces it.
			PreConfig: release,
			Config:    config,
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(address, plancheck.ResourceActionDestroyBeforeCreate),
			}},
		},
	)
}

// TestVirtualMachineTokenExpiry: one 401 mid-wait recovers; two in a row fail; a pre-issued token
// fails at once.
func TestVirtualMachineTokenExpiry(t *testing.T) {
	t.Run("one 401 recovers", func(t *testing.T) {
		s := fakevcfa.New(t)
		s.ExpireTokensAtRead(vmMatch, 1)
		test(t, resource.TestStep{Config: vmConfig(s.ProviderConfig())})
	})
	t.Run("two in a row fail", func(t *testing.T) {
		s := fakevcfa.New(t)
		s.RejectEveryTokenAtRead(vmMatch, 1)
		config := vmConfig(s.ProviderConfig())
		test(t,
			resource.TestStep{Config: config, ExpectError: regexp.MustCompile(`authentication\s+failed\s+twice\s+in\s+a\s+row\s+during\s+the\s+wait`)},
			resource.TestStep{PreConfig: s.AcceptTokensAgain, Config: config, PlanOnly: true, ExpectNonEmptyPlan: true},
		)
	})
	t.Run("pre-issued token fails at once", func(t *testing.T) {
		s := fakevcfa.New(t)
		s.ExpireTokensAtRead(vmMatch, 1)
		logins := 0
		test(t,
			resource.TestStep{
				PreConfig:   func() { logins = s.Logins() },
				Config:      vmConfig(s.ProviderConfigToken()),
				ExpectError: regexp.MustCompile(`pre-issued token cannot be renewed`),
			},
			resource.TestStep{
				PreConfig: func() {
					if s.Logins() != logins {
						t.Errorf("a pre-issued token must not log in again: %d logins, want %d", s.Logins(), logins)
					}
				},
				// Destroy with a login that works.
				Config: vmConfig(s.ProviderConfig()), PlanOnly: true, ExpectNonEmptyPlan: true,
			},
		)
	})
}

// TestVirtualMachineVersionNotServed: with vm.v1alpha5-not-served on, create fails with the
// version error.
func TestVirtualMachineVersionNotServed(t *testing.T) {
	s := fakevcfa.New(t)
	s.Enable(fakevcfa.BehaviourVMV1alpha5NotServed)
	test(t, resource.TestStep{
		Config:      vmConfig(s.ProviderConfig()),
		ExpectError: regexp.MustCompile("VM Service API version vmoperator.vmware.com/v1alpha5 is not served by\\s+Supervisor namespace\\s+`" + namespace + "`"),
	})
}

// TestVirtualMachineDataSource reads a VM, then plans again with no changes.
func TestVirtualMachineDataSource(t *testing.T) {
	s := fakevcfa.New(t)
	config := vmConfig(s.ProviderConfig()) + fmt.Sprintf(`
data "vcfa_virtual_machine" "read" {
  context = { project = %q, namespace = %q }
  name    = vcfa_virtual_machine.web.name

  depends_on = [vcfa_virtual_machine.web]
}
`, project, namespace)
	ds := "data.vcfa_virtual_machine.read"
	test(t,
		resource.TestStep{
			Config: config,
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrPair(ds, "uid", address, "uid"),
				resource.TestCheckResourceAttr(ds, "class", fakevcfa.SeedVMClass),
				resource.TestCheckResourceAttr(ds, "image", fakevcfa.SeedNamespaceImage),
				resource.TestCheckResourceAttr(ds, "network_interfaces.#", "1"),
				resource.TestCheckResourceAttr(ds, "network_interfaces.0.name", "eth0"),
				resource.TestCheckResourceAttr(ds, "primary_ip4", fakevcfa.VMPrimaryIP4),
			),
		},
		resource.TestStep{Config: config, PlanOnly: true},
	)
}
