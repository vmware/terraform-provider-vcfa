// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachineclass

import "github.com/hashicorp/terraform-plugin-framework/types"

type vcfaVirtualMachineClassModel struct {
	ID          types.String `tfsdk:"id"`
	Context     types.Object `tfsdk:"context"`
	Name        types.String `tfsdk:"name"`
	Cpus        types.Int64  `tfsdk:"cpus"`
	Memory      types.String `tfsdk:"memory"`
	Description types.String `tfsdk:"description"`
}
