// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package transitgateway

import (
	"context"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/helpers"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

// attachmentCRName gives the name of the TGWAttachment, which is prefixed by the name of its Transit Gateway.
func attachmentCRName(gatewayName, name string) string {
	return gatewayName + ":" + name
}

// buildTransitGatewayAttachments builds the TGWAttachments of the Transit Gateway, by attachment name.
func buildTransitGatewayAttachments(ctx context.Context, model *vcfaTransitGatewayResourceModel, diags *diag.Diagnostics) map[string]vcfatypes.TgwAttachment {
	attachments := map[string]vcfatypes.TgwAttachment{}
	for _, a := range helpers.Elements[attachmentModel](ctx, model.ExternalConnections, diags) {
		spec := vcfatypes.TgwAttachmentSpec{
			RegionName:                     model.RegionName.ValueString(),
			TransitGatewayName:             model.Name.ValueString(),
			GatewayConnectionName:          a.CentralizedConnectionName.ValueStringPointer(),
			DistributedVLANConnectionName:  a.DistributedVLANConnectionName.ValueStringPointer(),
			DistributedVXLANConnectionName: a.DistributedVXLANConnectionName.ValueStringPointer(),
		}
		routeTypes := helpers.Elements[types.String](ctx, a.RouteAdvertisementTypes, diags)
		sort.Slice(routeTypes, func(i, j int) bool { return routeTypes[i].ValueString() < routeTypes[j].ValueString() })
		for _, t := range routeTypes {
			spec.RouteAdvertisementRules = append(spec.RouteAdvertisementRules, vcfatypes.TgwRouteAdvertisementRule{RouteAdvertisementType: t.ValueString()})
		}
		attachments[a.Name.ValueString()] = vcfatypes.TgwAttachment{
			TypeMeta:   metav1.TypeMeta{Kind: vcfatypes.TgwAttachmentKind, APIVersion: vcfatypes.TgwAttachmentAPI + "/" + vcfatypes.TgwAttachmentVersion},
			ObjectMeta: metav1.ObjectMeta{Name: attachmentCRName(model.Name.ValueString(), a.Name.ValueString())},
			Spec:       spec,
		}
	}
	return attachments
}

// sortedRules gives the rules sorted by type, so specs can be compared.
func sortedRules(rules []vcfatypes.TgwRouteAdvertisementRule) []vcfatypes.TgwRouteAdvertisementRule {
	out := append([]vcfatypes.TgwRouteAdvertisementRule(nil), rules...)
	sort.Slice(out, func(i, j int) bool { return out[i].RouteAdvertisementType < out[j].RouteAdvertisementType })
	return out
}

// mapTransitGatewayAttachmentsToResourceModel populates the attachments of the model from the TGWAttachments
// of the Transit Gateway. No attachments give a null set.
func mapTransitGatewayAttachmentsToResourceModel(ctx context.Context, gatewayName string, attachments []vcfatypes.TgwAttachment, model *vcfaTransitGatewayResourceModel, diags *diag.Diagnostics) {
	models := make([]attachmentModel, 0, len(attachments))
	for _, a := range attachments {
		if a.Spec.TransitGatewayName != gatewayName {
			continue
		}
		rules := make([]string, 0, len(a.Spec.RouteAdvertisementRules))
		for _, r := range a.Spec.RouteAdvertisementRules {
			rules = append(rules, r.RouteAdvertisementType)
		}
		ruleSet, d := types.SetValueFrom(ctx, types.StringType, rules)
		diags.Append(d...)
		models = append(models, attachmentModel{
			Name:                           types.StringValue(strings.TrimPrefix(a.Name, gatewayName+":")),
			CentralizedConnectionName:      types.StringPointerValue(a.Spec.GatewayConnectionName),
			DistributedVLANConnectionName:  types.StringPointerValue(a.Spec.DistributedVLANConnectionName),
			DistributedVXLANConnectionName: types.StringPointerValue(a.Spec.DistributedVXLANConnectionName),
			RouteAdvertisementTypes:        ruleSet,
		})
	}
	if len(models) == 0 {
		model.ExternalConnections = types.SetNull(attachmentObjectType)
		return
	}
	model.ExternalConnections = helpers.SetFrom(ctx, attachmentObjectType, models, diags)
}
