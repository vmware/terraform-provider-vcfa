// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package fakevcfa

import (
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/uuid"
)

func init() {
	controllerFactories = append(controllerFactories, func(s *Server) {
		s.ServeKind(SecretsGVR, Kind{Name: "Secret", Namespaced: true})
		s.ServeKind(ProjectsGVR, Kind{Name: "Project", Namespaced: false})
		s.ServeKind(SupervisorNamespacesGVR, Kind{Name: "SupervisorNamespace", Namespaced: true})
		s.ServeKind(ProjectRoleBindingsGVR, Kind{Name: "ProjectRoleBinding", Namespaced: true})

		// secret.tenant-write: the fake lets a Tenant write Secrets in its Supervisor namespace.
		s.AddController(Controller{
			Behaviour: BehaviourSecretTenantWrite,
			Resource:  SecretsGVR,
			Admit: func(s *Server, req Request, _, _ *unstructured.Unstructured) *apierrors.StatusError {
				s.use(BehaviourSecretTenantWrite)
				return nil
			},
		})
	})
}

// ServeKind makes the Server serve a resource from its object store, at both CCI and every
// Supervisor namespace endpoint.
func (s *Server) ServeKind(gvr schema.GroupVersionResource, kind Kind) {
	s.store.serve(gvr, kind)
}

// Seed stores an object as if it already existed, filling in uid, resourceVersion,
// creationTimestamp and, for kinds outside the core group, generation. It returns the stored copy.
func (s *Server) Seed(gvr schema.GroupVersionResource, obj *unstructured.Unstructured) *unstructured.Unstructured {
	if _, ok := s.store.kind(gvr); !ok {
		s.t.Fatalf("fakevcfa: Seed: resource %s is not served", gvr)
	}
	obj = obj.DeepCopy()
	if obj.GetUID() == "" {
		obj.SetUID(uuid.NewUUID())
	}
	if ts := obj.GetCreationTimestamp(); ts.IsZero() {
		obj.SetCreationTimestamp(metav1.NewTime(time.Now().UTC().Truncate(time.Second)))
	}
	if gvr.Group != "" && obj.GetGeneration() == 0 {
		obj.SetGeneration(1)
	}
	obj.SetResourceVersion(s.store.nextResourceVersion())
	s.store.put(gvr, obj)
	return s.store.get(gvr, obj.GetNamespace(), obj.GetName())
}

// SeedProject seeds a Project. The shape is go-vcloud-director's ccitypes.Project, which
// upstream's client reads (reported).
func (s *Server) SeedProject(name string) *unstructured.Unstructured {
	return s.Seed(ProjectsGVR, &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": ProjectsGVR.GroupVersion().String(),
		"kind":       "Project",
		"metadata":   map[string]any{"name": name},
		"spec":       map[string]any{},
	}})
}

// SeedSupervisorNamespace seeds a Supervisor namespace in a Project's namespace, with a Ready=True
// condition and status.namespaceEndpointURL pointing at this Server under its random path prefix.
// It also seeds the VM classes, VM images and Namespace subnets every Supervisor namespace has
// (vm.seed-classes-images, nsx.seed-subnets).
// The shape is go-vcloud-director's ccitypes.SupervisorNamespace (reported). That
// namespaceEndpointURL is the Supervisor namespace's Kubernetes API URL is documented.
func (s *Server) SeedSupervisorNamespace(project, name string) *unstructured.Unstructured {
	defer s.seedSupervisorNamespaceContents(name)
	return s.Seed(SupervisorNamespacesGVR, &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": SupervisorNamespacesGVR.GroupVersion().String(),
		"kind":       "SupervisorNamespace",
		"metadata":   map[string]any{"name": name, "namespace": project},
		"status": map[string]any{
			"phase":                "Created",
			"namespaceEndpointURL": s.SupervisorNamespaceEndpoint(name),
			"conditions": []any{map[string]any{
				"type":   "Ready",
				"status": "True",
			}},
		},
	}})
}

// SeedSecret seeds a Secret in a Supervisor namespace with the given data, stored base64-encoded.
func (s *Server) SeedSecret(supervisorNamespace, name string, data map[string]string) *unstructured.Unstructured {
	secret := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "v1",
		"kind":       "Secret",
		"metadata":   map[string]any{"name": name, "namespace": supervisorNamespace},
		"type":       "Opaque",
	}}
	stringData := map[string]any{}
	for k, v := range data {
		stringData[k] = v
	}
	secret.Object["stringData"] = stringData
	foldStringData(secret)
	return s.Seed(SecretsGVR, secret)
}

func toUnstructured(v any) (map[string]any, error) {
	return runtime.DefaultUnstructuredConverter.ToUnstructured(v)
}

func fromUnstructured(m map[string]any, v any) error {
	return runtime.DefaultUnstructuredConverter.FromUnstructured(m, v)
}
