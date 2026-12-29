// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package postgrespolicy

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

// The four values of backups and maintenance_window.
const (
	stateOptional     = "optional"
	stateRequired     = "required"
	stateForbidden    = "forbidden"
	stateNotPermitted = "not_permitted"
)

const wildcard = "*"

// policy is the translated Effective policy in plain Go values. A nil pointer is a null attribute.
type policy struct {
	Versions                []string
	AllowedVersionPrefixes  []string
	InfrastructurePolicies  []infrastructurePolicy
	AllowedReplicas         []int64
	BackupLocations         []string
	AnyBackupLocation       bool
	StorageSpaceMin         *string
	StorageSpaceMax         *string
	Backups                 string
	MaintenanceWindow       string
	BackupRetentionDaysMin  *int64
	BackupRetentionDaysMax  *int64
	RequiredBackupSchedules []backupSchedule
}

type infrastructurePolicy struct {
	Name            string
	Status          string
	ZoneCount       *int64
	StoragePolicies []string
	VMClasses       []vmClass
}

type vmClass struct {
	Name      string
	CPU       int64
	MemoryGiB int64
}

type backupSchedule struct {
	Name, Type, Cron string
}

// translate turns the binding's status into the Effective policy for PostgreSQL clusters. It
// converts every field before returning, so a bad value fails the whole read.
func translate(status *vcfatypes.DataServicePolicyBindingStatus) (*policy, error) {
	pg := status.AggregatePostgresPolicy
	if pg == nil {
		pg = &vcfatypes.AggregatePostgresPolicy{}
	}
	backup := pg.BackupConfig
	if backup == nil {
		backup = &vcfatypes.AggregateBackupConfig{}
	}

	p := &policy{
		Versions:               postgresVersions(status.DataServiceVersions),
		AllowedVersionPrefixes: versionPrefixes(pg.AllowedVersions),
		AllowedReplicas:        replicas(pg.AllowedReplicas),
		Backups:                state(backup.AllowedStates),
		MaintenanceWindow:      state(pg.Common.AllowedMaintenanceWindowStates),
	}
	p.BackupLocations, p.AnyBackupLocation = backupLocations(pg.Common.AllowedBackupLocations)

	var err error
	if p.InfrastructurePolicies, err = infrastructurePolicies(status.InfrastructurePolicies, pg.Common.AllowedInfrastructurePolicies); err != nil {
		return nil, err
	}
	if space := pg.Common.AllowedStorageSpace; space != nil {
		const field = "aggregatePostgresPolicy.common.allowedStorageSpace"
		if p.StorageSpaceMin, err = quantityBound(space.Min, field+".min"); err != nil {
			return nil, err
		}
		if p.StorageSpaceMax, err = quantityBound(space.Max, field+".max"); err != nil {
			return nil, err
		}
	}
	if days := backup.AllowedRetentionDays; days != nil {
		const field = "aggregatePostgresPolicy.backupConfig.allowedRetentionDays"
		if p.BackupRetentionDaysMin, err = integerBound(days.Min, field+".min"); err != nil {
			return nil, err
		}
		if p.BackupRetentionDaysMax, err = integerBound(days.Max, field+".max"); err != nil {
			return nil, err
		}
	}
	p.RequiredBackupSchedules = make([]backupSchedule, 0, len(backup.RequiredSchedules))
	for _, s := range backup.RequiredSchedules {
		p.RequiredBackupSchedules = append(p.RequiredBackupSchedules, backupSchedule{Name: s.Name, Type: s.Type, Cron: s.Schedule})
	}
	return p, nil
}

// postgresVersions returns the versions of every PostgreSQL entry, in the server's order.
func postgresVersions(entries []vcfatypes.DataServiceVersionBinding) []string {
	versions := []string{}
	for _, e := range entries {
		if e.ServiceType != vcfatypes.PostgresServiceType {
			continue
		}
		for _, v := range e.Versions {
			versions = append(versions, v.Version)
		}
	}
	return versions
}

// versionPrefixes keeps the list as stated. Absent means "allow all", ["*"].
func versionPrefixes(allowed *[]string) []string {
	if allowed == nil {
		return []string{wildcard}
	}
	return slices.Clone(*allowed)
}

// replicas expands the allowed replica counts. Absent or containing -1 means "allow all", [0, 1];
// otherwise the listed values, sorted. An empty list stays empty.
func replicas(allowed *[]int64) []int64 {
	if allowed == nil || slices.Contains(*allowed, -1) {
		return []int64{0, 1}
	}
	out := slices.Clone(*allowed)
	slices.Sort(out)
	return out
}

// backupLocations returns the named locations, and whether any location is allowed (absent or
// containing "*"). An empty list allows none.
func backupLocations(allowed *[]string) ([]string, bool) {
	if allowed == nil || slices.Contains(*allowed, wildcard) {
		return []string{}, true
	}
	return slices.Clone(*allowed), false
}

// state translates an allowed-states list ("on", "off", "*") into one of the four state values.
func state(allowed *[]string) string {
	if allowed == nil {
		return stateOptional
	}
	list := *allowed
	on, off := slices.Contains(list, "on"), slices.Contains(list, "off")
	switch {
	case slices.Contains(list, wildcard) || (on && off):
		return stateOptional
	case on:
		return stateRequired
	case off:
		return stateForbidden
	default:
		return stateNotPermitted
	}
}

// infrastructurePolicies returns the infrastructure policies the PostgreSQL policy allows, in the
// server's order. Absent or containing "*" allows all of them. Names not in the status are ignored.
func infrastructurePolicies(all []vcfatypes.InfrastructurePolicyBinding, allowed *[]string) ([]infrastructurePolicy, error) {
	allowAll := allowed == nil || slices.Contains(*allowed, wildcard)
	out := []infrastructurePolicy{}
	for _, ip := range all {
		if !allowAll && !slices.Contains(*allowed, ip.Name) {
			continue
		}
		zones, err := integerBound(ip.ZoneCount, "zoneCount")
		if err != nil {
			return nil, conversionError(fmt.Sprintf("Infrastructure policy `%s`: %s", ip.Name, err))
		}
		converted := infrastructurePolicy{
			Name:            ip.Name,
			Status:          ip.Status,
			ZoneCount:       zones,
			StoragePolicies: append([]string{}, ip.StoragePolicies...),
			VMClasses:       make([]vmClass, 0, len(ip.VMClasses)),
		}
		for _, c := range ip.VMClasses {
			cpu, err := integerString(c.Requests.CPU, ip.Name, c.Name, "cpu")
			if err != nil {
				return nil, err
			}
			memory, err := integerString(c.Requests.Memory, ip.Name, c.Name, "memory")
			if err != nil {
				return nil, err
			}
			converted.VMClasses = append(converted.VMClasses, vmClass{Name: c.Name, CPU: cpu, MemoryGiB: memory})
		}
		out = append(out, converted)
	}
	return out, nil
}

// integerString parses a VM class request, documented as an integer string such as "2". A JSON
// integer is accepted too; anything else fails with an error naming the field.
func integerString(value any, policyName, className, field string) (int64, error) {
	switch v := value.(type) {
	case string:
		if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
			return n, nil
		}
	case int64:
		return v, nil
	}
	shown := ""
	if value != nil {
		shown = fmt.Sprint(value)
	}
	return 0, conversionError(fmt.Sprintf("Infrastructure policy `%s`, VM class `%s`: `%s` is `%s`, expected an integer.", policyName, className, field, shown))
}

// integerBound converts an optional integer field. Nil is null; anything but an integer fails.
func integerBound(value any, field string) (*int64, error) {
	switch v := value.(type) {
	case nil:
		return nil, nil
	case int64:
		return &v, nil
	case float64:
		if v == math.Trunc(v) && math.Abs(v) < math.MaxInt64 {
			n := int64(v)
			return &n, nil
		}
	}
	return nil, conversionError(fmt.Sprintf("`%s` is `%v`, expected an integer.", field, value))
}

// quantityBound converts an optional storage bound. Nil is null; it must be a string in
// Kubernetes quantity form, and is kept as stated.
func quantityBound(value any, field string) (*string, error) {
	if value == nil {
		return nil, nil
	}
	s, ok := value.(string)
	if ok {
		if _, err := resource.ParseQuantity(s); err == nil {
			return &s, nil
		}
	}
	return nil, conversionError(fmt.Sprintf("`%s` is `%v`, expected a quantity string.", field, value))
}

// conversionError is a value of the binding's status that cannot be converted. Its text is the
// full diagnostic detail, as the spec words it.
type conversionError string

func (e conversionError) Error() string { return string(e) }

// listOf builds a list value, never null: an empty Go slice is an empty list.
func listOf[T any](ctx context.Context, elem attr.Type, values []T, diags *diag.Diagnostics) types.List {
	if values == nil {
		values = []T{}
	}
	list, d := types.ListValueFrom(ctx, elem, values)
	diags.Append(d...)
	return list
}

// policyID joins Project and Supervisor Namespace with the import separator.
func policyID(project, namespace, separator string) string {
	return strings.Join([]string{project, namespace}, separator)
}

// toModel sets every attribute except id and context.
func (p *policy) toModel(ctx context.Context, m *vcfaPostgresPolicyModel, diags *diag.Diagnostics) {
	m.Versions = listOf(ctx, types.StringType, p.Versions, diags)
	m.AllowedVersionPrefixes = listOf(ctx, types.StringType, p.AllowedVersionPrefixes, diags)
	m.AllowedReplicas = listOf(ctx, types.Int64Type, p.AllowedReplicas, diags)
	m.BackupLocations = listOf(ctx, types.StringType, p.BackupLocations, diags)
	m.AnyBackupLocation = types.BoolValue(p.AnyBackupLocation)
	m.StorageSpaceMin = types.StringPointerValue(p.StorageSpaceMin)
	m.StorageSpaceMax = types.StringPointerValue(p.StorageSpaceMax)
	m.Backups = types.StringValue(p.Backups)
	m.MaintenanceWindow = types.StringValue(p.MaintenanceWindow)
	m.BackupRetentionDaysMin = types.Int64PointerValue(p.BackupRetentionDaysMin)
	m.BackupRetentionDaysMax = types.Int64PointerValue(p.BackupRetentionDaysMax)

	type vmClassValue struct {
		Name      types.String `tfsdk:"name"`
		CPU       types.Int64  `tfsdk:"cpu"`
		MemoryGiB types.Int64  `tfsdk:"memory_gib"`
	}
	type infrastructurePolicyValue struct {
		Name            types.String `tfsdk:"name"`
		Status          types.String `tfsdk:"status"`
		ZoneCount       types.Int64  `tfsdk:"zone_count"`
		StoragePolicies types.List   `tfsdk:"storage_policies"`
		VMClasses       types.List   `tfsdk:"vm_classes"`
	}
	policies := make([]infrastructurePolicyValue, 0, len(p.InfrastructurePolicies))
	for _, ip := range p.InfrastructurePolicies {
		classes := make([]vmClassValue, 0, len(ip.VMClasses))
		for _, c := range ip.VMClasses {
			classes = append(classes, vmClassValue{Name: types.StringValue(c.Name), CPU: types.Int64Value(c.CPU), MemoryGiB: types.Int64Value(c.MemoryGiB)})
		}
		policies = append(policies, infrastructurePolicyValue{
			Name:            types.StringValue(ip.Name),
			Status:          types.StringValue(ip.Status),
			ZoneCount:       types.Int64PointerValue(ip.ZoneCount),
			StoragePolicies: listOf(ctx, types.StringType, ip.StoragePolicies, diags),
			VMClasses:       listOf(ctx, types.ObjectType{AttrTypes: vmClassAttrTypes}, classes, diags),
		})
	}
	m.InfrastructurePolicies = listOf(ctx, types.ObjectType{AttrTypes: infrastructurePolicyAttrTypes}, policies, diags)

	type scheduleValue struct {
		Name types.String `tfsdk:"name"`
		Type types.String `tfsdk:"type"`
		Cron types.String `tfsdk:"cron"`
	}
	schedules := make([]scheduleValue, 0, len(p.RequiredBackupSchedules))
	for _, s := range p.RequiredBackupSchedules {
		schedules = append(schedules, scheduleValue{Name: types.StringValue(s.Name), Type: types.StringValue(s.Type), Cron: types.StringValue(s.Cron)})
	}
	m.RequiredBackupSchedules = listOf(ctx, types.ObjectType{AttrTypes: backupScheduleAttrTypes}, schedules, diags)
}
