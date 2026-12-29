// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachine

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

const (
	nsxAPIVersion           = vcfatypes.NsxGroup + "/" + vcfatypes.NsxVersion
	defaultInterfaceName    = "eth0"
	interfaceNamePatternStr = "^[a-z0-9]{2,}$"
)

// interfaceNamePattern is the pattern vm-operator v1alpha5 puts on an interface name (reported).
var interfaceNamePattern = regexp.MustCompile(interfaceNamePatternStr)

// iface is one network interface in plain form. A field is unknown when its Terraform value is.
type iface struct {
	Name, Subnet, SubnetSet                      string
	NameUnknown, SubnetUnknown, SubnetSetUnknown bool
	HasSubnet, HasSubnetSet                      bool
}

// desiredVM is the part of the configuration sent to the API, in plain form.
type desiredVM struct {
	Class, Image, StorageClass string
	// PowerState is empty when power_state is unset.
	PowerState string
	CloudInit  *vcfatypes.SecretKeySelector
	Sysprep    *vcfatypes.SecretKeySelector
	// Interfaces is nil when network_interfaces is unset.
	Interfaces []iface
}

// buildVirtualMachine returns the object to create. With no interfaces, nothing is sent and the
// server adds eth0 on the default subnet set.
func buildVirtualMachine(namespace, name string, d desiredVM) *vcfatypes.VirtualMachine {
	vm := &vcfatypes.VirtualMachine{
		TypeMeta:   metav1.TypeMeta{APIVersion: vcfatypes.VMOperatorGroup + "/" + vcfatypes.VMOperatorVersion, Kind: vcfatypes.VirtualMachineKind},
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
		Spec: vcfatypes.VirtualMachineSpec{
			ClassName:    d.Class,
			ImageName:    d.Image,
			StorageClass: d.StorageClass,
			PowerState:   d.PowerState,
			Bootstrap:    bootstrapSpec(d),
		},
	}
	if d.Interfaces != nil {
		vm.Spec.Network = &vcfatypes.VirtualMachineNetworkSpec{Interfaces: interfacesToSpec(d.Interfaces)}
	}
	return vm
}

func bootstrapSpec(d desiredVM) *vcfatypes.VirtualMachineBootstrapSpec {
	switch {
	case d.CloudInit != nil:
		return &vcfatypes.VirtualMachineBootstrapSpec{CloudInit: &vcfatypes.VirtualMachineBootstrapCloudInitSpec{RawCloudConfig: d.CloudInit}}
	case d.Sysprep != nil:
		return &vcfatypes.VirtualMachineBootstrapSpec{Sysprep: &vcfatypes.VirtualMachineBootstrapSysprepSpec{RawSysprep: d.Sysprep}}
	}
	return nil
}

// interfacesToSpec always sends apiVersion and kind, so the server's "missing kind means
// SubnetSet" default never applies.
func interfacesToSpec(ifs []iface) []vcfatypes.VirtualMachineNetworkInterfaceSpec {
	out := make([]vcfatypes.VirtualMachineNetworkInterfaceSpec, 0, len(ifs))
	for _, i := range ifs {
		network := &vcfatypes.PartialObjectRef{APIVersion: nsxAPIVersion, Kind: vcfatypes.NsxSubnetSetKind, Name: i.SubnetSet}
		if i.HasSubnet {
			network = &vcfatypes.PartialObjectRef{APIVersion: nsxAPIVersion, Kind: vcfatypes.NsxSubnetKind, Name: i.Subnet}
		}
		out = append(out, vcfatypes.VirtualMachineNetworkInterfaceSpec{Name: i.Name, Network: network})
	}
	return out
}

// interfacesFromSpec maps kind back to subnet or subnet_set. A missing kind is a SubnetSet, as the
// server treats it.
func interfacesFromSpec(spec []vcfatypes.VirtualMachineNetworkInterfaceSpec) []iface {
	out := make([]iface, 0, len(spec))
	for _, s := range spec {
		i := iface{Name: s.Name}
		name, kind := "", ""
		if s.Network != nil {
			name, kind = s.Network.Name, s.Network.Kind
		}
		if kind == vcfatypes.NsxSubnetKind {
			i.Subnet, i.HasSubnet = name, true
		} else {
			i.SubnetSet, i.HasSubnetSet = name, true
		}
		out = append(out, i)
	}
	return out
}

// isDefaultInterfaceList reports whether the interfaces are the single eth0 the server adds when
// none is sent: in VPC mode, a SubnetSet reference with an empty name (reported, vm-operator
// mutation webhook).
func isDefaultInterfaceList(spec []vcfatypes.VirtualMachineNetworkInterfaceSpec) bool {
	if len(spec) != 1 || spec[0].Name != defaultInterfaceName {
		return false
	}
	n := spec[0].Network
	return n == nil || ((n.Kind == "" || n.Kind == vcfatypes.NsxSubnetSetKind) && n.Name == "")
}

// buildUpdatePatch returns the JSON merge patch for the in-place arguments that changed, and false
// when nothing changed. power_state is sent only when it is set in the configuration.
func buildUpdatePatch(old, new desiredVM) ([]byte, bool, error) {
	spec := map[string]any{}
	if old.Class != new.Class {
		spec["className"] = new.Class
	}
	if new.PowerState != "" && old.PowerState != new.PowerState {
		spec["powerState"] = new.PowerState
	}
	if new.CloudInit != nil && (old.CloudInit == nil || *old.CloudInit != *new.CloudInit) {
		spec["bootstrap"] = map[string]any{"cloudInit": map[string]any{"rawCloudConfig": map[string]any{"name": new.CloudInit.Name, "key": new.CloudInit.Key}}}
	}
	if new.Sysprep != nil && (old.Sysprep == nil || *old.Sysprep != *new.Sysprep) {
		spec["bootstrap"] = map[string]any{"sysprep": map[string]any{"rawSysprep": map[string]any{"name": new.Sysprep.Name, "key": new.Sysprep.Key}}}
	}
	if len(spec) == 0 {
		return nil, false, nil
	}
	patch, err := json.Marshal(map[string]any{"spec": spec})
	return patch, true, err
}

// desiredFromModel reads the arguments sent to the API. Unknown values read as empty.
func desiredFromModel(ctx context.Context, m vmAttributes, diags *diag.Diagnostics) desiredVM {
	d := desiredVM{
		Class:        m.Class.ValueString(),
		Image:        m.Image.ValueString(),
		StorageClass: m.StorageClass.ValueString(),
		PowerState:   m.PowerState.ValueString(),
		CloudInit:    secretRefFromObject(ctx, m.CloudInitSecret, diags),
		Sysprep:      secretRefFromObject(ctx, m.SysprepSecret, diags),
		Interfaces:   interfacesFromList(ctx, m.NetworkInterfaces, diags),
	}
	return d
}

func secretRefFromObject(ctx context.Context, obj types.Object, diags *diag.Diagnostics) *vcfatypes.SecretKeySelector {
	if obj.IsNull() || obj.IsUnknown() {
		return nil
	}
	var ref secretRef
	diags.Append(obj.As(ctx, &ref, basetypes.ObjectAsOptions{})...)
	return &vcfatypes.SecretKeySelector{Name: ref.Name.ValueString(), Key: ref.Key.ValueString()}
}

func interfacesFromList(ctx context.Context, list types.List, diags *diag.Diagnostics) []iface {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	var entries []networkInterface
	diags.Append(list.ElementsAs(ctx, &entries, false)...)
	out := make([]iface, 0, len(entries))
	for _, e := range entries {
		out = append(out, iface{
			Name: e.Name.ValueString(), NameUnknown: e.Name.IsUnknown(),
			Subnet: e.Subnet.ValueString(), SubnetUnknown: e.Subnet.IsUnknown(), HasSubnet: !e.Subnet.IsNull(),
			SubnetSet: e.SubnetSet.ValueString(), SubnetSetUnknown: e.SubnetSet.IsUnknown(), HasSubnetSet: !e.SubnetSet.IsNull(),
		})
	}
	return out
}

// interfaceMode says how applyVirtualMachine sets network_interfaces.
type interfaceMode int

const (
	// interfacesKeepNull leaves an unset network_interfaces null and reads a set one back.
	interfacesKeepNull interfaceMode = iota
	// interfacesImport sets network_interfaces unless the server holds only the defaulted eth0.
	interfacesImport
	// interfacesAlways sets network_interfaces from the spec whatever its origin (data source).
	interfacesAlways
)

func stringOrNull(s string) types.String {
	if s == "" {
		return types.StringNull()
	}
	return types.StringValue(s)
}

// applyVirtualMachine maps a VM read from the API onto the attributes. image keeps the user's
// string when it is already set.
func applyVirtualMachine(ctx context.Context, vm *vcfatypes.VirtualMachine, m *vmAttributes, mode interfaceMode, diags *diag.Diagnostics) {
	var d diag.Diagnostics
	m.UID = types.StringValue(string(vm.UID))
	m.Class = types.StringValue(vm.Spec.ClassName)
	if m.Image.IsNull() || m.Image.IsUnknown() {
		m.Image = types.StringValue(vm.Spec.ImageName)
	}
	m.StorageClass = types.StringValue(vm.Spec.StorageClass)
	m.PowerState = stringOrNull(vm.Spec.PowerState)

	m.CloudInitSecret = types.ObjectNull(secretRefAttrTypes)
	m.SysprepSecret = types.ObjectNull(secretRefAttrTypes)
	if b := vm.Spec.Bootstrap; b != nil {
		if b.CloudInit != nil && b.CloudInit.RawCloudConfig != nil {
			m.CloudInitSecret, d = types.ObjectValueFrom(ctx, secretRefAttrTypes, secretRef{Name: types.StringValue(b.CloudInit.RawCloudConfig.Name), Key: types.StringValue(b.CloudInit.RawCloudConfig.Key)})
			diags.Append(d...)
		}
		if b.Sysprep != nil && b.Sysprep.RawSysprep != nil {
			m.SysprepSecret, d = types.ObjectValueFrom(ctx, secretRefAttrTypes, secretRef{Name: types.StringValue(b.Sysprep.RawSysprep.Name), Key: types.StringValue(b.Sysprep.RawSysprep.Key)})
			diags.Append(d...)
		}
	}

	var spec []vcfatypes.VirtualMachineNetworkInterfaceSpec
	if vm.Spec.Network != nil {
		spec = vm.Spec.Network.Interfaces
	}
	setInterfaces := false
	switch mode {
	case interfacesKeepNull:
		setInterfaces = !m.NetworkInterfaces.IsNull() && !m.NetworkInterfaces.IsUnknown()
	case interfacesImport:
		setInterfaces = len(spec) > 0 && !isDefaultInterfaceList(spec)
	case interfacesAlways:
		setInterfaces = true
	}
	if setInterfaces {
		entries := make([]networkInterface, 0, len(spec))
		for _, i := range interfacesFromSpec(spec) {
			e := networkInterface{Name: types.StringValue(i.Name), Subnet: types.StringNull(), SubnetSet: types.StringNull()}
			if i.HasSubnet {
				e.Subnet = types.StringValue(i.Subnet)
			} else {
				e.SubnetSet = types.StringValue(i.SubnetSet)
			}
			entries = append(entries, e)
		}
		m.NetworkInterfaces, d = types.ListValueFrom(ctx, types.ObjectType{AttrTypes: networkInterfaceAttrTypes}, entries)
		diags.Append(d...)
	} else {
		m.NetworkInterfaces = types.ListNull(types.ObjectType{AttrTypes: networkInterfaceAttrTypes})
	}

	status := make([]statusNetworkInterface, 0, len(spec))
	for _, s := range spec {
		kind, name := vcfatypes.NsxSubnetSetKind, ""
		if s.Network != nil {
			name = s.Network.Name
			if s.Network.Kind != "" {
				kind = s.Network.Kind
			}
		}
		status = append(status, statusNetworkInterface{Name: types.StringValue(s.Name), Kind: types.StringValue(kind), NetworkName: types.StringValue(name)})
	}
	m.StatusNetworkInterfaces, d = types.ListValueFrom(ctx, types.ObjectType{AttrTypes: statusNetworkInterfaceAttrTypes}, status)
	diags.Append(d...)

	m.StatusPowerState = stringOrNull(vm.Status.PowerState)
	ip4, ip6 := "", ""
	if vm.Status.Network != nil {
		ip4, ip6 = vm.Status.Network.PrimaryIP4, vm.Status.Network.PrimaryIP6
	}
	m.PrimaryIP4 = stringOrNull(ip4)
	m.PrimaryIP6 = stringOrNull(ip6)
	m.BiosUUID = stringOrNull(vm.Status.BiosUUID)
	m.InstanceUUID = stringOrNull(vm.Status.InstanceUUID)
	m.ImageKind, m.ImageResourceName = types.StringNull(), types.StringNull()
	if vm.Spec.Image != nil {
		m.ImageKind = stringOrNull(vm.Spec.Image.Kind)
		m.ImageResourceName = stringOrNull(vm.Spec.Image.Name)
	}
}

// configProblem is a plan-time check failure on an argument.
type configProblem struct {
	Path    path.Path
	Message string
}

// checkConfig runs the plan-time checks of the configuration. Unknown values are skipped.
func checkConfig(vmName string, vmNameKnown bool, ifs []iface, cloudInitSet, sysprepSet bool) []configProblem {
	var problems []configProblem
	if cloudInitSet && sysprepSet {
		problems = append(problems, configProblem{path.Root("sysprep_secret"), "cloud_init_secret and sysprep_secret cannot both be set"})
	}
	if len(ifs) > vcfatypes.VirtualMachineMaxInterfaces {
		problems = append(problems, configProblem{path.Root("network_interfaces"), fmt.Sprintf("at most %d network interfaces are allowed, got %d", vcfatypes.VirtualMachineMaxInterfaces, len(ifs))})
	}
	seen := map[string]bool{}
	for idx, i := range ifs {
		p := path.Root("network_interfaces").AtListIndex(idx)
		if !i.NameUnknown {
			if !interfaceNamePattern.MatchString(i.Name) {
				problems = append(problems, configProblem{p.AtName("name"), fmt.Sprintf("interface name %q must match %s", i.Name, interfaceNamePatternStr)})
			}
			if seen[i.Name] {
				problems = append(problems, configProblem{p.AtName("name"), fmt.Sprintf("interface name %q is used more than once", i.Name)})
			}
			seen[i.Name] = true
		}
		if i.HasSubnet == i.HasSubnetSet && !i.SubnetUnknown && !i.SubnetSetUnknown {
			problems = append(problems, configProblem{p, "exactly one of subnet and subnet_set must be set"})
			continue
		}
		network, networkUnknown := i.SubnetSet, i.SubnetSetUnknown
		if i.HasSubnet {
			network, networkUnknown = i.Subnet, i.SubnetUnknown
		}
		if vmNameKnown && !i.NameUnknown && !networkUnknown {
			port := strings.Join([]string{vmName, network, i.Name}, "-")
			if errs := validation.IsDNS1123Subdomain(port); len(errs) > 0 {
				problems = append(problems, configProblem{p, fmt.Sprintf("the SubnetPort name %q (<vm>-<network>-<interface>) is not a valid DNS subdomain: %s", port, strings.Join(errs, "; "))})
			}
		}
	}
	return problems
}
