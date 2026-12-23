// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package transitgateway

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/helpers"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
	"github.com/vmware/terraform-provider-vcfa/vcfa"
)

var (
	_ resource.Resource                = (*vcfaTransitGatewayResource)(nil)
	_ resource.ResourceWithConfigure   = (*vcfaTransitGatewayResource)(nil)
	_ resource.ResourceWithImportState = (*vcfaTransitGatewayResource)(nil)
	_ resource.ResourceWithModifyPlan  = (*vcfaTransitGatewayResource)(nil)
)

type vcfaTransitGatewayResource struct {
	tmClient *vcfa.VCDClient
}

func NewVcfaTransitGatewayResource() resource.Resource {
	return &vcfaTransitGatewayResource{}
}

func (r *vcfaTransitGatewayResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_transit_gateway"
}

func (r *vcfaTransitGatewayResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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
func (r *vcfaTransitGatewayResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var plan, state vcfaTransitGatewayResourceModel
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

func (r *vcfaTransitGatewayResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan vcfaTransitGatewayResourceModel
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
			fmt.Sprintf("error creating %s %s", vcfatypes.LabelTransitGateway, name),
			fmt.Sprintf("error creating Kubernetes client for the CCI endpoint: %s", err),
		)
		return
	}
	defer func() { resp.Diagnostics.Append(kubernetesClient.FlushWarnings()...) }()

	gateway := buildTransitGateway(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	var created vcfatypes.TransitGateway
	if err := kubernetesClient.CreateClusterScopedResourceRetrying(ctx, vcfatypes.GetTransitGatewayGVR(), &gateway, &created, createTimeout); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error creating %s %s", vcfatypes.LabelTransitGateway, name),
			fmt.Sprintf("could not create %s %s: %s", vcfatypes.LabelTransitGateway, name, err.Error()),
		)
		return
	}

	// A Transit Gateway whose external connections could not be attached is rolled back, rather than left half-created.
	desired := buildTransitGatewayAttachments(ctx, &plan, &resp.Diagnostics)
	if err := applyTransitGatewayAttachments(ctx, kubernetesClient, name, desired); err != nil {
		detail := err.Error()
		if delErr := deleteTransitGatewayAttachments(ctx, kubernetesClient, name); delErr != nil {
			detail += fmt.Sprintf("\n\nThe external connection attachments could not be removed, delete them manually: %s", delErr)
		}
		if delErr := kubernetesClient.DeleteClusterScopedResource(ctx, name, vcfatypes.GetTransitGatewayGVR(), false); delErr != nil && !apierrors.IsNotFound(delErr) {
			detail += fmt.Sprintf("\n\nThe %s could not be removed, delete it manually: %s", vcfatypes.LabelTransitGateway, delErr)
		}
		resp.Diagnostics.AddError(fmt.Sprintf("error creating %s %s", vcfatypes.LabelTransitGateway, name), detail)
		return
	}

	if plan.WaitForRealized.ValueBool() {
		if err := waitForTransitGatewayRealized(ctx, kubernetesClient, name, desired, createTimeout); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("%s %s created but not yet realized", vcfatypes.LabelTransitGateway, name),
				err.Error(),
			)
		} else if err := kubernetesClient.ReadClusterScopedResource(ctx, name, vcfatypes.GetTransitGatewayGVR(), &created); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("error reading %s %s", vcfatypes.LabelTransitGateway, name),
				fmt.Sprintf("could not read %s %s after it was realized: %s", vcfatypes.LabelTransitGateway, name, err.Error()),
			)
		}
	}

	attachments, err := listTransitGatewayAttachments(ctx, kubernetesClient, name)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error creating %s %s", vcfatypes.LabelTransitGateway, name),
			fmt.Sprintf("could not read the external connections of %s %s: %s", vcfatypes.LabelTransitGateway, name, err.Error()),
		)
		return
	}

	mapTransitGatewayToResourceModel(ctx, &created, &plan, &resp.Diagnostics)
	mapTransitGatewayAttachmentsToResourceModel(ctx, name, attachments, &plan, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *vcfaTransitGatewayResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state vcfaTransitGatewayResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := state.Name.ValueString()
	kubernetesClient, err := kubernetes.NewClient(r.tmClient, "", "")
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error reading %s %s", vcfatypes.LabelTransitGateway, name),
			fmt.Sprintf("error creating Kubernetes client for the CCI endpoint: %s", err),
		)
		return
	}
	defer func() { resp.Diagnostics.Append(kubernetesClient.FlushWarnings()...) }()

	var gateway vcfatypes.TransitGateway
	if err := kubernetesClient.ReadClusterScopedResource(ctx, name, vcfatypes.GetTransitGatewayGVR(), &gateway); err != nil {
		if apierrors.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			fmt.Sprintf("error reading %s %s", vcfatypes.LabelTransitGateway, name),
			fmt.Sprintf("could not read %s %s: %s", vcfatypes.LabelTransitGateway, name, err.Error()),
		)
		return
	}

	attachments, err := listTransitGatewayAttachments(ctx, kubernetesClient, name)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error reading %s %s", vcfatypes.LabelTransitGateway, name),
			fmt.Sprintf("could not read the external connections of %s %s: %s", vcfatypes.LabelTransitGateway, name, err.Error()),
		)
		return
	}

	mapTransitGatewayToResourceModel(ctx, &gateway, &state, &resp.Diagnostics)
	mapTransitGatewayAttachmentsToResourceModel(ctx, name, attachments, &state, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *vcfaTransitGatewayResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan vcfaTransitGatewayResourceModel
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
			fmt.Sprintf("error updating %s %s", vcfatypes.LabelTransitGateway, name),
			fmt.Sprintf("error creating Kubernetes client for the CCI endpoint: %s", err),
		)
		return
	}
	defer func() { resp.Diagnostics.Append(kubernetesClient.FlushWarnings()...) }()

	gateway := buildTransitGateway(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	gvr := vcfatypes.GetTransitGatewayGVR()
	var existing, updated vcfatypes.TransitGateway
	if err := kubernetesClient.ReadClusterScopedResource(ctx, name, gvr, &existing); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error updating %s %s", vcfatypes.LabelTransitGateway, name),
			fmt.Sprintf("could not read %s %s: %s", vcfatypes.LabelTransitGateway, name, err.Error()),
		)
		return
	}
	gateway.ResourceVersion = existing.ResourceVersion
	if err := kubernetesClient.UpdateClusterScopedResource(ctx, gvr, &gateway, &updated, false); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error updating %s %s", vcfatypes.LabelTransitGateway, name),
			fmt.Sprintf("could not update %s %s: %s", vcfatypes.LabelTransitGateway, name, err.Error()),
		)
		return
	}

	desired := buildTransitGatewayAttachments(ctx, &plan, &resp.Diagnostics)
	if err := applyTransitGatewayAttachments(ctx, kubernetesClient, name, desired); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("error updating %s %s", vcfatypes.LabelTransitGateway, name), err.Error())
		return
	}

	if plan.WaitForRealized.ValueBool() {
		if err := waitForTransitGatewayRealized(ctx, kubernetesClient, name, desired, updateTimeout); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("%s %s updated but not yet realized", vcfatypes.LabelTransitGateway, name),
				err.Error(),
			)
		} else if err := kubernetesClient.ReadClusterScopedResource(ctx, name, vcfatypes.GetTransitGatewayGVR(), &updated); err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("error reading %s %s", vcfatypes.LabelTransitGateway, name),
				fmt.Sprintf("could not read %s %s after it was realized: %s", vcfatypes.LabelTransitGateway, name, err.Error()),
			)
		}
	}

	attachments, err := listTransitGatewayAttachments(ctx, kubernetesClient, name)
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error updating %s %s", vcfatypes.LabelTransitGateway, name),
			fmt.Sprintf("could not read the external connections of %s %s: %s", vcfatypes.LabelTransitGateway, name, err.Error()),
		)
		return
	}

	planned := plan
	mapTransitGatewayToResourceModel(ctx, &updated, &plan, &resp.Diagnostics)
	mapTransitGatewayAttachmentsToResourceModel(ctx, name, attachments, &plan, &resp.Diagnostics)
	// The planned value is kept, as it is what the plan showed. The next refresh reads the actual one
	if !planned.Realized.IsUnknown() {
		plan.Realized = planned.Realized
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *vcfaTransitGatewayResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state vcfaTransitGatewayResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := state.Name.ValueString()
	kubernetesClient, err := kubernetes.NewClient(r.tmClient, "", "")
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error deleting %s %s", vcfatypes.LabelTransitGateway, name),
			fmt.Sprintf("error creating Kubernetes client for the CCI endpoint: %s", err),
		)
		return
	}
	defer func() { resp.Diagnostics.Append(kubernetesClient.FlushWarnings()...) }()

	// The attachments of the external connections go first, as they depend on the Transit Gateway.
	if err := deleteTransitGatewayAttachments(ctx, kubernetesClient, name); err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error deleting %s %s", vcfatypes.LabelTransitGateway, name),
			err.Error(),
		)
		return
	}

	if err := kubernetesClient.DeleteClusterScopedResource(ctx, name, vcfatypes.GetTransitGatewayGVR(), false); err != nil && !apierrors.IsNotFound(err) {
		resp.Diagnostics.AddError(
			fmt.Sprintf("error deleting %s %s", vcfatypes.LabelTransitGateway, name),
			fmt.Sprintf("could not delete %s %s: %s", vcfatypes.LabelTransitGateway, name, err.Error()),
		)
	}
}

func (r *vcfaTransitGatewayResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), req.ID)...)
	// Not read from the API: the default applies to the imported resource, so the next plan has no changes
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("wait_for_realized"), true)...)
}

// waitForTransitGatewayRealized waits until the Transit Gateway and its attachments are realized.
func waitForTransitGatewayRealized(ctx context.Context, client *kubernetes.Client, gatewayName string, attachments map[string]vcfatypes.TgwAttachment, timeout time.Duration) error {
	if err := client.WaitForClusterScopedCondition(ctx, vcfatypes.GetTransitGatewayGVR(), gatewayName, vcfatypes.LabelTransitGateway, vcfatypes.TransitGatewayConditionRealized, timeout); err != nil {
		return err
	}

	for _, a := range attachments {
		if err := client.WaitForClusterScopedCondition(ctx, vcfatypes.GetTgwAttachmentGVR(), a.Name, vcfatypes.LabelTransitGatewayAttachment, vcfatypes.TgwAttachmentConditionRealized, timeout); err != nil {
			return err
		}
	}

	return nil
}
