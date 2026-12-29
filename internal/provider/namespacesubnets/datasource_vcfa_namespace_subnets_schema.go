// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package namespacesubnets

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/common"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func (d *vcfaNamespaceSubnetsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("Data source for listing the %s of a Supervisor Namespace: its NSX Subnet and SubnetSet objects. "+
			"Use it to find the subnet or subnet set to put in a network interface of vcfa_virtual_machine, "+
			"such as the in-namespace name of a shared Organization subnet. Filter the list with Terraform expressions.", vcfatypes.LabelNamespaceSubnets),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Identifier: Project and Supervisor Namespace joined by the import separator",
			},
			"context": common.VcfContextDataSourceSchema,
			"subnets": schema.ListNestedAttribute{
				Computed:    true,
				Description: "The Subnet and SubnetSet objects of the Supervisor Namespace, sorted by kind, then name",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Computed:    true,
							Description: "Name of the object (metadata.name)",
						},
						"kind": schema.StringAttribute{
							Computed:    true,
							Description: fmt.Sprintf("%s or %s", vcfatypes.NsxSubnetKind, vcfatypes.NsxSubnetSetKind),
						},
						"shared": schema.BoolAttribute{
							Computed:    true,
							Description: "Whether a Subnet is shared (status.shared). Always false for a SubnetSet, which has no such field",
						},
						"access_mode": schema.StringAttribute{
							Computed:    true,
							Description: "Access mode (spec.accessMode), such as Private or Public",
						},
						"network_addresses": schema.ListAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Network addresses in CIDR form: status.networkAddresses of a Subnet, or those of every member subnet of a SubnetSet",
						},
						"ready": schema.BoolAttribute{
							Computed:    true,
							Description: "Whether the Ready condition is True",
						},
					},
				},
			},
		},
	}
}
