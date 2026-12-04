---
page_title: "VMware Cloud Foundation Automation: vcfa_transit_gateway"
subcategory: ""
description: |-
  Provides a resource to manage Transit Gateways in VMware Cloud Foundation Automation.
---

# vcfa_transit_gateway

Provides a resource to manage Transit Gateways in VMware Cloud Foundation Automation.

~> **Note:** The default Transit Gateway of a Region, created by the system, can be modified but not deleted.

_Used by: **Tenant**_

## Example Usage

```hcl
resource "vcfa_transit_gateway" "dev" {
  name            = "dev-tgw"
  region_name     = "my-region"
  description     = "Transit Gateway for development"
  transit_subnets = ["100.80.0.0/21"]
}
```

### With a centralized external connection

```hcl
resource "vcfa_transit_gateway" "dev" {
  name        = "dev-tgw"
  region_name = "my-region"

  external_connections = [
    {
      name                        = "gateway"
      centralized_connection_name = "my-provider-gateway"
      route_advertisement_types   = ["Public"]
    }
  ]
}
```

### With a distributed external connection

```hcl
resource "vcfa_transit_gateway" "dev" {
  name        = "dev-tgw"
  region_name = "my-region"

  external_connections = [
    {
      name                             = "vlan"
      distributed_vlan_connection_name = "my-vlan-connection"
    }
  ]
}
```

## Argument Reference

The following arguments are supported:

- `name` - (Required) Name of the Transit Gateway. It must be at most 253 characters, consisting of lowercase alphanumeric characters, '-' or '.', and starting and ending with an alphanumeric character. Changing it forces a new resource.
- `region_name` - (Required) Name of the Region where the Transit Gateway is placed. Changing it forces a new resource.
- `description` - (Optional) Description of the Transit Gateway.
- `transit_subnets` - (Optional) IPv4 CIDRs of the internal VPC attachment networks. When not set, the system assigns them, and they are exported in the state.
- `external_connections` - (Optional) External connections that the Transit Gateway is attached to. The external connections that are not listed are detached, including the ones that were not attached by Terraform, so they must all be listed to keep them:
  - `name` - (Required) Name of the external connection, unique within the Transit Gateway. It must be at most 63 characters, consisting of lowercase alphanumeric characters or '-', and must start and end with an alphanumeric character.
  - `centralized_connection_name` - (Optional) Name of the Provider Gateway to attach.
  - `distributed_vlan_connection_name` - (Optional) Name of the Distributed VLAN Connection to attach.
  - `distributed_vxlan_connection_name` - (Optional) Name of the Distributed VXLAN Connection to attach.
  - `route_advertisement_types` - (Optional) Routes that the Transit Gateway advertises to the connection: `Public` advertises all the public subnets and NAT IPs, and `TGWPrivate` all the private Transit Gateway subnets. Defaults to `Public`.

  Each external connection requires exactly one of `centralized_connection_name`, `distributed_vlan_connection_name` and `distributed_vxlan_connection_name`. The connection must be shared with the Project of the Organization, otherwise NSX rejects the attachment.
- `wait_for_realized` - (Optional) When `true`, create and update operations block until the `Realized` condition of the Transit Gateway and of its external connection attachments is `True`, or the timeout expires. Set it to `false` to return immediately after the API call. Defaults to `true`.
- `timeouts` - (Optional) How long to wait for the `Realized` condition when `wait_for_realized` is `true`:
  - `create` - (Optional) Defaults to `10m`.
  - `update` - (Optional) Defaults to `10m`.

## Attribute Reference

In addition to the arguments above, the following computed attributes are exported:

- `id` - Internal identifier, which is the name of the Transit Gateway.
- `is_default` - Whether the Transit Gateway is the default one of the Region.
- `realized` - Whether the Transit Gateway is realized in NSX.

## Importing

~> **Note:** The current implementation of Terraform import can only import resources into the state. It does not generate configuration. However, an experimental feature in Terraform 1.5+ allows also code generation. See [Importing resources][importing-resources] for more information.

An existing Transit Gateway can be [imported][docs-import] into this resource via its name, and its external connections are imported with it:

```shell
terraform import vcfa_transit_gateway.dev "dev-tgw"
```

[docs-import]: https://developer.hashicorp.com/terraform/cli/import
[importing-resources]: /providers/vmware/vcfa/latest/docs/guides/importing_resources
