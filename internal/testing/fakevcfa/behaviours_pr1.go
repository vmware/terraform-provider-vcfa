// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package fakevcfa

// Behaviour registry entries added by PR 1 (Virtual machine, Secret, Namespace subnets).
// The IDs are the ones the Planning repo's spec/pr-1-vm.md section 4 lists.
const (
	BehaviourVMCreated                = "vm.created"
	BehaviourVMDefaultEth0            = "vm.default-eth0"
	BehaviourVMInterfacesImmutable    = "vm.interfaces-immutable"
	BehaviourVMImageRef               = "vm.image-ref"
	BehaviourVMClassImmutable         = "vm.class-immutable"
	BehaviourVMV1alpha5NotServed      = "vm.v1alpha5-not-served"
	BehaviourVMSeedClassesImages      = "vm.seed-classes-images"
	BehaviourVMClusterImagesForbidden = "vm.cluster-images-forbidden"
	BehaviourNSXSeedSubnets           = "nsx.seed-subnets"
	BehaviourSecretTenantWrite        = "secret.tenant-write"
	BehaviourVMTenantListClusterImgs  = "vm.tenant-list-cluster-images"
	BehaviourNSXTenantListSubnets     = "nsx.tenant-list-subnets"
)

const (
	vmOperatorSource  = "https://github.com/vmware-tanzu/vm-operator/tree/770055883feb2b4f250f6da15fbc53543af5d638/api/v1alpha5 (release-vc-9.1.0)"
	nsxOperatorSource = "https://github.com/vmware-tanzu/nsx-operator/tree/v9.1.0"
	vcfaDeployVMDoc   = "https://techdocs.broadcom.com/us/en/vmware-cis/vcf/vcf-9-0-and-later/9-1/administration-sdks-cli-and-tools/about-the-vcf-automation-api/tenant-portal/procedure-to-create-namespace-and-deploy-vm.html"
)

func init() {
	register(Behaviour{
		ID:          BehaviourVMCreated,
		Description: "A created VM gets VirtualMachineCreated=True, the requested power state and a primary IPv4 address after a few reads.",
		Evidence:    Reported,
		Source:      "condition documented: " + vcfaDeployVMDoc + "; status fields reported: " + vmOperatorSource,
	})
	register(Behaviour{
		ID:          BehaviourVMDefaultEth0,
		Description: "A VM created without interfaces gets eth0 on the default subnet set written back to spec.network.interfaces.",
		Evidence:    Reported,
		Source:      vmOperatorSource,
	})
	register(Behaviour{
		ID:          BehaviourVMInterfacesImmutable,
		Description: "A change to spec.network.interfaces is rejected.",
		Evidence:    Reported,
		Source:      vmOperatorSource + " (webhook); lab check 4",
	})
	register(Behaviour{
		ID:          BehaviourVMImageRef,
		Description: "spec.image is filled in from spec.imageName.",
		Evidence:    Reported,
		Source:      vmOperatorSource,
	})
	register(Behaviour{
		ID:          BehaviourVMClassImmutable,
		Description: "A change to spec.className is rejected as immutable.",
		Evidence:    Scenario,
		Source:      "lab check 22",
		OptIn:       true,
	})
	register(Behaviour{
		ID:          BehaviourVMV1alpha5NotServed,
		Description: "vmoperator.vmware.com/v1alpha5 is not served.",
		Evidence:    Scenario,
		Source:      "lab check 21",
		OptIn:       true,
	})
	register(Behaviour{
		ID:          BehaviourVMSeedClassesImages,
		Description: "VM classes, namespace images and cluster-wide images are seeded: names from the documented procedure, shapes reported, sizes and display names illustrative.",
		Evidence:    Documented,
		Source:      "names: " + vcfaDeployVMDoc + "; shapes: " + vmOperatorSource,
	})
	register(Behaviour{
		ID:          BehaviourVMClusterImagesForbidden,
		Description: "Listing cluster-wide VM images returns 403.",
		Evidence:    Scenario,
		Source:      "lab check 20",
		OptIn:       true,
	})
	register(Behaviour{
		ID:          BehaviourNSXSeedSubnets,
		Description: "Every Supervisor namespace has Subnet and SubnetSet objects, one of them shared.",
		Evidence:    Reported,
		Source:      nsxOperatorSource + "; the shared object's name is proposed, lab check 5",
	})
	register(Behaviour{
		ID:          BehaviourVMTenantListClusterImgs,
		Description: "A Tenant may list cluster-wide VM images (ClusterVirtualMachineImage) at its Supervisor namespace endpoint.",
		Evidence:    Proposed,
		Source:      "lab check 20",
	})
	register(Behaviour{
		ID:          BehaviourNSXTenantListSubnets,
		Description: "A Tenant may list Subnet and SubnetSet objects in its Supervisor namespace.",
		Evidence:    Proposed,
		Source:      "lab check 24",
	})
	register(Behaviour{
		ID:          BehaviourSecretTenantWrite,
		Description: "A Tenant may create, patch and delete Secrets in its Supervisor namespace.",
		Evidence:    Proposed,
		Source:      "lab check 18",
	})
}
