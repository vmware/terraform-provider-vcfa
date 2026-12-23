// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package transitgateway

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/validators"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func (r *vcfaTransitGatewayResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	label := vcfatypes.LabelTransitGateway
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("Resource for managing a %s", label),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   fmt.Sprintf("Internal identifier of the %s, which is its name", label),
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:      true,
				Description:   fmt.Sprintf("Name of the %s", label),
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 253),
					stringvalidator.RegexMatches(kubernetes.ReDNSSubdomain, kubernetes.ReDNSSubdomainMessage),
				},
			},
			"region_name": schema.StringAttribute{
				Required:      true,
				Description:   fmt.Sprintf("Name of the Region where the %s is placed. Changing it forces a new resource", label),
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: fmt.Sprintf("Description of the %s", label),
			},
			"is_default": schema.BoolAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
				Description:   fmt.Sprintf("Whether the %s is the default one of the Region, created by the system. The default one can be modified but not deleted", label),
			},
			"transit_subnets": schema.ListAttribute{
				Optional:    true,
				Computed:    true,
				ElementType: types.StringType,
				Description: "IPv4 CIDRs of the internal VPC attachment networks. When not set, the system assigns them",
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					listvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
				},
			},
			"external_connections": schema.SetNestedAttribute{
				Optional: true,
				Description: fmt.Sprintf("External connections that the %s is attached to. "+
					"External connections that are not listed are detached, including the ones that were not attached by Terraform", label),
				Validators: []validator.Set{setvalidator.SizeAtLeast(1)},
				NestedObject: schema.NestedAttributeObject{
					Validators: []validator.Object{
						validators.ObjectExactlyOneAttribute("centralized_connection_name", "distributed_vlan_connection_name", "distributed_vxlan_connection_name"),
					},
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: fmt.Sprintf("Name of the external connection attachment, unique within the %s", vcfatypes.LabelTransitGateway),
							Validators: []validator.String{
								stringvalidator.LengthBetween(1, 63),
								stringvalidator.RegexMatches(kubernetes.ReDNSLabel, kubernetes.ReDNSLabelMessage),
							},
						},
						"centralized_connection_name": schema.StringAttribute{
							Optional:    true,
							Description: "Name of the Provider Gateway to attach. Exactly one of `centralized_connection_name`, `distributed_vlan_connection_name` and `distributed_vxlan_connection_name` is required",
							Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
						},
						"distributed_vlan_connection_name": schema.StringAttribute{
							Optional:    true,
							Description: "Name of the Distributed VLAN Connection to attach",
							Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
						},
						"distributed_vxlan_connection_name": schema.StringAttribute{
							Optional:    true,
							Description: "Name of the Distributed VXLAN Connection to attach",
							Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
						},
						"route_advertisement_types": schema.SetAttribute{
							Optional:    true,
							Computed:    true,
							ElementType: types.StringType,
							Default:     setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{types.StringValue(vcfatypes.TgwRouteAdvertisementPublic)})),
							Description: fmt.Sprintf("Routes that the %s advertises to the connection: `Public` advertises all the public subnets and NAT IPs, and `TGWPrivate` all the private %s subnets. Defaults to `Public`", vcfatypes.LabelTransitGateway, vcfatypes.LabelTransitGateway),
							Validators: []validator.Set{
								setvalidator.SizeAtLeast(1),
								setvalidator.ValueStringsAre(stringvalidator.OneOf(vcfatypes.TgwRouteAdvertisementPublic, vcfatypes.TgwRouteAdvertisementTGWPrivate)),
							},
						},
					},
				},
			},
			"wait_for_realized": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: fmt.Sprintf("When true, Create and Update operations block until the Realized condition of the %s and of its external connection attachments is True, or the timeout expires. Set to false to return immediately after the API call. Defaults to true", vcfatypes.LabelTransitGateway),
			},
			"timeouts": timeouts.Attributes(ctx, timeouts.Opts{
				Create: true,
				Update: true,
			}),
			"realized": schema.BoolAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Whether the %s is realized in NSX", label),
			},
		},
	}
}
