//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachine

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/common"
	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func TestBuildVirtualMachine(t *testing.T) {
	d := desiredVM{
		Class: "best-effort-small", Image: "vmi-1", StorageClass: "gold",
		CloudInit: &vcfatypes.SecretKeySelector{Name: "web-ci", Key: "user-data"},
		Interfaces: []iface{
			{Name: "eth0", Subnet: "shared", HasSubnet: true},
			{Name: "eth1", SubnetSet: "vm-default", HasSubnetSet: true},
		},
	}
	vm := buildVirtualMachine("ns", "web", d)
	raw, _ := json.Marshal(vm.Spec)
	want := `{"className":"best-effort-small","imageName":"vmi-1","storageClass":"gold",` +
		`"bootstrap":{"cloudInit":{"rawCloudConfig":{"name":"web-ci","key":"user-data"}}},` +
		`"network":{"interfaces":[` +
		`{"name":"eth0","network":{"apiVersion":"crd.nsx.vmware.com/v1alpha1","kind":"Subnet","name":"shared"}},` +
		`{"name":"eth1","network":{"apiVersion":"crd.nsx.vmware.com/v1alpha1","kind":"SubnetSet","name":"vm-default"}}]}}`
	if string(raw) != want {
		t.Errorf("spec:\n got %s\nwant %s", raw, want)
	}
	if vm.APIVersion != "vmoperator.vmware.com/v1alpha5" || vm.Kind != "VirtualMachine" || vm.Namespace != "ns" {
		t.Errorf("object meta: %+v %+v", vm.TypeMeta, vm.ObjectMeta)
	}

	// No interfaces and no power state: nothing is sent for them.
	raw, _ = json.Marshal(buildVirtualMachine("ns", "web", desiredVM{Class: "c", Image: "i", StorageClass: "s",
		Sysprep: &vcfatypes.SecretKeySelector{Name: "sp", Key: "unattend"}}).Spec)
	if want := `{"className":"c","imageName":"i","storageClass":"s","bootstrap":{"sysprep":{"rawSysprep":{"name":"sp","key":"unattend"}}}}`; string(raw) != want {
		t.Errorf("minimal spec:\n got %s\nwant %s", raw, want)
	}
}

func TestInterfacesRoundTrip(t *testing.T) {
	in := []iface{
		{Name: "eth0", Subnet: "a", HasSubnet: true},
		{Name: "eth1", SubnetSet: "b", HasSubnetSet: true},
	}
	if got := interfacesFromSpec(interfacesToSpec(in)); !reflect.DeepEqual(got, in) {
		t.Errorf("round trip: got %+v", got)
	}
	// A missing kind is a SubnetSet.
	got := interfacesFromSpec([]vcfatypes.VirtualMachineNetworkInterfaceSpec{{Name: "eth0", Network: &vcfatypes.PartialObjectRef{Name: "x"}}})
	if !got[0].HasSubnetSet || got[0].SubnetSet != "x" {
		t.Errorf("missing kind: got %+v", got)
	}
}

func TestIsDefaultInterfaceList(t *testing.T) {
	ref := func(kind, name string) *vcfatypes.PartialObjectRef {
		return &vcfatypes.PartialObjectRef{APIVersion: nsxAPIVersion, Kind: kind, Name: name}
	}
	for _, tc := range []struct {
		spec []vcfatypes.VirtualMachineNetworkInterfaceSpec
		want bool
	}{
		{[]vcfatypes.VirtualMachineNetworkInterfaceSpec{{Name: "eth0", Network: ref("SubnetSet", "")}}, true},
		{[]vcfatypes.VirtualMachineNetworkInterfaceSpec{{Name: "eth0"}}, true},
		{[]vcfatypes.VirtualMachineNetworkInterfaceSpec{{Name: "eth0", Network: ref("SubnetSet", "vm-default")}}, false},
		{[]vcfatypes.VirtualMachineNetworkInterfaceSpec{{Name: "eth0", Network: ref("Subnet", "")}}, false},
		{[]vcfatypes.VirtualMachineNetworkInterfaceSpec{{Name: "eth1", Network: ref("SubnetSet", "")}}, false},
		{[]vcfatypes.VirtualMachineNetworkInterfaceSpec{{Name: "eth0", Network: ref("SubnetSet", "")}, {Name: "eth1", Network: ref("SubnetSet", "")}}, false},
		{nil, false},
	} {
		if got := isDefaultInterfaceList(tc.spec); got != tc.want {
			t.Errorf("isDefaultInterfaceList(%+v) = %t, want %t", tc.spec, got, tc.want)
		}
	}
}

func serverVM(interfaces ...vcfatypes.VirtualMachineNetworkInterfaceSpec) *vcfatypes.VirtualMachine {
	return &vcfatypes.VirtualMachine{
		ObjectMeta: metav1.ObjectMeta{Name: "web", UID: "uid-1"},
		Spec: vcfatypes.VirtualMachineSpec{
			ClassName: "c", ImageName: "vmi-1", StorageClass: "s", PowerState: "PoweredOn",
			Image:   &vcfatypes.VirtualMachineImageRef{Kind: "VirtualMachineImage", Name: "vmi-1"},
			Network: &vcfatypes.VirtualMachineNetworkSpec{Interfaces: interfaces},
		},
		Status: vcfatypes.VirtualMachineStatus{PowerState: "PoweredOn", Network: &vcfatypes.VirtualMachineNetworkStatus{PrimaryIP4: "10.0.0.2"}},
	}
}

func TestApplyVirtualMachineInterfaceModes(t *testing.T) {
	ctx := context.Background()
	defaultEth0 := vcfatypes.VirtualMachineNetworkInterfaceSpec{Name: "eth0", Network: &vcfatypes.PartialObjectRef{APIVersion: nsxAPIVersion, Kind: "SubnetSet"}}
	ownEth0 := vcfatypes.VirtualMachineNetworkInterfaceSpec{Name: "eth0", Network: &vcfatypes.PartialObjectRef{APIVersion: nsxAPIVersion, Kind: "Subnet", Name: "shared"}}
	nullList := types.ListNull(types.ObjectType{AttrTypes: networkInterfaceAttrTypes})

	for _, tc := range []struct {
		name      string
		vm        *vcfatypes.VirtualMachine
		prior     types.List
		mode      interfaceMode
		wantNull  bool
		wantFirst string
	}{
		{"unset stays null with the defaulted eth0", serverVM(defaultEth0), nullList, interfacesKeepNull, true, ""},
		{"import of the defaulted eth0 is null", serverVM(defaultEth0), nullList, interfacesImport, true, ""},
		{"import of own interfaces is set", serverVM(ownEth0), nullList, interfacesImport, false, "shared"},
		{"data source always sets", serverVM(defaultEth0), nullList, interfacesAlways, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var diags diag.Diagnostics
			m := vmAttributes{NetworkInterfaces: tc.prior, Image: types.StringNull()}
			applyVirtualMachine(ctx, tc.vm, &m, tc.mode, &diags)
			if diags.HasError() {
				t.Fatal(diags)
			}
			if m.NetworkInterfaces.IsNull() != tc.wantNull {
				t.Fatalf("network_interfaces null = %t, want %t", m.NetworkInterfaces.IsNull(), tc.wantNull)
			}
			if !tc.wantNull && tc.wantFirst != "" {
				var entries []networkInterface
				m.NetworkInterfaces.ElementsAs(ctx, &entries, false)
				if entries[0].Subnet.ValueString() != tc.wantFirst || !entries[0].SubnetSet.IsNull() {
					t.Errorf("first interface = %+v", entries[0])
				}
			}
			var status []statusNetworkInterface
			m.StatusNetworkInterfaces.ElementsAs(ctx, &status, false)
			if len(status) != 1 || status[0].Name.ValueString() != "eth0" {
				t.Errorf("status_network_interfaces = %+v", status)
			}
			if m.UID.ValueString() != "uid-1" || m.ImageKind.ValueString() != "VirtualMachineImage" || m.PrimaryIP4.ValueString() != "10.0.0.2" || !m.PrimaryIP6.IsNull() {
				t.Errorf("computed attributes: %+v", m)
			}
		})
	}

	// image keeps the user's string.
	var diags diag.Diagnostics
	m := vmAttributes{Image: types.StringValue("my-image"), NetworkInterfaces: nullList}
	applyVirtualMachine(ctx, serverVM(defaultEth0), &m, interfacesKeepNull, &diags)
	if m.Image.ValueString() != "my-image" {
		t.Errorf("image = %s", m.Image)
	}
}

func TestBuildUpdatePatch(t *testing.T) {
	base := desiredVM{Class: "small", PowerState: "PoweredOn", CloudInit: &vcfatypes.SecretKeySelector{Name: "a", Key: "k"}}
	for _, tc := range []struct {
		name string
		new  desiredVM
		want string
	}{
		{"nothing", base, ""},
		{"class", desiredVM{Class: "large", PowerState: "PoweredOn", CloudInit: base.CloudInit}, `{"spec":{"className":"large"}}`},
		{"power", desiredVM{Class: "small", PowerState: "PoweredOff", CloudInit: base.CloudInit}, `{"spec":{"powerState":"PoweredOff"}}`},
		{"power unset is never sent", desiredVM{Class: "small", CloudInit: base.CloudInit}, ""},
		{"bootstrap key", desiredVM{Class: "small", PowerState: "PoweredOn", CloudInit: &vcfatypes.SecretKeySelector{Name: "a", Key: "k2"}},
			`{"spec":{"bootstrap":{"cloudInit":{"rawCloudConfig":{"key":"k2","name":"a"}}}}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			patch, changed, err := buildUpdatePatch(base, tc.new)
			if err != nil || changed != (tc.want != "") || string(patch) != tc.want {
				t.Errorf("got %s, %t, %v; want %s", patch, changed, err, tc.want)
			}
		})
	}
}

func TestCheckConfig(t *testing.T) {
	subnet := func(name, network string) iface { return iface{Name: name, Subnet: network, HasSubnet: true} }
	many := []iface{}
	for i := 0; i < 11; i++ {
		many = append(many, subnet(fmt.Sprintf("eth%d", i), "s"))
	}
	for _, tc := range []struct {
		name             string
		vmName           string
		ifs              []iface
		cloudInit, sysp  bool
		wantSubstr, path string
	}{
		{"valid", "web", []iface{subnet("eth0", "shared"), {Name: "eth1", SubnetSet: "vm-default", HasSubnetSet: true}}, true, false, "", ""},
		{"bad name", "web", []iface{subnet("Eth0", "s")}, false, false, "must match", "network_interfaces[0].name"},
		{"one-letter name", "web", []iface{subnet("e", "s")}, false, false, "must match", "network_interfaces[0].name"},
		{"duplicate", "web", []iface{subnet("eth0", "s"), subnet("eth0", "t")}, false, false, "more than once", "network_interfaces[1].name"},
		{"too many", "web", many, false, false, "at most 10", "network_interfaces"},
		{"neither", "web", []iface{{Name: "eth0"}}, false, false, "exactly one of subnet and subnet_set", "network_interfaces[0]"},
		{"both", "web", []iface{{Name: "eth0", Subnet: "a", HasSubnet: true, SubnetSet: "b", HasSubnetSet: true}}, false, false, "exactly one", "network_interfaces[0]"},
		{"subnet port name", "web", []iface{subnet("eth0", "Bad_Net")}, false, false, "SubnetPort name", "network_interfaces[0]"},
		{"subnet port too long", strings.Repeat("a", 250), []iface{subnet("eth0", "s")}, false, false, "SubnetPort name", "network_interfaces[0]"},
		{"both bootstrap", "web", nil, true, true, "cannot both be set", "sysprep_secret"},
		{"unknown name skipped", "web", []iface{{Name: "", NameUnknown: true, Subnet: "s", HasSubnet: true}}, false, false, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			problems := checkConfig(tc.vmName, true, tc.ifs, tc.cloudInit, tc.sysp)
			if tc.wantSubstr == "" {
				if len(problems) != 0 {
					t.Fatalf("unexpected problems: %+v", problems)
				}
				return
			}
			for _, p := range problems {
				if strings.Contains(p.Message, tc.wantSubstr) && p.Path.String() == tc.path {
					return
				}
			}
			t.Fatalf("no problem %q at %s in %+v", tc.wantSubstr, tc.path, problems)
		})
	}
}

func TestVMReadyAndTimeoutMessage(t *testing.T) {
	created := metav1.Condition{Type: "VirtualMachineCreated", Status: metav1.ConditionTrue}
	vm := serverVM()
	if vmReady(vm, "", true) {
		t.Error("ready without VirtualMachineCreated")
	}
	vm.Status.Conditions = []metav1.Condition{created}
	if !vmReady(vm, "", true) || !vmReady(vm, "PoweredOn", true) {
		t.Error("not ready although created, powered on and with an IP")
	}
	if vmReady(vm, "PoweredOff", true) {
		t.Error("ready in the wrong power state")
	}
	vm.Status.Network = nil
	if vmReady(vm, "", true) || !vmReady(vm, "", false) {
		t.Error("wait_for_ip not honoured")
	}

	vm.Status.Conditions = []metav1.Condition{created, {Type: "VirtualMachineImageReady", Status: metav1.ConditionFalse, Reason: "NotFound", Message: "image missing"}}
	msg := notReadyMessage("web", 5*time.Minute, vm)
	if msg != "Virtual machine `web` was not ready after `5m0s`:\nVirtualMachineImageReady: NotFound: image missing" {
		t.Errorf("message = %q", msg)
	}
}

func TestVersionNotServed(t *testing.T) {
	gr := schema.GroupResource{Group: "vmoperator.vmware.com", Resource: "virtualmachines"}
	if !versionNotServed(fmt.Errorf("wrapped: %w", apierrors.NewNotFound(gr, ""))) {
		t.Error("an unnamed 404 is a version not served")
	}
	if versionNotServed(apierrors.NewNotFound(gr, "web")) {
		t.Error("a 404 naming the object is a missing object")
	}
	if versionNotServed(apierrors.NewForbidden(gr, "", fmt.Errorf("no"))) {
		t.Error("a 403 is not a version not served")
	}
	if !strings.Contains(versionNotServedMessage("ns"), "vmoperator.vmware.com/v1alpha5 is not served by Supervisor namespace `ns`") {
		t.Error(versionNotServedMessage("ns"))
	}
}

func TestParseID(t *testing.T) {
	for _, sep := range []string{".", "/", "::"} {
		id := common.SupervisorNamespaceObjectID("p", "ns", "web.v2", sep)
		p, ns, name, err := common.ParseSupervisorNamespaceObjectID(id, sep)
		if err != nil || p != "p" || ns != "ns" || name != "web.v2" {
			t.Errorf("separator %q: %s %s %s %v", sep, p, ns, name, err)
		}
	}
	if _, _, _, err := common.ParseSupervisorNamespaceObjectID("p.ns", "."); err == nil {
		t.Error("an ID without a name must fail")
	}
}

func TestSchemas(t *testing.T) {
	ctx := context.Background()
	rresp := &resource.SchemaResponse{}
	NewVcfaVirtualMachineResource().Schema(ctx, resource.SchemaRequest{}, rresp)
	if diags := rresp.Schema.ValidateImplementation(ctx); diags.HasError() {
		t.Fatalf("resource schema: %v", diags)
	}
	dresp := &datasource.SchemaResponse{}
	NewVcfaVirtualMachineDataSource().Schema(ctx, datasource.SchemaRequest{}, dresp)
	if diags := dresp.Schema.ValidateImplementation(ctx); diags.HasError() {
		t.Fatalf("data source schema: %v", diags)
	}
	// Every resource attribute except wait_for_ip and timeouts is in the data source.
	for name := range rresp.Schema.Attributes {
		if _, ok := dresp.Schema.Attributes[name]; !ok && name != "wait_for_ip" && name != "timeouts" {
			t.Errorf("data source lacks %s", name)
		}
	}
}
