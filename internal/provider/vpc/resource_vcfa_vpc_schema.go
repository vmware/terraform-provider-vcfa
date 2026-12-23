// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vpc

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/validators"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func (r *vcfaVpcResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("Resource for managing a %s", vcfatypes.LabelVpc),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   fmt.Sprintf("Internal identifier of the %s, which is its name", vcfatypes.LabelVpc),
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:      true,
				Description:   fmt.Sprintf("Name of the %s", vcfatypes.LabelVpc),
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 253),
					stringvalidator.RegexMatches(kubernetes.ReDNSSubdomain, kubernetes.ReDNSSubdomainMessage),
				},
			},
			"region_name": schema.StringAttribute{
				Required:      true,
				Description:   fmt.Sprintf("Name of the Region where the %s is placed. Changing it forces a new resource", vcfatypes.LabelVpc),
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: fmt.Sprintf("Description of the %s", vcfatypes.LabelVpc),
			},
			"project_name": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Default:       stringdefault.StaticString(""),
				Description:   "Name of the Project that the VPC is scoped to. When set, the VPC can only be assigned to a single Supervisor Namespace of the Project. Changing it forces a new resource",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"private_ips": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Private IPv4 CIDRs of the private subnets of the VPC. A private IP block is created for each one. At most 5",
				Validators: []validator.List{
					listvalidator.SizeBetween(1, 5),
					listvalidator.ValueStringsAre(validators.IsValidCIDR()),
				},
			},
			"ip_quotas": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Names of the IP block quota limits applied to the VPC",
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					listvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
				},
			},
			"vpc_connectivity_profile_name": schema.StringAttribute{
				Optional:    true,
				Description: "Name of the VPC Connectivity Profile that the VPC is attached to. When not set, the VPC is detached from any VPC Connectivity Profile",
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"load_balancer_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Whether the AVI Load Balancer is supported in the VPC. When enabled, private IPs from the private block of the VPC are allocated to the Load Balancer",
			},
			"ip_quota_usage": schema.ListNestedAttribute{
				Computed:    true,
				Description: "State of the IP block quota limits applied to the VPC",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"ip_quota_name": schema.StringAttribute{
							Computed:    true,
							Description: "Name of the IP Quota",
						},
						"ip_block_names": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType, Description: "Names of the IP blocks of the quota",
						},
						"ip_block_visibility": schema.StringAttribute{
							Computed:    true,
							Description: "Visibility of the IP blocks on which the quota applies, `External` or `Private`",
						},
						"ip_block_address_type": schema.StringAttribute{
							Computed:    true,
							Description: "Type of address of the IP blocks, `IPv4` or `IPv6`",
						},
						"single_ip_cidrs": schema.Int32Attribute{
							Computed:    true,
							Description: "Single IP quota count. It is -1 when there is no single IP restriction, and null when the restriction is not in effect for the VPC",
						},
						"other_cidrs_mask": schema.StringAttribute{
							Computed:    true,
							Description: "Largest CIDR mask allowed, e.g. `/28`. It is null when the restriction is not in effect for the VPC",
						},
						"other_cidrs_total_count": schema.Int32Attribute{
							Computed:    true,
							Description: "Total count of CIDRs allowed. It is -1 when there is no restriction, and null when it is not in effect for the VPC",
						},
						"usage": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Consumption of the quota",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"consumer_vpc_name": schema.StringAttribute{
										Computed:    true,
										Description: "Name of the VPC that consumes the quota",
									},
									"single_ips_consumed": schema.Int32Attribute{
										Computed:    true,
										Description: "Number of single IPs allocated to the consumer",
									},
									"cidrs_consumed": schema.Int32Attribute{
										Computed:    true,
										Description: "Number of CIDRs allocated to the consumer",
									},
								},
							},
						},
					},
				},
			},
			"ip_block_usage": schema.ListNestedAttribute{
				Computed:    true,
				Description: "IP address usage of the VPC per IP block",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"ip_block_name": schema.StringAttribute{
							Computed:    true,
							Description: "Name of the IP block",
						},
						"cidrs": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType, Description: "CIDRs of the IP block",
						},
						"ranges": schema.ListNestedAttribute{
							Computed:    true,
							Description: "IP address ranges of the IP block",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"start": schema.StringAttribute{
										Computed:    true,
										Description: "First IP address of the range",
									},
									"end": schema.StringAttribute{
										Computed:    true,
										Description: "Last IP address of the range",
									},
								},
							},
						},
						"excluded_ips": schema.ListNestedAttribute{
							Computed:    true,
							Description: "IP address ranges excluded from the IP block",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"start": schema.StringAttribute{
										Computed:    true,
										Description: "First IP address of the range",
									},
									"end": schema.StringAttribute{
										Computed:    true,
										Description: "Last IP address of the range",
									},
								},
							},
						},
						"total": schema.Int64Attribute{
							Computed:    true,
							Description: "Total IP address space of the IP block",
						},
						"available": schema.Int64Attribute{
							Computed:    true,
							Description: "Available IP address space of the IP block",
						},
						"percentage_used": schema.StringAttribute{
							Computed:    true,
							Description: "Percentage of the IP address space of the IP block that is used",
						},
						"visibility": schema.StringAttribute{
							Computed:    true,
							Description: "Visibility of the IP block, `External` or `Private`",
						},
						"allocated_count": schema.Int64Attribute{
							Computed:    true,
							Description: "Number of IPs used by the VPC from the IP block",
						},
						"allocated_access_mode": schema.StringAttribute{
							Computed:    true,
							Description: "Access mode of the subnets allocated from the IP block, `Public`, `PrivateTGW` or `Private`",
						},
						"allocated_percentage_used": schema.StringAttribute{
							Computed:    true,
							Description: "Percentage of the IP address resources of the IP block that is used by the VPC",
						},
						"allocated_ip_addresses": schema.ListNestedAttribute{
							Computed:    true,
							Description: "Addresses allocated to the VPC from the IP block",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"address": schema.StringAttribute{
										Computed:    true,
										Description: "Allocated address or CIDR",
									},
									"subnet_name": schema.StringAttribute{
										Computed:    true,
										Description: "Name of the Subnet the address is allocated to. Only one of `subnet_name` and `ip_address_allocation_name` is set",
									},
									"ip_address_allocation_name": schema.StringAttribute{
										Computed:    true,
										Description: "Name of the IPAddressAllocation the address is allocated to. Only one of `subnet_name` and `ip_address_allocation_name` is set",
									},
								},
							},
						},
					},
				},
			},
			"wait_for_realized": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "When true, Create and Update operations block until the Realized condition of the VPC is True, or the timeout expires. Set to false to return immediately after the API call. Defaults to true",
			},
			"timeouts": timeouts.Attributes(ctx, timeouts.Opts{
				Create: true,
				Update: true,
			}),
			"realized": schema.BoolAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Whether the %s is realized in NSX", vcfatypes.LabelVpc),
			},
		},
	}
}
