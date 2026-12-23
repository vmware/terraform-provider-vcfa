// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vpc

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/helpers"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

// readVpcStates reads the VPCLimitState and the VPCIPAddressUsage of the VPC, which have its name. They are
// informative, so a missing one gives a nil result and any other failure gives a warning: the VPC still works.
func readVpcStates(ctx context.Context, client *kubernetes.Client, name string, diags *diag.Diagnostics) (*vcfatypes.VpcLimitState, *vcfatypes.VpcIPAddressUsage) {
	var limitState *vcfatypes.VpcLimitState
	var usage *vcfatypes.VpcIPAddressUsage

	warn := func(label string, err error) {
		diags.AddWarning(
			fmt.Sprintf("could not read the %s of %s %s", label, vcfatypes.LabelVpc, name),
			fmt.Sprintf("its attributes are left empty: %s", err),
		)
	}

	var ls vcfatypes.VpcLimitState
	if found, err := client.ReadClusterScopedResourceIfExists(ctx, name, vcfatypes.GetVpcLimitStateGVR(), &ls); err != nil {
		warn("limit state", err)
	} else if found {
		limitState = &ls
	}
	var u vcfatypes.VpcIPAddressUsage
	if found, err := client.ReadClusterScopedResourceIfExists(ctx, name, vcfatypes.GetVpcIPAddressUsageGVR(), &u); err != nil {
		warn("IP address usage", err)
	} else if found {
		usage = &u
	}
	return limitState, usage
}

func ipRangeList(ctx context.Context, ranges []vcfatypes.VpcIPRange, diags *diag.Diagnostics) types.List {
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

// mapVpcStatesToResourceModel populates the read-only state attributes of the model. A nil state gives an empty list.
func mapVpcStatesToResourceModel(ctx context.Context, limitState *vcfatypes.VpcLimitState, usage *vcfatypes.VpcIPAddressUsage, model *vcfaVpcResourceModel, diags *diag.Diagnostics) {
	limits := []limitStateModel{}
	if limitState != nil {
		for _, l := range limitState.LimitStateForVPCs {
			m := limitStateModel{
				IPQuotaName:        types.StringPointerValue(l.LimitName),
				IPBlockNames:       types.ListNull(types.StringType),
				IPBlockVisibility:  types.StringNull(),
				IPBlockAddressType: types.StringNull(),
				SingleIPCIDRs:      types.Int32Null(),
				OtherCIDRsMask:     types.StringNull(),
				OtherCIDRsCount:    types.Int32Null(),
				Usage:              types.ListNull(limitUsageObjectType),
			}
			if q := l.Quota; q != nil {
				m.IPBlockNames = helpers.StringList(ctx, q.IPBlockNames, diags)
				m.IPBlockVisibility = types.StringPointerValue(q.IPBlockVisibility)
				m.IPBlockAddressType = types.StringPointerValue(q.IPBlockAddressType)
				m.SingleIPCIDRs = types.Int32PointerValue(q.SingleIPCIDRs)
				if q.OtherCIDRs != nil {
					m.OtherCIDRsMask = types.StringPointerValue(q.OtherCIDRs.Mask)
					m.OtherCIDRsCount = types.Int32PointerValue(q.OtherCIDRs.TotalCount)
				}
				if len(q.Usages) > 0 {
					usages := make([]limitUsageModel, 0, len(q.Usages))
					for _, u := range q.Usages {
						usages = append(usages, limitUsageModel{
							ConsumerVPCName:   types.StringPointerValue(u.ConsumerVPCName),
							SingleIPsConsumed: types.Int32PointerValue(u.SingleIPsConsumed),
							CIDRsConsumed:     types.Int32PointerValue(u.CIDRsConsumed),
						})
					}
					var d diag.Diagnostics
					m.Usage, d = types.ListValueFrom(ctx, limitUsageObjectType, usages)
					diags.Append(d...)
				}
			}
			limits = append(limits, m)
		}
	}
	var d diag.Diagnostics
	model.IPQuotaUsage, d = types.ListValueFrom(ctx, limitStateObjectType, limits)
	diags.Append(d...)

	blocks := []ipBlockUsageModel{}
	if usage != nil {
		for _, b := range usage.IPBlocks {
			m := ipBlockUsageModel{
				IPBlockName:             types.StringValue(b.IPBlockName),
				CIDRs:                   helpers.StringList(ctx, b.CIDRs, diags),
				Ranges:                  ipRangeList(ctx, b.Ranges, diags),
				ExcludedIPs:             ipRangeList(ctx, b.ExcludedIPs, diags),
				Total:                   types.Int64Value(b.Total),
				Available:               types.Int64Value(b.Available),
				PercentageUsed:          types.StringPointerValue(b.PercentageUsed),
				Visibility:              types.StringPointerValue(b.Visibility),
				AllocatedCount:          types.Int64Value(b.AllocatedByVPC.Count),
				AllocatedAccessMode:     types.StringPointerValue(b.AllocatedByVPC.AccessMode),
				AllocatedPercentageUsed: types.StringPointerValue(b.AllocatedByVPC.PercentageUsed),
				AllocatedIPAddresses:    types.ListNull(allocatedIPObjectType),
			}
			if len(b.AllocatedByVPC.IPAddresses) > 0 {
				allocs := make([]allocatedIPModel, 0, len(b.AllocatedByVPC.IPAddresses))
				for _, a := range b.AllocatedByVPC.IPAddresses {
					allocs = append(allocs, allocatedIPModel{
						Address:                 types.StringPointerValue(a.Address),
						SubnetName:              types.StringPointerValue(a.SubnetName),
						IPAddressAllocationName: types.StringPointerValue(a.IPAddressAllocationName),
					})
				}
				var d diag.Diagnostics
				m.AllocatedIPAddresses, d = types.ListValueFrom(ctx, allocatedIPObjectType, allocs)
				diags.Append(d...)
			}
			blocks = append(blocks, m)
		}
	}
	model.IPBlockUsage, d = types.ListValueFrom(ctx, ipBlockUsageObjectType, blocks)
	diags.Append(d...)
}
