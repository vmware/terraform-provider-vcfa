// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachineclass

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/common"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func (d *vcfaVirtualMachineClassDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("Data source for reading a %s available in a Supervisor Namespace "+
			"(vm-operator VirtualMachineClass, read through the Supervisor Namespace's Kubernetes API). "+
			"Unlike vcfa_region_vm_class, which reads the VM classes of a Region through the VCF Automation API, "+
			"it shows the class as a Virtual machine in the Supervisor Namespace sees it.", vcfatypes.LabelVirtualMachineClass),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: fmt.Sprintf("Identifier of the %s: Project, Supervisor Namespace and name joined by the import separator", vcfatypes.LabelVirtualMachineClass),
			},
			"context": common.VcfContextDataSourceSchema,
			"name": schema.StringAttribute{
				Required:    true,
				Description: fmt.Sprintf("Name of the %s, the value for vcfa_virtual_machine.class", vcfatypes.LabelVirtualMachineClass),
			},
			"cpus": schema.Int64Attribute{
				Computed:    true,
				Description: "Number of virtual CPUs (spec.hardware.cpus)",
			},
			"memory": schema.StringAttribute{
				Computed:    true,
				Description: "Memory, as a Kubernetes quantity such as 4Gi (spec.hardware.memory)",
			},
			"description": schema.StringAttribute{
				Computed:    true,
				Description: "Description of the class (spec.description)",
			},
		},
	}
}
