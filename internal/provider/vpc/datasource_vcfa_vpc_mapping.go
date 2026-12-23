// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vpc

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

// mapVpcToDataSourceModel populates a vcfaVpcDataSourceModel by delegating all mapping logic
// to mapVpcToResourceModel and copying the shared fields.
func mapVpcToDataSourceModel(ctx context.Context, vpc *vcfatypes.Vpc, profileName string, limitState *vcfatypes.VpcLimitState, usage *vcfatypes.VpcIPAddressUsage, model *vcfaVpcDataSourceModel, diags *diag.Diagnostics) {
	rsModel := &vcfaVpcResourceModel{}
	mapVpcToResourceModel(ctx, vpc, rsModel, diags)
	mapVpcConnectivityProfileName(profileName, rsModel)
	mapVpcStatesToResourceModel(ctx, limitState, usage, rsModel, diags)

	model.ID = rsModel.ID
	model.Name = rsModel.Name
	model.RegionName = rsModel.RegionName
	model.Description = rsModel.Description
	model.ProjectName = rsModel.ProjectName
	model.PrivateIPs = rsModel.PrivateIPs
	model.IPQuotas = rsModel.IPQuotas
	model.VpcConnectivityProfileName = rsModel.VpcConnectivityProfileName
	model.LoadBalancerEnabled = rsModel.LoadBalancerEnabled
	model.Realized = rsModel.Realized
	model.IPQuotaUsage = rsModel.IPQuotaUsage
	model.IPBlockUsage = rsModel.IPBlockUsage
}
