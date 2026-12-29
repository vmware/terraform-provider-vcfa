// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package secret

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/common"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/helpers"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/vcfa"
)

var (
	// deleteTimeout is how long Delete polls until the Secret is gone. Fake-backed tests shorten it.
	deleteTimeout = time.Minute
	// deletePollInterval is the time between two reads while Delete polls.
	deletePollInterval = 2 * time.Second
)

var (
	_ resource.Resource                = (*vcfaSecretResource)(nil)
	_ resource.ResourceWithConfigure   = (*vcfaSecretResource)(nil)
	_ resource.ResourceWithImportState = (*vcfaSecretResource)(nil)
)

type vcfaSecretResource struct {
	tmClient *vcfa.VCDClient
}

// NewVcfaSecretResource returns the vcfa_secret resource.
func NewVcfaSecretResource() resource.Resource {
	return &vcfaSecretResource{}
}

func (r *vcfaSecretResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_secret"
}

func (r *vcfaSecretResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	tmClient, err := helpers.GetTmClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("error retrieving TM client from provider data", err.Error())
		return
	}
	r.tmClient = tmClient
}

// newClient returns a client for the Supervisor Namespace, after checking that the login can be
// used with the Kubernetes API.
func newClient(tmClient *vcfa.VCDClient, project, namespace string) (*kubernetes.Client, error) {
	if err := kubernetes.CheckKubernetesLogin(tmClient); err != nil {
		return nil, err
	}
	k8sClient, err := kubernetes.NewClient(tmClient, project, namespace)
	if err != nil {
		return nil, fmt.Errorf("error creating Kubernetes client for VCF context %s/%s: %w", project, namespace, err)
	}
	return k8sClient, nil
}

// configData reads data_wo from the configuration: write-only values are never in the plan.
func configData(ctx context.Context, config vcfaSecretResourceModel, diags *diag.Diagnostics) map[string]string {
	data := map[string]string{}
	if config.DataWO.IsNull() || config.DataWO.IsUnknown() {
		return data
	}
	diags.Append(config.DataWO.ElementsAs(ctx, &data, false)...)
	return data
}

func (r *vcfaSecretResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config vcfaSecretResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	vcfContext := common.ExtractVcfContext(ctx, plan.Context, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	project := vcfContext.Project.ValueString()
	namespace := vcfContext.Namespace.ValueString()
	name := plan.Name.ValueString()
	summary := fmt.Sprintf("error creating %s %s", labelSecret, name)

	data := configData(ctx, config, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	k8sClient, err := newClient(r.tmClient, project, namespace)
	if err != nil {
		resp.Diagnostics.AddError(summary, err.Error())
		return
	}
	defer func() { resp.Diagnostics.Append(k8sClient.FlushWarnings()...) }()

	created, err := k8sClient.CreateSecret(ctx, namespace, &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		Type:       corev1.SecretTypeOpaque,
		Data:       encodeSecretData(data),
	})
	if err != nil {
		if apierrors.IsAlreadyExists(err) {
			resp.Diagnostics.AddError(summary, fmt.Sprintf("%s %s already exists in Supervisor Namespace %s of Project %s: import it to manage it with Terraform",
				labelSecret, name, namespace, project))
			return
		}
		resp.Diagnostics.AddError(summary, fmt.Sprintf("could not create %s %s in VCF context %s/%s: %s", labelSecret, name, project, namespace, err))
		return
	}

	plan.ID = types.StringValue(secretID(project, namespace, name, vcfa.ImportSeparator))
	plan.UID = types.StringValue(string(created.UID))
	plan.DataWO = types.MapNull(types.StringType)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *vcfaSecretResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state vcfaSecretResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	vcfContext := common.ExtractVcfContext(ctx, state.Context, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	project := vcfContext.Project.ValueString()
	namespace := vcfContext.Namespace.ValueString()
	name := state.Name.ValueString()
	summary := fmt.Sprintf("error reading %s %s", labelSecret, name)

	k8sClient, err := newClient(r.tmClient, project, namespace)
	if err != nil {
		resp.Diagnostics.AddError(summary, err.Error())
		return
	}
	defer func() { resp.Diagnostics.Append(k8sClient.FlushWarnings()...) }()

	// Refresh checks only that the Secret exists with the stored UID. Its data is never read
	// into the state.
	secret, err := k8sClient.ReadSecret(ctx, namespace, name)
	if err != nil {
		if apierrors.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(summary, fmt.Sprintf("could not read %s %s in VCF context %s/%s: %s", labelSecret, name, project, namespace, err))
		return
	}
	if uid := state.UID.ValueString(); uid != "" && uid != string(secret.UID) {
		// Another object now has the name: the Secret Terraform created is gone.
		resp.State.RemoveResource(ctx)
		return
	}

	state.ID = types.StringValue(secretID(project, namespace, name, vcfa.ImportSeparator))
	state.UID = types.StringValue(string(secret.UID))
	state.DataWO = types.MapNull(types.StringType)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *vcfaSecretResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state, config vcfaSecretResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	vcfContext := common.ExtractVcfContext(ctx, plan.Context, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	project := vcfContext.Project.ValueString()
	namespace := vcfContext.Namespace.ValueString()
	name := plan.Name.ValueString()
	summary := fmt.Sprintf("error updating %s %s", labelSecret, name)

	// data_wo_version is the only argument that changes in place. Data is sent only when it changes.
	if !plan.DataWOVersion.Equal(state.DataWOVersion) {
		data := configData(ctx, config, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}

		k8sClient, err := newClient(r.tmClient, project, namespace)
		if err != nil {
			resp.Diagnostics.AddError(summary, err.Error())
			return
		}
		defer func() { resp.Diagnostics.Append(k8sClient.FlushWarnings()...) }()

		// The keys on the server come from a read just before the patch, so that every key not in
		// data_wo is removed.
		current, err := k8sClient.ReadSecret(ctx, namespace, name)
		if err != nil {
			resp.Diagnostics.AddError(summary, fmt.Sprintf("could not read %s %s in VCF context %s/%s: %s", labelSecret, name, project, namespace, err))
			return
		}
		patch, err := buildDataPatch(data, keysOf(current.Data))
		if err != nil {
			resp.Diagnostics.AddError(summary, err.Error())
			return
		}
		if _, err := k8sClient.PatchSecret(ctx, namespace, name, patch); err != nil {
			resp.Diagnostics.AddError(summary, fmt.Sprintf("could not update the data of %s %s in VCF context %s/%s: %s", labelSecret, name, project, namespace, err))
			return
		}
	}

	plan.ID = state.ID
	plan.UID = state.UID
	plan.DataWO = types.MapNull(types.StringType)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *vcfaSecretResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state vcfaSecretResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	vcfContext := common.ExtractVcfContext(ctx, state.Context, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	project := vcfContext.Project.ValueString()
	namespace := vcfContext.Namespace.ValueString()
	name := state.Name.ValueString()
	summary := fmt.Sprintf("error deleting %s %s", labelSecret, name)

	k8sClient, err := newClient(r.tmClient, project, namespace)
	if err != nil {
		resp.Diagnostics.AddError(summary, err.Error())
		return
	}
	defer func() { resp.Diagnostics.Append(k8sClient.FlushWarnings()...) }()

	if err := k8sClient.DeleteSecret(ctx, namespace, name); err != nil {
		if apierrors.IsNotFound(err) {
			return
		}
		resp.Diagnostics.AddError(summary, fmt.Sprintf("could not delete %s %s in VCF context %s/%s: %s", labelSecret, name, project, namespace, err))
		return
	}

	// Poll at a fixed interval until the Secret is gone. Finalizers are never removed.
	if err := waitUntilSecretGone(ctx, k8sClient, namespace, name); err != nil {
		resp.Diagnostics.AddError(summary, fmt.Sprintf("%s %s in VCF context %s/%s was not deleted within %s: %s", labelSecret, name, project, namespace, deleteTimeout, err))
	}
}

// waitUntilSecretGone reads the Secret every deletePollInterval until it is not found, an error
// other than not found occurs, or deleteTimeout passes.
func waitUntilSecretGone(ctx context.Context, k8sClient *kubernetes.Client, namespace, name string) error {
	ctx, cancel := context.WithTimeout(ctx, deleteTimeout)
	defer cancel()
	ticker := time.NewTicker(deletePollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("%s %s still exists", labelSecret, name)
		case <-ticker.C:
		}
		_, err := k8sClient.ReadSecret(ctx, namespace, name)
		if apierrors.IsNotFound(err) {
			return nil
		}
		if err != nil {
			if ctx.Err() != nil {
				return fmt.Errorf("%s %s still exists", labelSecret, name)
			}
			return err
		}
	}
}

func (r *vcfaSecretResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	project, namespace, name, err := parseSecretID(req.ID, vcfa.ImportSeparator)
	if err != nil {
		resp.Diagnostics.AddError("invalid import ID", err.Error())
		return
	}

	// data_wo stays null after import: the next apply with a raised data_wo_version writes the data.
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("context").AtName("project"), project)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("context").AtName("namespace"), namespace)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
}
