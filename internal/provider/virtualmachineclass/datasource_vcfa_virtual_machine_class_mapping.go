// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachineclass

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

// classID joins Project, Supervisor Namespace and name with the import separator.
func classID(project, namespace, name, separator string) string {
	return strings.Join([]string{project, namespace, name}, separator)
}

func mapVirtualMachineClassToModel(class *vcfatypes.VirtualMachineClass, model *vcfaVirtualMachineClassModel) {
	model.Cpus = types.Int64Value(class.Spec.Hardware.Cpus)
	model.Memory = types.StringValue(class.Spec.Hardware.Memory)
	model.Description = types.StringValue(class.Spec.Description)
}
