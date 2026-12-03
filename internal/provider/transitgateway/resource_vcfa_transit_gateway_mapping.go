// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package transitgateway

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/helpers"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

// buildTransitGateway builds the TransitGateway to create or update.
func buildTransitGateway(ctx context.Context, model *vcfaTransitGatewayResourceModel, diags *diag.Diagnostics) vcfatypes.TransitGateway {
	spec := vcfatypes.TransitGatewaySpec{
		RegionName:  model.RegionName.ValueString(),
		Description: model.Description.ValueString(),
	}
	if !model.TransitSubnets.IsNull() && !model.TransitSubnets.IsUnknown() {
		diags.Append(model.TransitSubnets.ElementsAs(ctx, &spec.TransitSubnets, false)...)
	}

	return vcfatypes.TransitGateway{
		TypeMeta:   metav1.TypeMeta{Kind: vcfatypes.TransitGatewayKind, APIVersion: vcfatypes.TransitGatewayAPI + "/" + vcfatypes.TransitGatewayVersion},
		ObjectMeta: metav1.ObjectMeta{Name: model.Name.ValueString()},
		Spec:       spec,
	}
}

// mapTransitGatewayToResourceModel populates the model from the Transit Gateway.
func mapTransitGatewayToResourceModel(ctx context.Context, gateway *vcfatypes.TransitGateway, model *vcfaTransitGatewayResourceModel, diags *diag.Diagnostics) {
	model.ID = types.StringValue(gateway.Name)
	model.Name = types.StringValue(gateway.Name)
	model.RegionName = types.StringValue(gateway.Spec.RegionName)
	model.Description = types.StringValue(gateway.Spec.Description)
	model.IsDefault = types.BoolValue(gateway.Spec.IsDefault)
	model.TransitSubnets = helpers.StringList(ctx, gateway.Spec.TransitSubnets, diags)

	model.Realized = types.BoolValue(kubernetes.IsConditionTrue(gateway.Status.Conditions, vcfatypes.TransitGatewayConditionRealized))
}
