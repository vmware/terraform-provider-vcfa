// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachineimage

import "github.com/hashicorp/terraform-plugin-framework/types"

type vcfaVirtualMachineImageModel struct {
	ID           types.String `tfsdk:"id"`
	Context      types.Object `tfsdk:"context"`
	DisplayName  types.String `tfsdk:"display_name"`
	ResourceName types.String `tfsdk:"resource_name"`
	Kind         types.String `tfsdk:"kind"`
}
