// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package ipblock

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

// mapIpBlockToDataSourceModel populates a vcfaIpBlockDataSourceModel by delegating the mapping logic
// to mapIpBlockToResourceModel and copying the shared fields.
func mapIpBlockToDataSourceModel(ctx context.Context, b *vcfatypes.IpBlock, model *vcfaIpBlockDataSourceModel, diags *diag.Diagnostics) {
	rsModel := &vcfaIpBlockResourceModel{}
	mapIpBlockToResourceModel(ctx, b, rsModel, diags)

	model.ID = rsModel.ID
	model.Name = rsModel.Name
	model.RegionName = rsModel.RegionName
	model.Visibility = rsModel.Visibility
	model.CIDRs = rsModel.CIDRs
	model.Ranges = rsModel.Ranges
	model.ExcludedIPs = rsModel.ExcludedIPs
	model.IPAddressType = rsModel.IPAddressType
	model.SystemOwned = rsModel.SystemOwned
	model.SubnetExclusive = rsModel.SubnetExclusive
	model.Realized = rsModel.Realized
	model.TotalSize = types.StringPointerValue(b.Status.TotalSize)
	model.UsagePercentage = types.Float64PointerValue(b.Status.UsagePercentage)
	model.UsedSize = types.StringPointerValue(b.Status.UsedSize)
}
