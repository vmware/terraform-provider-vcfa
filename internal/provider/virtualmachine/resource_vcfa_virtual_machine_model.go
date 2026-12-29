// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachine

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// vmAttributes holds the attributes the resource and the data source share.
type vmAttributes struct {
	ID                      types.String `tfsdk:"id"`
	Context                 types.Object `tfsdk:"context"`
	Name                    types.String `tfsdk:"name"`
	Class                   types.String `tfsdk:"class"`
	Image                   types.String `tfsdk:"image"`
	StorageClass            types.String `tfsdk:"storage_class"`
	PowerState              types.String `tfsdk:"power_state"`
	CloudInitSecret         types.Object `tfsdk:"cloud_init_secret"`
	SysprepSecret           types.Object `tfsdk:"sysprep_secret"`
	NetworkInterfaces       types.List   `tfsdk:"network_interfaces"`
	UID                     types.String `tfsdk:"uid"`
	StatusPowerState        types.String `tfsdk:"status_power_state"`
	PrimaryIP4              types.String `tfsdk:"primary_ip4"`
	PrimaryIP6              types.String `tfsdk:"primary_ip6"`
	BiosUUID                types.String `tfsdk:"bios_uuid"`
	InstanceUUID            types.String `tfsdk:"instance_uuid"`
	ImageKind               types.String `tfsdk:"image_kind"`
	ImageResourceName       types.String `tfsdk:"image_resource_name"`
	StatusNetworkInterfaces types.List   `tfsdk:"status_network_interfaces"`
}

type vcfaVirtualMachineResourceModel struct {
	vmAttributes
	WaitForIP types.Bool     `tfsdk:"wait_for_ip"`
	Timeouts  timeouts.Value `tfsdk:"timeouts"`
}

type vcfaVirtualMachineDataSourceModel struct {
	vmAttributes
}

// secretRef is cloud_init_secret or sysprep_secret.
type secretRef struct {
	Name types.String `tfsdk:"name"`
	Key  types.String `tfsdk:"key"`
}

var secretRefAttrTypes = map[string]attr.Type{"name": types.StringType, "key": types.StringType}

// networkInterface is one entry of network_interfaces.
type networkInterface struct {
	Name      types.String `tfsdk:"name"`
	Subnet    types.String `tfsdk:"subnet"`
	SubnetSet types.String `tfsdk:"subnet_set"`
}

var networkInterfaceAttrTypes = map[string]attr.Type{"name": types.StringType, "subnet": types.StringType, "subnet_set": types.StringType}

// statusNetworkInterface is one entry of status_network_interfaces.
type statusNetworkInterface struct {
	Name        types.String `tfsdk:"name"`
	Kind        types.String `tfsdk:"kind"`
	NetworkName types.String `tfsdk:"network_name"`
}

var statusNetworkInterfaceAttrTypes = map[string]attr.Type{"name": types.StringType, "kind": types.StringType, "network_name": types.StringType}
