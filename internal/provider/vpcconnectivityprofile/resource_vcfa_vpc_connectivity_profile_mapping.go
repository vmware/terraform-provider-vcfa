// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vpcconnectivityprofile

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/helpers"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

// buildVpcConnectivityProfile builds the VPCConnectivityProfile to create or update.
func buildVpcConnectivityProfile(ctx context.Context, m *vcfaVpcConnectivityProfileResourceModel, diags *diag.Diagnostics) vcfatypes.VpcConnectivityProfile {
	serviceGatewayEnabled := m.ServiceGatewayEnabled.ValueBool()
	defaultSnat := m.DefaultSNATEnabled.ValueBool()
	nat := &vcfatypes.VpcConnectivityProfileNATConfig{EnableDefaultSNAT: &defaultSnat}
	if !m.AutoSNATIPBlockName.IsNull() && !m.AutoSNATIPBlockName.IsUnknown() {
		v := m.AutoSNATIPBlockName.ValueString()
		nat.AutoSNATIPBlockName = &v
	}

	spec := vcfatypes.VpcConnectivityProfileSpec{
		RegionName:         m.RegionName.ValueString(),
		TransitGatewayName: m.TransitGatewayName.ValueString(),
		ServiceGateway:     &vcfatypes.VpcConnectivityProfileServiceGatewayConfig{Enable: &serviceGatewayEnabled, NATConfig: nat},
	}
	if !m.ExternalIPBlockNames.IsNull() && !m.ExternalIPBlockNames.IsUnknown() {
		diags.Append(m.ExternalIPBlockNames.ElementsAs(ctx, &spec.ExternalIPBlockNames, false)...)
	}
	if !m.PrivateTransitGatewayIPBlockNames.IsNull() && !m.PrivateTransitGatewayIPBlockNames.IsUnknown() {
		diags.Append(m.PrivateTransitGatewayIPBlockNames.ElementsAs(ctx, &spec.PrivateTGWIPBlockNames, false)...)
	}

	return vcfatypes.VpcConnectivityProfile{
		TypeMeta:   metav1.TypeMeta{Kind: vcfatypes.VpcConnectivityProfileKind, APIVersion: vcfatypes.VpcConnectivityProfileAPI + "/" + vcfatypes.VpcConnectivityProfileVersion},
		ObjectMeta: metav1.ObjectMeta{Name: m.Name.ValueString()},
		Spec:       spec,
	}
}

// mapVpcConnectivityProfileToResourceModel populates the model from the VPC Connectivity Profile.
func mapVpcConnectivityProfileToResourceModel(ctx context.Context, p *vcfatypes.VpcConnectivityProfile, m *vcfaVpcConnectivityProfileResourceModel, diags *diag.Diagnostics) {
	m.ID = types.StringValue(p.Name)
	m.Name = types.StringValue(p.Name)
	m.RegionName = types.StringValue(p.Spec.RegionName)
	m.IsDefault = types.BoolValue(p.Spec.IsDefault)
	m.ExternalIPBlockNames = helpers.StringList(ctx, p.Spec.ExternalIPBlockNames, diags)
	m.PrivateTransitGatewayIPBlockNames = helpers.StringList(ctx, p.Spec.PrivateTGWIPBlockNames, diags)
	m.TransitGatewayName = types.StringValue(p.Spec.TransitGatewayName)

	// Both flags default to true when absent.
	m.ServiceGatewayEnabled = types.BoolValue(true)
	m.DefaultSNATEnabled = types.BoolValue(true)
	m.AutoSNATIPBlockName = types.StringNull()
	if sg := p.Spec.ServiceGateway; sg != nil {
		if sg.Enable != nil {
			m.ServiceGatewayEnabled = types.BoolValue(*sg.Enable)
		}
		if nat := sg.NATConfig; nat != nil {
			if nat.EnableDefaultSNAT != nil {
				m.DefaultSNATEnabled = types.BoolValue(*nat.EnableDefaultSNAT)
			}
			if nat.AutoSNATIPBlockName != nil && *nat.AutoSNATIPBlockName != "" {
				m.AutoSNATIPBlockName = types.StringValue(*nat.AutoSNATIPBlockName)
			}
		}
	}

	m.Realized = types.BoolValue(kubernetes.IsConditionTrue(p.Status.Conditions, vcfatypes.VpcConnectivityProfileConditionRealized))
}
