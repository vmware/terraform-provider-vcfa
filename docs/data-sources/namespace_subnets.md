---
page_title: "VMware Cloud Foundation Automation: vcfa_namespace_subnets"
subcategory: ""
description: |-
  Provides a data source to list the subnets of a Supervisor Namespace in VMware Cloud Foundation Automation.
---

# vcfa_namespace_subnets

Provides a data source to list the Namespace subnets of a Supervisor Namespace: its NSX `Subnet` and `SubnetSet` objects (`crd.nsx.vmware.com/v1alpha1`). Use it to choose the `subnet` or `subnet_set` of a network interface in [`vcfa_virtual_machine`](/providers/vmware/vcfa/latest/docs/resources/virtual_machine), for example the in-namespace name of a shared Organization subnet. There are no filter arguments: filter the list with Terraform expressions.

_Used by: **Tenant**_

## Example Usage

```hcl
data "vcfa_namespace_subnets" "team_a" {
  context = {
    project   = "team-a"
    namespace = "team-a-x7k2p"
  }
}

locals {
  shared_subnet = one([for s in data.vcfa_namespace_subnets.team_a.subnets : s.name if s.shared])
}
```

## Argument Reference

- `context` - (Required) The Supervisor Namespace, with `project` and `namespace`.

## Attribute Reference

- `id` - The Project and Supervisor Namespace, joined by the import separator.
- `subnets` - The `Subnet` and `SubnetSet` objects, sorted by kind, then name. Each has:
  - `name` - Name of the object.
  - `kind` - `Subnet` or `SubnetSet`.
  - `shared` - Whether a `Subnet` is shared. Always `false` for a `SubnetSet`.
  - `access_mode` - Access mode, such as `Private` or `Public`.
  - `network_addresses` - Network addresses in CIDR form. For a `SubnetSet`, those of all its member subnets.
  - `ready` - Whether the `Ready` condition is `True`.
