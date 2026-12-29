//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachineimage

import (
	"context"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func image(name, displayName string) vcfatypes.VirtualMachineImage {
	return vcfatypes.VirtualMachineImage{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Status:     vcfatypes.VirtualMachineImageStatus{Name: displayName},
	}
}

func TestFindImages(t *testing.T) {
	ns := []vcfatypes.VirtualMachineImage{image("vmi-b", "ubuntu"), image("vmi-a", "photon"), image("vmi-c", "ubuntu")}
	cluster := []vcfatypes.VirtualMachineImage{image("vmi-z", "ubuntu"), image("vmi-y", "windows")}
	tests := []struct {
		display string
		want    []imageMatch
	}{
		{"photon", []imageMatch{{vcfatypes.VirtualMachineImageKind, "vmi-a"}}},
		{"windows", []imageMatch{{vcfatypes.ClusterVirtualMachineImageKind, "vmi-y"}}},
		{"ubuntu", []imageMatch{
			{vcfatypes.VirtualMachineImageKind, "vmi-b"},
			{vcfatypes.VirtualMachineImageKind, "vmi-c"},
			{vcfatypes.ClusterVirtualMachineImageKind, "vmi-z"},
		}},
		{"missing", nil},
		{"Photon", nil}, // display names match exactly
	}
	for _, tt := range tests {
		if got := findImages(tt.display, ns, cluster); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("findImages(%q) = %v, want %v", tt.display, got, tt.want)
		}
	}
	if got := describeMatches(findImages("ubuntu", ns, cluster)); got != "VirtualMachineImage vmi-b, VirtualMachineImage vmi-c, ClusterVirtualMachineImage vmi-z" {
		t.Errorf("describeMatches = %q", got)
	}
	if got := imageID("p", "n", "vmi-a", "/"); got != "p/n/vmi-a" {
		t.Errorf("imageID = %q", got)
	}
}

func TestVirtualMachineImageSchema(t *testing.T) {
	resp := &datasource.SchemaResponse{}
	NewVcfaVirtualMachineImageDataSource().Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if diags := resp.Schema.ValidateImplementation(context.Background()); diags.HasError() {
		t.Fatalf("schema: %v", diags)
	}
}
