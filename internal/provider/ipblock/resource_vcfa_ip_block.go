// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package ipblock

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/helpers"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
	"github.com/vmware/terraform-provider-vcfa/vcfa"
)

var (
	_ resource.Resource                = (*vcfaIpBlockResource)(nil)
	_ resource.ResourceWithConfigure   = (*vcfaIpBlockResource)(nil)
	_ resource.ResourceWithImportState = (*vcfaIpBlockResource)(nil)
	_ resource.ResourceWithModifyPlan  = (*vcfaIpBlockResource)(nil)
)

type vcfaIpBlockResource struct {
	tmClient *vcfa.VCDClient
}

func NewVcfaIpBlockResource() resource.Resource {
	return &vcfaIpBlockResource{}
}

func (r *vcfaIpBlockResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ip_block"
}

func (r *vcfaIpBlockResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// ModifyPlan keeps the realized attribute of the state, as it is true again once an update with
// wait_for_realized finishes, so the plan does not show it as known after apply.
func (r *vcfaIpBlockResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var plan, state vcfaIpBlockResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if state.Realized.ValueBool() && plan.WaitForRealized.ValueBool() {
		plan.Realized = state.Realized
		resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
	}
}

func (r *vcfaIpBlockResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan vcfaIpBlockResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := plan.Name.ValueString()

	createTimeout, timeoutDiags := plan.Timeouts.Create(ctx, kubernetes.DefaultConditionTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	kubernetesClient, err := kubernetes.NewClient(r.tmClient, "", "")
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error creating %s %s", vcfatypes.LabelIpBlock, name),
			fmt.Sprintf("error creating Kubernetes client for the CCI endpoint: %s", err),
		)
		return
	}
	defer func() { resp.Diagnostics.Append(kubernetesClient.FlushWarnings()...) }()

	ipBlock := buildIpBlock(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	var created vcfatypes.IpBlock
	if err := kubernetesClient.CreateClusterScopedResourceRetrying(ctx, vcfatypes.GetIpBlockGVR(), &ipBlock, &created, createTimeout); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error creating %s %s", vcfatypes.LabelIpBlock, name),
			fmt.Sprintf("could not create %s %s: %s", vcfatypes.LabelIpBlock, name, err.Error()),
		)
		return
	}

	if plan.WaitForRealized.ValueBool() {
		if err := kubernetesClient.WaitForClusterScopedCondition(ctx, vcfatypes.GetIpBlockGVR(), name, vcfatypes.LabelIpBlock, vcfatypes.IpBlockConditionRealized, createTimeout); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("%s %s created but not yet realized", vcfatypes.LabelIpBlock, name),
				err.Error(),
			)
		} else if err := kubernetesClient.ReadClusterScopedResource(ctx, name, vcfatypes.GetIpBlockGVR(), &created); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("error reading %s %s", vcfatypes.LabelIpBlock, name),
				fmt.Sprintf("could not read %s %s after it was realized: %s", vcfatypes.LabelIpBlock, name, err.Error()),
			)
		}
	}

	mapIpBlockToResourceModel(ctx, &created, &plan, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *vcfaIpBlockResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state vcfaIpBlockResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := state.Name.ValueString()
	kubernetesClient, err := kubernetes.NewClient(r.tmClient, "", "")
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
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("error reading %s %s", vcfatypes.LabelIpBlock, name),
			fmt.Sprintf("could not read %s %s: %s", vcfatypes.LabelIpBlock, name, err.Error()),
		)
		return
	}

	mapIpBlockToResourceModel(ctx, &ipBlock, &state, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *vcfaIpBlockResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan vcfaIpBlockResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := plan.Name.ValueString()

	updateTimeout, timeoutDiags := plan.Timeouts.Update(ctx, kubernetes.DefaultConditionTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	kubernetesClient, err := kubernetes.NewClient(r.tmClient, "", "")
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error updating %s %s", vcfatypes.LabelIpBlock, name),
			fmt.Sprintf("error creating Kubernetes client for the CCI endpoint: %s", err),
		)
		return
	}
	defer func() { resp.Diagnostics.Append(kubernetesClient.FlushWarnings()...) }()

	ipBlock := buildIpBlock(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	gvr := vcfatypes.GetIpBlockGVR()
	var live, updated vcfatypes.IpBlock
	if err := kubernetesClient.ReadClusterScopedResource(ctx, name, gvr, &live); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error updating %s %s", vcfatypes.LabelIpBlock, name),
			fmt.Sprintf("could not read %s %s: %s", vcfatypes.LabelIpBlock, name, err.Error()),
		)
		return
	}
	ipBlock.ResourceVersion = live.ResourceVersion
	if err := kubernetesClient.UpdateClusterScopedResource(ctx, gvr, &ipBlock, &updated, false); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error updating %s %s", vcfatypes.LabelIpBlock, name),
			fmt.Sprintf("could not update %s %s: %s", vcfatypes.LabelIpBlock, name, err.Error()),
		)
		return
	}

	if plan.WaitForRealized.ValueBool() {
		if err := kubernetesClient.WaitForClusterScopedCondition(ctx, vcfatypes.GetIpBlockGVR(), name, vcfatypes.LabelIpBlock, vcfatypes.IpBlockConditionRealized, updateTimeout); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("%s %s updated but not yet realized", vcfatypes.LabelIpBlock, name),
				err.Error(),
			)
		} else if err := kubernetesClient.ReadClusterScopedResource(ctx, name, vcfatypes.GetIpBlockGVR(), &updated); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("error reading %s %s", vcfatypes.LabelIpBlock, name),
				fmt.Sprintf("could not read %s %s after it was realized: %s", vcfatypes.LabelIpBlock, name, err.Error()),
			)
		}
	}

	planned := plan
	mapIpBlockToResourceModel(ctx, &updated, &plan, &resp.Diagnostics)
	// The planned value is kept, as it is what the plan showed. The next refresh reads the actual one
	if !planned.Realized.IsUnknown() {
		plan.Realized = planned.Realized
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *vcfaIpBlockResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state vcfaIpBlockResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := state.Name.ValueString()
	kubernetesClient, err := kubernetes.NewClient(r.tmClient, "", "")
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error deleting %s %s", vcfatypes.LabelIpBlock, name),
			fmt.Sprintf("error creating Kubernetes client for the CCI endpoint: %s", err),
		)
		return
	}
	defer func() { resp.Diagnostics.Append(kubernetesClient.FlushWarnings()...) }()

	if err := kubernetesClient.DeleteClusterScopedResource(ctx, name, vcfatypes.GetIpBlockGVR(), false); err != nil && !apierrors.IsNotFound(err) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error deleting %s %s", vcfatypes.LabelIpBlock, name),
			fmt.Sprintf("could not delete %s %s: %s", vcfatypes.LabelIpBlock, name, err.Error()),
		)
	}
}

func (r *vcfaIpBlockResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), req.ID)...)
	// Not read from the API: the default applies to the imported resource, so the next plan has no changes
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("wait_for_realized"), true)...)
}
