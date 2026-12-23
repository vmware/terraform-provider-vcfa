// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vcfatypes

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	LabelVpc           = "VPC"
	LabelVpcAttachment = "VPC Attachment"
)

const (
	VpcAPI      = "vpc.nsx.vmware.com"
	VpcVersion  = "v1alpha1"
	VpcKind     = "VPC"
	VpcResource = "vpcs"

	// VpcConditionRealized is the condition type that reports the VPC is realized in NSX.
	VpcConditionRealized = "Realized"
)

// GetVpcGVR returns the GroupVersionResource for VPC. It is cluster-scoped and served by the base CCI endpoint.
func GetVpcGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: VpcAPI, Version: VpcVersion, Resource: VpcResource}
}

type Vpc struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   VpcSpec   `json:"spec,omitempty"`
	Status VpcStatus `json:"status,omitempty"`
}

type VpcSpec struct {
	RegionName              string                   `json:"regionName"`
	Description             string                   `json:"description,omitempty"`
	ProjectName             string                   `json:"projectName,omitempty"`
	PrivateIPs              []string                 `json:"privateIPs,omitempty"`
	LimitNames              []string                 `json:"limitNames,omitempty"`
	LoadBalancerVPCEndpoint *VpcLoadBalancerEndpoint `json:"loadBalancerVPCEndpoint,omitempty"`
}

type VpcLoadBalancerEndpoint struct {
	Enabled *bool `json:"enabled,omitempty"`
}

type VpcStatus struct {
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

const (
	VpcAttachmentKind         = "VPCAttachment"
	VpcAttachmentResource     = "vpcattachments"
	VpcLimitStateResource     = "vpclimitstates"
	VpcIPAddressUsageResource = "vpcipaddressusages"
)

// GetVpcLimitStateGVR returns the GroupVersionResource for VPCLimitState, the read-only state of the
// limits applied to the VPC with the same name.
func GetVpcLimitStateGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: VpcAPI, Version: VpcVersion, Resource: VpcLimitStateResource}
}

// GetVpcIPAddressUsageGVR returns the GroupVersionResource for VPCIPAddressUsage, the read-only IP
// address usage of the VPC with the same name.
func GetVpcIPAddressUsageGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: VpcAPI, Version: VpcVersion, Resource: VpcIPAddressUsageResource}
}

type VpcLimitState struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	RegionName        string             `json:"regionName"`
	LimitStateForVPCs []VpcLimitStateFor `json:"limitStateForVPCs"`
}

type VpcLimitStateFor struct {
	LimitName *string               `json:"limitName,omitempty"`
	Quota     *VpcIPBlockQuotaState `json:"quota,omitempty"`
}

type VpcIPBlockQuotaState struct {
	SingleIPCIDRs      *int32          `json:"singleIPCIDRs,omitempty"`
	OtherCIDRs         *VpcOtherCIDRs  `json:"otherCIDRs,omitempty"`
	IPBlockNames       []string        `json:"ipBlockNames,omitempty"`
	IPBlockVisibility  *string         `json:"ipBlockVisibility"`
	IPBlockAddressType *string         `json:"ipBlockAddressType"`
	Usages             []VpcQuotaUsage `json:"usage,omitempty"`
}

type VpcOtherCIDRs struct {
	Mask       *string `json:"mask,omitempty"`
	TotalCount *int32  `json:"totalCount,omitempty"`
}

type VpcQuotaUsage struct {
	ConsumerVPCName   *string `json:"consumerVPCName,omitempty"`
	SingleIPsConsumed *int32  `json:"singleIPsConsumed,omitempty"`
	CIDRsConsumed     *int32  `json:"cidrsConsumed,omitempty"`
}

type VpcIPAddressUsage struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	RegionName string              `json:"regionName"`
	IPBlocks   []VpcIPAddressBlock `json:"ipBlocks"`
}

type VpcIPAddressBlock struct {
	IPBlockName    string            `json:"ipBlockName"`
	Total          int64             `json:"total"`
	Available      int64             `json:"available"`
	PercentageUsed *string           `json:"percentageUsed"`
	Visibility     *string           `json:"visibility,omitempty"`
	AllocatedByVPC VpcAllocatedByVpc `json:"allocatedByVPC"`
	CIDRs          []string          `json:"cidrs,omitempty"`
	Ranges         []VpcIPRange      `json:"ranges,omitempty"`
	ExcludedIPs    []VpcIPRange      `json:"excludedIPs,omitempty"`
}

type VpcAllocatedByVpc struct {
	Count          int64               `json:"count"`
	IPAddresses    []VpcIPAddressAlloc `json:"ipAddresses,omitempty"`
	AccessMode     *string             `json:"accessMode,omitempty"`
	PercentageUsed *string             `json:"percentageUsed,omitempty"`
}

type VpcIPAddressAlloc struct {
	Address                 *string `json:"address,omitempty"`
	SubnetName              *string `json:"subnetName,omitempty"`
	IPAddressAllocationName *string `json:"ipAddressAllocationName,omitempty"`
}

type VpcIPRange struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// GetVpcAttachmentGVR returns the GroupVersionResource for VPCAttachment, which attaches a VPC to a VPC
// Connectivity Profile. It is cluster-scoped and served by the base CCI endpoint.
func GetVpcAttachmentGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: VpcAPI, Version: VpcVersion, Resource: VpcAttachmentResource}
}

type VpcAttachment struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   VpcAttachmentSpec `json:"spec,omitempty"`
	Status VpcStatus         `json:"status,omitempty"`
}

type VpcAttachmentSpec struct {
	RegionName                 string `json:"regionName,omitempty"`
	VpcName                    string `json:"vpcName"`
	VpcConnectivityProfileName string `json:"vpcConnectivityProfileName"`
}

type VpcAttachmentList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []VpcAttachment `json:"items"`
}
