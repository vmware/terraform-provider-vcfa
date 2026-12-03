// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vpcconnectivityprofile

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type vcfaVpcConnectivityProfileResourceModel struct {
	ID                                types.String   `tfsdk:"id"`
	Name                              types.String   `tfsdk:"name"`
	RegionName                        types.String   `tfsdk:"region_name"`
	IsDefault                         types.Bool     `tfsdk:"is_default"`
	ExternalIPBlockNames              types.List     `tfsdk:"external_ip_block_names"`
	PrivateTransitGatewayIPBlockNames types.List     `tfsdk:"private_transit_gateway_ip_block_names"`
	TransitGatewayName                types.String   `tfsdk:"transit_gateway_name"`
	ServiceGatewayEnabled             types.Bool     `tfsdk:"service_gateway_enabled"`
	DefaultSNATEnabled                types.Bool     `tfsdk:"default_snat_enabled"`
	AutoSNATIPBlockName               types.String   `tfsdk:"auto_snat_ip_block_name"`
	Realized                          types.Bool     `tfsdk:"realized"`
	WaitForRealized                   types.Bool     `tfsdk:"wait_for_realized"`
	Timeouts                          timeouts.Value `tfsdk:"timeouts"`
}
