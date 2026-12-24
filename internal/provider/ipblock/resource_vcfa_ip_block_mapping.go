// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package ipblock

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/helpers"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

// buildIpBlock builds the IPBlock to create or update.
func buildIpBlock(ctx context.Context, m *vcfaIpBlockResourceModel, diags *diag.Diagnostics) vcfatypes.IpBlock {
	spec := vcfatypes.IpBlockSpec{
		RegionName:  m.RegionName.ValueString(),
		Visibility:  m.Visibility.ValueString(),
		Ranges:      buildIpRanges(ctx, m.Ranges, diags),
		ExcludedIPs: buildIpRanges(ctx, m.ExcludedIPs, diags),
	}
	if !m.CIDRs.IsNull() && !m.CIDRs.IsUnknown() {
		diags.Append(m.CIDRs.ElementsAs(ctx, &spec.CIDRs, false)...)
	}

	return vcfatypes.IpBlock{
		TypeMeta:   metav1.TypeMeta{Kind: vcfatypes.IpBlockKind, APIVersion: vcfatypes.IpBlockAPI + "/" + vcfatypes.IpBlockVersion},
		ObjectMeta: metav1.ObjectMeta{Name: m.Name.ValueString()},
		Spec:       spec,
	}
}

func buildIpRanges(ctx context.Context, list types.List, diags *diag.Diagnostics) []vcfatypes.IpPoolRange {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	var models []ipRangeModel
	diags.Append(list.ElementsAs(ctx, &models, false)...)
	ranges := make([]vcfatypes.IpPoolRange, 0, len(models))
	for _, r := range models {
		ranges = append(ranges, vcfatypes.IpPoolRange{Start: r.Start.ValueString(), End: r.End.ValueString()})
	}
	return ranges
}

func ipRangeList(ctx context.Context, ranges []vcfatypes.IpPoolRange, diags *diag.Diagnostics) types.List {
	if len(ranges) == 0 {
		return types.ListNull(ipRangeObjectType)
	}
	models := make([]ipRangeModel, 0, len(ranges))
	for _, r := range ranges {
		models = append(models, ipRangeModel{Start: types.StringValue(r.Start), End: types.StringValue(r.End)})
	}
	l, d := types.ListValueFrom(ctx, ipRangeObjectType, models)
	diags.Append(d...)
	return l
}

// mapIpBlockToResourceModel populates the model from the IP Block.
func mapIpBlockToResourceModel(ctx context.Context, b *vcfatypes.IpBlock, m *vcfaIpBlockResourceModel, diags *diag.Diagnostics) {
	m.ID = types.StringValue(b.Name)
	m.Name = types.StringValue(b.Name)
	m.RegionName = types.StringValue(b.Spec.RegionName)
	m.Visibility = types.StringValue(b.Spec.Visibility)
	m.CIDRs = helpers.StringList(ctx, b.Spec.CIDRs, diags)
	m.Ranges = ipRangeList(ctx, b.Spec.Ranges, diags)
	m.ExcludedIPs = ipRangeList(ctx, b.Spec.ExcludedIPs, diags)
	m.IPAddressType = types.StringValue(b.Spec.IPAddressType)
	m.SystemOwned = types.BoolValue(b.Spec.SystemOwned)
	m.SubnetExclusive = types.BoolValue(b.Spec.SubnetExclusive)
	m.Realized = types.BoolValue(kubernetes.IsConditionTrue(b.Status.Conditions, vcfatypes.IpBlockConditionRealized))
}
