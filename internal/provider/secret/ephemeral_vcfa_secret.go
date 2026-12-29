// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package secret

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/common"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/helpers"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/vcfa"
)

var (
	_ ephemeral.EphemeralResource              = (*vcfaSecretEphemeralResource)(nil)
	_ ephemeral.EphemeralResourceWithConfigure = (*vcfaSecretEphemeralResource)(nil)
)

type vcfaSecretEphemeralResource struct {
	tmClient *vcfa.VCDClient
}

// NewVcfaSecretEphemeralResource returns the vcfa_secret ephemeral resource.
func NewVcfaSecretEphemeralResource() ephemeral.EphemeralResource {
	return &vcfaSecretEphemeralResource{}
}

func (e *vcfaSecretEphemeralResource) Metadata(_ context.Context, req ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_secret"
}

func (e *vcfaSecretEphemeralResource) Schema(_ context.Context, _ ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads a Secret in a Supervisor Namespace, within the permissions of the login. Its values are ephemeral: " +
			"they can go to write-only arguments, provider configuration, other ephemeral resources and locals, never to state or a root output. " +
			"Requires Terraform 1.11 or OpenTofu 1.11 or later.",
		Attributes: map[string]schema.Attribute{
			"context": common.VcfContextEphemeralSchema,
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the Secret",
			},
			"data": schema.MapAttribute{
				Computed:    true,
				Sensitive:   true,
				ElementType: types.StringType,
				Description: "Data of the Secret, each value decoded from base64",
			},
			"type": schema.StringAttribute{
				Computed:    true,
				Description: "Type of the Secret",
			},
		},
	}
}

func (e *vcfaSecretEphemeralResource) Configure(_ context.Context, req ephemeral.ConfigureRequest, resp *ephemeral.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	tmClient, err := helpers.GetTmClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("error retrieving TM client from provider data", err.Error())
		return
	}
	e.tmClient = tmClient
}

func (e *vcfaSecretEphemeralResource) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	var model vcfaSecretEphemeralModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	vcfContext := common.ExtractVcfContext(ctx, model.Context, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	project := vcfContext.Project.ValueString()
	namespace := vcfContext.Namespace.ValueString()
	name := model.Name.ValueString()
	summary := fmt.Sprintf("error reading %s %s", labelSecret, name)

	k8sClient, err := kubernetes.NewCheckedClient(e.tmClient, project, namespace)
	if err != nil {
		resp.Diagnostics.AddError(summary, err.Error())
		return
	}
	defer func() { resp.Diagnostics.Append(k8sClient.FlushWarnings()...) }()

	secret, err := k8sClient.ReadSecret(ctx, namespace, name)
	switch {
	case apierrors.IsNotFound(err):
		resp.Diagnostics.AddError(summary, fmt.Sprintf("%s `%s` not found in Supervisor Namespace `%s`", labelSecret, name, namespace))
		return
	case apierrors.IsForbidden(err):
		resp.Diagnostics.AddError(summary, fmt.Sprintf("%s `%s` in Supervisor Namespace `%s` is not readable with this login", labelSecret, name, namespace))
		return
	case err != nil:
		resp.Diagnostics.AddError(summary, fmt.Sprintf("could not read %s %s in VCF context %s/%s: %s", labelSecret, name, project, namespace, err))
		return
	}

	data, err := decodeSecretData(secret.Data)
	if err != nil {
		resp.Diagnostics.AddError(summary, fmt.Sprintf("%s `%s` in Supervisor Namespace `%s`: %s", labelSecret, name, namespace, err))
		return
	}

	dataValue, diags := types.MapValueFrom(ctx, types.StringType, data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Data = dataValue
	model.Type = types.StringValue(string(secret.Type))
	resp.Diagnostics.Append(resp.Result.Set(ctx, &model)...)
}
