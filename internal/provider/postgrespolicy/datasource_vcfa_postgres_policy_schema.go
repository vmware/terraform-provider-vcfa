// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package postgrespolicy

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vmware/terraform-provider-vcfa/internal/provider/common"
)

const stateDescription = "`optional` (may be configured or left out), `required` (must be configured), " +
	"`forbidden` (must be left out) or `not_permitted` (the policy allows no option, so it permits no PostgreSQL cluster at all)"

func (d *vcfaPostgresPolicyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Data source for reading the Effective policy for PostgreSQL clusters in a Supervisor Namespace: " +
			"what the Data Services Manager policies applied there allow. It reads the Supervisor Namespace's " +
			"DataServicePolicyBinding `binding`. The policy is advisory input: the API enforces it when a cluster is created or changed.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Identifier of the policy: Project and Supervisor Namespace joined by the import separator",
			},
			"context": common.VcfContextDataSourceSchema,
			"versions": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "PostgreSQL versions available in the Supervisor Namespace, in the server's order",
			},
			"allowed_version_prefixes": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "Version prefixes the policy allows, as stated. `[\"*\"]` allows every version; an empty list allows none",
			},
			"infrastructure_policies": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Infrastructure policies the PostgreSQL policy allows, in the server's order, whatever their status",
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"name": schema.StringAttribute{Computed: true, Description: "Name of the infrastructure policy"},
					"status": schema.StringAttribute{
						Computed:    true,
						Description: "Status of the infrastructure policy, as the server reports it",
					},
					"zone_count": schema.Int64Attribute{Computed: true, Description: "Number of zones of the infrastructure policy"},
					"storage_policies": schema.ListAttribute{
						Computed:    true,
						ElementType: types.StringType,
						Description: "Storage policies of the infrastructure policy",
					},
					"vm_classes": schema.ListNestedAttribute{
						Computed:    true,
						Description: "VM classes of the infrastructure policy",
						NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
							"name":       schema.StringAttribute{Computed: true, Description: "Name of the VM class"},
							"cpu":        schema.Int64Attribute{Computed: true, Description: "Number of CPUs the VM class requests"},
							"memory_gib": schema.Int64Attribute{Computed: true, Description: "Memory the VM class requests, in GiB"},
						}},
					},
				}},
			},
			"allowed_replicas": schema.ListAttribute{
				Computed:    true,
				ElementType: types.Int64Type,
				Description: "Replica counts the policy allows, sorted. `[0, 1]` when every count is allowed; an empty list allows none",
			},
			"backup_locations": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "Backup locations the policy allows by name. Empty when any_backup_location is true",
			},
			"any_backup_location": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the policy allows any backup location",
			},
			"storage_space_min": schema.StringAttribute{
				Computed:    true,
				Description: "Smallest storage space the policy allows, as a Kubernetes quantity. Null when there is no limit",
			},
			"storage_space_max": schema.StringAttribute{
				Computed:    true,
				Description: "Largest storage space the policy allows, as a Kubernetes quantity. Null when there is no limit",
			},
			"backups": schema.StringAttribute{
				Computed:    true,
				Description: "Whether backups must be configured: " + stateDescription,
			},
			"maintenance_window": schema.StringAttribute{
				Computed:    true,
				Description: "Whether a maintenance window must be configured: " + stateDescription,
			},
			"backup_retention_days_min": schema.Int64Attribute{
				Computed:    true,
				Description: "Shortest backup retention the policy allows, in days. Null when there is no limit",
			},
			"backup_retention_days_max": schema.Int64Attribute{
				Computed:    true,
				Description: "Longest backup retention the policy allows, in days. Null when there is no limit",
			},
			"required_backup_schedules": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Backup schedules the policy requires, in the server's order",
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"name": schema.StringAttribute{Computed: true, Description: "Name of the schedule"},
					"type": schema.StringAttribute{Computed: true, Description: "Type of backup: `full` or `incremental`"},
					"cron": schema.StringAttribute{Computed: true, Description: "Schedule, as a cron expression"},
				}},
			},
		},
	}
}
