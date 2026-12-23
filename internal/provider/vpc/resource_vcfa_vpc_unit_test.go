//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vpc

import (
	"context"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func TestVpcRoundTrip(t *testing.T) {
	ctx := context.Background()
	enabled := true
	in := vcfatypes.Vpc{
		Spec: vcfatypes.VpcSpec{
			RegionName:              "region1",
			Description:             "desc",
			ProjectName:             "project1",
			PrivateIPs:              []string{"10.0.0.0/24", "10.1.0.0/24"},
			LimitNames:              []string{"limit-a"},
			LoadBalancerVPCEndpoint: &vcfatypes.VpcLoadBalancerEndpoint{Enabled: &enabled},
		},
		Status: vcfatypes.VpcStatus{Conditions: []metav1.Condition{{Type: "Realized", Status: "True"}}},
	}
	in.Name = "my-vpc"

	var diags diag.Diagnostics
	var model vcfaVpcResourceModel
	mapVpcToResourceModel(ctx, &in, &model, &diags)
	if !model.Realized.ValueBool() {
		t.Errorf("expected realized")
	}
	got := buildVpc(ctx, &model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !reflect.DeepEqual(got.Spec, in.Spec) {
		t.Errorf("spec = %+v, want %+v", got.Spec, in.Spec)
	}
	if got.Name != "my-vpc" || got.Kind != "VPC" || got.APIVersion != "vpc.nsx.vmware.com/v1alpha1" {
		t.Errorf("unexpected metadata %s %s %s", got.APIVersion, got.Kind, got.Name)
	}
}

func TestMapVpcEmptyOptionals(t *testing.T) {
	var diags diag.Diagnostics
	var model vcfaVpcResourceModel
	mapVpcToResourceModel(context.Background(), &vcfatypes.Vpc{Spec: vcfatypes.VpcSpec{RegionName: "r"}}, &model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !model.PrivateIPs.IsNull() || !model.IPQuotas.IsNull() {
		t.Errorf("absent lists must be null")
	}
	if model.LoadBalancerEnabled != types.BoolValue(false) || model.Realized != types.BoolValue(false) {
		t.Errorf("booleans must default to false")
	}
}

func TestMapVpcStates(t *testing.T) {
	ctx := context.Background()
	one, two, three := int32(1), int32(2), int32(3)
	mask, limitA, private, ipv4, vpcName := "/28", "limit-a", "Private", "IPv4", "my-vpc"
	pct, subnet, addr := "21.8", "subnet-1", "10.0.0.0/28"
	limitState := &vcfatypes.VpcLimitState{LimitStateForVPCs: []vcfatypes.VpcLimitStateFor{{
		LimitName: &limitA,
		Quota: &vcfatypes.VpcIPBlockQuotaState{
			SingleIPCIDRs:      &one,
			OtherCIDRs:         &vcfatypes.VpcOtherCIDRs{Mask: &mask, TotalCount: &two},
			IPBlockNames:       []string{"block-a"},
			IPBlockVisibility:  &private,
			IPBlockAddressType: &ipv4,
			Usages:             []vcfatypes.VpcQuotaUsage{{ConsumerVPCName: &vpcName, SingleIPsConsumed: &one, CIDRsConsumed: &three}},
		},
	}}}
	usage := &vcfatypes.VpcIPAddressUsage{IPBlocks: []vcfatypes.VpcIPAddressBlock{{
		IPBlockName: "block-a", Total: 256, Available: 200, PercentageUsed: &pct, Visibility: &private,
		CIDRs:  []string{"10.0.0.0/24"},
		Ranges: []vcfatypes.VpcIPRange{{Start: "10.0.0.1", End: "10.0.0.9"}},
		AllocatedByVPC: vcfatypes.VpcAllocatedByVpc{
			Count: 56, AccessMode: &private, PercentageUsed: &pct,
			IPAddresses: []vcfatypes.VpcIPAddressAlloc{{Address: &addr, SubnetName: &subnet}},
		},
	}}}

	var diags diag.Diagnostics
	var model vcfaVpcResourceModel
	mapVpcStatesToResourceModel(ctx, limitState, usage, &model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if len(model.IPQuotaUsage.Elements()) != 1 || len(model.IPBlockUsage.Elements()) != 1 {
		t.Fatalf("unexpected states: %v %v", model.IPQuotaUsage, model.IPBlockUsage)
	}
	var limits []limitStateModel
	diags.Append(model.IPQuotaUsage.ElementsAs(ctx, &limits, false)...)
	if limits[0].IPQuotaName.ValueString() != "limit-a" || limits[0].SingleIPCIDRs.ValueInt32() != 1 ||
		limits[0].OtherCIDRsMask.ValueString() != "/28" || len(limits[0].Usage.Elements()) != 1 {
		t.Errorf("unexpected limit state: %+v", limits[0])
	}
	var blocks []ipBlockUsageModel
	diags.Append(model.IPBlockUsage.ElementsAs(ctx, &blocks, false)...)
	if blocks[0].Total.ValueInt64() != 256 || blocks[0].AllocatedCount.ValueInt64() != 56 ||
		!blocks[0].ExcludedIPs.IsNull() || len(blocks[0].AllocatedIPAddresses.Elements()) != 1 {
		t.Errorf("unexpected IP block usage: %+v", blocks[0])
	}

	// Missing states give empty lists, not null ones.
	mapVpcStatesToResourceModel(ctx, nil, nil, &model, &diags)
	if model.IPQuotaUsage.IsNull() || len(model.IPQuotaUsage.Elements()) != 0 || model.IPBlockUsage.IsNull() || len(model.IPBlockUsage.Elements()) != 0 {
		t.Errorf("expected empty lists: %v %v", model.IPQuotaUsage, model.IPBlockUsage)
	}
}

func TestMapVpcConnectivityProfileName(t *testing.T) {
	model := &vcfaVpcResourceModel{}

	mapVpcConnectivityProfileName("default--demo-region", model)
	if model.VpcConnectivityProfileName.ValueString() != "default--demo-region" {
		t.Errorf("expected the profile name, got %s", model.VpcConnectivityProfileName)
	}

	mapVpcConnectivityProfileName("", model)
	if !model.VpcConnectivityProfileName.IsNull() {
		t.Errorf("expected null without attachment, got %s", model.VpcConnectivityProfileName)
	}
}
