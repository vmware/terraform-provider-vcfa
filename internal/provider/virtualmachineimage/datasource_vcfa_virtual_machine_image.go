// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachineimage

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
	_ datasource.DataSource              = (*vcfaVirtualMachineImageDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*vcfaVirtualMachineImageDataSource)(nil)
)

type vcfaVirtualMachineImageDataSource struct {
	tmClient *vcfa.VCDClient
}

// NewVcfaVirtualMachineImageDataSource returns the vcfa_virtual_machine_image data source.
func NewVcfaVirtualMachineImageDataSource() datasource.DataSource {
	return &vcfaVirtualMachineImageDataSource{}
}

func (d *vcfaVirtualMachineImageDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_virtual_machine_image"
}

func (d *vcfaVirtualMachineImageDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *vcfaVirtualMachineImageDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data vcfaVirtualMachineImageModel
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
	displayName := data.DisplayName.ValueString()
	label := vcfatypes.LabelVirtualMachineImage
	summary := fmt.Sprintf("error reading %s %q", label, displayName)

	k8sClient, err := kubernetes.NewCheckedClient(d.tmClient, project, namespace)
	if err != nil {
		resp.Diagnostics.AddError(summary, err.Error())
		return
	}
	defer func() { resp.Diagnostics.Append(k8sClient.FlushWarnings()...) }()

	var namespaceImages vcfatypes.VirtualMachineImageList
	if err := k8sClient.ListNamespaceScopedResources(ctx, namespace, vcfatypes.GetVirtualMachineImageGVR(), "", &namespaceImages); err != nil {
		resp.Diagnostics.AddError(summary, fmt.Sprintf("could not list the %s objects of Supervisor Namespace %s of Project %s: %s",
			vcfatypes.VirtualMachineImageKind, namespace, project, err))
		return
	}

	var clusterImages vcfatypes.VirtualMachineImageList
	clusterSearched := true
	if err := k8sClient.ListClusterScopedResources(ctx, vcfatypes.GetClusterVirtualMachineImageGVR(), "", "", &clusterImages); err != nil {
		if !apierrors.IsForbidden(err) {
			resp.Diagnostics.AddError(summary, fmt.Sprintf("could not list the cluster-wide %s objects through Supervisor Namespace %s of Project %s: %s",
				vcfatypes.ClusterVirtualMachineImageKind, namespace, project, err))
			return
		}
		clusterSearched = false
		clusterImages.Items = nil
		resp.Diagnostics.AddWarning(fmt.Sprintf("cluster-wide %ss were not searched", label),
			fmt.Sprintf("This login may not list %s objects, so only the %s objects of Supervisor Namespace %s were searched for %q.",
				vcfatypes.ClusterVirtualMachineImageKind, vcfatypes.VirtualMachineImageKind, namespace, displayName))
	}

	matches := findImages(displayName, namespaceImages.Items, clusterImages.Items)
	switch {
	case len(matches) == 0:
		where := fmt.Sprintf("Supervisor Namespace %s of Project %s or cluster-wide", namespace, project)
		if !clusterSearched {
			where = fmt.Sprintf("Supervisor Namespace %s of Project %s (cluster-wide images were not searched)", namespace, project)
		}
		resp.Diagnostics.AddError(summary, fmt.Sprintf("no %s with display name %q in %s", label, displayName, where))
		return
	case len(matches) > 1:
		resp.Diagnostics.AddError(summary, fmt.Sprintf("%d %ss have display name %q: %s. Use the resource name of the one you want in vcfa_virtual_machine.image",
			len(matches), label, displayName, describeMatches(matches)))
		return
	}

	data.ID = types.StringValue(imageID(project, namespace, matches[0].ResourceName, vcfa.ImportSeparator))
	data.ResourceName = types.StringValue(matches[0].ResourceName)
	data.Kind = types.StringValue(matches[0].Kind)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
