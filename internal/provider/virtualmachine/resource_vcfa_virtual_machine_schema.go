// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachine

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/common"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/validators"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func computedString(description string) schema.StringAttribute {
	return schema.StringAttribute{Computed: true, Description: description}
}

func computedStableString(description string) schema.StringAttribute {
	return schema.StringAttribute{
		Computed:      true,
		Description:   description,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
}

// replaceIfAddedOrRemoved forces replacement when a bootstrap Secret reference is added or
// removed. Changing its name or key is sent in place.
var replaceIfAddedOrRemoved = objectplanmodifier.RequiresReplaceIf(
	func(_ context.Context, req planmodifier.ObjectRequest, resp *objectplanmodifier.RequiresReplaceIfFuncResponse) {
		resp.RequiresReplace = req.StateValue.IsNull() != req.PlanValue.IsNull()
	},
	"Adding or removing the bootstrap Secret reference replaces the Virtual machine.",
	"Adding or removing the bootstrap Secret reference replaces the Virtual machine.",
)

func secretRefAttribute(description string) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:      true,
		Description:   description,
		PlanModifiers: []planmodifier.Object{replaceIfAddedOrRemoved},
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the Secret, in the Virtual machine's Supervisor Namespace",
				Validators:  []validator.String{validators.IsKubernetesName()},
			},
			"key": schema.StringAttribute{
				Required:    true,
				Description: "Key of the Secret that holds the data",
			},
		},
	}
}

func (r *vcfaVirtualMachineResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("Provides a %s in a Supervisor Namespace (vm-operator %s %s/%s).",
			vcfatypes.LabelVirtualMachine, vcfatypes.VirtualMachineKind, vcfatypes.VMOperatorGroup, vcfatypes.VMOperatorVersion),
		Attributes: map[string]schema.Attribute{
			"id":      computedStableString("Identifier: Project, Supervisor Namespace and name joined by the import separator"),
			"context": common.VcfContextResourceSchema,
			"name": schema.StringAttribute{
				Required:      true,
				Description:   "Name of the Virtual machine (metadata.name)",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{validators.IsKubernetesName()},
			},
			"class": schema.StringAttribute{
				Required: true,
				Description: "VM class (spec.className). A change is sent in place, which needs VM resize on the Supervisor; " +
					"otherwise replace the Virtual machine",
			},
			"image": schema.StringAttribute{
				Required:      true,
				Description:   "Image (spec.imageName), such as the resource_name of vcfa_virtual_machine_image",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"storage_class": schema.StringAttribute{
				Required:      true,
				Description:   "Storage class (spec.storageClass)",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"power_state": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: fmt.Sprintf("Desired power state (spec.powerState): %s or %s. When unset, the server default (%s) applies "+
					"and a power change made outside Terraform is not drift", vcfatypes.VirtualMachinePowerStateOn, vcfatypes.VirtualMachinePowerStateOff, vcfatypes.VirtualMachinePowerStateOn),
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Validators:    []validator.String{stringvalidator.OneOf(vcfatypes.VirtualMachinePowerStateOn, vcfatypes.VirtualMachinePowerStateOff)},
			},
			"cloud_init_secret": secretRefAttribute("Secret key holding the cloud-init data (spec.bootstrap.cloudInit.rawCloudConfig). " +
				"Changing the name or key may not take effect on a Virtual machine that has already bootstrapped"),
			"sysprep_secret": secretRefAttribute("Secret key holding the sysprep XML (spec.bootstrap.sysprep.rawSysprep). " +
				"Conflicts with cloud_init_secret"),
			"network_interfaces": schema.ListNestedAttribute{
				Optional: true,
				Description: fmt.Sprintf("Network interfaces (spec.network.interfaces), at most %d. When unset, the server adds eth0 on the "+
					"Supervisor Namespace's default subnet set. Any change replaces the Virtual machine", vcfatypes.VirtualMachineMaxInterfaces),
				PlanModifiers: []planmodifier.List{listplanmodifier.RequiresReplace()},
				Validators:    []validator.List{listvalidator.SizeAtMost(vcfatypes.VirtualMachineMaxInterfaces)},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Interface name, such as eth0",
						},
						"subnet": schema.StringAttribute{
							Optional:    true,
							Description: "Name of a Subnet in the Supervisor Namespace. Exactly one of subnet and subnet_set is required",
						},
						"subnet_set": schema.StringAttribute{
							Optional:    true,
							Description: "Name of a SubnetSet in the Supervisor Namespace. Exactly one of subnet and subnet_set is required",
						},
					},
				},
			},
			"wait_for_ip": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether create and update wait for a primary IP address when the Virtual machine is powered on. Default true",
			},
			"timeouts": timeouts.Attributes(ctx, timeouts.Opts{Create: true, Update: true, Delete: true}),

			"uid":                       computedStableString("Kubernetes UID (metadata.uid)"),
			"status_power_state":        computedString("Observed power state (status.powerState)"),
			"primary_ip4":               computedString("Primary IPv4 address (status.network.primaryIP4)"),
			"primary_ip6":               computedString("Primary IPv6 address (status.network.primaryIP6)"),
			"bios_uuid":                 computedStableString("BIOS UUID (status.biosUUID)"),
			"instance_uuid":             computedStableString("Instance UUID (status.instanceUUID)"),
			"image_kind":                computedStableString("Kind of the image the server resolved (spec.image.kind): VirtualMachineImage or ClusterVirtualMachineImage"),
			"image_resource_name":       computedStableString("Name of the image the server resolved (spec.image.name)"),
			"status_network_interfaces": statusNetworkInterfacesAttribute(),
		},
	}
}

func statusNetworkInterfacesAttribute() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Computed: true,
		Description: "Network interfaces as the server stores them (spec.network.interfaces), including a defaulted eth0. " +
			"An empty network_name means the default subnet set",
		PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()},
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"name":         schema.StringAttribute{Computed: true, Description: "Interface name"},
				"kind":         schema.StringAttribute{Computed: true, Description: "Kind of the network: Subnet or SubnetSet"},
				"network_name": schema.StringAttribute{Computed: true, Description: "Name of the network"},
			},
		},
	}
}
