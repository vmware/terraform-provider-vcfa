// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vpcconnectivityprofile

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func (d *vcfaVpcConnectivityProfileDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("Data source for reading a %s", vcfatypes.LabelVpcConnectivityProfile),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Internal identifier of the %s, which is its name", vcfatypes.LabelVpcConnectivityProfile),
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: fmt.Sprintf("Name of the %s", vcfatypes.LabelVpcConnectivityProfile),
			},
			"region_name": schema.StringAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Name of the Region of the %s", vcfatypes.LabelVpcConnectivityProfile),
			},
			"is_default": schema.BoolAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Whether the %s is the default one of the Region", vcfatypes.LabelVpcConnectivityProfile),
			},
			"external_ip_block_names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "Names of the external IP blocks",
			},
			"private_transit_gateway_ip_block_names": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "Names of the private Transit Gateway IP blocks",
			},
			"transit_gateway_name": schema.StringAttribute{
				Computed:    true,
				Description: "Name of the Transit Gateway",
			},
			"service_gateway_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the Service Router of the VPC Service Gateway is activated",
			},
			"default_snat_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the default SNAT of the VPC Service Gateway is activated",
			},
			"auto_snat_ip_block_name": schema.StringAttribute{
				Computed:    true,
				Description: "Name of the IP block used to allocate the translated IPs of the default SNAT rules",
			},
			"realized": schema.BoolAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Whether the %s is realized in NSX", vcfatypes.LabelVpcConnectivityProfile),
			},
		},
	}
}
