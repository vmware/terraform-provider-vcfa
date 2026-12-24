---
page_title: "VMware Cloud Foundation Automation: vcfa_ip_block"
subcategory: ""
description: |-
  Provides a data source to read IP Blocks from VMware Cloud Foundation Automation.
---

# vcfa_ip_block

Provides a data source to read an IP Block from VMware Cloud Foundation Automation. To manage one, use the [`vcfa_ip_block`](/providers/vmware/vcfa/latest/docs/resources/ip_block) resource.

_Used by: **Tenant**_

## Example Usage

```hcl
data "vcfa_ip_block" "shared" {
  name = ":ipspaces-my-region"
}
```

## Argument Reference

The following arguments are supported:

- `name` - (Required) Name of the IP Block. The ones that start with `:` are shared, and managed by the network provider.

## Attribute Reference

The following attributes are exported:

- `id` - Internal identifier, which is the name of the IP Block.
- `region_name` - Name of the Region where the IP Block is placed.
- `visibility` - Visibility of the IP Block, `External` or `Private`.
- `cidrs` - CIDRs of the contiguous address spaces.
- `ranges` - Ranges of IP addresses. Each one has:
  - `start` - First IP address of the range.
  - `end` - Last IP address of the range.
- `excluded_ips` - Ranges of IP addresses that are excluded from the IP Block, with the same `start` and `end` as `ranges`.
- `ip_address_type` - Type of the IP addresses, `IPv4` or `IPv6`.
- `system_owned` - Whether the IP Block is owned by the system.
- `subnet_exclusive` - Whether the IP Block is reserved for the direct VLAN extension use case.
- `total_size` - Total number of IP addresses of the IP Block.
- `usage_percentage` - Percentage of the IP Block that is allocated.
- `used_size` - Number of IP addresses of the IP Block that are allocated.
- `realized` - Whether the IP Block is realized in NSX.
