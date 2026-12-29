// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package namespacesubnets

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/common"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/helpers"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
	"github.com/vmware/terraform-provider-vcfa/vcfa"
)

var (
	_ datasource.DataSource              = (*vcfaNamespaceSubnetsDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*vcfaNamespaceSubnetsDataSource)(nil)
)

type vcfaNamespaceSubnetsDataSource struct {
	tmClient *vcfa.VCDClient
}

// NewVcfaNamespaceSubnetsDataSource returns the vcfa_namespace_subnets data source.
func NewVcfaNamespaceSubnetsDataSource() datasource.DataSource {
	return &vcfaNamespaceSubnetsDataSource{}
}

func (d *vcfaNamespaceSubnetsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_namespace_subnets"
}

func (d *vcfaNamespaceSubnetsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *vcfaNamespaceSubnetsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data vcfaNamespaceSubnetsModel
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
	summary := fmt.Sprintf("error reading %s of Supervisor Namespace %s", vcfatypes.LabelNamespaceSubnets, namespace)

	k8sClient, err := kubernetes.NewCheckedClient(d.tmClient, project, namespace)
	if err != nil {
		resp.Diagnostics.AddError(summary, err.Error())
		return
	}
	defer func() { resp.Diagnostics.Append(k8sClient.FlushWarnings()...) }()

	var subnets vcfatypes.NsxSubnetList
	if err := k8sClient.ListNamespaceScopedResources(ctx, namespace, vcfatypes.GetNsxSubnetGVR(), "", &subnets); err != nil {
		resp.Diagnostics.AddError(summary, fmt.Sprintf("could not list the %s objects of Supervisor Namespace %s of Project %s: %s", vcfatypes.NsxSubnetKind, namespace, project, err))
		return
	}
	var subnetSets vcfatypes.NsxSubnetSetList
	if err := k8sClient.ListNamespaceScopedResources(ctx, namespace, vcfatypes.GetNsxSubnetSetGVR(), "", &subnetSets); err != nil {
		resp.Diagnostics.AddError(summary, fmt.Sprintf("could not list the %s objects of Supervisor Namespace %s of Project %s: %s", vcfatypes.NsxSubnetSetKind, namespace, project, err))
		return
	}

	data.ID = types.StringValue(subnetsID(project, namespace, vcfa.ImportSeparator))
	data.Subnets = subnetsListValue(ctx, subnetEntries(subnets.Items, subnetSets.Items), &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
