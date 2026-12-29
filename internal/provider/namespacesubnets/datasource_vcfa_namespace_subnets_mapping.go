// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package namespacesubnets

import (
	"context"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vmware/terraform-provider-vcfa/internal/vcfatypes"
)

// subnetEntry is the plain form of one subnets entry, before conversion to Terraform values.
type subnetEntry struct {
	Name             string
	Kind             string
	Shared           bool
	AccessMode       string
	NetworkAddresses []string
	Ready            bool
}

func isReady(conditions []vcfatypes.NsxCondition) bool {
	for _, c := range conditions {
		if c.Type == "Ready" {
			return c.Status == "True"
		}
	}
	return false
}

// subnetEntries turns Subnet and SubnetSet objects into entries sorted by kind, then name. A
// SubnetSet is never shared, and its addresses are those of its member subnets, in order.
func subnetEntries(subnets []vcfatypes.NsxSubnet, subnetSets []vcfatypes.NsxSubnetSet) []subnetEntry {
	entries := make([]subnetEntry, 0, len(subnets)+len(subnetSets))
	for _, s := range subnets {
		entries = append(entries, subnetEntry{
			Name:             s.Name,
			Kind:             vcfatypes.NsxSubnetKind,
			Shared:           s.Status.Shared,
			AccessMode:       s.Spec.AccessMode,
			NetworkAddresses: append([]string{}, s.Status.NetworkAddresses...),
			Ready:            isReady(s.Status.Conditions),
		})
	}
	for _, s := range subnetSets {
		addresses := []string{}
		for _, member := range s.Status.Subnets {
			addresses = append(addresses, member.NetworkAddresses...)
		}
		entries = append(entries, subnetEntry{
			Name:             s.Name,
			Kind:             vcfatypes.NsxSubnetSetKind,
			AccessMode:       s.Spec.AccessMode,
			NetworkAddresses: addresses,
			Ready:            isReady(s.Status.Conditions),
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Kind != entries[j].Kind {
			return entries[i].Kind < entries[j].Kind
		}
		return entries[i].Name < entries[j].Name
	})
	return entries
}

func subnetsListValue(ctx context.Context, entries []subnetEntry, diags *diag.Diagnostics) types.List {
	values := make([]namespaceSubnet, 0, len(entries))
	for _, e := range entries {
		addresses, d := types.ListValueFrom(ctx, types.StringType, e.NetworkAddresses)
		diags.Append(d...)
		values = append(values, namespaceSubnet{
			Name:             types.StringValue(e.Name),
			Kind:             types.StringValue(e.Kind),
			Shared:           types.BoolValue(e.Shared),
			AccessMode:       types.StringValue(e.AccessMode),
			NetworkAddresses: addresses,
			Ready:            types.BoolValue(e.Ready),
		})
	}
	list, d := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: namespaceSubnetAttrTypes}, values)
	diags.Append(d...)
	return list
}

// subnetsID joins Project and Supervisor Namespace with the import separator.
func subnetsID(project, namespace, separator string) string {
	return strings.Join([]string{project, namespace}, separator)
}
