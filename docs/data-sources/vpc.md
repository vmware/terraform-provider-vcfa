---
page_title: "VMware Cloud Foundation Automation: vcfa_vpc"
subcategory: ""
description: |-
  Provides a data source to read VPCs from VMware Cloud Foundation Automation.
---

# vcfa_vpc

Provides a data source to read a VPC from VMware Cloud Foundation Automation. To manage one, use the [`vcfa_vpc`](/providers/vmware/vcfa/latest/docs/resources/vpc) resource.

_Used by: **Tenant**_

## Example Usage

```hcl
data "vcfa_vpc" "dev" {
  name = "dev-vpc"
}
```

## Argument Reference

The following arguments are supported:

- `name` - (Required) Name of the VPC.

## Attribute Reference

The following attributes are exported:

- `id` - Internal identifier, which is the name of the VPC.
- `region_name` - Name of the Region where the VPC is placed.
- `description` - Description of the VPC.
- `project_name` - Name of the Project that the VPC is scoped to, if any.
- `private_ips` - Private IPv4 CIDRs of the private subnets of the VPC.
- `ip_quotas` - Names of the IP block quota limits applied to the VPC.
- `vpc_connectivity_profile_name` - Name of the VPC Connectivity Profile that the VPC is attached to, if any.
- `load_balancer_enabled` - Whether the AVI Load Balancer is supported in the VPC.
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
