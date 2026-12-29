// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package postgrespolicy

import (
	"context"
	"errors"
	"fmt"
	"net/http"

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
	_ datasource.DataSource              = (*vcfaPostgresPolicyDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*vcfaPostgresPolicyDataSource)(nil)
)

type vcfaPostgresPolicyDataSource struct {
	tmClient *vcfa.VCDClient
}

// NewVcfaPostgresPolicyDataSource returns the vcfa_postgres_policy data source.
func NewVcfaPostgresPolicyDataSource() datasource.DataSource {
	return &vcfaPostgresPolicyDataSource{}
}

func (d *vcfaPostgresPolicyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_postgres_policy"
}

func (d *vcfaPostgresPolicyDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *vcfaPostgresPolicyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data vcfaPostgresPolicyModel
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
	summary := "error reading " + vcfatypes.LabelPostgresPolicy

	k8sClient, err := kubernetes.NewCheckedClient(d.tmClient, project, namespace)
	if err != nil {
		resp.Diagnostics.AddError(summary, err.Error())
		return
	}
	defer func() { resp.Diagnostics.Append(k8sClient.FlushWarnings()...) }()

	var binding vcfatypes.DataServicePolicyBinding
	err = k8sClient.ReadNamespaceScopedResource(ctx, namespace, vcfatypes.DataServicePolicyBindingName, vcfatypes.GetDataServicePolicyBindingGVR(), &binding)
	if err != nil {
		resp.Diagnostics.AddError(summary, readErrorMessage(err, project, namespace))
		return
	}

	policy, err := translate(&binding.Status)
	if err != nil {
		resp.Diagnostics.AddError(summary, err.Error())
		return
	}
	data.ID = types.StringValue(policyID(project, namespace, vcfa.ImportSeparator))
	policy.toModel(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// groupNotServed reports a 404 whose Status names no object: the resource itself is not served,
// as opposed to a missing binding.
func groupNotServed(err error) bool {
	var status apierrors.APIStatus
	if !errors.As(err, &status) {
		return false
	}
	s := status.Status()
	return s.Code == http.StatusNotFound && (s.Details == nil || s.Details.Name == "")
}

func readErrorMessage(err error, project, namespace string) string {
	switch {
	case groupNotServed(err):
		return fmt.Sprintf("Supervisor namespace `%s` does not serve %s. Data Services Manager may not be enabled for this region.",
			namespace, vcfatypes.GetDataServicePolicyBindingGVR().GroupVersion())
	case apierrors.IsForbidden(err) || apierrors.IsNotFound(err):
		code := http.StatusNotFound
		if apierrors.IsForbidden(err) {
			code = http.StatusForbidden
		}
		return fmt.Sprintf("The Effective policy for PostgreSQL clusters is not readable in Supervisor namespace `%s` of Project `%s` (HTTP %d). "+
			"This Terraform provider reads it only from the namespace's DataServicePolicyBinding `%s` and has no Provider admin fallback.",
			namespace, project, code, vcfatypes.DataServicePolicyBindingName)
	default:
		return fmt.Sprintf("could not read the DataServicePolicyBinding `%s` in VCF context %s/%s: %s",
			vcfatypes.DataServicePolicyBindingName, project, namespace, err)
	}
}
