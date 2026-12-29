// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package namespacesubnets

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type vcfaNamespaceSubnetsModel struct {
	ID      types.String `tfsdk:"id"`
	Context types.Object `tfsdk:"context"`
	Subnets types.List   `tfsdk:"subnets"`
}

// namespaceSubnet is one entry of subnets.
type namespaceSubnet struct {
	Name             types.String `tfsdk:"name"`
	Kind             types.String `tfsdk:"kind"`
	Shared           types.Bool   `tfsdk:"shared"`
	AccessMode       types.String `tfsdk:"access_mode"`
	NetworkAddresses types.List   `tfsdk:"network_addresses"`
	Ready            types.Bool   `tfsdk:"ready"`
}

var namespaceSubnetAttrTypes = map[string]attr.Type{
	"name":              types.StringType,
	"kind":              types.StringType,
	"shared":            types.BoolType,
	"access_mode":       types.StringType,
	"network_addresses": types.ListType{ElemType: types.StringType},
	"ready":             types.BoolType,
}
