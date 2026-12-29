//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachineclass

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func TestMapVirtualMachineClass(t *testing.T) {
	class := vcfatypes.VirtualMachineClass{Spec: vcfatypes.VirtualMachineClassSpec{
		Hardware:    vcfatypes.VirtualMachineClassHardware{Cpus: 4, Memory: "16Gi"},
		Description: "large",
	}}
	var model vcfaVirtualMachineClassModel
	mapVirtualMachineClassToModel(&class, &model)
	if model.Cpus.ValueInt64() != 4 || model.Memory.ValueString() != "16Gi" || model.Description.ValueString() != "large" {
		t.Errorf("mapped model = %+v", model)
	}
	if got := classID("p", "n", "best-effort.small", "."); got != "p.n.best-effort.small" {
		t.Errorf("classID = %q", got)
	}
}

func TestVirtualMachineClassSchema(t *testing.T) {
	resp := &datasource.SchemaResponse{}
	NewVcfaVirtualMachineClassDataSource().Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if diags := resp.Schema.ValidateImplementation(context.Background()); diags.HasError() {
		t.Fatalf("schema: %v", diags)
	}
}
