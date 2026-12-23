// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vpc

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Models and types of the read-only attributes that come from the VPCLimitState and the VPCIPAddressUsage
// of the VPC, shared by the resource and the data source.

type limitStateModel struct {
	IPQuotaName        types.String `tfsdk:"ip_quota_name"`
	IPBlockNames       types.List   `tfsdk:"ip_block_names"`
	IPBlockVisibility  types.String `tfsdk:"ip_block_visibility"`
	IPBlockAddressType types.String `tfsdk:"ip_block_address_type"`
	SingleIPCIDRs      types.Int32  `tfsdk:"single_ip_cidrs"`
	OtherCIDRsMask     types.String `tfsdk:"other_cidrs_mask"`
	OtherCIDRsCount    types.Int32  `tfsdk:"other_cidrs_total_count"`
	Usage              types.List   `tfsdk:"usage"`
}

type limitUsageModel struct {
	ConsumerVPCName   types.String `tfsdk:"consumer_vpc_name"`
	SingleIPsConsumed types.Int32  `tfsdk:"single_ips_consumed"`
	CIDRsConsumed     types.Int32  `tfsdk:"cidrs_consumed"`
}

type ipBlockUsageModel struct {
	IPBlockName             types.String `tfsdk:"ip_block_name"`
	CIDRs                   types.List   `tfsdk:"cidrs"`
	Ranges                  types.List   `tfsdk:"ranges"`
	ExcludedIPs             types.List   `tfsdk:"excluded_ips"`
	Total                   types.Int64  `tfsdk:"total"`
	Available               types.Int64  `tfsdk:"available"`
	PercentageUsed          types.String `tfsdk:"percentage_used"`
	Visibility              types.String `tfsdk:"visibility"`
	AllocatedCount          types.Int64  `tfsdk:"allocated_count"`
	AllocatedAccessMode     types.String `tfsdk:"allocated_access_mode"`
	AllocatedPercentageUsed types.String `tfsdk:"allocated_percentage_used"`
	AllocatedIPAddresses    types.List   `tfsdk:"allocated_ip_addresses"`
}

type ipRangeModel struct {
	Start types.String `tfsdk:"start"`
	End   types.String `tfsdk:"end"`
}

type allocatedIPModel struct {
	Address                 types.String `tfsdk:"address"`
	SubnetName              types.String `tfsdk:"subnet_name"`
	IPAddressAllocationName types.String `tfsdk:"ip_address_allocation_name"`
}

var (
	limitUsageAttrTypes = map[string]attr.Type{
		"consumer_vpc_name":   types.StringType,
		"single_ips_consumed": types.Int32Type,
		"cidrs_consumed":      types.Int32Type,
	}
	limitUsageObjectType = types.ObjectType{AttrTypes: limitUsageAttrTypes}

	limitStateAttrTypes = map[string]attr.Type{
		"ip_quota_name":           types.StringType,
		"ip_block_names":          types.ListType{ElemType: types.StringType},
		"ip_block_visibility":     types.StringType,
		"ip_block_address_type":   types.StringType,
		"single_ip_cidrs":         types.Int32Type,
		"other_cidrs_mask":        types.StringType,
		"other_cidrs_total_count": types.Int32Type,
		"usage":                   types.ListType{ElemType: limitUsageObjectType},
	}
	limitStateObjectType = types.ObjectType{AttrTypes: limitStateAttrTypes}

	ipRangeAttrTypes  = map[string]attr.Type{"start": types.StringType, "end": types.StringType}
	ipRangeObjectType = types.ObjectType{AttrTypes: ipRangeAttrTypes}

	allocatedIPAttrTypes = map[string]attr.Type{
		"address":                    types.StringType,
		"subnet_name":                types.StringType,
		"ip_address_allocation_name": types.StringType,
	}
	allocatedIPObjectType = types.ObjectType{AttrTypes: allocatedIPAttrTypes}

	ipBlockUsageAttrTypes = map[string]attr.Type{
		"ip_block_name":             types.StringType,
		"cidrs":                     types.ListType{ElemType: types.StringType},
		"ranges":                    types.ListType{ElemType: ipRangeObjectType},
		"excluded_ips":              types.ListType{ElemType: ipRangeObjectType},
		"total":                     types.Int64Type,
		"available":                 types.Int64Type,
		"percentage_used":           types.StringType,
		"visibility":                types.StringType,
		"allocated_count":           types.Int64Type,
		"allocated_access_mode":     types.StringType,
		"allocated_percentage_used": types.StringType,
		"allocated_ip_addresses":    types.ListType{ElemType: allocatedIPObjectType},
	}
	ipBlockUsageObjectType = types.ObjectType{AttrTypes: ipBlockUsageAttrTypes}
)
