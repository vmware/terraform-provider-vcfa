// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vcfatypes

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	LabelVpcConnectivityProfile = "VPC Connectivity Profile"

	VpcConnectivityProfileAPI      = "vpc.nsx.vmware.com"
	VpcConnectivityProfileKind     = "VPCConnectivityProfile"
	VpcConnectivityProfileVersion  = "v1alpha1"
	VpcConnectivityProfileResource = "vpcconnectivityprofiles"

	// VpcConnectivityProfileConditionRealized is the condition type that reports the VPC Connectivity Profile is realized in NSX.
	VpcConnectivityProfileConditionRealized = "Realized"
)

// GetVpcConnectivityProfileGVR returns the GroupVersionResource for VPCConnectivityProfile.
// It is cluster-scoped and served by the base CCI endpoint, like VPC.
func GetVpcConnectivityProfileGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: VpcConnectivityProfileAPI, Version: VpcConnectivityProfileVersion, Resource: VpcConnectivityProfileResource}
}

type VpcConnectivityProfile struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   VpcConnectivityProfileSpec   `json:"spec"`
	Status VpcConnectivityProfileStatus `json:"status,omitempty"`
}

type VpcConnectivityProfileSpec struct {
	RegionName             string                                      `json:"regionName"`
	IsDefault              bool                                        `json:"isDefault"`
	ExternalIPBlockNames   []string                                    `json:"externalIPBlockNames,omitempty"`
	PrivateTGWIPBlockNames []string                                    `json:"privateTGWIPBlockNames,omitempty"`
	TransitGatewayName     string                                      `json:"transitGatewayName,omitempty"`
	ServiceGateway         *VpcConnectivityProfileServiceGatewayConfig `json:"serviceGateway,omitempty"`
}

type VpcConnectivityProfileServiceGatewayConfig struct {
	Enable    *bool                            `json:"enable,omitempty"`
	NATConfig *VpcConnectivityProfileNATConfig `json:"natConfig,omitempty"`
}

type VpcConnectivityProfileNATConfig struct {
	AutoSNATIPBlockName *string `json:"autoSNATIPBlockName,omitempty"`
	EnableDefaultSNAT   *bool   `json:"enableDefaultSNAT,omitempty"`
}

type VpcConnectivityProfileStatus struct {
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}
