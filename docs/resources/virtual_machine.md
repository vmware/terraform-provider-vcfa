---
page_title: "VMware Cloud Foundation Automation: vcfa_virtual_machine"
subcategory: ""
description: |-
  Provides a resource to manage a Virtual Machine in a Supervisor Namespace of VMware Cloud Foundation Automation.
---

# vcfa_virtual_machine

Provides a resource to manage a Virtual Machine in a Supervisor Namespace of VMware Cloud Foundation Automation, through the VM Service API (`vmoperator.vmware.com/v1alpha5` `VirtualMachine`). No other API version is used: if the Supervisor Namespace does not serve `v1alpha5`, every operation fails with an error naming the version.

_Used by: **Tenant**_

-> Cloud-init and sysprep data are passed only as a reference to a Secret, normally a [`vcfa_secret`](/providers/vmware/vcfa/latest/docs/resources/secret). `vcfa_secret` needs Terraform 1.11 or later, or OpenTofu 1.11 or later.

## Example Usage

```hcl
locals {
  team_a_ns = {
    project   = "team-a"
    namespace = "team-a-x7k2p"
  }
}

data "vcfa_virtual_machine_image" "ubuntu" {
  context      = local.team_a_ns
  display_name = "ubuntu-24.04"
}

data "vcfa_namespace_subnets" "team_a" {
  context = local.team_a_ns
}

resource "vcfa_secret" "web_init" {
  context         = local.team_a_ns
  name            = "web-cloud-init"
  data_wo         = { "user-data" = file("${path.module}/cloud-init.yaml") }
  data_wo_version = 1
}

resource "vcfa_virtual_machine" "web" {
  context       = local.team_a_ns
  name          = "web-1"
  class         = "best-effort-small"
  image         = data.vcfa_virtual_machine_image.ubuntu.resource_name
  storage_class = "vsan-default-storage-policy"

  cloud_init_secret = {
    name = vcfa_secret.web_init.name
    key  = "user-data"
  }

  network_interfaces = [
    {
      name   = "eth0"
      subnet = one([for s in data.vcfa_namespace_subnets.team_a.subnets : s.name if s.shared])
    },
  ]
}
```

## Argument Reference

The following arguments are supported:

- `context` - (Required) The Supervisor Namespace of the Virtual Machine. Changing it forces a new resource to be created:
  - `project` - (Required) Name of the Project.
  - `namespace` - (Required) Name of the Supervisor Namespace.
- `name` - (Required) Name of the Virtual Machine, a Kubernetes name. Changing it forces a new resource to be created.
- `class` - (Required) Name of the VM class, see [`vcfa_virtual_machine_class`](/providers/vmware/vcfa/latest/docs/data-sources/virtual_machine_class). A change is sent in place; see the class change note below.
- `image` - (Required) Image to deploy, normally the `resource_name` of [`vcfa_virtual_machine_image`](/providers/vmware/vcfa/latest/docs/data-sources/virtual_machine_image). Changing it forces a new resource to be created.
- `storage_class` - (Required) Storage class of the Virtual Machine's disks. Changing it forces a new resource to be created.
- `power_state` - (Optional) `PoweredOn` or `PoweredOff`. When unset, the server default (`PoweredOn`) applies, and a power change made outside Terraform is not drift. When set, a different power state is drift and is changed back. Powering off uses the server's default mode (`TrySoft`).
- `cloud_init_secret` - (Optional) The Secret key holding the cloud-init data. Conflicts with `sysprep_secret`:
  - `name` - (Required) Name of a Secret in the same Supervisor Namespace.
  - `key` - (Required) Key of the Secret. There is no default key.
- `sysprep_secret` - (Optional) The Secret key holding the sysprep XML, with the same `name` and `key` fields. Conflicts with `cloud_init_secret`.
- `network_interfaces` - (Optional) Up to 10 network interfaces. When unset, nothing is sent and the server adds `eth0` on the Supervisor Namespace's default subnet set; that interface shows in `status_network_interfaces` only. When set, Terraform owns the whole list, and an out-of-band change is drift. Any change to the list forces a new resource to be created. Each entry has:
  - `name` - (Required) Interface name, such as `eth0`, matching `^[a-z0-9]{2,}$`. Names must be unique.
  - `subnet` - (Optional) Name of a `Subnet` in the Supervisor Namespace.
  - `subnet_set` - (Optional) Name of a `SubnetSet` in the Supervisor Namespace. Exactly one of `subnet` and `subnet_set` is required. The SubnetPort name `<vm>-<subnet>-<interface>` must be a valid DNS subdomain.
- `wait_for_ip` - (Optional) Whether create and update wait, when the Virtual Machine is powered on, for a primary IPv4 or IPv6 address. Defaults to `true`.
- `timeouts` - (Optional) `create` and `update` default to `30m`, `delete` to `15m`.

Adding, removing or switching between `cloud_init_secret` and `sysprep_secret` forces a new resource to be created. Changing their `name` or `key` is sent in place.

## Attribute Reference

In addition to the arguments above, the following computed attributes are exported:

- `id` - The Project, Supervisor Namespace and name, joined by the import separator.
- `uid` - Kubernetes UID of the Virtual Machine.
- `status_power_state` - Observed power state.
- `primary_ip4`, `primary_ip6` - Primary IP addresses.
- `bios_uuid`, `instance_uuid` - BIOS and instance UUIDs of the Virtual Machine.
- `image_kind`, `image_resource_name` - The image the server resolved: kind `VirtualMachineImage` (Supervisor Namespace) or `ClusterVirtualMachineImage` (cluster-wide), and its name.
- `status_network_interfaces` - The interfaces as the server stores them, each with `name`, `kind` (`Subnet` or `SubnetSet`) and `network_name`. An empty `network_name` is the default subnet set.

## Creating and waiting

Create and update wait for the `VirtualMachineCreated` condition, the desired power state and, when powered on and `wait_for_ip` is true, a primary IP address. On timeout the error lists every `False` condition. A failed or timed-out create leaves the Virtual Machine in state, tainted. A failed update fails the apply and records what the server reports.

~> **Note:** A pre-issued `token` (`auth_type = "token"`) cannot be renewed and can expire during a long create: the apply then fails at once. The `integrated`, `api_token`, `api_token_file` and `service_account_token_file` login types let the provider log in again once when the session token expires during a wait.

~> **Note:** Changing the referenced bootstrap Secret, or its data, may not take effect on a Virtual Machine that has already bootstrapped. Raising `data_wo_version` on the Secret never touches the Virtual Machine.

~> **Note:** A `class` change is applied in place only when the Supervisor has VM resize enabled. Otherwise the API rejects it, and the error suggests replacing the Virtual Machine with `terraform apply -replace=<address>`. The provider never power-cycles a Virtual Machine to resize it.

~> **Note:** Any change to `network_interfaces` replaces the Virtual Machine, including going from unset to set.

## Shared Organization subnets

The name under which a shared Organization subnet appears in a Supervisor Namespace is not fixed by the provider. Find it with [`vcfa_namespace_subnets`](/providers/vmware/vcfa/latest/docs/data-sources/namespace_subnets), filtering on `shared`, as in the example above.

## Importing

~> **Note:** The current implementation of Terraform import can only import resources into the state. It does not generate configuration. However, an experimental feature in Terraform 1.5+ allows also code generation. See [Importing resources][importing-resources] for more information.

An existing Virtual Machine can be [imported][docs-import] into this resource via its Project, Supervisor Namespace and name, joined by the import separator (`.` by default):

```shell
terraform import vcfa_virtual_machine.web "team-a.team-a-x7k2p.web-1"
```

All arguments are read back. `network_interfaces` stays unset if the Virtual Machine has only the defaulted `eth0`.

[docs-import]: https://developer.hashicorp.com/terraform/cli/import
[importing-resources]: /providers/vmware/vcfa/latest/docs/guides/importing_resources
