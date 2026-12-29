// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package common

import (
	"fmt"
	"strings"
)

// SupervisorNamespaceObjectID joins the Project, Supervisor Namespace and name of an object in a
// Supervisor Namespace with the import separator.
func SupervisorNamespaceObjectID(project, namespace, name, separator string) string {
	return strings.Join([]string{project, namespace, name}, separator)
}

// ParseSupervisorNamespaceObjectID splits an ID of the form project<sep>namespace<sep>name.
// Kubernetes names may contain '.', the default separator, so the split stops after the
// Supervisor Namespace and the name keeps any further separators.
func ParseSupervisorNamespaceObjectID(id, separator string) (project, namespace, name string, err error) {
	parts := strings.SplitN(id, separator, 3)
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return "", "", "", fmt.Errorf("expected an ID of the form project%snamespace%sname, got %q", separator, separator, id)
	}
	return parts[0], parts[1], parts[2], nil
}
