// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vpcconnectivityprofile

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func (r *vcfaVpcConnectivityProfileResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("Resource for managing a %s", vcfatypes.LabelVpcConnectivityProfile),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Internal identifier of the %s, which is its name", vcfatypes.LabelVpcConnectivityProfile),
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: fmt.Sprintf("Name of the %s", vcfatypes.LabelVpcConnectivityProfile),
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 253),
					stringvalidator.RegexMatches(kubernetes.ReDNSSubdomain, kubernetes.ReDNSSubdomainMessage),
				},
			},
			"region_name": schema.StringAttribute{
				Required:    true,
				Description: fmt.Sprintf("Name of the Region of the %s. Changing it forces a new resource", vcfatypes.LabelVpcConnectivityProfile),
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"is_default": schema.BoolAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
				Description:   fmt.Sprintf("Whether the %s is the default one of the Region, created by the system. Default profiles can be modified but not deleted", vcfatypes.LabelVpcConnectivityProfile),
			},
			"external_ip_block_names": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Names of the external IP blocks",
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					listvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
				},
			},
			"private_transit_gateway_ip_block_names": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Names of the private Transit Gateway IP blocks",
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					listvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
				},
			},
			"transit_gateway_name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Name of the Transit Gateway. When not set, the default Transit Gateway is used. Changing it forces a new resource, as NSX does not support changing the Transit Gateway of a VPC Connectivity Profile",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"service_gateway_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the Service Router of the VPC Service Gateway is activated. Defaults to `true`",
			},
			"default_snat_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the default SNAT of the VPC Service Gateway is activated. Defaults to `true`",
			},
			"auto_snat_ip_block_name": schema.StringAttribute{
				Optional:    true,
				Description: "Name of the IP block used to allocate the translated IPs of the default SNAT rules",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"wait_for_realized": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "When true, Create and Update operations block until the Realized condition of the VPC Connectivity Profile is True, or the timeout expires. Set to false to return immediately after the API call. Defaults to true",
			},
			"timeouts": timeouts.Attributes(ctx, timeouts.Opts{
				Create: true,
				Update: true,
			}),
			"realized": schema.BoolAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Whether the %s is realized in NSX", vcfatypes.LabelVpcConnectivityProfile),
			},
		},
	}
}
