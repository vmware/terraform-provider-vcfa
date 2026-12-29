// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package fakevcfa

import (
	"net/http"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// DataServicePolicyBindingsGVR is the DSM policy binding. Group, version and kind are documented
// (dsmAPIReference); the plural is proposed (lab check 25).
var DataServicePolicyBindingsGVR = schema.GroupVersionResource{Group: "infrastructure.dataservices.vmware.com", Version: "v1alpha1", Resource: "dataservicepolicybindings"}

// PolicyBindingName is the one binding's name in every Supervisor namespace (documented).
const PolicyBindingName = "binding"

// fixtureAnnotation marks a binding whose status a test replaced (dsm.binding-status).
const fixtureAnnotation = "fakevcfa.test/status-fixture"

func init() {
	controllerFactories = append(controllerFactories, func(s *Server) {
		s.ServeKind(DataServicePolicyBindingsGVR, Kind{Name: "DataServicePolicyBinding", Namespaced: true})

		// dsm.not-served (opt-in): the DSM API groups are not served at all.
		s.AddController(Controller{
			Behaviour: BehaviourDSMNotServed,
			Resource:  DataServicePolicyBindingsGVR,
			NotServed: func(s *Server, _ Request) bool { return s.isEnabled(BehaviourDSMNotServed) },
		})
		// dsm.binding-unreadable (opt-in, 403 form): reads of the binding are forbidden. The 404
		// form deletes the binding, so plain CRUD answers it.
		s.AddController(Controller{
			Behaviour: BehaviourDSMBindingUnreadable,
			Resource:  DataServicePolicyBindingsGVR,
			Intercept: func(s *Server, req Request) *apierrors.StatusError {
				if !s.isEnabled(BehaviourDSMBindingUnreadable) || !s.bindingForbidden(req.Namespace) {
					return nil
				}
				return apierrors.NewForbidden(DataServicePolicyBindingsGVR.GroupResource(), req.Name, errString("fakevcfa: the policy binding is not readable (dsm.binding-unreadable)"))
			},
		})
		// The always-on DSM behaviours count as relied on when a request reaches the binding.
		s.AddController(Controller{
			Behaviour: BehaviourDSMServed,
			Resource:  DataServicePolicyBindingsGVR,
			Intercept: func(s *Server, req Request) *apierrors.StatusError {
				if req.SupervisorNamespace == "" {
					return nil
				}
				s.use(BehaviourDSMServed)
				if req.APIToken {
					s.use(BehaviourDSMAPIToken)
					s.mu.Lock()
					s.dsmAPITokenRequests++
					s.mu.Unlock()
				}
				if req.Verb == VerbGet && req.Name == PolicyBindingName && req.Namespace == req.SupervisorNamespace {
					s.use(BehaviourDSMBindingPath)
				}
				return nil
			},
		})
		s.AddController(Controller{
			Behaviour: BehaviourDSMBindingSeed,
			Resource:  DataServicePolicyBindingsGVR,
			AfterRead: func(s *Server, _ Request, obj *unstructured.Unstructured) bool {
				if obj.GetAnnotations()[fixtureAnnotation] == "" {
					s.use(BehaviourDSMBindingSeed)
					s.use(BehaviourDSMPostgresServiceType)
				} else {
					s.use(BehaviourDSMBindingStatus)
				}
				return false
			},
		})
	})
}

// SeedPolicyBinding seeds the binding of a Supervisor namespace with the given status. The binding
// lives in the Supervisor namespace of the same name (proposed, lab check 25). Numbers in the status
// must be int64 or float64, as JSON decoding gives them.
func (s *Server) SeedPolicyBinding(supervisorNamespace string, status map[string]any) *unstructured.Unstructured {
	return s.Seed(DataServicePolicyBindingsGVR, &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": DataServicePolicyBindingsGVR.GroupVersion().String(),
		"kind":       "DataServicePolicyBinding",
		"metadata": map[string]any{
			"name": PolicyBindingName, "namespace": supervisorNamespace,
			"annotations": map[string]any{illustrativeAnnotation: illustrativeAnnotationV},
		},
		"spec":   map[string]any{"namespaceProperties": map[string]any{"namespace": supervisorNamespace}},
		"status": status,
	}})
}

// SetPolicyBindingStatus replaces the status of a Supervisor namespace's binding with a fixture
// (dsm.binding-status), such as PolicyStatusEmptyLists().
func (s *Server) SetPolicyBindingStatus(supervisorNamespace string, status map[string]any) {
	obj := s.store.get(DataServicePolicyBindingsGVR, supervisorNamespace, PolicyBindingName)
	if obj == nil {
		s.t.Fatalf("fakevcfa: SetPolicyBindingStatus: no policy binding in %s", supervisorNamespace)
		return
	}
	s.Enable(BehaviourDSMBindingStatus)
	obj.Object["status"] = status
	annotations := obj.GetAnnotations()
	if annotations == nil {
		annotations = map[string]string{}
	}
	annotations[fixtureAnnotation] = "true"
	obj.SetAnnotations(annotations)
	obj.SetResourceVersion(s.store.nextResourceVersion())
	s.store.put(DataServicePolicyBindingsGVR, obj)
}

// MakePolicyBindingUnreadable makes a Supervisor namespace's binding answer 403, or deletes it so
// that it answers 404 (dsm.binding-unreadable).
func (s *Server) MakePolicyBindingUnreadable(supervisorNamespace string, code int) {
	switch code {
	case http.StatusForbidden:
		s.Enable(BehaviourDSMBindingUnreadable)
		s.mu.Lock()
		if s.forbiddenBindings == nil {
			s.forbiddenBindings = map[string]bool{}
		}
		s.forbiddenBindings[supervisorNamespace] = true
		s.mu.Unlock()
	case http.StatusNotFound:
		s.Enable(BehaviourDSMBindingUnreadable)
		markRelied(BehaviourDSMBindingUnreadable)
		s.store.remove(DataServicePolicyBindingsGVR, supervisorNamespace, PolicyBindingName)
	default:
		s.t.Fatalf("fakevcfa: MakePolicyBindingUnreadable takes 403 or 404, not %d", code)
	}
}

func (s *Server) bindingForbidden(supervisorNamespace string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.forbiddenBindings[supervisorNamespace]
}

// DSMRequestsWithAPIToken returns how many DSM requests carried a token from the API-token
// exchange (dsm.api-token).
func (s *Server) DSMRequestsWithAPIToken() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dsmAPITokenRequests
}
