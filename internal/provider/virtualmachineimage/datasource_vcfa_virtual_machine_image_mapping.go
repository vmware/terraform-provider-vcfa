// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package virtualmachineimage

import (
	"sort"
	"strings"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

// imageMatch is one image whose display name matches.
type imageMatch struct {
	Kind         string
	ResourceName string
}

func (m imageMatch) String() string { return m.Kind + " " + m.ResourceName }

// findImages returns the images of both scopes whose status.name is displayName, Supervisor
// Namespace images first, each scope sorted by resource name.
func findImages(displayName string, namespaceImages, clusterImages []vcfatypes.VirtualMachineImage) []imageMatch {
	var matches []imageMatch
	for _, scope := range []struct {
		kind   string
		images []vcfatypes.VirtualMachineImage
	}{
		{vcfatypes.VirtualMachineImageKind, namespaceImages},
		{vcfatypes.ClusterVirtualMachineImageKind, clusterImages},
	} {
		var names []string
		for _, image := range scope.images {
			if image.Status.Name == displayName {
				names = append(names, image.Name)
			}
		}
		sort.Strings(names)
		for _, name := range names {
			matches = append(matches, imageMatch{Kind: scope.kind, ResourceName: name})
		}
	}
	return matches
}

func describeMatches(matches []imageMatch) string {
	parts := make([]string, 0, len(matches))
	for _, m := range matches {
		parts = append(parts, m.String())
	}
	return strings.Join(parts, ", ")
}

// imageID joins Project, Supervisor Namespace and resource name with the import separator.
func imageID(project, namespace, resourceName, separator string) string {
	return strings.Join([]string{project, namespace, resourceName}, separator)
}
