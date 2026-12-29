// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package fakevcfa

import (
	"fmt"
	"reflect"
	"sync"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/uuid"
	"k8s.io/apimachinery/pkg/util/validation/field"
)

// VirtualMachinesGVR is vm-operator's VirtualMachine (reported, config/crd/bases at
// release/vc-9.1.0).
var VirtualMachinesGVR = schema.GroupVersionResource{Group: "vmoperator.vmware.com", Version: "v1alpha5", Resource: "virtualmachines"}

// VMReadsUntilCreated is the number of reads of a new VM after which vm.created reports it created.
const VMReadsUntilCreated = 2

// VMPrimaryIP4 is the primary IPv4 address vm.created reports for a powered-on VM. It is
// illustrative.
const VMPrimaryIP4 = "10.244.0.2"

const nsxSubnetAPIVersion = "crd.nsx.vmware.com/v1alpha1"

func init() {
	controllerFactories = append(controllerFactories, func(s *Server) {
		s.ServeKind(VirtualMachinesGVR, Kind{Name: "VirtualMachine", Namespaced: true})

		// vm.v1alpha5-not-served (opt-in): the version is not served at all.
		s.AddController(Controller{
			Behaviour: BehaviourVMV1alpha5NotServed,
			Resource:  VirtualMachinesGVR,
			NotServed: func(s *Server, _ Request) bool { return s.isEnabled(BehaviourVMV1alpha5NotServed) },
		})

		// vm.class-immutable (opt-in): a change of spec.className is rejected.
		s.AddController(Controller{
			Behaviour: BehaviourVMClassImmutable,
			Resource:  VirtualMachinesGVR,
			Admit: func(s *Server, req Request, old, new *unstructured.Unstructured) *apierrors.StatusError {
				if !s.isEnabled(BehaviourVMClassImmutable) || old == nil || new == nil {
					return nil
				}
				oldClass, _, _ := unstructured.NestedString(old.Object, "spec", "className")
				newClass, _, _ := unstructured.NestedString(new.Object, "spec", "className")
				if oldClass == newClass {
					return nil
				}
				return apierrors.NewInvalid(schema.GroupKind{Group: VirtualMachinesGVR.Group, Kind: "VirtualMachine"}, req.Name, field.ErrorList{
					field.Forbidden(field.NewPath("spec", "className"), "field is immutable"),
				})
			},
		})

		// vm.interfaces-immutable: a change of spec.network.interfaces is rejected (reported: the
		// vm-operator validation webhook, with MutableNetworks off).
		s.AddController(Controller{
			Behaviour: BehaviourVMInterfacesImmutable,
			Resource:  VirtualMachinesGVR,
			Admit: func(s *Server, req Request, old, new *unstructured.Unstructured) *apierrors.StatusError {
				if old == nil || new == nil {
					return nil
				}
				oldIfs, _, _ := unstructured.NestedSlice(old.Object, "spec", "network", "interfaces")
				newIfs, _, _ := unstructured.NestedSlice(new.Object, "spec", "network", "interfaces")
				if reflect.DeepEqual(oldIfs, newIfs) {
					return nil
				}
				return apierrors.NewInvalid(schema.GroupKind{Group: VirtualMachinesGVR.Group, Kind: "VirtualMachine"}, req.Name, field.ErrorList{
					field.Forbidden(field.NewPath("spec", "network", "interfaces"), "field is immutable"),
				})
			},
		})

		// vm.default-eth0: a VM created without interfaces gets eth0. In VPC mode vm-operator's
		// mutation webhook (AddDefaultNetworkInterface, getDefaultNetworkRef) writes kind
		// SubnetSet, apiVersion crd.nsx.vmware.com/v1alpha1 and an empty name (reported).
		s.AddController(Controller{
			Behaviour: BehaviourVMDefaultEth0,
			Resource:  VirtualMachinesGVR,
			AfterWrite: func(s *Server, req Request, obj *unstructured.Unstructured) bool {
				if req.Verb != VerbCreate {
					return false
				}
				if ifs, _, _ := unstructured.NestedSlice(obj.Object, "spec", "network", "interfaces"); len(ifs) > 0 {
					return false
				}
				_ = unstructured.SetNestedSlice(obj.Object, []any{map[string]any{
					"name":    "eth0",
					"network": map[string]any{"apiVersion": nsxSubnetAPIVersion, "kind": "SubnetSet", "name": ""},
				}}, "spec", "network", "interfaces")
				return true
			},
		})

		// vm.image-ref: spec.image is filled in from spec.imageName, looking in the Supervisor
		// namespace first, then cluster-wide (reported).
		s.AddController(Controller{
			Behaviour: BehaviourVMImageRef,
			Resource:  VirtualMachinesGVR,
			AfterWrite: func(s *Server, req Request, obj *unstructured.Unstructured) bool {
				if req.Verb != VerbCreate {
					return false
				}
				imageName, _, _ := unstructured.NestedString(obj.Object, "spec", "imageName")
				kind := ""
				switch {
				case s.Get(VirtualMachineImagesGVR, obj.GetNamespace(), imageName) != nil:
					kind = "VirtualMachineImage"
				case s.Get(ClusterVirtualMachineImagesGVR, "", imageName) != nil:
					kind = "ClusterVirtualMachineImage"
				default:
					return false
				}
				_ = unstructured.SetNestedStringMap(obj.Object, map[string]string{"kind": kind, "name": imageName}, "spec", "image")
				return true
			},
		})

		// vm.created: after a few reads a VM is created, reaches the requested power state and,
		// when powered on, has a primary IPv4 address. A missing spec.powerState defaults to
		// PoweredOn, as vm-operator's mutation webhook does (reported).
		reads := &vmReadCounter{counts: map[string]int{}}
		s.AddController(Controller{
			Behaviour: BehaviourVMCreated,
			Resource:  VirtualMachinesGVR,
			AfterWrite: func(s *Server, req Request, obj *unstructured.Unstructured) bool {
				if req.Verb != VerbCreate {
					return false
				}
				if p, _, _ := unstructured.NestedString(obj.Object, "spec", "powerState"); p == "" {
					_ = unstructured.SetNestedField(obj.Object, "PoweredOn", "spec", "powerState")
					return true
				}
				return false
			},
			AfterRead: func(s *Server, req Request, obj *unstructured.Unstructured) bool {
				if obj.GetDeletionTimestamp() != nil || vmHeld(obj) || reads.next(string(obj.GetUID())) < VMReadsUntilCreated {
					return false
				}
				return reconcileVM(obj)
			},
		})
	})
}

type vmReadCounter struct {
	mu     sync.Mutex
	counts map[string]int
}

func (c *vmReadCounter) next(uid string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counts[uid]++
	return c.counts[uid]
}

// reconcileVM brings a VM's status in line with its spec. It returns true when it changed it.
func reconcileVM(obj *unstructured.Unstructured) bool {
	before := obj.DeepCopy()
	power, _, _ := unstructured.NestedString(obj.Object, "spec", "powerState")
	_ = unstructured.SetNestedField(obj.Object, power, "status", "powerState")
	if power == "PoweredOn" {
		_ = unstructured.SetNestedField(obj.Object, VMPrimaryIP4, "status", "network", "primaryIP4")
	} else {
		unstructured.RemoveNestedField(obj.Object, "status", "network", "primaryIP4")
	}
	if id, _, _ := unstructured.NestedString(obj.Object, "status", "biosUUID"); id == "" {
		_ = unstructured.SetNestedField(obj.Object, string(uuid.NewUUID()), "status", "biosUUID")
		_ = unstructured.SetNestedField(obj.Object, string(uuid.NewUUID()), "status", "instanceUUID")
	}
	conditions, _, _ := unstructured.NestedSlice(obj.Object, "status", "conditions")
	for _, c := range conditions {
		if m, ok := c.(map[string]any); ok && m["type"] == "VirtualMachineCreated" {
			return !reflect.DeepEqual(before.Object, obj.Object)
		}
	}
	setConditions(obj, metav1.Condition{Type: "VirtualMachineCreated", Status: metav1.ConditionTrue, Reason: "True"})
	return true
}

// HoldVMCreation keeps every VM created until release is called from being reported created:
// vm.created skips it, and its status gets the given False conditions. It is for wait-timeout
// tests.
func (s *Server) HoldVMCreation(conditions ...metav1.Condition) (release func()) {
	var mu sync.Mutex
	holding := true
	s.AddController(Controller{
		Behaviour: HookConditionsAfter,
		Resource:  VirtualMachinesGVR,
		AfterWrite: func(s *Server, req Request, obj *unstructured.Unstructured) bool {
			mu.Lock()
			defer mu.Unlock()
			if req.Verb != VerbCreate || !holding {
				return false
			}
			obj.SetAnnotations(map[string]string{vmHoldAnnotation: "true"})
			setConditions(obj, conditions...)
			return true
		},
	})
	return func() {
		mu.Lock()
		holding = false
		mu.Unlock()
	}
}

const vmHoldAnnotation = "fakevcfa.test/hold-creation"

// vmHeld reports whether HoldVMCreation applies to the object.
func vmHeld(obj *unstructured.Unstructured) bool {
	return obj.GetAnnotations()[vmHoldAnnotation] == "true"
}

// ExpireTokensAtRead makes every token issued so far stop working right after the given read of a
// matching object, so that the next request of a waiter gets 401.
func (s *Server) ExpireTokensAtRead(m Match, read int) {
	s.use(HookSessionExpiry)
	s.addReadHook(m, read, false, HookSessionExpiry, func(*unstructured.Unstructured) {
		s.mu.Lock()
		s.auth.valid = map[string]bool{}
		s.mu.Unlock()
	})
}

// RejectEveryTokenAtRead makes the Kubernetes endpoints answer 401 to every token, including
// tokens issued by later logins, right after the given read of a matching object.
func (s *Server) RejectEveryTokenAtRead(m Match, read int) {
	s.use(HookSessionExpiry)
	s.addReadHook(m, read, false, HookSessionExpiry, func(*unstructured.Unstructured) {
		s.mu.Lock()
		s.auth.rejectAll = true
		s.mu.Unlock()
	})
}

// ProviderConfigToken returns a terraform block and a Terraform provider block that use a
// pre-issued token, which the Terraform provider cannot renew.
func (s *Server) ProviderConfigToken() string {
	return requiredProviders + fmt.Sprintf(`
provider "vcfa" {
  url                  = %q
  org                  = %q
  sysorg               = %q
  auth_type            = "token"
  token                = %q
  allow_unverified_ssl = true
}
`, s.URL(), s.Org, s.Org, s.auth.issueToken(s.User))
}
