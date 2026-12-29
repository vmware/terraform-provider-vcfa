// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package fakevcfa

import (
	"fmt"
	"sort"
	"strconv"
	"sync"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/tools/cache"
)

// Kind describes a resource the Fake VCFA serves.
type Kind struct {
	// Name is the Kubernetes kind, such as "Secret".
	Name string
	// Namespaced is false for organization-wide (cluster-scoped) kinds.
	Namespaced bool
}

// objectStore is the in-memory object store behind every endpoint: one client-go cache.Store per
// resource, keyed by namespace and name.
type objectStore struct {
	mu              sync.Mutex
	kinds           map[schema.GroupVersionResource]Kind
	stores          map[schema.GroupVersionResource]cache.Store
	resourceVersion int64
}

func newObjectStore() *objectStore {
	return &objectStore{
		kinds:  map[schema.GroupVersionResource]Kind{},
		stores: map[schema.GroupVersionResource]cache.Store{},
	}
}

// Resources the Fake VCFA serves from the start. Later PRs add theirs with Server.ServeKind.
var (
	// SecretsGVR is core v1 Secrets, served at every Supervisor namespace endpoint.
	SecretsGVR = schema.GroupVersionResource{Version: "v1", Resource: "secrets"}
	// ProjectsGVR is project.cci.vmware.com/v1alpha2 Projects, served by CCI. Reported: the version
	// and plural upstream's client uses (go-vcloud-director ccitypes.ProjectsURL).
	ProjectsGVR = schema.GroupVersionResource{Group: "project.cci.vmware.com", Version: "v1alpha2", Resource: "projects"}
	// SupervisorNamespacesGVR is infrastructure.cci.vmware.com/v1alpha3 Supervisor namespaces,
	// served by CCI in each Project's namespace. Reported: go-vcloud-director
	// ccitypes.SupervisorNamespacesURL.
	SupervisorNamespacesGVR = schema.GroupVersionResource{Group: "infrastructure.cci.vmware.com", Version: "v1alpha3", Resource: "supervisornamespaces"}
	// ProjectRoleBindingsGVR is authorization.cci.vmware.com/v1alpha1 Project role bindings, served
	// by CCI in each Project's namespace. Reported: upstream's internal/vcfatypes/project.go.
	ProjectRoleBindingsGVR = schema.GroupVersionResource{Group: "authorization.cci.vmware.com", Version: "v1alpha1", Resource: "projectrolebindings"}
)

func (o *objectStore) serve(gvr schema.GroupVersionResource, kind Kind) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.kinds[gvr] = kind
	if _, ok := o.stores[gvr]; !ok {
		o.stores[gvr] = cache.NewStore(cache.MetaNamespaceKeyFunc)
	}
}

func (o *objectStore) kind(gvr schema.GroupVersionResource) (Kind, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	k, ok := o.kinds[gvr]
	return k, ok
}

func (o *objectStore) nextResourceVersion() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.resourceVersion++
	return strconv.FormatInt(o.resourceVersion, 10)
}

func (o *objectStore) currentResourceVersion() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return strconv.FormatInt(o.resourceVersion, 10)
}

func storeKey(namespace, name string) string {
	if namespace == "" {
		return name
	}
	return namespace + "/" + name
}

// get returns a copy of the stored object, or nil.
func (o *objectStore) get(gvr schema.GroupVersionResource, namespace, name string) *unstructured.Unstructured {
	o.mu.Lock()
	st := o.stores[gvr]
	o.mu.Unlock()
	if st == nil {
		return nil
	}
	item, ok, err := st.GetByKey(storeKey(namespace, name))
	if err != nil || !ok {
		return nil
	}
	return item.(*unstructured.Unstructured).DeepCopy()
}

// list returns copies of the stored objects in namespace (every namespace when empty), sorted by
// namespace and name.
func (o *objectStore) list(gvr schema.GroupVersionResource, namespace string) []*unstructured.Unstructured {
	o.mu.Lock()
	st := o.stores[gvr]
	o.mu.Unlock()
	if st == nil {
		return nil
	}
	var out []*unstructured.Unstructured
	for _, item := range st.List() {
		obj := item.(*unstructured.Unstructured)
		if namespace == "" || obj.GetNamespace() == namespace {
			out = append(out, obj.DeepCopy())
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return storeKey(out[i].GetNamespace(), out[i].GetName()) < storeKey(out[j].GetNamespace(), out[j].GetName())
	})
	return out
}

// put stores a copy of the object, replacing any object of the same namespace and name.
func (o *objectStore) put(gvr schema.GroupVersionResource, obj *unstructured.Unstructured) {
	o.mu.Lock()
	st := o.stores[gvr]
	o.mu.Unlock()
	if st == nil {
		panic(fmt.Sprintf("fakevcfa: resource %s is not served", gvr))
	}
	if err := st.Update(obj.DeepCopy()); err != nil {
		panic(fmt.Sprintf("fakevcfa: storing %s %s: %s", gvr, storeKey(obj.GetNamespace(), obj.GetName()), err))
	}
}

func (o *objectStore) remove(gvr schema.GroupVersionResource, namespace, name string) {
	o.mu.Lock()
	st := o.stores[gvr]
	o.mu.Unlock()
	if st == nil {
		return
	}
	if item, ok, _ := st.GetByKey(storeKey(namespace, name)); ok {
		_ = st.Delete(item)
	}
}
