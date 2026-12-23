// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vpc

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/helpers"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
	"github.com/vmware/terraform-provider-vcfa/vcfa"
)

var (
	_ datasource.DataSource              = (*vcfaVpcDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*vcfaVpcDataSource)(nil)
)

type vcfaVpcDataSource struct {
	tmClient *vcfa.VCDClient
}

func NewVcfaVpcDataSource() datasource.DataSource {
	return &vcfaVpcDataSource{}
}

func (d *vcfaVpcDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vpc"
}

func (d *vcfaVpcDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	tmClient, err := helpers.GetTmClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("error getting TM client", err.Error())
		return
	}
	d.tmClient = tmClient
}

func (d *vcfaVpcDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data vcfaVpcDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := data.Name.ValueString()
	kubernetesClient, err := kubernetes.NewClient(d.tmClient, "", "")
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error reading %s %s", vcfatypes.LabelVpc, name),
			fmt.Sprintf("error creating Kubernetes client for the CCI endpoint: %s", err),
		)
		return
	}
	defer func() { resp.Diagnostics.Append(kubernetesClient.FlushWarnings()...) }()

	var vpc vcfatypes.Vpc
	if err := kubernetesClient.ReadClusterScopedResource(ctx, name, vcfatypes.GetVpcGVR(), &vpc); err != nil {
		summary := fmt.Sprintf("error reading %s %s", vcfatypes.LabelVpc, name)
		if apierrors.IsNotFound(err) {
			summary = fmt.Sprintf("%s %s not found", vcfatypes.LabelVpc, name)
		}
		resp.Diagnostics.AddError(summary, fmt.Sprintf("could not read %s %s: %s", vcfatypes.LabelVpc, name, err.Error()))
		return
	}

	profileName, err := readVpcConnectivityProfileName(ctx, kubernetesClient, name)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("error reading %s %s", vcfatypes.LabelVpc, name), err.Error())
		return
	}

	limitState, usage := readVpcStates(ctx, kubernetesClient, name, &resp.Diagnostics)
	mapVpcToDataSourceModel(ctx, &vpc, profileName, limitState, usage, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
