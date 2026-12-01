// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package transitgateway

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func (d *vcfaTransitGatewayDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("Data source for reading a %s", vcfatypes.LabelTransitGateway),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Internal identifier of the %s, which is its name", vcfatypes.LabelTransitGateway),
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: fmt.Sprintf("Name of the %s", vcfatypes.LabelTransitGateway),
			},
			"region_name": schema.StringAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Name of the Region where the %s is placed", vcfatypes.LabelTransitGateway),
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Description of the %s", vcfatypes.LabelTransitGateway),
			},
			"is_default": schema.BoolAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Whether the %s is the default one of the Region, created by the system. The default one can be modified but not deleted", vcfatypes.LabelTransitGateway),
			},
			"transit_subnets": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "IPv4 CIDRs of the internal VPC attachment networks",
			},
			"external_connections": schema.SetNestedAttribute{
				Computed:    true,
				Description: fmt.Sprintf("External connections that the %s is attached to", vcfatypes.LabelTransitGateway),
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Computed:    true,
							Description: fmt.Sprintf("Name of the external connection attachment, unique within the %s", vcfatypes.LabelTransitGateway),
						},
						"centralized_connection_name": schema.StringAttribute{
							Computed:    true,
							Description: "Name of the attached Provider Gateway, if any",
						},
						"distributed_vlan_connection_name": schema.StringAttribute{
							Computed:    true,
							Description: "Name of the attached Distributed VLAN Connection, if any",
						},
						"distributed_vxlan_connection_name": schema.StringAttribute{
							Computed:    true,
							Description: "Name of the attached Distributed VXLAN Connection, if any",
						},
						"route_advertisement_types": schema.SetAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: fmt.Sprintf("Routes that the %s advertises to the connection, `Public` and `TGWPrivate`", vcfatypes.LabelTransitGateway),
						},
					},
				},
			},
			"realized": schema.BoolAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Whether the %s is realized in NSX", vcfatypes.LabelTransitGateway),
			},
		},
	}
}
