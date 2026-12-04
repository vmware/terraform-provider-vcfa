---
page_title: "VMware Cloud Foundation Automation: vcfa_vpc_connectivity_profile"
subcategory: ""
description: |-
  Provides a data source to read VPC Connectivity Profiles from VMware Cloud Foundation Automation.
---

# vcfa_vpc_connectivity_profile

Provides a data source to read a VPC Connectivity Profile from VMware Cloud Foundation Automation. To manage one, use the [`vcfa_vpc_connectivity_profile`](/providers/vmware/vcfa/latest/docs/resources/vpc_connectivity_profile) resource.

_Used by: **Tenant**_

## Example Usage

```hcl
data "vcfa_vpc_connectivity_profile" "dev" {
  name = "dev-profile"
}
```

## Argument Reference

The following arguments are supported:

- `name` - (Required) Name of the VPC Connectivity Profile.

## Attribute Reference

The following attributes are exported:

- `id` - Internal identifier, which is the name of the VPC Connectivity Profile.
- `region_name` - Name of the Region of the profile.
- `is_default` - Whether the profile is the default one of the Region.
- `external_ip_block_names` - Names of the external IP blocks.
- `private_transit_gateway_ip_block_names` - Names of the private Transit Gateway IP blocks.
- `transit_gateway_name` - Name of the Transit Gateway.
- `service_gateway_enabled` - Whether the Service Router of the VPC Service Gateway is activated.
- `default_snat_enabled` - Whether the default SNAT of the VPC Service Gateway is activated.
- `auto_snat_ip_block_name` - Name of the IP block used to allocate the translated IPs of the default SNAT rules.
- `realized` - Whether the profile is realized in NSX.
