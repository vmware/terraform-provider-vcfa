// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package fakevcfa

import (
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// Resources served at every Supervisor namespace endpoint for PR 1's data sources. Group, version,
// plural and scope are reported from the CRDs: vm-operator config/crd/bases at release/vc-9.1.0
// (https://github.com/vmware-tanzu/vm-operator/tree/2466b94844f549ff7e565e5d82d9df606e71f4d2/config/crd/bases)
// and nsx-operator build/yaml/crd/vpc at v9.1.0
// (https://github.com/vmware-tanzu/nsx-operator/tree/d51f550d462371f2b4c99000638900b1d1783f1a/build/yaml/crd/vpc).
var (
	VirtualMachineClassesGVR        = schema.GroupVersionResource{Group: "vmoperator.vmware.com", Version: "v1alpha5", Resource: "virtualmachineclasses"}
	VirtualMachineImagesGVR         = schema.GroupVersionResource{Group: "vmoperator.vmware.com", Version: "v1alpha5", Resource: "virtualmachineimages"}
	ClusterVirtualMachineImagesGVR  = schema.GroupVersionResource{Group: "vmoperator.vmware.com", Version: "v1alpha5", Resource: "clustervirtualmachineimages"}
	SubnetsGVR                      = schema.GroupVersionResource{Group: "crd.nsx.vmware.com", Version: "v1alpha1", Resource: "subnets"}
	SubnetSetsGVR                   = schema.GroupVersionResource{Group: "crd.nsx.vmware.com", Version: "v1alpha1", Resource: "subnetsets"}
	vmSeedKinds                     = []schema.GroupVersionResource{VirtualMachineClassesGVR, VirtualMachineImagesGVR, ClusterVirtualMachineImagesGVR}
	nsxSeedKinds                    = []schema.GroupVersionResource{SubnetsGVR, SubnetSetsGVR}
	errClusterImagesForbiddenReason = "fakevcfa: listing cluster-wide VM images is forbidden (vm.cluster-images-forbidden)"
)

// Seeded names. The VM class and namespace image names are the ones the documented procedure uses
// (vcfaDeployVMDoc: className ar-ns-class1, imageName vmi-feea133c28594bd00). The cluster image name
// is the example in the Planning repo's spec/pr-1-vm.md. The default SubnetSet names are reported
// from nsx-operator pkg/nsx/services/common/types.go (DefaultVMSubnetSet, DefaultPodSubnetSet) at
// v9.1.0. The shared Subnet's name is proposed (lab check 5).
const (
	SeedVMClass             = "ar-ns-class1"
	SeedNamespaceImage      = "vmi-feea133c28594bd00"
	SeedClusterImage        = "vmi-0123456789abcdef0"
	SeedVMSubnetSet         = "vm-default"
	SeedPodSubnetSet        = "pod-default"
	SeedSharedSubnet        = "shared-org-subnet"
	SeedNamespaceImageName  = "example-namespace-image"
	SeedClusterImageName    = "example-cluster-image"
	seedClusterImageMarker  = "fakevcfa.test/seed"
	illustrativeAnnotation  = "fakevcfa.test/values"
	illustrativeAnnotationV = "illustrative: the documented procedure gives no sizes, display names or addresses"
)

func init() {
	controllerFactories = append(controllerFactories, func(s *Server) {
		s.ServeKind(VirtualMachineClassesGVR, Kind{Name: "VirtualMachineClass", Namespaced: true})
		s.ServeKind(VirtualMachineImagesGVR, Kind{Name: "VirtualMachineImage", Namespaced: true})
		s.ServeKind(ClusterVirtualMachineImagesGVR, Kind{Name: "ClusterVirtualMachineImage", Namespaced: false})
		s.ServeKind(SubnetsGVR, Kind{Name: "Subnet", Namespaced: true})
		s.ServeKind(SubnetSetsGVR, Kind{Name: "SubnetSet", Namespaced: true})

		// vm.cluster-images-forbidden (opt-in): listing cluster-wide VM images returns 403. It is
		// installed first so that it is the behaviour relied on when it is enabled.
		s.AddController(Controller{
			Behaviour: BehaviourVMClusterImagesForbidden,
			Resource:  ClusterVirtualMachineImagesGVR,
			Intercept: func(s *Server, req Request) *apierrors.StatusError {
				if !s.isEnabled(BehaviourVMClusterImagesForbidden) || req.Verb != VerbList {
					return nil
				}
				return apierrors.NewForbidden(ClusterVirtualMachineImagesGVR.GroupResource(), "", errString(errClusterImagesForbiddenReason))
			},
		})
		// The seeds count as relied on only when a request reads the seeded kinds.
		for _, gvr := range vmSeedKinds {
			s.AddController(Controller{Behaviour: BehaviourVMSeedClassesImages, Resource: gvr, Intercept: markUsed(BehaviourVMSeedClassesImages)})
		}
		for _, gvr := range nsxSeedKinds {
			s.AddController(Controller{Behaviour: BehaviourNSXSeedSubnets, Resource: gvr, Intercept: markUsed(BehaviourNSXSeedSubnets)})
			s.AddController(Controller{Behaviour: BehaviourNSXTenantListSubnets, Resource: gvr, Intercept: markUsedOnList(BehaviourNSXTenantListSubnets)})
		}
		s.AddController(Controller{Behaviour: BehaviourVMTenantListClusterImgs, Resource: ClusterVirtualMachineImagesGVR, Intercept: markUsedOnList(BehaviourVMTenantListClusterImgs)})
	})
}

type errString string

func (e errString) Error() string { return string(e) }

// markUsedOnList marks the behaviour as relied on when a list of the kind is let through.
func markUsedOnList(id string) func(s *Server, req Request) *apierrors.StatusError {
	return func(s *Server, req Request) *apierrors.StatusError {
		if req.Verb == VerbList && (id != BehaviourVMTenantListClusterImgs || !s.isEnabled(BehaviourVMClusterImagesForbidden)) {
			s.use(id)
		}
		return nil
	}
}

func markUsed(id string) func(s *Server, req Request) *apierrors.StatusError {
	return func(s *Server, _ Request) *apierrors.StatusError {
		s.use(id)
		return nil
	}
}

// seedSupervisorNamespaceContents seeds what every Supervisor namespace has: a VM class, a
// namespace VM image, the default SubnetSets, a shared Subnet and the DSM policy binding. The
// cluster-wide VM image is seeded once per Server.
func (s *Server) seedSupervisorNamespaceContents(supervisorNamespace string) {
	s.SeedVirtualMachineClass(supervisorNamespace, SeedVMClass, 2, "4Gi")
	s.SeedVirtualMachineImage(supervisorNamespace, SeedNamespaceImage, SeedNamespaceImageName)
	if s.Get(ClusterVirtualMachineImagesGVR, "", SeedClusterImage) == nil {
		s.SeedVirtualMachineImage("", SeedClusterImage, SeedClusterImageName)
	}
	s.SeedSubnetSet(supervisorNamespace, SeedVMSubnetSet, "Private", "10.244.0.0/28")
	s.SeedSubnetSet(supervisorNamespace, SeedPodSubnetSet, "Private", "10.244.0.16/28")
	s.SeedSubnet(supervisorNamespace, SeedSharedSubnet, "Public", true, "192.168.100.0/24")
	s.SeedPolicyBinding(supervisorNamespace, PolicyStatusSeed())
}

// SeedVirtualMachineClass seeds a VirtualMachineClass. The shape is vm-operator v1alpha5's
// VirtualMachineClassSpec: spec.hardware.cpus, spec.hardware.memory and spec.description (reported).
func (s *Server) SeedVirtualMachineClass(supervisorNamespace, name string, cpus int64, memory string) *unstructured.Unstructured {
	return s.Seed(VirtualMachineClassesGVR, &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": VirtualMachineClassesGVR.GroupVersion().String(),
		"kind":       "VirtualMachineClass",
		"metadata": map[string]any{
			"name": name, "namespace": supervisorNamespace,
			"annotations": map[string]any{illustrativeAnnotation: illustrativeAnnotationV},
		},
		"spec": map[string]any{
			"hardware":    map[string]any{"cpus": cpus, "memory": memory},
			"description": "Fake VCFA VM class with " + memory + " of memory",
		},
	}})
}

// SeedVirtualMachineImage seeds a VirtualMachineImage in a Supervisor namespace, or a
// ClusterVirtualMachineImage when supervisorNamespace is empty. The display name is status.name,
// as vm-operator v1alpha5's VirtualMachineImageStatus has it (reported).
func (s *Server) SeedVirtualMachineImage(supervisorNamespace, name, displayName string) *unstructured.Unstructured {
	gvr, kind := VirtualMachineImagesGVR, "VirtualMachineImage"
	metadata := map[string]any{"name": name, "annotations": map[string]any{illustrativeAnnotation: illustrativeAnnotationV}}
	if supervisorNamespace == "" {
		gvr, kind = ClusterVirtualMachineImagesGVR, "ClusterVirtualMachineImage"
		metadata["labels"] = map[string]any{seedClusterImageMarker: "true"}
	} else {
		metadata["namespace"] = supervisorNamespace
	}
	return s.Seed(gvr, &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": gvr.GroupVersion().String(),
		"kind":       kind,
		"metadata":   metadata,
		"spec":       map[string]any{},
		"status":     map[string]any{"name": displayName},
	}})
}

// SeedSubnetSet seeds a ready SubnetSet. The shape is nsx-operator v1alpha1's SubnetSet:
// spec.accessMode, status.subnets[].networkAddresses and status.conditions (reported). SubnetSet
// has no status.shared.
func (s *Server) SeedSubnetSet(supervisorNamespace, name, accessMode string, networkAddresses ...string) *unstructured.Unstructured {
	addresses := make([]any, 0, len(networkAddresses))
	for _, a := range networkAddresses {
		addresses = append(addresses, a)
	}
	return s.Seed(SubnetSetsGVR, &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": SubnetSetsGVR.GroupVersion().String(),
		"kind":       "SubnetSet",
		"metadata": map[string]any{
			"name": name, "namespace": supervisorNamespace,
			"annotations": map[string]any{illustrativeAnnotation: illustrativeAnnotationV},
		},
		"spec": map[string]any{"accessMode": accessMode},
		"status": map[string]any{
			"subnets":    []any{map[string]any{"networkAddresses": addresses}},
			"conditions": []any{map[string]any{"type": "Ready", "status": "True"}},
		},
	}})
}

// SeedSubnet seeds a ready Subnet. The shape is nsx-operator v1alpha1's Subnet: spec.accessMode,
// status.networkAddresses, status.shared and status.conditions (reported).
func (s *Server) SeedSubnet(supervisorNamespace, name, accessMode string, shared bool, networkAddresses ...string) *unstructured.Unstructured {
	addresses := make([]any, 0, len(networkAddresses))
	for _, a := range networkAddresses {
		addresses = append(addresses, a)
	}
	return s.Seed(SubnetsGVR, &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": SubnetsGVR.GroupVersion().String(),
		"kind":       "Subnet",
		"metadata": map[string]any{
			"name": name, "namespace": supervisorNamespace,
			"annotations": map[string]any{illustrativeAnnotation: illustrativeAnnotationV},
		},
		"spec": map[string]any{"accessMode": accessMode},
		"status": map[string]any{
			"networkAddresses": addresses,
			"shared":           shared,
			"conditions":       []any{map[string]any{"type": "Ready", "status": "True"}},
		},
	}})
}
