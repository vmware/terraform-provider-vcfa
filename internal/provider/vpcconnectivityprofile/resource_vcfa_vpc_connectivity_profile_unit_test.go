//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vpcconnectivityprofile

import (
	"context"
	"reflect"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func TestVpcConnectivityProfileRoundTrip(t *testing.T) {
	ctx := context.Background()
	enable, snat, block := false, false, "snat-block"
	in := vcfatypes.VpcConnectivityProfile{
		Spec: vcfatypes.VpcConnectivityProfileSpec{
			RegionName:             "region1",
			ExternalIPBlockNames:   []string{"ext-1", "ext-2"},
			PrivateTGWIPBlockNames: []string{"tgw-1"},
			TransitGatewayName:     "my-tgw",
			ServiceGateway: &vcfatypes.VpcConnectivityProfileServiceGatewayConfig{
				Enable:    &enable,
				NATConfig: &vcfatypes.VpcConnectivityProfileNATConfig{EnableDefaultSNAT: &snat, AutoSNATIPBlockName: &block},
			},
		},
		Status: vcfatypes.VpcConnectivityProfileStatus{Conditions: []metav1.Condition{{Type: "Realized", Status: "True"}}},
	}
	in.Name = "my-profile"

	var diags diag.Diagnostics
	var model vcfaVpcConnectivityProfileResourceModel
	mapVpcConnectivityProfileToResourceModel(ctx, &in, &model, &diags)
	if !model.Realized.ValueBool() {
		t.Errorf("expected realized")
	}
	got := buildVpcConnectivityProfile(ctx, &model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !reflect.DeepEqual(got.Spec, in.Spec) {
		t.Errorf("spec = %+v, want %+v", got.Spec, in.Spec)
	}
	if got.Name != "my-profile" || got.Kind != "VPCConnectivityProfile" || got.APIVersion != "vpc.nsx.vmware.com/v1alpha1" {
		t.Errorf("unexpected metadata %s %s %s", got.APIVersion, got.Kind, got.Name)
	}
}

func TestMapVpcConnectivityProfileDefaults(t *testing.T) {
	var diags diag.Diagnostics
	var model vcfaVpcConnectivityProfileResourceModel
	mapVpcConnectivityProfileToResourceModel(context.Background(), &vcfatypes.VpcConnectivityProfile{
		Spec: vcfatypes.VpcConnectivityProfileSpec{RegionName: "r"},
	}, &model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !model.ExternalIPBlockNames.IsNull() || !model.PrivateTransitGatewayIPBlockNames.IsNull() || !model.AutoSNATIPBlockName.IsNull() {
		t.Errorf("absent optional attributes must be null")
	}
	if !model.ServiceGatewayEnabled.ValueBool() || !model.DefaultSNATEnabled.ValueBool() || model.Realized.ValueBool() {
		t.Errorf("service gateway and default SNAT default to true, realized to false")
	}
}
