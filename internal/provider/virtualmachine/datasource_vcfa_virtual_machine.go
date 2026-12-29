// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachine

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/common"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/helpers"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/kubernetes"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
	"github.com/vmware/terraform-provider-vcfa/vcfa"
)

var (
	_ datasource.DataSource              = (*vcfaVirtualMachineDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*vcfaVirtualMachineDataSource)(nil)
)

type vcfaVirtualMachineDataSource struct {
	tmClient *vcfa.VCDClient
}

// NewVcfaVirtualMachineDataSource returns the vcfa_virtual_machine data source.
func NewVcfaVirtualMachineDataSource() datasource.DataSource {
	return &vcfaVirtualMachineDataSource{}
}

func (d *vcfaVirtualMachineDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_virtual_machine"
}

func (d *vcfaVirtualMachineDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func computedDSString(description string) schema.StringAttribute {
	return schema.StringAttribute{Computed: true, Description: description}
}

func computedSecretRef(description string) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed:    true,
		Description: description,
		Attributes: map[string]schema.Attribute{
			"name": computedDSString("Name of the Secret"),
			"key":  computedDSString("Key of the Secret"),
		},
	}
}

func computedInterfaces(description string, attrs ...string) schema.ListNestedAttribute {
	nested := map[string]schema.Attribute{}
	for _, a := range attrs {
		nested[a] = computedDSString(a)
	}
	return schema.ListNestedAttribute{Computed: true, Description: description, NestedObject: schema.NestedAttributeObject{Attributes: nested}}
}

func (d *vcfaVirtualMachineDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("Data source for reading a %s in a Supervisor Namespace. It never waits.", labelVM),
		Attributes: map[string]schema.Attribute{
			"id":      computedDSString("Identifier: Project, Supervisor Namespace and name joined by the import separator"),
			"context": common.VcfContextDataSourceSchema,
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the Virtual machine",
			},
			"class":                     computedDSString("VM class (spec.className)"),
			"image":                     computedDSString("Image (spec.imageName)"),
			"storage_class":             computedDSString("Storage class (spec.storageClass)"),
			"power_state":               computedDSString("Desired power state (spec.powerState)"),
			"cloud_init_secret":         computedSecretRef("Secret key holding the cloud-init data"),
			"sysprep_secret":            computedSecretRef("Secret key holding the sysprep XML"),
			"network_interfaces":        computedInterfaces("Network interfaces from spec.network.interfaces, whatever their origin", "name", "subnet", "subnet_set"),
			"uid":                       computedDSString("Kubernetes UID (metadata.uid)"),
			"status_power_state":        computedDSString("Observed power state (status.powerState)"),
			"primary_ip4":               computedDSString("Primary IPv4 address (status.network.primaryIP4)"),
			"primary_ip6":               computedDSString("Primary IPv6 address (status.network.primaryIP6)"),
			"bios_uuid":                 computedDSString("BIOS UUID (status.biosUUID)"),
			"instance_uuid":             computedDSString("Instance UUID (status.instanceUUID)"),
			"image_kind":                computedDSString("Kind of the resolved image (spec.image.kind)"),
			"image_resource_name":       computedDSString("Name of the resolved image (spec.image.name)"),
			"status_network_interfaces": computedInterfaces("Network interfaces as the server stores them", "name", "kind", "network_name"),
		},
	}
}

func (d *vcfaVirtualMachineDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data vcfaVirtualMachineDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	project, namespace := placement(ctx, data.vmAttributes, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	name := data.Name.ValueString()
	summary := fmt.Sprintf("error reading %s %s", labelVM, name)

	k8sClient, err := kubernetes.NewCheckedClient(d.tmClient, project, namespace)
	if err != nil {
		resp.Diagnostics.AddError(summary, err.Error())
		return
	}
	defer func() { resp.Diagnostics.Append(k8sClient.FlushWarnings()...) }()

	var vm vcfatypes.VirtualMachine
	if err := k8sClient.ReadNamespaceScopedResource(ctx, namespace, name, vcfatypes.GetVirtualMachineGVR(), &vm); err != nil {
		switch {
		case versionNotServed(err):
			resp.Diagnostics.AddError(summary, versionNotServedMessage(namespace))
		case apierrors.IsNotFound(err):
			resp.Diagnostics.AddError(summary, fmt.Sprintf("%s `%s` not found in Supervisor namespace `%s`", labelVM, name, namespace))
		default:
			resp.Diagnostics.AddError(summary, fmt.Sprintf("could not read %s %s in VCF context %s/%s: %s", labelVM, name, project, namespace, err))
		}
		return
	}
	data.ID = types.StringValue(common.SupervisorNamespaceObjectID(project, namespace, name, vcfa.ImportSeparator))
	data.Image = types.StringNull()
	applyVirtualMachine(ctx, &vm, &data.vmAttributes, interfacesAlways, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
