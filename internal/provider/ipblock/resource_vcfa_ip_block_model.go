// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package ipblock

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type vcfaIpBlockResourceModel struct {
	ID              types.String   `tfsdk:"id"`
	Name            types.String   `tfsdk:"name"`
	RegionName      types.String   `tfsdk:"region_name"`
	Visibility      types.String   `tfsdk:"visibility"`
	CIDRs           types.List     `tfsdk:"cidrs"`
	Ranges          types.List     `tfsdk:"ranges"`
	ExcludedIPs     types.List     `tfsdk:"excluded_ips"`
	IPAddressType   types.String   `tfsdk:"ip_address_type"`
	SystemOwned     types.Bool     `tfsdk:"system_owned"`
	SubnetExclusive types.Bool     `tfsdk:"subnet_exclusive"`
	Realized        types.Bool     `tfsdk:"realized"`
	WaitForRealized types.Bool     `tfsdk:"wait_for_realized"`
	Timeouts        timeouts.Value `tfsdk:"timeouts"`
}

// ipRangeModel is a range of IP addresses, given by its first and last ones.
type ipRangeModel struct {
	Start types.String `tfsdk:"start"`
	End   types.String `tfsdk:"end"`
}

var (
	ipRangeAttrTypes  = map[string]attr.Type{"start": types.StringType, "end": types.StringType}
	ipRangeObjectType = types.ObjectType{AttrTypes: ipRangeAttrTypes}
)
