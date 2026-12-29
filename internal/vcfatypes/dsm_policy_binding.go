// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package vcfatypes

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// The Data Services Manager types below hold only the DataServicePolicyBinding status fields that
// vcfa_postgres_policy reads. Field names and types are documented in the DSM Kubernetes API
// reference, 9.1.2.0 (the same in 9.1.1.0):
// https://developer.broadcom.com/xapis/vmware-data-services-manager-kubernetes-api/latest/dsm-k8s-api.html#dataservicepolicybindingstatus
//
// List fields whose absence means something different from an empty list are pointers: nil is
// absent. Scalars whose type the Terraform provider checks itself, so that a wrong value fails with
// an error naming the field, are kept untyped.

const (
	DSMInfrastructureGroup   = "infrastructure.dataservices.vmware.com"
	DSMInfrastructureVersion = "v1alpha1"

	DataServicePolicyBindingKind = "DataServicePolicyBinding"
	// DataServicePolicyBindingResource is the plural. It follows Kubernetes' default and is
	// proposed (lab check 25).
	DataServicePolicyBindingResource = "dataservicepolicybindings"
	// DataServicePolicyBindingName is the name of the one binding in every Supervisor namespace
	// (documented).
	DataServicePolicyBindingName = "binding"

	// PostgresServiceType is the serviceType of PostgreSQL in status.dataServiceVersions. It is
	// documented for DataServiceVersion.spec.serviceType; that the binding uses it is proposed
	// (lab check 26).
	PostgresServiceType = "vmware-sql-postgres"
)

const LabelPostgresPolicy = "Effective policy for PostgreSQL clusters"

// DataServicePolicyBinding is the DSM policy binding of a Supervisor namespace, a namespaced kind.
type DataServicePolicyBinding struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Status DataServicePolicyBindingStatus `json:"status,omitempty"`
}

// DataServicePolicyBindingStatus is the observed state of the binding: the Effective policy per
// engine, and the versions and infrastructure policies it references.
type DataServicePolicyBindingStatus struct {
	AggregatePostgresPolicy *AggregatePostgresPolicy      `json:"aggregatePostgresPolicy,omitempty"`
	DataServiceVersions     []DataServiceVersionBinding   `json:"dataServiceVersions,omitempty"`
	InfrastructurePolicies  []InfrastructurePolicyBinding `json:"infrastructurePolicies,omitempty"`
}

// AggregatePostgresPolicy is the effective policy for PostgresCluster, a logical AND of every
// matching policy.
type AggregatePostgresPolicy struct {
	Common AggregateCommonPolicy `json:"common,omitempty"`
	// AllowedReplicas holds -1, 0 or 1. Absent or [-1] means "allow all".
	AllowedReplicas *[]int64 `json:"allowedReplicas,omitempty"`
	// AllowedVersions holds version prefixes. Absent or ["*"] means "allow all".
	AllowedVersions *[]string              `json:"allowedVersions,omitempty"`
	BackupConfig    *AggregateBackupConfig `json:"backupConfig,omitempty"`
}

// AggregateCommonPolicy holds the policy elements shared by every data service type.
type AggregateCommonPolicy struct {
	AllowedBackupLocations         *[]string `json:"allowedBackupLocations,omitempty"`
	AllowedInfrastructurePolicies  *[]string `json:"allowedInfrastructurePolicies,omitempty"`
	AllowedMaintenanceWindowStates *[]string `json:"allowedMaintenanceWindowStates,omitempty"`
	// AllowedStorageSpace bounds are strings in the documented form (quantities).
	AllowedStorageSpace *AllowedRange `json:"allowedStorageSpace,omitempty"`
}

// AggregateBackupConfig holds the backup rules.
type AggregateBackupConfig struct {
	// AllowedRetentionDays bounds are documented as int64.
	AllowedRetentionDays *AllowedRange    `json:"allowedRetentionDays,omitempty"`
	AllowedStates        *[]string        `json:"allowedStates,omitempty"`
	RequiredSchedules    []BackupSchedule `json:"requiredSchedules,omitempty"`
}

// AllowedRange is a min/max range. Each bound is untyped so that the Terraform provider can check
// it: a string quantity for storage space, an integer for retention days. Nil means "no limit".
type AllowedRange struct {
	Min any `json:"min,omitempty"`
	Max any `json:"max,omitempty"`
}

// BackupSchedule is one required backup schedule.
type BackupSchedule struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Schedule string `json:"schedule"`
}

// DataServiceVersionBinding lists the allowed and enabled versions of one data service type.
type DataServiceVersionBinding struct {
	ServiceType string                   `json:"serviceType"`
	Versions    []DataServiceVersionInfo `json:"versions,omitempty"`
}

// DataServiceVersionInfo is one data service version.
type DataServiceVersionInfo struct {
	Version string `json:"version"`
}

// InfrastructurePolicyBinding describes an infrastructure policy the aggregate policies reference.
type InfrastructurePolicyBinding struct {
	Name string `json:"name,omitempty"`
	// Status is the reason of the infrastructure policy's Ready condition.
	Status          string        `json:"status,omitempty"`
	StoragePolicies []string      `json:"storagePolicies,omitempty"`
	VMClasses       []VMClassInfo `json:"vmClasses,omitempty"`
	// ZoneCount is documented as an integer; untyped so that the Terraform provider can check it.
	ZoneCount any `json:"zoneCount,omitempty"`
}

// VMClassInfo is a VM class of an infrastructure policy.
type VMClassInfo struct {
	Name     string           `json:"name,omitempty"`
	Requests VMClassResources `json:"requests,omitempty"`
}

// VMClassResources holds a VM class's requests. Both are documented as integer strings: cpu in
// vCPUs, memory in GiB. They are untyped so that the Terraform provider can check them itself and
// name the field when a value is not an integer.
type VMClassResources struct {
	CPU    any `json:"cpu,omitempty"`
	Memory any `json:"memory,omitempty"`
}

// GetDataServicePolicyBindingGVR returns the GroupVersionResource of DataServicePolicyBinding.
func GetDataServicePolicyBindingGVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{Group: DSMInfrastructureGroup, Version: DSMInfrastructureVersion, Resource: DataServicePolicyBindingResource}
}
