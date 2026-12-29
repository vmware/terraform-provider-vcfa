// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/common"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/helpers"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
	"github.com/vmware/terraform-provider-vcfa/vcfa"
)

var (
	// pollInterval is the time between two reads while waiting. Tests shorten it.
	pollInterval = 5 * time.Second

	defaultCreateTimeout = 30 * time.Minute
	defaultUpdateTimeout = 30 * time.Minute
	defaultDeleteTimeout = 15 * time.Minute
)

const (
	// privateImportKey marks, in private state, the Read that follows an import.
	privateImportKey = "imported"

	labelVM      = vcfatypes.LabelVirtualMachine
	versionLabel = vcfatypes.VMOperatorGroup + "/" + vcfatypes.VMOperatorVersion

	createForbiddenHint = "Creating Virtual machines needs a Project role that may use all services in the Supervisor namespace, such as the `admin` Project role."
	classImmutableHint  = "The VM class cannot be changed in place on this Supervisor. Replace the Virtual machine with `terraform apply -replace=<address of this vcfa_virtual_machine>`."
)

var (
	_ resource.Resource                   = (*vcfaVirtualMachineResource)(nil)
	_ resource.ResourceWithConfigure      = (*vcfaVirtualMachineResource)(nil)
	_ resource.ResourceWithImportState    = (*vcfaVirtualMachineResource)(nil)
	_ resource.ResourceWithValidateConfig = (*vcfaVirtualMachineResource)(nil)
)

type vcfaVirtualMachineResource struct {
	tmClient *vcfa.VCDClient
}

// NewVcfaVirtualMachineResource returns the vcfa_virtual_machine resource.
func NewVcfaVirtualMachineResource() resource.Resource {
	return &vcfaVirtualMachineResource{}
}

func (r *vcfaVirtualMachineResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_virtual_machine"
}

func (r *vcfaVirtualMachineResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// versionNotServed reports whether err is the 404 a Supervisor Namespace endpoint gives for a
// resource it does not serve. A missing object gives a 404 that names the object instead.
func versionNotServed(err error) bool {
	var status apierrors.APIStatus
	if !errors.As(err, &status) {
		return false
	}
	s := status.Status()
	return s.Code == 404 && (s.Details == nil || s.Details.Name == "")
}

func versionNotServedMessage(namespace string) string {
	return fmt.Sprintf("VM Service API version %s is not served by Supervisor namespace `%s`; this Terraform provider supports only %s.",
		versionLabel, namespace, vcfatypes.VMOperatorVersion)
}

// placement returns the Project and Supervisor Namespace of the context attribute.
func placement(ctx context.Context, m vmAttributes, diags *diag.Diagnostics) (project, namespace string) {
	vcfContext := common.ExtractVcfContext(ctx, m.Context, diags)
	return vcfContext.Project.ValueString(), vcfContext.Namespace.ValueString()
}

func (r *vcfaVirtualMachineResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config vcfaVirtualMachineResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ifs := interfacesFromList(ctx, config.NetworkInterfaces, &resp.Diagnostics)
	problems := checkConfig(config.Name.ValueString(), !config.Name.IsUnknown() && !config.Name.IsNull(), ifs,
		!config.CloudInitSecret.IsNull(), !config.SysprepSecret.IsNull())
	for _, p := range problems {
		resp.Diagnostics.AddAttributeError(p.Path, "invalid Virtual machine configuration", p.Message)
	}
}

// readVM reads the VM once, logging in again once if the session token expired.
func readVM(ctx context.Context, k *kubernetes.Client, namespace, name string) (*vcfatypes.VirtualMachine, error) {
	var vm vcfatypes.VirtualMachine
	err := k.RunReauthenticating(func() error {
		return k.ReadNamespaceScopedResource(ctx, namespace, name, vcfatypes.GetVirtualMachineGVR(), &vm)
	})
	if err != nil {
		return nil, err
	}
	return &vm, nil
}

// vmReady reports whether the VM is created, in the desired power state and, when powered on and
// waitForIP is true, has a primary IP address. With no desired power state, the spec's applies.
func vmReady(vm *vcfatypes.VirtualMachine, desiredPower string, waitForIP bool) bool {
	if !meta.IsStatusConditionTrue(vm.Status.Conditions, vcfatypes.VirtualMachineConditionCreated) {
		return false
	}
	power := desiredPower
	if power == "" {
		power = vm.Spec.PowerState
	}
	if power == "" {
		power = vcfatypes.VirtualMachinePowerStateOn
	}
	if vm.Status.PowerState != power {
		return false
	}
	if power == vcfatypes.VirtualMachinePowerStateOn && waitForIP {
		return vm.Status.Network != nil && (vm.Status.Network.PrimaryIP4 != "" || vm.Status.Network.PrimaryIP6 != "")
	}
	return true
}

// notReadyMessage lists every False condition of the VM.
func notReadyMessage(name string, timeout time.Duration, vm *vcfatypes.VirtualMachine) string {
	lines := []string{fmt.Sprintf("%s `%s` was not ready after `%s`:", labelVM, name, timeout)}
	if vm != nil {
		for _, c := range vm.Status.Conditions {
			if c.Status == metav1.ConditionFalse {
				lines = append(lines, fmt.Sprintf("%s: %s: %s", c.Type, c.Reason, c.Message))
			}
		}
	}
	if len(lines) == 1 {
		lines = append(lines, "no condition is False")
	}
	return strings.Join(lines, "\n")
}

// waitForVM reads the VM every pollInterval until vmReady or timeout. It returns the last VM read,
// which may be nil, with an error when the VM did not become ready.
func waitForVM(ctx context.Context, k *kubernetes.Client, namespace, name, desiredPower string, waitForIP bool, timeout time.Duration) (*vcfatypes.VirtualMachine, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var last *vcfatypes.VirtualMachine
	for {
		vm, err := readVM(ctx, k, namespace, name)
		switch {
		case err == nil:
			last = vm
			if vmReady(vm, desiredPower, waitForIP) {
				return vm, nil
			}
		case ctx.Err() != nil:
			return last, errors.New(notReadyMessage(name, timeout, last))
		case versionNotServed(err):
			return last, errors.New(versionNotServedMessage(namespace))
		default:
			return last, fmt.Errorf("could not read %s %s while waiting for it: %w", labelVM, name, err)
		}
		select {
		case <-ctx.Done():
			return last, errors.New(notReadyMessage(name, timeout, last))
		case <-time.After(pollInterval):
		}
	}
}

func desiredPowerOf(config vcfaVirtualMachineResourceModel) string {
	if config.PowerState.IsNull() || config.PowerState.IsUnknown() {
		return ""
	}
	return config.PowerState.ValueString()
}

func (r *vcfaVirtualMachineResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config vcfaVirtualMachineResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	project, namespace := placement(ctx, plan.vmAttributes, &resp.Diagnostics)
	name := plan.Name.ValueString()
	desired := desiredFromModel(ctx, plan.vmAttributes, &resp.Diagnostics)
	desired.PowerState = desiredPowerOf(config)
	timeout, d := plan.Timeouts.Create(ctx, defaultCreateTimeout)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	summary := fmt.Sprintf("error creating %s %s", labelVM, name)

	k8sClient, err := kubernetes.NewCheckedClient(r.tmClient, project, namespace)
	if err != nil {
		resp.Diagnostics.AddError(summary, err.Error())
		return
	}
	defer func() { resp.Diagnostics.Append(k8sClient.FlushWarnings()...) }()

	var created vcfatypes.VirtualMachine
	if err := k8sClient.CreateNamespaceScopedResource(ctx, vcfatypes.GetVirtualMachineGVR(), namespace, buildVirtualMachine(namespace, name, desired), &created, false); err != nil {
		switch {
		case versionNotServed(err):
			resp.Diagnostics.AddError(summary, versionNotServedMessage(namespace))
		case apierrors.IsAlreadyExists(err):
			resp.Diagnostics.AddError(summary, fmt.Sprintf("%s `%s` already exists in Supervisor namespace `%s`. Import it with ID `%s`.",
				labelVM, name, namespace, common.SupervisorNamespaceObjectID(project, namespace, name, vcfa.ImportSeparator)))
		case apierrors.IsForbidden(err):
			resp.Diagnostics.AddError(summary, fmt.Sprintf("%s\n\n%s", err, createForbiddenHint))
		default:
			resp.Diagnostics.AddError(summary, fmt.Sprintf("could not create %s %s in VCF context %s/%s: %s", labelVM, name, project, namespace, err))
		}
		return
	}

	// From here on the VM exists: state always gets its ID, so a failed wait leaves it tainted.
	plan.ID = types.StringValue(common.SupervisorNamespaceObjectID(project, namespace, name, vcfa.ImportSeparator))
	vm, waitErr := waitForVM(ctx, k8sClient, namespace, name, desired.PowerState, plan.WaitForIP.ValueBool(), timeout)
	if vm == nil {
		vm = &created
	}
	applyVirtualMachine(ctx, vm, &plan.vmAttributes, interfacesKeepNull, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if waitErr != nil {
		resp.Diagnostics.AddError(summary, waitErr.Error())
	}
}

func (r *vcfaVirtualMachineResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state vcfaVirtualMachineResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	project, namespace := placement(ctx, state.vmAttributes, &resp.Diagnostics)
	name := state.Name.ValueString()
	summary := fmt.Sprintf("error reading %s %s", labelVM, name)

	k8sClient, err := kubernetes.NewCheckedClient(r.tmClient, project, namespace)
	if err != nil {
		resp.Diagnostics.AddError(summary, err.Error())
		return
	}
	defer func() { resp.Diagnostics.Append(k8sClient.FlushWarnings()...) }()

	vm, err := readVM(ctx, k8sClient, namespace, name)
	switch {
	case err == nil:
	case versionNotServed(err):
		resp.Diagnostics.AddError(summary, versionNotServedMessage(namespace))
		return
	case apierrors.IsNotFound(err):
		resp.State.RemoveResource(ctx)
		return
	default:
		resp.Diagnostics.AddError(summary, fmt.Sprintf("could not read %s %s in VCF context %s/%s: %s", labelVM, name, project, namespace, err))
		return
	}

	mode := interfacesKeepNull
	imported, d := req.Private.GetKey(ctx, privateImportKey)
	resp.Diagnostics.Append(d...)
	if len(imported) > 0 {
		mode = interfacesImport
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, privateImportKey, nil)...)
	} else if !state.UID.IsNull() && state.UID.ValueString() != string(vm.UID) {
		// Deleted and recreated outside Terraform: not the object in state.
		resp.State.RemoveResource(ctx)
		return
	}
	if state.WaitForIP.IsNull() {
		state.WaitForIP = types.BoolValue(true)
	}
	state.ID = types.StringValue(common.SupervisorNamespaceObjectID(project, namespace, name, vcfa.ImportSeparator))
	applyVirtualMachine(ctx, vm, &state.vmAttributes, mode, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *vcfaVirtualMachineResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state, config vcfaVirtualMachineResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	project, namespace := placement(ctx, plan.vmAttributes, &resp.Diagnostics)
	name := plan.Name.ValueString()
	old := desiredFromModel(ctx, state.vmAttributes, &resp.Diagnostics)
	desired := desiredFromModel(ctx, plan.vmAttributes, &resp.Diagnostics)
	desired.PowerState = desiredPowerOf(config)
	timeout, d := plan.Timeouts.Update(ctx, defaultUpdateTimeout)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	summary := fmt.Sprintf("error updating %s %s", labelVM, name)

	k8sClient, err := kubernetes.NewCheckedClient(r.tmClient, project, namespace)
	if err != nil {
		resp.Diagnostics.AddError(summary, err.Error())
		return
	}
	defer func() { resp.Diagnostics.Append(k8sClient.FlushWarnings()...) }()

	patch, changed, err := buildUpdatePatch(old, desired)
	if err != nil {
		resp.Diagnostics.AddError(summary, err.Error())
		return
	}
	if changed {
		var patched vcfatypes.VirtualMachine
		err := k8sClient.PatchNamespaceScopedResource(ctx, vcfatypes.GetVirtualMachineGVR(), namespace, name, k8stypes.MergePatchType, patch, &patched, false)
		switch {
		case err == nil:
		case versionNotServed(err):
			resp.Diagnostics.AddError(summary, versionNotServedMessage(namespace))
			return
		case apierrors.IsInvalid(err) && strings.Contains(err.Error(), "className"):
			resp.Diagnostics.AddError(summary, fmt.Sprintf("%s\n\n%s", err, classImmutableHint))
			return
		default:
			resp.Diagnostics.AddError(summary, fmt.Sprintf("could not update %s %s in VCF context %s/%s: %s", labelVM, name, project, namespace, err))
			return
		}
	}

	vm, waitErr := waitForVM(ctx, k8sClient, namespace, name, desired.PowerState, plan.WaitForIP.ValueBool(), timeout)
	if vm != nil {
		// State records what the server reports, also when the wait failed.
		applyVirtualMachine(ctx, vm, &plan.vmAttributes, interfacesKeepNull, &resp.Diagnostics)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
	if waitErr != nil {
		resp.Diagnostics.AddError(summary, waitErr.Error())
	}
}

func (r *vcfaVirtualMachineResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state vcfaVirtualMachineResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	project, namespace := placement(ctx, state.vmAttributes, &resp.Diagnostics)
	name := state.Name.ValueString()
	timeout, d := state.Timeouts.Delete(ctx, defaultDeleteTimeout)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	summary := fmt.Sprintf("error deleting %s %s", labelVM, name)

	k8sClient, err := kubernetes.NewCheckedClient(r.tmClient, project, namespace)
	if err != nil {
		resp.Diagnostics.AddError(summary, err.Error())
		return
	}
	defer func() { resp.Diagnostics.Append(k8sClient.FlushWarnings()...) }()

	// The server's default power-off mode (TrySoft) applies.
	if err := k8sClient.DeleteNamespaceScopedResource(ctx, namespace, name, vcfatypes.GetVirtualMachineGVR(), false); err != nil {
		switch {
		case versionNotServed(err):
			resp.Diagnostics.AddError(summary, versionNotServedMessage(namespace))
		case apierrors.IsNotFound(err):
		default:
			resp.Diagnostics.AddError(summary, fmt.Sprintf("could not delete %s %s in VCF context %s/%s: %s", labelVM, name, project, namespace, err))
		}
		return
	}

	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	for {
		_, err := readVM(waitCtx, k8sClient, namespace, name)
		if apierrors.IsNotFound(err) {
			return
		}
		if err != nil && waitCtx.Err() == nil {
			resp.Diagnostics.AddError(summary, fmt.Sprintf("could not read %s %s while waiting for its deletion: %s", labelVM, name, err))
			return
		}
		select {
		case <-waitCtx.Done():
			resp.Diagnostics.AddError(summary, fmt.Sprintf("%s `%s` in VCF context %s/%s was not deleted within %s", labelVM, name, project, namespace, timeout))
			return
		case <-time.After(pollInterval):
		}
	}
}

func (r *vcfaVirtualMachineResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	project, namespace, name, err := common.ParseSupervisorNamespaceObjectID(req.ID, vcfa.ImportSeparator)
	if err != nil {
		resp.Diagnostics.AddError("invalid import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("context").AtName("project"), project)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("context").AtName("namespace"), namespace)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("wait_for_ip"), true)...)
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, privateImportKey, []byte(`"true"`))...)
}
