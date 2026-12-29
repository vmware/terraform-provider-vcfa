// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachineclass

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/common"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/helpers"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
	"github.com/vmware/terraform-provider-vcfa/vcfa"
)

var (
	_ datasource.DataSource              = (*vcfaVirtualMachineClassDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*vcfaVirtualMachineClassDataSource)(nil)
)

type vcfaVirtualMachineClassDataSource struct {
	tmClient *vcfa.VCDClient
}

// NewVcfaVirtualMachineClassDataSource returns the vcfa_virtual_machine_class data source.
func NewVcfaVirtualMachineClassDataSource() datasource.DataSource {
	return &vcfaVirtualMachineClassDataSource{}
}

func (d *vcfaVirtualMachineClassDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_virtual_machine_class"
}

func (d *vcfaVirtualMachineClassDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	tmClient, err := helpers.GetTmClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("error retrieving TM client from provider data", err.Error())
		return
	}
	d.tmClient = tmClient
}

func (d *vcfaVirtualMachineClassDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data vcfaVirtualMachineClassModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	vcfContext := common.ExtractVcfContext(ctx, data.Context, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	project := vcfContext.Project.ValueString()
	namespace := vcfContext.Namespace.ValueString()
	name := data.Name.ValueString()
	summary := fmt.Sprintf("error reading %s %s", vcfatypes.LabelVirtualMachineClass, name)

	k8sClient, err := kubernetes.NewCheckedClient(d.tmClient, project, namespace)
	if err != nil {
		resp.Diagnostics.AddError(summary, err.Error())
		return
	}
	defer func() { resp.Diagnostics.Append(k8sClient.FlushWarnings()...) }()

	var class vcfatypes.VirtualMachineClass
	if err := k8sClient.ReadNamespaceScopedResource(ctx, namespace, name, vcfatypes.GetVirtualMachineClassGVR(), &class); err != nil {
		if apierrors.IsNotFound(err) {
			resp.Diagnostics.AddError(summary, fmt.Sprintf("%s %s is not available in Supervisor Namespace %s of Project %s", vcfatypes.LabelVirtualMachineClass, name, namespace, project))
			return
		}
		resp.Diagnostics.AddError(summary, fmt.Sprintf("could not read %s %s in VCF context %s/%s: %s", vcfatypes.LabelVirtualMachineClass, name, project, namespace, err))
		return
	}

	data.ID = types.StringValue(classID(project, namespace, name, vcfa.ImportSeparator))
	mapVirtualMachineClassToModel(&class, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
