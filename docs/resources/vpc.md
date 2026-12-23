---
page_title: "VMware Cloud Foundation Automation: vcfa_vpc"
subcategory: ""
description: |-
  Provides a resource to manage VPCs in VMware Cloud Foundation Automation.
---

# vcfa_vpc

Provides a resource to manage VPCs in VMware Cloud Foundation Automation.

_Used by: **Tenant**_

## Example Usage

```hcl
resource "vcfa_vpc" "dev" {
  name                          = "dev-vpc"
  region_name                   = "my-region"
  description                   = "VPC for development"
  private_ips                   = ["10.20.0.0/24"]
  vpc_connectivity_profile_name = "default--my-region"
}
```

## Argument Reference

The following arguments are supported:

- `name` - (Required) Name of the VPC. It must be a lowercase DNS subdomain. Changing it forces a new resource.
- `region_name` - (Required) Name of the Region where the VPC is placed. Changing it forces a new resource.
- `description` - (Optional) Description of the VPC.
- `project_name` - (Optional) Name of the Project that the VPC is scoped to. When set, the VPC can only be assigned to a single Supervisor Namespace of the Project. Changing it forces a new resource.
- `private_ips` - (Optional) Private IPv4 CIDRs of the private subnets of the VPC. A private IP block is created for each one. At most 5.
- `ip_quotas` - (Optional) Names of the IP block quota limits applied to the VPC.
- `vpc_connectivity_profile_name` - (Optional) Name of the VPC Connectivity Profile that the VPC is attached to. When it is not set, the VPC is detached from any VPC Connectivity Profile.
- `load_balancer_enabled` - (Optional) Whether the AVI Load Balancer is supported in the VPC. When enabled, private IPs from the private block of the VPC are allocated to the Load Balancer. Defaults to `false`.
- `wait_for_realized` - (Optional) When `true`, create and update operations block until the `Realized` condition of the VPC is `True`, or the timeout expires. Set it to `false` to return immediately after the API call. Defaults to `true`.
- `timeouts` - (Optional) How long to wait for the `Realized` condition when `wait_for_realized` is `true`:
  - `create` - (Optional) Defaults to `10m`.
  - `update` - (Optional) Defaults to `10m`.

## Attribute Reference

In addition to the arguments above, the following computed attributes are exported:

- `id` - Internal identifier, which is the name of the VPC.
- `realized` - Whether the VPC is realized in NSX.
- `ip_quota_usage` - State of the IP block quota limits applied to the VPC. Each one has:
  - `ip_quota_name` - Name of the IP Quota.
  - `ip_block_names`, `ip_block_visibility`, `ip_block_address_type` - IP blocks, visibility (`External` or `Private`) and address type (`IPv4` or `IPv6`) of the quota.
  - `single_ip_cidrs` - Single IP quota count, or null if the restriction is not in effect for the VPC.
  - `other_cidrs_mask`, `other_cidrs_total_count` - Largest CIDR mask and total count of CIDRs allowed, or null if not in effect for the VPC.
  - `usage` - Consumption of the quota: `consumer_vpc_name`, `single_ips_consumed` and `cidrs_consumed`.
- `ip_block_usage` - IP address usage of the VPC per IP block. Each one has:
  - `ip_block_name` - Name of the IP block.
  - `cidrs`, `ranges`, `excluded_ips` - CIDRs, and address ranges (each with a `start` and an `end`) of the IP block.
  - `total`, `available`, `percentage_used`, `visibility` - Total and available address space of the IP block, percentage used, and visibility.
  - `allocated_count`, `allocated_access_mode`, `allocated_percentage_used` - Addresses used by the VPC from the IP block, access mode of the subnets allocated from it (`Public`, `PrivateTGW` or `Private`), and percentage used by the VPC.
  - `allocated_ip_addresses` - Addresses allocated to the VPC: `address`, and the `subnet_name` or `ip_address_allocation_name` they belong to.

## Importing

~> **Note:** The current implementation of Terraform import can only import resources into the state. It does not generate configuration. However, an experimental feature in Terraform 1.5+ allows also code generation. See [Importing resources][importing-resources] for more information.

An existing VPC can be [imported][docs-import] into this resource via its name:

```shell
terraform import vcfa_vpc.dev "dev-vpc"
```

[docs-import]: https://developer.hashicorp.com/terraform/cli/import
[importing-resources]: /providers/vmware/vcfa/latest/docs/guides/importing_resources
