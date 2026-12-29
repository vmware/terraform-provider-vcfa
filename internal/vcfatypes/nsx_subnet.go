// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vcfatypes

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// The nsx-operator types below hold only the fields the Terraform provider reads. Field paths are
// reported from nsx-operator pkg/apis/vpc/v1alpha1 at v9.1.0:
// https://github.com/vmware-tanzu/nsx-operator/blob/d51f550d462371f2b4c99000638900b1d1783f1a/pkg/apis/vpc/v1alpha1/subnet_types.go
// https://github.com/vmware-tanzu/nsx-operator/blob/d51f550d462371f2b4c99000638900b1d1783f1a/pkg/apis/vpc/v1alpha1/subnetset_types.go

const (
	NsxGroup   = "crd.nsx.vmware.com"
	NsxVersion = "v1alpha1"

	NsxSubnetKind        = "Subnet"
	NsxSubnetResource    = "subnets"
	NsxSubnetSetKind     = "SubnetSet"
	NsxSubnetSetResource = "subnetsets"
)

const LabelNamespaceSubnets = "Namespace subnets"

// NsxCondition is nsx-operator's condition type. Ready is the condition type of a ready subnet.
type NsxCondition struct {
	Type   string `json:"type"`
	Status string `json:"status"`
}

// NsxSubnet is an nsx-operator v1alpha1 Subnet.
type NsxSubnet struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   NsxSubnetSpec   `json:"spec,omitempty"`
	Status NsxSubnetStatus `json:"status,omitempty"`
}

// NsxSubnetSpec holds the access mode of a Subnet or SubnetSet.
type NsxSubnetSpec struct {
	AccessMode string `json:"accessMode,omitempty"`
}

// NsxSubnetStatus holds a Subnet's addresses, whether it is shared, and its conditions.
type NsxSubnetStatus struct {
	NetworkAddresses []string       `json:"networkAddresses,omitempty"`
	Shared           bool           `json:"shared,omitempty"`
	Conditions       []NsxCondition `json:"conditions,omitempty"`
}

// NsxSubnetList is a list of Subnet objects.
type NsxSubnetList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []NsxSubnet `json:"items"`
}

// NsxSubnetSet is an nsx-operator v1alpha1 SubnetSet. It has no status.shared, and its addresses
// are per member subnet.
type NsxSubnetSet struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   NsxSubnetSpec      `json:"spec,omitempty"`
	Status NsxSubnetSetStatus `json:"status,omitempty"`
}

// NsxSubnetSetStatus holds a SubnetSet's member subnets and conditions.
type NsxSubnetSetStatus struct {
	Conditions []NsxCondition  `json:"conditions,omitempty"`
	Subnets    []NsxSubnetInfo `json:"subnets,omitempty"`
}

// NsxSubnetInfo is one member subnet of a SubnetSet.
type NsxSubnetInfo struct {
	NetworkAddresses []string `json:"networkAddresses,omitempty"`
}

// NsxSubnetSetList is a list of SubnetSet objects.
type NsxSubnetSetList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []NsxSubnetSet `json:"items"`
}

// GetNsxSubnetGVR returns the GroupVersionResource of nsx-operator v1alpha1 Subnet.
func GetNsxSubnetGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: NsxGroup, Version: NsxVersion, Resource: NsxSubnetResource}
}

// GetNsxSubnetSetGVR returns the GroupVersionResource of nsx-operator v1alpha1 SubnetSet.
func GetNsxSubnetSetGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: NsxGroup, Version: NsxVersion, Resource: NsxSubnetSetResource}
}
