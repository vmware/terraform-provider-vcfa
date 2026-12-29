// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package secret

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const labelSecret = "Secret"

type vcfaSecretResourceModel struct {
	ID            types.String `tfsdk:"id"`
	Context       types.Object `tfsdk:"context"`
	Name          types.String `tfsdk:"name"`
	DataWO        types.Map    `tfsdk:"data_wo"`
	DataWOVersion types.Int64  `tfsdk:"data_wo_version"`
	UID           types.String `tfsdk:"uid"`
}

type vcfaSecretEphemeralModel struct {
	Context types.Object `tfsdk:"context"`
	Name    types.String `tfsdk:"name"`
	Data    types.Map    `tfsdk:"data"`
	Type    types.String `tfsdk:"type"`
}
