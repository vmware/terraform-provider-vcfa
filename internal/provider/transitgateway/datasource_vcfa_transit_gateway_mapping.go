// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package transitgateway

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

// mapTransitGatewayToDataSourceModel populates a vcfaTransitGatewayDataSourceModel by delegating
// all mapping logic to mapTransitGatewayToResourceModel and copying the shared fields.
func mapTransitGatewayToDataSourceModel(ctx context.Context, gateway *vcfatypes.TransitGateway, attachments []vcfatypes.TgwAttachment, model *vcfaTransitGatewayDataSourceModel, diags *diag.Diagnostics) {
	rsModel := &vcfaTransitGatewayResourceModel{}
	mapTransitGatewayToResourceModel(ctx, gateway, rsModel, diags)
	mapTransitGatewayAttachmentsToResourceModel(ctx, gateway.Name, attachments, rsModel, diags)

	model.ID = rsModel.ID
	model.Name = rsModel.Name
	model.RegionName = rsModel.RegionName
	model.Description = rsModel.Description
	model.IsDefault = rsModel.IsDefault
	model.TransitSubnets = rsModel.TransitSubnets
	model.Realized = rsModel.Realized
	model.ExternalConnections = rsModel.ExternalConnections
}
