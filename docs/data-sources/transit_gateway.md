---
page_title: "VMware Cloud Foundation Automation: vcfa_transit_gateway"
subcategory: ""
description: |-
  Provides a data source to read Transit Gateways from VMware Cloud Foundation Automation.
---

# vcfa_transit_gateway

Provides a data source to read a Transit Gateway from VMware Cloud Foundation Automation. To manage one, use the [`vcfa_transit_gateway`](/providers/vmware/vcfa/latest/docs/resources/transit_gateway) resource.

_Used by: **Tenant**_

## Example Usage

```hcl
data "vcfa_transit_gateway" "default" {
  name = "default-transit-gateway"
}
```

## Argument Reference

The following arguments are supported:

- `name` - (Required) Name of the Transit Gateway.

## Attribute Reference

The following attributes are exported:

- `id` - Internal identifier, which is the name of the Transit Gateway.
- `region_name` - Name of the Region where the Transit Gateway is placed.
- `description` - Description of the Transit Gateway.
- `is_default` - Whether the Transit Gateway is the default one of the Region.
- `transit_subnets` - IPv4 CIDRs of the internal VPC attachment networks.
- `external_connections` - External connections that the Transit Gateway is attached to.
  - `name` - Name of the external connection.
  - `centralized_connection_name` -  Name of the attached Provider Gateway, if any.
  - `distributed_vlan_connection_name` - Name of the attached Distributed VLAN Connection, if any.
  - `distributed_vxlan_connection_name` - Name of the attached Distributed VXLAN Connection, if any.
  - `route_advertisement_types` -  Routes that the Transit Gateway advertises to the connection: `Public` advertises all the public subnets and NAT IPs, and `TGWPrivate` all the private Transit Gateway subnets.
- `realized` - Whether the Transit Gateway is realized in NSX.
