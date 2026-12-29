// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachineimage

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/common"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func (d *vcfaVirtualMachineImageDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("Data source for finding a %s by its display name, among the Supervisor Namespace's "+
			"VirtualMachineImage objects and the cluster-wide ClusterVirtualMachineImage objects. "+
			"It returns the value to put in vcfa_virtual_machine.image.", vcfatypes.LabelVirtualMachineImage),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Identifier of the %s: Project, Supervisor Namespace and resource name joined by the import separator", vcfatypes.LabelVirtualMachineImage),
			},
			"context": common.VcfContextDataSourceSchema,
			"display_name": schema.StringAttribute{
				Required:    true,
				Description: "Display name of the image (status.name). Exactly one image must have it.",
			},
			"resource_name": schema.StringAttribute{
				Computed:    true,
				Description: "Name of the image object (metadata.name), such as vmi-0123456789abcdef0: the value for vcfa_virtual_machine.image",
			},
			"kind": schema.StringAttribute{
				Computed: true,
				Description: fmt.Sprintf("%s for an image of the Supervisor Namespace, %s for a cluster-wide image",
					vcfatypes.VirtualMachineImageKind, vcfatypes.ClusterVirtualMachineImageKind),
			},
		},
	}
}
