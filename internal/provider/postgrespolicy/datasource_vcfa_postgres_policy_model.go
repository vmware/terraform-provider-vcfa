// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package postgrespolicy

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type vcfaPostgresPolicyModel struct {
	ID                      types.String `tfsdk:"id"`
	Context                 types.Object `tfsdk:"context"`
	Versions                types.List   `tfsdk:"versions"`
	AllowedVersionPrefixes  types.List   `tfsdk:"allowed_version_prefixes"`
	InfrastructurePolicies  types.List   `tfsdk:"infrastructure_policies"`
	AllowedReplicas         types.List   `tfsdk:"allowed_replicas"`
	BackupLocations         types.List   `tfsdk:"backup_locations"`
	AnyBackupLocation       types.Bool   `tfsdk:"any_backup_location"`
	StorageSpaceMin         types.String `tfsdk:"storage_space_min"`
	StorageSpaceMax         types.String `tfsdk:"storage_space_max"`
	Backups                 types.String `tfsdk:"backups"`
	MaintenanceWindow       types.String `tfsdk:"maintenance_window"`
	BackupRetentionDaysMin  types.Int64  `tfsdk:"backup_retention_days_min"`
	BackupRetentionDaysMax  types.Int64  `tfsdk:"backup_retention_days_max"`
	RequiredBackupSchedules types.List   `tfsdk:"required_backup_schedules"`
}

var vmClassAttrTypes = map[string]attr.Type{
	"name":       types.StringType,
	"cpu":        types.Int64Type,
	"memory_gib": types.Int64Type,
}

var infrastructurePolicyAttrTypes = map[string]attr.Type{
	"name":             types.StringType,
	"status":           types.StringType,
	"zone_count":       types.Int64Type,
	"storage_policies": types.ListType{ElemType: types.StringType},
	"vm_classes":       types.ListType{ElemType: types.ObjectType{AttrTypes: vmClassAttrTypes}},
}

var backupScheduleAttrTypes = map[string]attr.Type{
	"name": types.StringType,
	"type": types.StringType,
	"cron": types.StringType,
}
