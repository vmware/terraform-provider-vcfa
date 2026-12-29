// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package fakevcfa

// Behaviour registry entries added by PR 2 (PostgreSQL policy discovery).
// The IDs are the ones the Planning repo's spec/pr-2-postgres-policy.md section 4 lists.
const (
	BehaviourDSMServed            = "dsm.served"
	BehaviourDSMAPIToken          = "dsm.api-token" // #nosec G101 -- a behaviour ID, not a credential
	BehaviourDSMBindingPath       = "dsm.binding-path"
	BehaviourDSMBindingSeed       = "dsm.binding-seed"
	BehaviourDSMBindingStatus     = "dsm.binding-status"
	BehaviourDSMBindingUnreadable = "dsm.binding-unreadable"
	BehaviourDSMNotServed         = "dsm.not-served"
	// BehaviourDSMPostgresServiceType is not in the spec's table: it makes lab check 26 show in the
	// run's list of proposed behaviours, which dsm.binding-seed (documented) cannot.
	BehaviourDSMPostgresServiceType = "dsm.postgres-service-type"
)

// dsmAPIReference is the DSM Kubernetes API reference the binding's status shape follows.
const dsmAPIReference = "https://developer.broadcom.com/xapis/vmware-data-services-manager-kubernetes-api/latest/dsm-k8s-api.html (9.1.2.0)"

func init() {
	register(Behaviour{
		ID:          BehaviourDSMServed,
		Description: "The DSM API groups are served at the Supervisor namespace endpoint.",
		Evidence:    Proposed,
		Source:      "lab check 1",
	})
	register(Behaviour{
		ID:          BehaviourDSMAPIToken,
		Description: "An access token exchanged from an API token is accepted at the Supervisor namespace endpoint for DSM kinds.",
		Evidence:    Proposed,
		Source:      "lab check 2",
	})
	register(Behaviour{
		ID:          BehaviourDSMBindingPath,
		Description: "The policy binding is at namespaces/<supervisor namespace>/dataservicepolicybindings/binding.",
		Evidence:    Proposed,
		Source:      "lab check 25",
	})
	register(Behaviour{
		ID: BehaviourDSMBindingSeed,
		Description: "Every Supervisor namespace has a DataServicePolicyBinding named binding, with one PostgreSQL version entry " +
			"under serviceType vmware-sql-postgres, two infrastructure policies and wildcard rules.",
		Evidence: Documented,
		Source:   "shape: " + dsmAPIReference + "; the serviceType value is proposed, lab check 26",
	})
	register(Behaviour{
		ID:          BehaviourDSMPostgresServiceType,
		Description: "In the policy binding's status.dataServiceVersions, PostgreSQL versions carry serviceType vmware-sql-postgres.",
		Evidence:    Proposed,
		Source:      "lab check 26",
	})
	register(Behaviour{
		ID:          BehaviourDSMBindingStatus,
		Description: "A test replaces the policy binding's status with a fixture of its choice.",
		Evidence:    Scenario,
		Source:      "test-programmed fixture; fixtures follow " + dsmAPIReference,
		OptIn:       true,
	})
	register(Behaviour{
		ID:          BehaviourDSMBindingUnreadable,
		Description: "The policy binding answers 403, or has been deleted (404).",
		Evidence:    Scenario,
		Source:      "test-programmed failure",
		OptIn:       true,
	})
	register(Behaviour{
		ID:          BehaviourDSMNotServed,
		Description: "The DSM API groups are not served.",
		Evidence:    Scenario,
		Source:      "lab check 1",
		OptIn:       true,
	})
}
