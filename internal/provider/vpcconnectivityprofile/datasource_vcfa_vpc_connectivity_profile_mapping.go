// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vpcconnectivityprofile

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

// mapVpcConnectivityProfileToDataSourceModel populates a vcfaVpcConnectivityProfileDataSourceModel by
// delegating all mapping logic to mapVpcConnectivityProfileToResourceModel and copying the shared fields.
func mapVpcConnectivityProfileToDataSourceModel(ctx context.Context, profile *vcfatypes.VpcConnectivityProfile, model *vcfaVpcConnectivityProfileDataSourceModel, diags *diag.Diagnostics) {
	rsModel := &vcfaVpcConnectivityProfileResourceModel{}
	mapVpcConnectivityProfileToResourceModel(ctx, profile, rsModel, diags)

	model.ID = rsModel.ID
	model.Name = rsModel.Name
	model.RegionName = rsModel.RegionName
	model.IsDefault = rsModel.IsDefault
	model.ExternalIPBlockNames = rsModel.ExternalIPBlockNames
	model.PrivateTransitGatewayIPBlockNames = rsModel.PrivateTransitGatewayIPBlockNames
	model.TransitGatewayName = rsModel.TransitGatewayName
	model.ServiceGatewayEnabled = rsModel.ServiceGatewayEnabled
	model.DefaultSNATEnabled = rsModel.DefaultSNATEnabled
	model.AutoSNATIPBlockName = rsModel.AutoSNATIPBlockName
	model.Realized = rsModel.Realized
}
