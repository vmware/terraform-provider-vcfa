//go:build unit || ALL

// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package postgrespolicy

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

func ptr[T any](v T) *T { return &v }

// decode converts an unstructured status, as the Kubernetes client does, so the tests also cover
// the vcfatypes JSON tags and the absent-versus-empty pointers.
func decode(t *testing.T, status map[string]any) *vcfatypes.DataServicePolicyBindingStatus {
	t.Helper()
	var binding vcfatypes.DataServicePolicyBinding
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(map[string]any{"status": status}, &binding); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return &binding.Status
}

func translated(t *testing.T, status map[string]any) *policy {
	t.Helper()
	p, err := translate(decode(t, status))
	if err != nil {
		t.Fatalf("translate: %v", err)
	}
	return p
}

func pgPolicy(fields map[string]any) map[string]any {
	if _, ok := fields["common"]; !ok {
		fields["common"] = map[string]any{}
	}
	return map[string]any{"aggregatePostgresPolicy": fields}
}

func commonRules(fields map[string]any) map[string]any {
	return pgPolicy(map[string]any{"common": fields})
}

func TestReplicas(t *testing.T) {
	for name, tc := range map[string]struct {
		status map[string]any
		want   []int64
	}{
		"absent":   {pgPolicy(map[string]any{}), []int64{0, 1}},
		"[-1]":     {pgPolicy(map[string]any{"allowedReplicas": []any{int64(-1)}}), []int64{0, 1}},
		"[1, 0]":   {pgPolicy(map[string]any{"allowedReplicas": []any{int64(1), int64(0)}}), []int64{0, 1}},
		"[0]":      {pgPolicy(map[string]any{"allowedReplicas": []any{int64(0)}}), []int64{0}},
		"[]":       {pgPolicy(map[string]any{"allowedReplicas": []any{}}), []int64{}},
		"no rules": {map[string]any{}, []int64{0, 1}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := translated(t, tc.status).AllowedReplicas; !reflect.DeepEqual(got, tc.want) {
				t.Errorf("allowed_replicas = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestVersionPrefixes(t *testing.T) {
	for name, tc := range map[string]struct {
		status map[string]any
		want   []string
	}{
		"absent":   {pgPolicy(map[string]any{}), []string{"*"}},
		"wildcard": {pgPolicy(map[string]any{"allowedVersions": []any{"*"}}), []string{"*"}},
		"stated":   {pgPolicy(map[string]any{"allowedVersions": []any{"17.", "16.11"}}), []string{"17.", "16.11"}},
		"[]":       {pgPolicy(map[string]any{"allowedVersions": []any{}}), []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := translated(t, tc.status).AllowedVersionPrefixes; !reflect.DeepEqual(got, tc.want) {
				t.Errorf("allowed_version_prefixes = %v, want %v", got, tc.want)
			}
		})
	}
}

func infraPolicies(names ...string) []any {
	out := []any{}
	for i, n := range names {
		out = append(out, map[string]any{
			"name": n, "status": "Ready", "zoneCount": int64(i + 1), "storagePolicies": []any{"sp-" + n},
			"vmClasses": []any{map[string]any{"name": "small", "requests": map[string]any{"cpu": "2", "memory": "8"}}},
		})
	}
	return out
}

func TestInfrastructurePolicies(t *testing.T) {
	withAllowed := func(allowed any) map[string]any {
		fields := map[string]any{}
		if allowed != nil {
			fields["allowedInfrastructurePolicies"] = allowed
		}
		status := commonRules(fields)
		status["infrastructurePolicies"] = infraPolicies("a", "b", "c")
		return status
	}
	for name, tc := range map[string]struct {
		status map[string]any
		want   []string
	}{
		"absent":          {withAllowed(nil), []string{"a", "b", "c"}},
		"wildcard":        {withAllowed([]any{"*"}), []string{"a", "b", "c"}},
		"named subset":    {withAllowed([]any{"c", "a"}), []string{"a", "c"}},
		"name not listed": {withAllowed([]any{"b", "missing"}), []string{"b"}},
		"[]":              {withAllowed([]any{}), []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			got := []string{}
			for _, ip := range translated(t, tc.status).InfrastructurePolicies {
				got = append(got, ip.Name)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("infrastructure policies = %v, want %v (server order kept)", got, tc.want)
			}
		})
	}

	t.Run("fields", func(t *testing.T) {
		status := map[string]any{"infrastructurePolicies": []any{map[string]any{
			"name": "p", "status": "NotReady", "zoneCount": int64(3), "storagePolicies": []any{"gold", "silver"},
			"vmClasses": []any{map[string]any{"name": "large", "requests": map[string]any{"cpu": "8", "memory": "64"}}},
		}}}
		want := []infrastructurePolicy{{
			Name: "p", Status: "NotReady", ZoneCount: ptr(int64(3)), StoragePolicies: []string{"gold", "silver"},
			VMClasses: []vmClass{{Name: "large", CPU: 8, MemoryGiB: 64}},
		}}
		if got := translated(t, status).InfrastructurePolicies; !reflect.DeepEqual(got, want) {
			t.Errorf("infrastructure_policies = %+v, want %+v", got, want)
		}
	})
	t.Run("cpu and memory as JSON integers", func(t *testing.T) {
		status := map[string]any{"infrastructurePolicies": []any{map[string]any{
			"name": "p", "vmClasses": []any{map[string]any{"name": "c", "requests": map[string]any{"cpu": int64(4), "memory": int64(32)}}},
		}}}
		if got := translated(t, status).InfrastructurePolicies[0].VMClasses[0]; got.CPU != 4 || got.MemoryGiB != 32 {
			t.Errorf("vm class = %+v, want cpu 4, memory_gib 32", got)
		}
	})
	t.Run("zone count zero is kept", func(t *testing.T) {
		status := map[string]any{"infrastructurePolicies": []any{map[string]any{"name": "p", "zoneCount": int64(0)}}}
		if got := translated(t, status).InfrastructurePolicies[0].ZoneCount; got == nil || *got != 0 {
			t.Errorf("zone_count = %v, want 0", got)
		}
	})
	t.Run("zone count absent is null", func(t *testing.T) {
		status := map[string]any{"infrastructurePolicies": []any{map[string]any{"name": "p"}}}
		if got := translated(t, status).InfrastructurePolicies[0].ZoneCount; got != nil {
			t.Errorf("zone_count = %v, want null", *got)
		}
	})
}

func TestBackupLocations(t *testing.T) {
	for name, tc := range map[string]struct {
		status  map[string]any
		want    []string
		wantAny bool
	}{
		"absent":   {commonRules(map[string]any{}), []string{}, true},
		"wildcard": {commonRules(map[string]any{"allowedBackupLocations": []any{"*"}}), []string{}, true},
		"names":    {commonRules(map[string]any{"allowedBackupLocations": []any{"s3-a", "s3-b"}}), []string{"s3-a", "s3-b"}, false},
		"[]":       {commonRules(map[string]any{"allowedBackupLocations": []any{}}), []string{}, false},
	} {
		t.Run(name, func(t *testing.T) {
			p := translated(t, tc.status)
			if !reflect.DeepEqual(p.BackupLocations, tc.want) || p.AnyBackupLocation != tc.wantAny {
				t.Errorf("backup_locations = %v, any_backup_location = %t; want %v, %t", p.BackupLocations, p.AnyBackupLocation, tc.want, tc.wantAny)
			}
		})
	}
}

func TestStates(t *testing.T) {
	for name, tc := range map[string]struct {
		list any
		want string
	}{
		"absent":       {nil, stateOptional},
		"wildcard":     {[]any{"*"}, stateOptional},
		"on and off":   {[]any{"on", "off"}, stateOptional},
		"on":           {[]any{"on"}, stateRequired},
		"off":          {[]any{"off"}, stateForbidden},
		"[]":           {[]any{}, stateNotPermitted},
		"on, wildcard": {[]any{"on", "*"}, stateOptional},
	} {
		t.Run(name, func(t *testing.T) {
			backupConfig, commonFields := map[string]any{}, map[string]any{}
			if tc.list != nil {
				backupConfig["allowedStates"] = tc.list
				commonFields["allowedMaintenanceWindowStates"] = tc.list
			}
			p := translated(t, pgPolicy(map[string]any{"backupConfig": backupConfig, "common": commonFields}))
			if p.Backups != tc.want || p.MaintenanceWindow != tc.want {
				t.Errorf("backups = %q, maintenance_window = %q, want %q", p.Backups, p.MaintenanceWindow, tc.want)
			}
		})
	}
	// The two lists are read from different fields: a policy may require one and forbid the other.
	t.Run("backups and maintenance window differ", func(t *testing.T) {
		p := translated(t, pgPolicy(map[string]any{
			"backupConfig": map[string]any{"allowedStates": []any{"on"}},
			"common":       map[string]any{"allowedMaintenanceWindowStates": []any{"off"}},
		}))
		if p.Backups != stateRequired || p.MaintenanceWindow != stateForbidden {
			t.Errorf("backups = %q, maintenance_window = %q, want required, forbidden", p.Backups, p.MaintenanceWindow)
		}
		p = translated(t, pgPolicy(map[string]any{
			"backupConfig": map[string]any{"allowedStates": []any{}},
			"common":       map[string]any{"allowedMaintenanceWindowStates": []any{"*"}},
		}))
		if p.Backups != stateNotPermitted || p.MaintenanceWindow != stateOptional {
			t.Errorf("backups = %q, maintenance_window = %q, want not_permitted, optional", p.Backups, p.MaintenanceWindow)
		}
	})
	t.Run("no backupConfig", func(t *testing.T) {
		if got := translated(t, pgPolicy(map[string]any{})).Backups; got != stateOptional {
			t.Errorf("backups = %q, want optional", got)
		}
	})
}

func TestVersions(t *testing.T) {
	entry := func(serviceType string, versions ...string) map[string]any {
		list := []any{}
		for _, v := range versions {
			list = append(list, map[string]any{"version": v, "releaseNotesLink": "https://example.invalid"})
		}
		return map[string]any{"serviceType": serviceType, "versions": list}
	}
	for name, tc := range map[string]struct {
		entries []any
		want    []string
	}{
		"no entries":          {nil, []string{}},
		"no PostgreSQL entry": {[]any{entry("vmware-sql-mysql", "8.4")}, []string{}},
		"MySQL and PostgreSQL": {
			[]any{entry("vmware-sql-mysql", "8.4"), entry(vcfatypes.PostgresServiceType, "17.7+vmware.v9.0.2.0", "16.11")},
			[]string{"17.7+vmware.v9.0.2.0", "16.11"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			status := map[string]any{}
			if tc.entries != nil {
				status["dataServiceVersions"] = tc.entries
			}
			if got := translated(t, status).Versions; !reflect.DeepEqual(got, tc.want) {
				t.Errorf("versions = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestLimitsAndSchedules(t *testing.T) {
	t.Run("absent limits are null", func(t *testing.T) {
		p := translated(t, map[string]any{})
		if p.StorageSpaceMin != nil || p.StorageSpaceMax != nil || p.BackupRetentionDaysMin != nil || p.BackupRetentionDaysMax != nil {
			t.Errorf("limits = %+v, want all null", p)
		}
		if len(p.RequiredBackupSchedules) != 0 || p.RequiredBackupSchedules == nil {
			t.Errorf("required_backup_schedules = %#v, want an empty list", p.RequiredBackupSchedules)
		}
	})
	t.Run("stated", func(t *testing.T) {
		status := pgPolicy(map[string]any{
			"common": map[string]any{"allowedStorageSpace": map[string]any{"min": "20Gi", "max": "1T"}},
			"backupConfig": map[string]any{
				"allowedRetentionDays": map[string]any{"min": int64(7), "max": int64(30)},
				"requiredSchedules": []any{
					map[string]any{"name": "nightly", "type": "full", "schedule": "0 1 * * *"},
					map[string]any{"name": "hourly", "type": "incremental", "schedule": "0 * * * *"},
				},
			},
		})
		p := translated(t, status)
		if *p.StorageSpaceMin != "20Gi" || *p.StorageSpaceMax != "1T" || *p.BackupRetentionDaysMin != 7 || *p.BackupRetentionDaysMax != 30 {
			t.Errorf("limits = %s %s %d %d", *p.StorageSpaceMin, *p.StorageSpaceMax, *p.BackupRetentionDaysMin, *p.BackupRetentionDaysMax)
		}
		want := []backupSchedule{{"nightly", "full", "0 1 * * *"}, {"hourly", "incremental", "0 * * * *"}}
		if !reflect.DeepEqual(p.RequiredBackupSchedules, want) {
			t.Errorf("required_backup_schedules = %v, want %v", p.RequiredBackupSchedules, want)
		}
	})
	t.Run("only min", func(t *testing.T) {
		p := translated(t, commonRules(map[string]any{"allowedStorageSpace": map[string]any{"min": "10Gi"}}))
		if p.StorageSpaceMin == nil || *p.StorageSpaceMin != "10Gi" || p.StorageSpaceMax != nil {
			t.Errorf("storage limits = %v, %v", p.StorageSpaceMin, p.StorageSpaceMax)
		}
	})
}

func TestNoMatchingPolicyTakesDefaults(t *testing.T) {
	p := translated(t, map[string]any{"policies": []any{}})
	want := &policy{
		Versions:                []string{},
		AllowedVersionPrefixes:  []string{"*"},
		InfrastructurePolicies:  []infrastructurePolicy{},
		AllowedReplicas:         []int64{0, 1},
		BackupLocations:         []string{},
		AnyBackupLocation:       true,
		Backups:                 stateOptional,
		MaintenanceWindow:       stateOptional,
		RequiredBackupSchedules: []backupSchedule{},
	}
	if !reflect.DeepEqual(p, want) {
		t.Errorf("policy = %+v, want %+v", p, want)
	}
}

func TestConversionErrors(t *testing.T) {
	class := func(cpu, memory any) map[string]any {
		return map[string]any{"infrastructurePolicies": []any{map[string]any{
			"name": "p", "vmClasses": []any{map[string]any{"name": "c", "requests": map[string]any{"cpu": cpu, "memory": memory}}},
		}}}
	}
	for name, tc := range map[string]struct {
		status map[string]any
		want   string
	}{
		"cpu not an integer":    {class("2.5", "8"), "Infrastructure policy `p`, VM class `c`: `cpu` is `2.5`, expected an integer."},
		"cpu a quantity":        {class("500m", "8"), "Infrastructure policy `p`, VM class `c`: `cpu` is `500m`, expected an integer."},
		"cpu empty":             {class("", "8"), "Infrastructure policy `p`, VM class `c`: `cpu` is ``, expected an integer."},
		"cpu absent":            {class(nil, "8"), "Infrastructure policy `p`, VM class `c`: `cpu` is ``, expected an integer."},
		"cpu a fraction number": {class(2.5, "8"), "Infrastructure policy `p`, VM class `c`: `cpu` is `2.5`, expected an integer."},
		"memory a bool":         {class("2", true), "Infrastructure policy `p`, VM class `c`: `memory` is `true`, expected an integer."},
		"memory with a unit":    {class("2", "8Gi"), "Infrastructure policy `p`, VM class `c`: `memory` is `8Gi`, expected an integer."},
		"zoneCount as a string": {map[string]any{"infrastructurePolicies": []any{map[string]any{"name": "p", "zoneCount": "3"}}}, "Infrastructure policy `p`: `zoneCount` is `3`, expected an integer."},
		"zoneCount fractional":  {map[string]any{"infrastructurePolicies": []any{map[string]any{"name": "p", "zoneCount": 1.5}}}, "Infrastructure policy `p`: `zoneCount` is `1.5`, expected an integer."},
		"retention min string": {
			pgPolicy(map[string]any{"backupConfig": map[string]any{"allowedRetentionDays": map[string]any{"min": "7"}}}),
			"`aggregatePostgresPolicy.backupConfig.allowedRetentionDays.min` is `7`, expected an integer.",
		},
		"retention max fractional": {
			pgPolicy(map[string]any{"backupConfig": map[string]any{"allowedRetentionDays": map[string]any{"max": 7.5}}}),
			"`aggregatePostgresPolicy.backupConfig.allowedRetentionDays.max` is `7.5`, expected an integer.",
		},
		"storage min a number": {
			commonRules(map[string]any{"allowedStorageSpace": map[string]any{"min": int64(20)}}),
			"`aggregatePostgresPolicy.common.allowedStorageSpace.min` is `20`, expected a quantity string.",
		},
		"storage max not a quantity": {
			commonRules(map[string]any{"allowedStorageSpace": map[string]any{"max": "lots"}}),
			"`aggregatePostgresPolicy.common.allowedStorageSpace.max` is `lots`, expected a quantity string.",
		},
	} {
		t.Run(name, func(t *testing.T) {
			p, err := translate(decode(t, tc.status))
			if err == nil {
				t.Fatalf("translate = %+v, want an error", p)
			}
			if p != nil {
				t.Errorf("a failed translation returned a partial policy: %+v", p)
			}
			if err.Error() != tc.want {
				t.Errorf("error = %q\nwant    %q", err, tc.want)
			}
		})
	}
}

func TestReadErrorMessages(t *testing.T) {
	gr := vcfatypes.GetDataServicePolicyBindingGVR().GroupResource()
	wrap := func(err error) error { return fmt.Errorf("error reading resource: %w", err) }
	for name, tc := range map[string]struct {
		err  error
		want string
	}{
		"403":        {wrap(apierrors.NewForbidden(gr, "binding", errors.New("no"))), "The Effective policy for PostgreSQL clusters is not readable in Supervisor namespace `ns` of Project `proj` (HTTP 403). This Terraform provider reads it only from the namespace's DataServicePolicyBinding `binding` and has no Provider admin fallback."},
		"404":        {wrap(apierrors.NewNotFound(gr, "binding")), "The Effective policy for PostgreSQL clusters is not readable in Supervisor namespace `ns` of Project `proj` (HTTP 404). This Terraform provider reads it only from the namespace's DataServicePolicyBinding `binding` and has no Provider admin fallback."},
		"not served": {wrap(apierrors.NewNotFound(gr, "")), "Supervisor namespace `ns` does not serve infrastructure.dataservices.vmware.com/v1alpha1. Data Services Manager may not be enabled for this region."},
		"other":      {errors.New("boom"), "could not read the DataServicePolicyBinding `binding` in VCF context proj/ns: boom"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := readErrorMessage(tc.err, "proj", "ns"); got != tc.want {
				t.Errorf("message = %q\nwant      %q", got, tc.want)
			}
		})
	}
}

func TestToModelNeverNullLists(t *testing.T) {
	var m vcfaPostgresPolicyModel
	var diags diag.Diagnostics
	p := translated(t, map[string]any{})
	p.toModel(context.Background(), &m, &diags)
	if diags.HasError() {
		t.Fatalf("toModel: %v", diags)
	}
	for name, l := range map[string]interface{ IsNull() bool }{
		"versions": m.Versions, "infrastructure_policies": m.InfrastructurePolicies, "backup_locations": m.BackupLocations,
		"required_backup_schedules": m.RequiredBackupSchedules,
	} {
		if l.IsNull() {
			t.Errorf("%s is null, want an empty list", name)
		}
	}
	if !m.StorageSpaceMin.IsNull() || !m.BackupRetentionDaysMax.IsNull() {
		t.Errorf("absent limits are not null")
	}
	if got := policyID("proj", "ns", "."); got != "proj.ns" {
		t.Errorf("policyID = %q", got)
	}
}

func TestPostgresPolicySchema(t *testing.T) {
	resp := &datasource.SchemaResponse{}
	NewVcfaPostgresPolicyDataSource().Schema(context.Background(), datasource.SchemaRequest{}, resp)
	if diags := resp.Schema.ValidateImplementation(context.Background()); diags.HasError() {
		t.Fatalf("schema: %v", diags)
	}
	for name, a := range resp.Schema.Attributes {
		if name != "context" && !a.IsComputed() {
			t.Errorf("attribute %s is not computed", name)
		}
		if strings.TrimSpace(a.GetDescription()) == "" {
			t.Errorf("attribute %s has no description", name)
		}
	}
}
