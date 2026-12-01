// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package transitgateway

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// attachmentModel is an attachment of the Transit Gateway to a connection, shared by the resource and the data source.
type attachmentModel struct {
	Name                           types.String `tfsdk:"name"`
	CentralizedConnectionName      types.String `tfsdk:"centralized_connection_name"`
	DistributedVLANConnectionName  types.String `tfsdk:"distributed_vlan_connection_name"`
	DistributedVXLANConnectionName types.String `tfsdk:"distributed_vxlan_connection_name"`
	RouteAdvertisementTypes        types.Set    `tfsdk:"route_advertisement_types"`
}

var (
	attachmentAttrTypes = map[string]attr.Type{
		"name":                              types.StringType,
		"centralized_connection_name":       types.StringType,
		"distributed_vlan_connection_name":  types.StringType,
		"distributed_vxlan_connection_name": types.StringType,
		"route_advertisement_types":         types.SetType{ElemType: types.StringType},
	}
	attachmentObjectType = types.ObjectType{AttrTypes: attachmentAttrTypes}
)
