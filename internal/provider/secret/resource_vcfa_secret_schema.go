// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package secret

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/common"
	"github.com/vmware/terraform-provider-vcfa/internal/provider/validators"
)

func (r *vcfaSecretResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an Opaque Secret in a Supervisor Namespace, whose data is write-only: it is never stored in the plan or the state. " +
			"Requires Terraform 1.11 or OpenTofu 1.11 or later.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the Secret: the Project, the Supervisor Namespace and the name, joined by the import separator",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"context": common.VcfContextResourceSchema,
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the Secret",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					validators.IsKubernetesName(),
				},
			},
			"data_wo": schema.MapAttribute{
				Required:    true,
				WriteOnly:   true,
				Sensitive:   true,
				ElementType: types.StringType,
				Description: "Data of the Secret, as a map of keys to string values. Write-only: it is sent on create and whenever " +
					"data_wo_version changes, and never stored. Changing data_wo alone plans no change: raise data_wo_version with every change.",
			},
			"data_wo_version": schema.Int64Attribute{
				Optional:    true,
				Description: "Version of data_wo. Raising it sends data_wo again and replaces the whole data of the Secret, in place.",
			},
			"uid": schema.StringAttribute{
				Computed:    true,
				Description: "Kubernetes UID of the Secret",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}
