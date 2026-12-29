// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vcfatypes

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// The vm-operator image types below hold only the fields the Terraform provider reads. Field paths
// and scopes are reported from vm-operator api/v1alpha5 at release/vc-9.1.0:
// https://github.com/vmware-tanzu/vm-operator/blob/2466b94844f549ff7e565e5d82d9df606e71f4d2/api/v1alpha5/virtualmachineimage_types.go

const (
	VirtualMachineImageKind            = "VirtualMachineImage"
	VirtualMachineImageResource        = "virtualmachineimages"
	ClusterVirtualMachineImageKind     = "ClusterVirtualMachineImage"
	ClusterVirtualMachineImageResource = "clustervirtualmachineimages"
)

const LabelVirtualMachineImage = "VM image"

// VirtualMachineImage is a vm-operator v1alpha5 VirtualMachineImage (namespaced) or
// ClusterVirtualMachineImage (cluster-wide): both have the same shape.
type VirtualMachineImage struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Status VirtualMachineImageStatus `json:"status,omitempty"`
}

// VirtualMachineImageStatus holds the image's display name.
type VirtualMachineImageStatus struct {
	Name string `json:"name,omitempty"`
}

// VirtualMachineImageList is a list of VirtualMachineImage or ClusterVirtualMachineImage objects.
type VirtualMachineImageList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []VirtualMachineImage `json:"items"`
}

// GetVirtualMachineImageGVR returns the GroupVersionResource of vm-operator v1alpha5 VirtualMachineImage.
func GetVirtualMachineImageGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: VMOperatorGroup, Version: VMOperatorVersion, Resource: VirtualMachineImageResource}
}

// GetClusterVirtualMachineImageGVR returns the GroupVersionResource of vm-operator v1alpha5
// ClusterVirtualMachineImage.
func GetClusterVirtualMachineImageGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: VMOperatorGroup, Version: VMOperatorVersion, Resource: ClusterVirtualMachineImageResource}
}
