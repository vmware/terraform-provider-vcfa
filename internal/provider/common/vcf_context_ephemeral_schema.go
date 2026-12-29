// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package common

import (
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
)

var VcfContextEphemeralSchema = schema.SingleNestedAttribute{
	Required:    true,
	Description: "VCF Automation context required to read this ephemeral resource",
	Attributes: map[string]schema.Attribute{
		"project": schema.StringAttribute{
			Required:    true,
			Description: "Name of the Project where the resource is located",
		},
		"namespace": schema.StringAttribute{
			Required:    true,
			Description: "Name of the Namespace where the resource is located",
		},
	},
}
