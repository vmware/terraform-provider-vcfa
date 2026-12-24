// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package ipblock

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/validators"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

// maxIpBlockEntries is the maximum number of CIDRs, ranges and excluded ranges of an IP Block.
const maxIpBlockEntries = 10

func ipRangeNestedAttribute(description string, extra ...validator.List) schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Optional:    true,
		Description: description,
		Validators:  append([]validator.List{listvalidator.SizeBetween(1, maxIpBlockEntries)}, extra...),
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"start": schema.StringAttribute{
					Required:    true,
					Description: "First IP address of the range",
					Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
				},
				"end": schema.StringAttribute{
					Required:    true,
					Description: "Last IP address of the range",
					Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
				},
			},
		},
	}
}

func (r *vcfaIpBlockResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("Resource for managing an %s", vcfatypes.LabelIpBlock),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   fmt.Sprintf("Internal identifier of the %s, which is its name", vcfatypes.LabelIpBlock),
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:      true,
				Description:   fmt.Sprintf("Name of the %s. It cannot start with `:`, which is reserved for the shared ones of the network provider. Changing it forces a new resource", vcfatypes.LabelIpBlock),
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 253),
					stringvalidator.RegexMatches(kubernetes.ReDNSSubdomain, kubernetes.ReDNSSubdomainMessage),
				},
			},
			"region_name": schema.StringAttribute{
				Required:      true,
				Description:   fmt.Sprintf("Name of the Region where the %s is placed. Changing it forces a new resource", vcfatypes.LabelIpBlock),
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"visibility": schema.StringAttribute{
				Required:      true,
				Description:   fmt.Sprintf("Visibility of the %s, either `%s` or `%s`. Changing it forces a new resource", vcfatypes.LabelIpBlock, vcfatypes.IpBlockVisibilityExternal, vcfatypes.IpBlockVisibilityPrivate),
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{stringvalidator.OneOf(vcfatypes.IpBlockVisibilityExternal, vcfatypes.IpBlockVisibilityPrivate)},
			},
			"cidrs": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "IPv4 or IPv6 CIDRs of the contiguous address spaces. At most 10",
				Validators: []validator.List{
					listvalidator.SizeBetween(1, maxIpBlockEntries),
					listvalidator.ValueStringsAre(validators.IsValidCIDR()),
				},
			},
			"ranges": ipRangeNestedAttribute("Ranges of IP addresses. At most 10"),
			"excluded_ips": ipRangeNestedAttribute("Ranges of IP addresses that are excluded from the IP Block. Each one must be contained in one of the cidrs or ranges. At most 10",
				validators.IPRangesContainedIn(path.Root("cidrs"), path.Root("ranges"))),
			"ip_address_type": schema.StringAttribute{
				Computed:      true,
				Description:   "Type of the IP addresses, `IPv4` or `IPv6`",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"system_owned": schema.BoolAttribute{
				Computed:      true,
				Description:   "Whether the IP Block is owned by the system",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"subnet_exclusive": schema.BoolAttribute{
				Computed:      true,
				Description:   "Whether the IP Block is reserved for the direct VLAN extension use case",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"wait_for_realized": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "When true, Create and Update operations block until the Realized condition of the IP Block is True, or the timeout expires. Set to false to return immediately after the API call. Defaults to true",
			},
			"timeouts": timeouts.Attributes(ctx, timeouts.Opts{
				Create: true,
				Update: true,
			}),
			"realized": schema.BoolAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Whether the %s is realized in NSX", vcfatypes.LabelIpBlock),
			},
		},
	}
}
