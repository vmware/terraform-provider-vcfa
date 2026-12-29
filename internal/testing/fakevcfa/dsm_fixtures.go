// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package fakevcfa

// DataServicePolicyBinding status fixtures. Every field follows the DSM Kubernetes API reference,
// 9.1.2.0, section "DataServicePolicyBinding.status" and the sections it links:
// https://developer.broadcom.com/xapis/vmware-data-services-manager-kubernetes-api/latest/dsm-k8s-api.html#dataservicepolicybindingstatus
// Names and values are illustrative. The version form "17.7+vmware.v9.0.2.0" is the one the DSM
// API samples use (https://developer.broadcom.com/xapis/vmware-data-services-manager-kubernetes-api/latest/api-samples.html).

// Seeded values of PolicyStatusSeed, for test assertions.
const (
	SeedPostgresVersion       = "17.7+vmware.v9.0.2.0"
	SeedInfrastructurePolicy  = "fake-infra-policy-a"
	SeedInfrastructurePolicyB = "fake-infra-policy-b"
	SeedStoragePolicy         = "fake-storage-policy"
	SeedDSMVMClass            = "fake-dsm-small"
)

// postgresVersions is the dataServiceVersions entry of PostgreSQL (#dataservicepolicybindingstatusdataserviceversionsindex).
func postgresVersions(versions ...string) map[string]any {
	list := make([]any, 0, len(versions))
	for _, v := range versions {
		list = append(list, map[string]any{"version": v, "releaseNotesLink": "https://example.invalid/release-notes"})
	}
	return map[string]any{"serviceType": "vmware-sql-postgres", "versions": list}
}

// infrastructurePolicyStatus is one infrastructurePolicies entry
// (#dataservicepolicybindingstatusinfrastructurepoliciesindex). cpu and memory are integer strings
// (#dataservicepolicybindingstatusinfrastructurepoliciesindexvmclassesindexrequests).
func infrastructurePolicyStatus(name string, zoneCount int64, cpu, memory string) map[string]any {
	return map[string]any{
		"name":            name,
		"status":          "Ready",
		"zoneCount":       zoneCount,
		"isSupervisor":    true,
		"storagePolicies": []any{SeedStoragePolicy},
		"vmClasses": []any{map[string]any{
			"name":     SeedDSMVMClass,
			"requests": map[string]any{"cpu": cpu, "memory": memory},
		}},
	}
}

func seedReferencedKinds() map[string]any {
	return map[string]any{
		"dataServiceVersions": []any{
			map[string]any{"serviceType": "vmware-sql-mysql", "versions": []any{map[string]any{"version": "8.4.5+vmware.v9.0.2.0", "releaseNotesLink": "https://example.invalid/release-notes"}}},
			postgresVersions(SeedPostgresVersion, "16.11+vmware.v9.0.2.0"),
		},
		"infrastructurePolicies": []any{
			infrastructurePolicyStatus(SeedInfrastructurePolicy, 1, "2", "8"),
			infrastructurePolicyStatus(SeedInfrastructurePolicyB, 3, "4", "16"),
		},
	}
}

// PolicyStatusSeed is the status every seeded binding has (dsm.binding-seed): one PostgreSQL
// version entry, two infrastructure policies, and an aggregate PostgreSQL policy whose rules are
// all wildcards (#dataservicepolicybindingstatusaggregatepostgrespolicy).
func PolicyStatusSeed() map[string]any {
	status := seedReferencedKinds()
	status["aggregatePostgresPolicy"] = map[string]any{
		"allowedReplicas": []any{int64(-1)},
		"allowedVersions": []any{"*"},
		"common": map[string]any{
			"allowedBackupLocations":         []any{"*"},
			"allowedInfrastructurePolicies":  []any{"*"},
			"allowedMaintenanceWindowStates": []any{"*"},
		},
		"backupConfig": map[string]any{"allowedStates": []any{"*"}},
	}
	status["policies"] = []any{}
	return status
}

// PolicyStatusAbsentRules has every rule of the aggregate PostgreSQL policy absent, so each takes
// its documented default ("allow all", "no limit").
func PolicyStatusAbsentRules() map[string]any {
	status := seedReferencedKinds()
	status["aggregatePostgresPolicy"] = map[string]any{"common": map[string]any{}}
	return status
}

// PolicyStatusExplicit states every rule as an explicit list or range.
func PolicyStatusExplicit() map[string]any {
	status := seedReferencedKinds()
	status["aggregatePostgresPolicy"] = map[string]any{
		"allowedReplicas": []any{int64(1), int64(0)},
		"allowedVersions": []any{"17.", "16.11"},
		"common": map[string]any{
			"allowedBackupLocations":         []any{"fake-backup-location"},
			"allowedInfrastructurePolicies":  []any{SeedInfrastructurePolicyB, "fake-infra-policy-missing"},
			"allowedMaintenanceWindowStates": []any{"on"},
			"allowedStorageSpace":            map[string]any{"min": "20Gi", "max": "1Ti"},
		},
		"backupConfig": map[string]any{
			"allowedStates":        []any{"on"},
			"allowedRetentionDays": map[string]any{"min": int64(7), "max": int64(30)},
			"requiredSchedules": []any{
				map[string]any{"name": "nightly", "type": "full", "schedule": "0 1 * * *"},
				map[string]any{"name": "hourly", "type": "incremental", "schedule": "0 * * * *"},
			},
		},
	}
	return status
}

// PolicyStatusEmptyLists states every list rule as an empty list: no version, no replica count,
// no backup location and no state is allowed, so no PostgreSQL cluster is permitted. It also lists
// no versions and no infrastructure policies.
func PolicyStatusEmptyLists() map[string]any {
	return map[string]any{
		"dataServiceVersions":    []any{},
		"infrastructurePolicies": []any{},
		"aggregatePostgresPolicy": map[string]any{
			"allowedReplicas": []any{},
			"allowedVersions": []any{},
			"common": map[string]any{
				"allowedBackupLocations":         []any{},
				"allowedInfrastructurePolicies":  []any{},
				"allowedMaintenanceWindowStates": []any{},
			},
			"backupConfig": map[string]any{"allowedStates": []any{}},
		},
	}
}

// PolicyStatusNonIntegerCPU is the seeded status with a VM class whose cpu is not an integer.
func PolicyStatusNonIntegerCPU() map[string]any {
	status := PolicyStatusSeed()
	status["infrastructurePolicies"] = []any{infrastructurePolicyStatus(SeedInfrastructurePolicy, 1, "2.5", "8")}
	return status
}

// PolicyStatusNoMatchingPolicy is a binding that matches no policy: the status lists no
// aggregate PostgreSQL policy and no matching policies.
func PolicyStatusNoMatchingPolicy() map[string]any {
	return map[string]any{"policies": []any{}}
}
