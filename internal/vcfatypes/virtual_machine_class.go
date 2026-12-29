// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vcfatypes

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// The vm-operator types below hold only the fields the Terraform provider reads. Field paths are
// reported from vm-operator api/v1alpha5 at release/vc-9.1.0:
// https://github.com/vmware-tanzu/vm-operator/blob/2466b94844f549ff7e565e5d82d9df606e71f4d2/api/v1alpha5/virtualmachineclass_types.go

const (
	VMOperatorGroup   = "vmoperator.vmware.com"
	VMOperatorVersion = "v1alpha5"

	VirtualMachineClassKind     = "VirtualMachineClass"
	VirtualMachineClassResource = "virtualmachineclasses"
)

const LabelVirtualMachineClass = "VM class"

// VirtualMachineClass is a vm-operator v1alpha5 VirtualMachineClass, a namespaced kind.
type VirtualMachineClass struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec VirtualMachineClassSpec `json:"spec,omitempty"`
}

// VirtualMachineClassSpec holds the class's hardware and description.
type VirtualMachineClassSpec struct {
	Hardware    VirtualMachineClassHardware `json:"hardware,omitempty"`
	Description string                      `json:"description,omitempty"`
}

// VirtualMachineClassHardware holds the virtual hardware of a class. Memory is a Kubernetes
// quantity, kept as the string the server returns.
type VirtualMachineClassHardware struct {
	Cpus   int64  `json:"cpus,omitempty"`
	Memory string `json:"memory,omitempty"`
}

// GetVirtualMachineClassGVR returns the GroupVersionResource of vm-operator v1alpha5 VirtualMachineClass.
func GetVirtualMachineClassGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: VMOperatorGroup, Version: VMOperatorVersion, Resource: VirtualMachineClassResource}
}
