// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package ipblock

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
	_ datasource.DataSource              = (*vcfaIpBlockDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*vcfaIpBlockDataSource)(nil)
)

type vcfaIpBlockDataSource struct {
	tmClient *vcfa.VCDClient
}

func NewVcfaIpBlockDataSource() datasource.DataSource {
	return &vcfaIpBlockDataSource{}
}

func (d *vcfaIpBlockDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ip_block"
}

func (d *vcfaIpBlockDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *vcfaIpBlockDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data vcfaIpBlockDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := data.Name.ValueString()

	kubernetesClient, err := kubernetes.NewClient(d.tmClient, "", "")
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error reading %s %s", vcfatypes.LabelIpBlock, name),
			fmt.Sprintf("error creating Kubernetes client for the CCI endpoint: %s", err),
		)
		return
	}
	defer func() { resp.Diagnostics.Append(kubernetesClient.FlushWarnings()...) }()

	var ipBlock vcfatypes.IpBlock
	if err := kubernetesClient.ReadClusterScopedResource(ctx, name, vcfatypes.GetIpBlockGVR(), &ipBlock); err != nil {
		if apierrors.IsNotFound(err) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("%s %s not found", vcfatypes.LabelIpBlock, name),
				fmt.Sprintf("could not find %s %s: %s", vcfatypes.LabelIpBlock, name, err.Error()),
			)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("error reading %s %s", vcfatypes.LabelIpBlock, name),
			fmt.Sprintf("could not read %s %s: %s", vcfatypes.LabelIpBlock, name, err.Error()),
		)
		return
	}

	mapIpBlockToDataSourceModel(ctx, &ipBlock, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
