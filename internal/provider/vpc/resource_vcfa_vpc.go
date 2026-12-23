// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vpc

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
	_ resource.Resource                = (*vcfaVpcResource)(nil)
	_ resource.ResourceWithConfigure   = (*vcfaVpcResource)(nil)
	_ resource.ResourceWithImportState = (*vcfaVpcResource)(nil)
	_ resource.ResourceWithModifyPlan  = (*vcfaVpcResource)(nil)
)

type vcfaVpcResource struct {
	tmClient *vcfa.VCDClient
}

func NewVcfaVpcResource() resource.Resource {
	return &vcfaVpcResource{}
}

func (r *vcfaVpcResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vpc"
}

func (r *vcfaVpcResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// ModifyPlan keeps the computed attributes of the state when the change does not affect them, so that the plan
// of an update of just the description does not show them as known after apply.
func (r *vcfaVpcResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var plan, state vcfaVpcResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !plan.PrivateIPs.Equal(state.PrivateIPs) ||
		!plan.IPQuotas.Equal(state.IPQuotas) ||
		!plan.LoadBalancerEnabled.Equal(state.LoadBalancerEnabled) ||
		!plan.VpcConnectivityProfileName.Equal(state.VpcConnectivityProfileName) {
		return
	}

	plan.IPBlockUsage = state.IPBlockUsage
	plan.IPQuotaUsage = state.IPQuotaUsage
	if state.Realized.ValueBool() && plan.WaitForRealized.ValueBool() {
		plan.Realized = state.Realized
	}
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

func (r *vcfaVpcResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan vcfaVpcResourceModel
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
			fmt.Sprintf("error creating %s %s", vcfatypes.LabelVpc, name),
			fmt.Sprintf("error creating Kubernetes client for the CCI endpoint: %s", err),
		)
		return
	}
	defer func() { resp.Diagnostics.Append(kubernetesClient.FlushWarnings()...) }()

	vpc := buildVpc(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	var created vcfatypes.Vpc
	if err := kubernetesClient.CreateClusterScopedResourceRetrying(ctx, vcfatypes.GetVpcGVR(), &vpc, &created, createTimeout); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error creating %s %s", vcfatypes.LabelVpc, name),
			fmt.Sprintf("could not create %s %s: %s", vcfatypes.LabelVpc, name, err.Error()),
		)
		return
	}

	if profile := plan.VpcConnectivityProfileName; !profile.IsNull() && !profile.IsUnknown() {
		if err := applyVpcAttachment(ctx, kubernetesClient, name, plan.RegionName.ValueString(), profile.ValueString(), plan.WaitForRealized.ValueBool(), createTimeout); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("error attaching %s %s to %s", vcfatypes.LabelVpc, name, profile.ValueString()),
				err.Error(),
			)
		}
	} else if err := deleteVpcAttachments(ctx, kubernetesClient, name); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("error detaching %s %s from its VPC Connectivity Profile", vcfatypes.LabelVpc, name), err.Error())
	}

	if plan.WaitForRealized.ValueBool() {
		if err := kubernetesClient.WaitForClusterScopedCondition(ctx, vcfatypes.GetVpcGVR(), name, vcfatypes.LabelVpc, vcfatypes.VpcConditionRealized, createTimeout); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("%s %s created but not yet realized", vcfatypes.LabelVpc, name),
				err.Error(),
			)
		} else if err := kubernetesClient.ReadClusterScopedResource(ctx, name, vcfatypes.GetVpcGVR(), &created); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("error reading %s %s", vcfatypes.LabelVpc, name),
				fmt.Sprintf("could not read %s %s after it was realized: %s", vcfatypes.LabelVpc, name, err.Error()),
			)
		}
	}

	mapVpcToResourceModel(ctx, &created, &plan, &resp.Diagnostics)
	profileName, err := readVpcConnectivityProfileName(ctx, kubernetesClient, name)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("error reading %s %s", vcfatypes.LabelVpc, name), err.Error())
		return
	}
	mapVpcConnectivityProfileName(profileName, &plan)
	limitState, usage := readVpcStates(ctx, kubernetesClient, name, &resp.Diagnostics)
	mapVpcStatesToResourceModel(ctx, limitState, usage, &plan, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *vcfaVpcResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state vcfaVpcResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := state.Name.ValueString()
	kubernetesClient, err := kubernetes.NewClient(r.tmClient, "", "")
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
		if apierrors.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("error reading %s %s", vcfatypes.LabelVpc, name),
			fmt.Sprintf("could not read %s %s: %s", vcfatypes.LabelVpc, name, err.Error()),
		)
		return
	}

	mapVpcToResourceModel(ctx, &vpc, &state, &resp.Diagnostics)
	profileName, err := readVpcConnectivityProfileName(ctx, kubernetesClient, name)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("error reading %s %s", vcfatypes.LabelVpc, name), err.Error())
		return
	}
	mapVpcConnectivityProfileName(profileName, &state)
	limitState, usage := readVpcStates(ctx, kubernetesClient, name, &resp.Diagnostics)
	mapVpcStatesToResourceModel(ctx, limitState, usage, &state, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *vcfaVpcResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan vcfaVpcResourceModel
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
			fmt.Sprintf("error updating %s %s", vcfatypes.LabelVpc, name),
			fmt.Sprintf("error creating Kubernetes client for the CCI endpoint: %s", err),
		)
		return
	}
	defer func() { resp.Diagnostics.Append(kubernetesClient.FlushWarnings()...) }()

	vpc := buildVpc(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	gvr := vcfatypes.GetVpcGVR()
	var live, updated vcfatypes.Vpc
	if err := kubernetesClient.ReadClusterScopedResource(ctx, name, gvr, &live); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error updating %s %s", vcfatypes.LabelVpc, name),
			fmt.Sprintf("could not read %s %s: %s", vcfatypes.LabelVpc, name, err.Error()),
		)
		return
	}
	vpc.ResourceVersion = live.ResourceVersion
	if err := kubernetesClient.UpdateClusterScopedResource(ctx, gvr, &vpc, &updated, false); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error updating %s %s", vcfatypes.LabelVpc, name),
			fmt.Sprintf("could not update %s %s: %s", vcfatypes.LabelVpc, name, err.Error()),
		)
		return
	}

	if profile := plan.VpcConnectivityProfileName; !profile.IsNull() && !profile.IsUnknown() {
		if err := applyVpcAttachment(ctx, kubernetesClient, name, plan.RegionName.ValueString(), profile.ValueString(), plan.WaitForRealized.ValueBool(), updateTimeout); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("error attaching %s %s to %s", vcfatypes.LabelVpc, name, profile.ValueString()),
				err.Error(),
			)
		}
	} else if err := deleteVpcAttachments(ctx, kubernetesClient, name); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("error detaching %s %s from its VPC Connectivity Profile", vcfatypes.LabelVpc, name), err.Error())
	}

	if plan.WaitForRealized.ValueBool() {
		if err := kubernetesClient.WaitForClusterScopedCondition(ctx, vcfatypes.GetVpcGVR(), name, vcfatypes.LabelVpc, vcfatypes.VpcConditionRealized, updateTimeout); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("%s %s updated but not yet realized", vcfatypes.LabelVpc, name),
				err.Error(),
			)
		} else if err := kubernetesClient.ReadClusterScopedResource(ctx, name, vcfatypes.GetVpcGVR(), &updated); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("error reading %s %s", vcfatypes.LabelVpc, name),
				fmt.Sprintf("could not read %s %s after it was realized: %s", vcfatypes.LabelVpc, name, err.Error()),
			)
		}
	}

	planned := plan
	mapVpcToResourceModel(ctx, &updated, &plan, &resp.Diagnostics)
	profileName, err := readVpcConnectivityProfileName(ctx, kubernetesClient, name)
	if err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("error reading %s %s", vcfatypes.LabelVpc, name), err.Error())
		return
	}
	mapVpcConnectivityProfileName(profileName, &plan)
	limitState, usage := readVpcStates(ctx, kubernetesClient, name, &resp.Diagnostics)
	mapVpcStatesToResourceModel(ctx, limitState, usage, &plan, &resp.Diagnostics)
	// The values planned as known are kept, as they can change between the plan and the apply. The next
	// refresh reads the actual ones
	if !planned.IPBlockUsage.IsUnknown() {
		plan.IPBlockUsage = planned.IPBlockUsage
	}
	if !planned.IPQuotaUsage.IsUnknown() {
		plan.IPQuotaUsage = planned.IPQuotaUsage
	}
	if !planned.Realized.IsUnknown() {
		plan.Realized = planned.Realized
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *vcfaVpcResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state vcfaVpcResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := state.Name.ValueString()
	kubernetesClient, err := kubernetes.NewClient(r.tmClient, "", "")
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error deleting %s %s", vcfatypes.LabelVpc, name),
			fmt.Sprintf("error creating Kubernetes client for the CCI endpoint: %s", err),
		)
		return
	}
	defer func() { resp.Diagnostics.Append(kubernetesClient.FlushWarnings()...) }()

	if err := deleteVpcAttachments(ctx, kubernetesClient, name); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("error deleting %s %s", vcfatypes.LabelVpc, name), err.Error())
		return
	}
	if err := kubernetesClient.DeleteClusterScopedResource(ctx, name, vcfatypes.GetVpcGVR(), false); err != nil && !apierrors.IsNotFound(err) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error deleting %s %s", vcfatypes.LabelVpc, name),
			fmt.Sprintf("could not delete %s %s: %s", vcfatypes.LabelVpc, name, err.Error()),
		)
	}
}

func (r *vcfaVpcResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), req.ID)...)
	// Not read from the API: the default applies to the imported resource, so the next plan has no changes
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("wait_for_realized"), true)...)
}
