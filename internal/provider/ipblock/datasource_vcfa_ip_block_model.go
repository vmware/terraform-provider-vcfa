// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package ipblock

import "github.com/hashicorp/terraform-plugin-framework/types"

type vcfaIpBlockDataSourceModel struct {
	ID              types.String  `tfsdk:"id"`
	Name            types.String  `tfsdk:"name"`
	RegionName      types.String  `tfsdk:"region_name"`
	Visibility      types.String  `tfsdk:"visibility"`
	CIDRs           types.List    `tfsdk:"cidrs"`
	Ranges          types.List    `tfsdk:"ranges"`
	ExcludedIPs     types.List    `tfsdk:"excluded_ips"`
	IPAddressType   types.String  `tfsdk:"ip_address_type"`
	SystemOwned     types.Bool    `tfsdk:"system_owned"`
	SubnetExclusive types.Bool    `tfsdk:"subnet_exclusive"`
	TotalSize       types.String  `tfsdk:"total_size"`
	UsagePercentage types.Float64 `tfsdk:"usage_percentage"`
	UsedSize        types.String  `tfsdk:"used_size"`
	Realized        types.Bool    `tfsdk:"realized"`
}
