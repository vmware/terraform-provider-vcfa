// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vcfatypes

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// The vm-operator VirtualMachine types below hold only the fields the Terraform provider sends or
// reads. Field paths are reported from vm-operator api/v1alpha5 at release/vc-9.1.0:
// https://github.com/vmware-tanzu/vm-operator/blob/2466b94844f549ff7e565e5d82d9df606e71f4d2/api/v1alpha5/virtualmachine_types.go
// https://github.com/vmware-tanzu/vm-operator/blob/2466b94844f549ff7e565e5d82d9df606e71f4d2/api/v1alpha5/virtualmachine_bootstrap_types.go
// https://github.com/vmware-tanzu/vm-operator/blob/2466b94844f549ff7e565e5d82d9df606e71f4d2/api/v1alpha5/virtualmachine_network_types.go

const (
	VirtualMachineKind     = "VirtualMachine"
	VirtualMachineResource = "virtualmachines"

	// VirtualMachineConditionCreated is the condition type of a created VM (VirtualMachineConditionCreated).
	VirtualMachineConditionCreated = "VirtualMachineCreated"

	VirtualMachinePowerStateOn  = "PoweredOn"
	VirtualMachinePowerStateOff = "PoweredOff"

	// VirtualMachineMaxInterfaces is the most network interfaces a VM may have.
	VirtualMachineMaxInterfaces = 10
)

const LabelVirtualMachine = "Virtual machine"

// VirtualMachine is a vm-operator v1alpha5 VirtualMachine.
type VirtualMachine struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   VirtualMachineSpec   `json:"spec,omitempty"`
	Status VirtualMachineStatus `json:"status,omitempty"`
}

// VirtualMachineSpec is the part of the VM spec the Terraform provider manages.
type VirtualMachineSpec struct {
	ClassName    string                       `json:"className,omitempty"`
	ImageName    string                       `json:"imageName,omitempty"`
	Image        *VirtualMachineImageRef      `json:"image,omitempty"`
	StorageClass string                       `json:"storageClass,omitempty"`
	PowerState   string                       `json:"powerState,omitempty"`
	Bootstrap    *VirtualMachineBootstrapSpec `json:"bootstrap,omitempty"`
	Network      *VirtualMachineNetworkSpec   `json:"network,omitempty"`
}

// VirtualMachineImageRef is the image reference the server fills in from spec.imageName.
type VirtualMachineImageRef struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

// VirtualMachineBootstrapSpec holds the Secret references of cloud-init and sysprep.
type VirtualMachineBootstrapSpec struct {
	CloudInit *VirtualMachineBootstrapCloudInitSpec `json:"cloudInit,omitempty"`
	Sysprep   *VirtualMachineBootstrapSysprepSpec   `json:"sysprep,omitempty"`
}

// VirtualMachineBootstrapCloudInitSpec references the Secret key holding the cloud-init data.
type VirtualMachineBootstrapCloudInitSpec struct {
	RawCloudConfig *SecretKeySelector `json:"rawCloudConfig,omitempty"`
}

// VirtualMachineBootstrapSysprepSpec references the Secret key holding the sysprep XML.
type VirtualMachineBootstrapSysprepSpec struct {
	RawSysprep *SecretKeySelector `json:"rawSysprep,omitempty"`
}

// SecretKeySelector names a key of a Secret in the VM's namespace.
type SecretKeySelector struct {
	Name string `json:"name"`
	Key  string `json:"key"`
}

// VirtualMachineNetworkSpec holds the VM's network interfaces.
type VirtualMachineNetworkSpec struct {
	Interfaces []VirtualMachineNetworkInterfaceSpec `json:"interfaces,omitempty"`
}

// VirtualMachineNetworkInterfaceSpec is one network interface and the network it attaches to.
type VirtualMachineNetworkInterfaceSpec struct {
	Name    string            `json:"name"`
	Network *PartialObjectRef `json:"network,omitempty"`
}

// PartialObjectRef references a network object by API version, kind and name.
type PartialObjectRef struct {
	APIVersion string `json:"apiVersion,omitempty"`
	Kind       string `json:"kind,omitempty"`
	Name       string `json:"name"`
}

// VirtualMachineStatus is the part of the VM status the Terraform provider reads.
type VirtualMachineStatus struct {
	PowerState   string                       `json:"powerState,omitempty"`
	Conditions   []metav1.Condition           `json:"conditions,omitempty"`
	Network      *VirtualMachineNetworkStatus `json:"network,omitempty"`
	BiosUUID     string                       `json:"biosUUID,omitempty"`
	InstanceUUID string                       `json:"instanceUUID,omitempty"`
}

// VirtualMachineNetworkStatus holds the VM's primary addresses.
type VirtualMachineNetworkStatus struct {
	PrimaryIP4 string `json:"primaryIP4,omitempty"`
	PrimaryIP6 string `json:"primaryIP6,omitempty"`
}

// GetVirtualMachineGVR returns the GroupVersionResource of vm-operator v1alpha5 VirtualMachine.
func GetVirtualMachineGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: VMOperatorGroup, Version: VMOperatorVersion, Resource: VirtualMachineResource}
}
