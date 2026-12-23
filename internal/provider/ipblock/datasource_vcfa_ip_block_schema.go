// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package ipblock

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func computedIpRanges(description string) schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Computed:    true,
		Description: description,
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
	}
}

func (d *vcfaIpBlockDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("Data source for reading an %s", vcfatypes.LabelIpBlock),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Internal identifier of the %s, which is its name", vcfatypes.LabelIpBlock),
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: fmt.Sprintf("Name of the %s. The ones that start with `:` are shared, and managed by the network provider", vcfatypes.LabelIpBlock),
			},
			"region_name": schema.StringAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Name of the Region where the %s is placed", vcfatypes.LabelIpBlock),
			},
			"visibility": schema.StringAttribute{
				Computed:    true,
				Description: "Visibility of the IP Block, `External` or `Private`",
			},
			"cidrs": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "CIDRs of the contiguous address spaces",
			},
			"ranges":       computedIpRanges("Ranges of IP addresses"),
			"excluded_ips": computedIpRanges("Ranges of IP addresses that are excluded from the IP Block"),
			"ip_address_type": schema.StringAttribute{
				Computed:    true,
				Description: "Type of the IP addresses, `IPv4` or `IPv6`",
			},
			"system_owned": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the IP Block is owned by the system",
			},
			"subnet_exclusive": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the IP Block is reserved for the direct VLAN extension use case",
			},
			"total_size": schema.StringAttribute{
				Computed:    true,
				Description: "Total number of IP addresses of the IP Block",
			},
			"usage_percentage": schema.Float64Attribute{
				Computed:    true,
				Description: "Percentage of the IP Block that is allocated",
			},
			"used_size": schema.StringAttribute{
				Computed:    true,
				Description: "Number of IP addresses of the IP Block that are allocated",
			},
			"realized": schema.BoolAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Whether the %s is realized in NSX", vcfatypes.LabelIpBlock),
			},
		},
	}
}
