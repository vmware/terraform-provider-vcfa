//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package ipblock

import (
	"context"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func TestIpBlockRoundTrip(t *testing.T) {
	ctx := context.Background()
	in := vcfatypes.IpBlock{
		Spec: vcfatypes.IpBlockSpec{
			RegionName:    "region1",
			CIDRs:         []string{"10.0.0.0/24", "10.1.0.0/24"},
			Ranges:        []vcfatypes.IpPoolRange{{Start: "10.2.0.1", End: "10.2.0.9"}},
			ExcludedIPs:   []vcfatypes.IpPoolRange{{Start: "10.0.0.1", End: "10.0.0.3"}},
			Visibility:    vcfatypes.IpBlockVisibilityPrivate,
			IPAddressType: "IPv4",
		},
		Status: vcfatypes.IpBlockStatus{Conditions: []metav1.Condition{{Type: "Realized", Status: "True"}}},
	}
	in.Name = "my-block"

	var diags diag.Diagnostics
	var model vcfaIpBlockResourceModel
	mapIpBlockToResourceModel(ctx, &in, &model, &diags)
	if !model.Realized.ValueBool() {
		t.Errorf("expected realized")
	}
	got := buildIpBlock(ctx, &model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	// IPAddressType is read-only, so it is not sent
	in.Spec.IPAddressType = ""
	if !reflect.DeepEqual(got.Spec, in.Spec) {
		t.Errorf("spec = %+v, want %+v", got.Spec, in.Spec)
	}
	if got.Name != "my-block" || got.Kind != "IPBlock" || got.APIVersion != "vpc.nsx.vmware.com/v1alpha1" {
		t.Errorf("unexpected metadata %s %s %s", got.APIVersion, got.Kind, got.Name)
	}
}

func TestMapIpBlockEmpty(t *testing.T) {
	var diags diag.Diagnostics
	var model vcfaIpBlockResourceModel
	mapIpBlockToResourceModel(context.Background(), &vcfatypes.IpBlock{Spec: vcfatypes.IpBlockSpec{RegionName: "r"}}, &model, &diags)
	if !model.CIDRs.IsNull() || !model.Ranges.IsNull() || !model.ExcludedIPs.IsNull() {
		t.Errorf("expected null lists, got %s %s %s", model.CIDRs, model.Ranges, model.ExcludedIPs)
	}
	if model.Realized.ValueBool() {
		t.Errorf("expected not realized")
	}
}
