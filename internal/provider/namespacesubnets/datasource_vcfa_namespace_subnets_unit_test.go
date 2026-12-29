//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package namespacesubnets

import (
	"context"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func TestSubnetEntries(t *testing.T) {
	ready := []vcfatypes.NsxCondition{{Type: "Ready", Status: "True"}}
	notReady := []vcfatypes.NsxCondition{{Type: "Ready", Status: "False"}}
	subnets := []vcfatypes.NsxSubnet{
		{ObjectMeta: metav1.ObjectMeta{Name: "z-shared"}, Spec: vcfatypes.NsxSubnetSpec{AccessMode: "Public"},
			Status: vcfatypes.NsxSubnetStatus{NetworkAddresses: []string{"192.168.0.0/24"}, Shared: true, Conditions: ready}},
		{ObjectMeta: metav1.ObjectMeta{Name: "a-private"}, Spec: vcfatypes.NsxSubnetSpec{AccessMode: "Private"},
			Status: vcfatypes.NsxSubnetStatus{Conditions: notReady}},
	}
	subnetSets := []vcfatypes.NsxSubnetSet{
		{ObjectMeta: metav1.ObjectMeta{Name: "vm-default"}, Spec: vcfatypes.NsxSubnetSpec{AccessMode: "Private"},
			Status: vcfatypes.NsxSubnetSetStatus{Conditions: ready, Subnets: []vcfatypes.NsxSubnetInfo{
				{NetworkAddresses: []string{"10.0.0.0/28"}}, {NetworkAddresses: []string{"10.0.0.16/28", "fd00::/64"}},
			}}},
		{ObjectMeta: metav1.ObjectMeta{Name: "pod-default"}},
	}
	want := []subnetEntry{
		{Name: "a-private", Kind: "Subnet", AccessMode: "Private", NetworkAddresses: []string{}},
		{Name: "z-shared", Kind: "Subnet", Shared: true, AccessMode: "Public", NetworkAddresses: []string{"192.168.0.0/24"}, Ready: true},
		{Name: "pod-default", Kind: "SubnetSet", NetworkAddresses: []string{}},
		{Name: "vm-default", Kind: "SubnetSet", AccessMode: "Private", NetworkAddresses: []string{"10.0.0.0/28", "10.0.0.16/28", "fd00::/64"}, Ready: true},
	}
	got := subnetEntries(subnets, subnetSets)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("subnetEntries =\n%+v\nwant\n%+v", got, want)
	}

	var diags diag.Diagnostics
	list := subnetsListValue(context.Background(), got, &diags)
	if diags.HasError() || len(list.Elements()) != 4 {
		t.Errorf("subnetsListValue: %d elements, %v", len(list.Elements()), diags)
	}
	if got := subnetsID("p", "n", "."); got != "p.n" {
		t.Errorf("subnetsID = %q", got)
	}
}

func TestNamespaceSubnetsSchema(t *testing.T) {
	resp := &datasource.SchemaResponse{}
	NewVcfaNamespaceSubnetsDataSource().Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if diags := resp.Schema.ValidateImplementation(context.Background()); diags.HasError() {
		t.Fatalf("schema: %v", diags)
	}
}
