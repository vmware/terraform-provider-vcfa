---
page_title: "VMware Cloud Foundation Automation: vcfa_ip_block"
subcategory: ""
description: |-
  Provides a resource to manage IP Blocks in VMware Cloud Foundation Automation.
---

# vcfa_ip_block

Provides a resource to manage IP Blocks in VMware Cloud Foundation Automation.

~> **Note:** The IP Blocks with a name that starts with `:` are shared ones, managed by the network provider. They can be read with the [`vcfa_ip_block`](/providers/vmware/vcfa/latest/docs/data-sources/ip_block) data source, but not managed with this resource.

_Used by: **Tenant**_

## Example Usage

```hcl
resource "vcfa_ip_block" "private" {
  name        = "dev-private-block"
  region_name = "my-region"
  visibility  = "Private"
  cidrs       = ["10.50.0.0/24"]
}
```

## Argument Reference

The following arguments are supported:

- `name` - (Required) Name of the IP Block. It must be a lowercase DNS subdomain, and it cannot start with `:`. Changing it forces a new resource.
- `region_name` - (Required) Name of the Region where the IP Block is placed. Changing it forces a new resource.
- `visibility` - (Required) Visibility of the IP Block, either `External` or `Private`. Changing it forces a new resource.
- `cidrs` - (Optional) IPv4 or IPv6 CIDRs of the contiguous address spaces. At most 10.
- `ranges` - (Optional) Ranges of IP addresses. At most 10. Each one has:
  - `start` - (Required) First IP address of the range.
  - `end` - (Required) Last IP address of the range.
- `excluded_ips` - (Optional) Ranges of IP addresses that are excluded from the IP Block. Each one must be contained in one of the `cidrs` or `ranges`. At most 10. Each one has the same `start` and `end` as `ranges`.
- `wait_for_realized` - (Optional) When `true`, create and update operations block until the `Realized` condition of the IP Block is `True`, or the timeout expires. Set it to `false` to return immediately after the API call. Defaults to `true`.
- `timeouts` - (Optional) How long to wait for the `Realized` condition when `wait_for_realized` is `true`:
  - `create` - (Optional) Defaults to `10m`.
  - `update` - (Optional) Defaults to `10m`.

## Attribute Reference

In addition to the arguments above, the following computed attributes are exported:

- `id` - Internal identifier, which is the name of the IP Block.
- `ip_address_type` - Type of the IP addresses, `IPv4` or `IPv6`.
- `system_owned` - Whether the IP Block is owned by the system.
- `subnet_exclusive` - Whether the IP Block is reserved for the direct VLAN extension use case.
- `realized` - Whether the IP Block is realized in NSX.

## Importing

~> **Note:** The current implementation of Terraform import can only import resources into the state. It does not generate configuration. However, an experimental feature in Terraform 1.5+ allows also code generation. See [Importing resources][importing-resources] for more information.

An existing IP Block can be [imported][docs-import] into this resource via its name:

```shell
terraform import vcfa_ip_block.private "dev-private-block"
```

[docs-import]: https://developer.hashicorp.com/terraform/cli/import
[importing-resources]: /providers/vmware/vcfa/latest/docs/guides/importing_resources
