// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package transitgateway

import "github.com/hashicorp/terraform-plugin-framework/types"

type vcfaTransitGatewayDataSourceModel struct {
	ID                  types.String `tfsdk:"id"`
	Name                types.String `tfsdk:"name"`
	RegionName          types.String `tfsdk:"region_name"`
	Description         types.String `tfsdk:"description"`
	IsDefault           types.Bool   `tfsdk:"is_default"`
	TransitSubnets      types.List   `tfsdk:"transit_subnets"`
	Realized            types.Bool   `tfsdk:"realized"`
	ExternalConnections types.Set    `tfsdk:"external_connections"`
}
