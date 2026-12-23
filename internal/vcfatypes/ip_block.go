// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vcfatypes

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

const (
	LabelIpBlock = "IP Block"

	IpBlockAPI      = "vpc.nsx.vmware.com"
	IpBlockKind     = "IPBlock"
	IpBlockVersion  = "v1alpha1"
	IpBlockResource = "ipblocks"

	// IpBlockConditionRealized is the condition type that reports the IP Block is realized in NSX.
	IpBlockConditionRealized = "Realized"

	IpBlockVisibilityExternal = "External"
	IpBlockVisibilityPrivate  = "Private"
)

// GetIpBlockGVR returns the GroupVersionResource for IPBlock. It is cluster-scoped and served by the base CCI
// endpoint. The IPBlocks with a name that starts with ":" are shared ones, managed by the network provider.
func GetIpBlockGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: IpBlockAPI, Version: IpBlockVersion, Resource: IpBlockResource}
}

type IpBlock struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   IpBlockSpec   `json:"spec"`
	Status IpBlockStatus `json:"status,omitempty"`
}

type IpBlockSpec struct {
	RegionName      string        `json:"regionName"`
	CIDRs           []string      `json:"cidrs,omitempty"`
	Ranges          []IpPoolRange `json:"ranges,omitempty"`
	ExcludedIPs     []IpPoolRange `json:"excludedIPs,omitempty"`
	Visibility      string        `json:"visibility,omitempty"`
	IPAddressType   string        `json:"ipAddressType,omitempty"`
	SystemOwned     bool          `json:"systemOwned,omitempty"`
	SubnetExclusive bool          `json:"subnetExclusive,omitempty"`
}

type IpPoolRange struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

type IpBlockStatus struct {
	Conditions      []metav1.Condition `json:"conditions,omitempty"`
	TotalSize       *string            `json:"totalSize,omitempty"`
	UsagePercentage *float64           `json:"usagePercentage,omitempty"`
	UsedSize        *string            `json:"usedSize,omitempty"`
}
