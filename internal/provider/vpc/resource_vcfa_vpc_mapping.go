// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vpc

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/helpers"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

// buildVpc builds the VPC to create or update.
func buildVpc(ctx context.Context, model *vcfaVpcResourceModel, diags *diag.Diagnostics) vcfatypes.Vpc {
	enabled := model.LoadBalancerEnabled.ValueBool()
	spec := vcfatypes.VpcSpec{
		RegionName:              model.RegionName.ValueString(),
		Description:             model.Description.ValueString(),
		ProjectName:             model.ProjectName.ValueString(),
		LoadBalancerVPCEndpoint: &vcfatypes.VpcLoadBalancerEndpoint{Enabled: &enabled},
	}
	if !model.PrivateIPs.IsNull() && !model.PrivateIPs.IsUnknown() {
		diags.Append(model.PrivateIPs.ElementsAs(ctx, &spec.PrivateIPs, false)...)
	}
	if !model.IPQuotas.IsNull() && !model.IPQuotas.IsUnknown() {
		diags.Append(model.IPQuotas.ElementsAs(ctx, &spec.LimitNames, false)...)
	}

	return vcfatypes.Vpc{
		TypeMeta:   metav1.TypeMeta{Kind: vcfatypes.VpcKind, APIVersion: vcfatypes.VpcAPI + "/" + vcfatypes.VpcVersion},
		ObjectMeta: metav1.ObjectMeta{Name: model.Name.ValueString()},
		Spec:       spec,
	}
}

// mapVpcToResourceModel populates the model from the VPC.
func mapVpcToResourceModel(ctx context.Context, vpc *vcfatypes.Vpc, model *vcfaVpcResourceModel, diags *diag.Diagnostics) {
	model.ID = types.StringValue(vpc.Name)
	model.Name = types.StringValue(vpc.Name)
	model.RegionName = types.StringValue(vpc.Spec.RegionName)
	model.Description = types.StringValue(vpc.Spec.Description)
	model.ProjectName = types.StringValue(vpc.Spec.ProjectName)
	model.PrivateIPs = helpers.StringList(ctx, vpc.Spec.PrivateIPs, diags)
	model.IPQuotas = helpers.StringList(ctx, vpc.Spec.LimitNames, diags)

	lb := vpc.Spec.LoadBalancerVPCEndpoint
	model.LoadBalancerEnabled = types.BoolValue(lb != nil && lb.Enabled != nil && *lb.Enabled)

	model.Realized = types.BoolValue(kubernetes.IsConditionTrue(vpc.Status.Conditions, vcfatypes.VpcConditionRealized))
}

// mapVpcConnectivityProfileName populates the model with the name of the VPC Connectivity Profile that the VPC
// is attached to, which is null when there is none.
func mapVpcConnectivityProfileName(profileName string, model *vcfaVpcResourceModel) {
	model.VpcConnectivityProfileName = types.StringNull()
	if profileName != "" {
		model.VpcConnectivityProfileName = types.StringValue(profileName)
	}
}
