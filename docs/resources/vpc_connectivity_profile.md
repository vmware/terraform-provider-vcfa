---
page_title: "VMware Cloud Foundation Automation: vcfa_vpc_connectivity_profile"
subcategory: ""
description: |-
  Provides a resource to manage VPC Connectivity Profiles in VMware Cloud Foundation Automation.
---

# vcfa_vpc_connectivity_profile

Provides a resource to manage VPC Connectivity Profiles in VMware Cloud Foundation Automation.

~> **Note:** The default VPC Connectivity Profile of a Region, created by the system, can be modified but not deleted.

_Used by: **Tenant**_

## Example Usage

```hcl
resource "vcfa_vpc_connectivity_profile" "dev" {
  name        = "dev-profile"
  region_name = "my-region"

  external_ip_block_names = ["external-block"]
  default_snat_enabled    = false
}
```

## Argument Reference

The following arguments are supported:

- `name` - (Required) Name of the VPC Connectivity Profile. It must be at most 253 characters, consisting of lowercase alphanumeric characters, '-' or '.', and starting and ending with an alphanumeric character. Changing it forces a new resource.
- `region_name` - (Required) Name of the Region of the profile. Changing it forces a new resource.
- `external_ip_block_names` - (Optional) Names of the external IP blocks.
- `private_transit_gateway_ip_block_names` - (Optional) Names of the private Transit Gateway IP blocks.
- `transit_gateway_name` - (Optional) Name of the Transit Gateway. When not set, the default Transit Gateway is used. Changing it forces a new resource.
- `service_gateway_enabled` - (Optional) Whether the Service Router of the VPC Service Gateway is activated. Defaults to `true`.
- `default_snat_enabled` - (Optional) Whether the default SNAT of the VPC Service Gateway is activated. Defaults to `true`.
- `auto_snat_ip_block_name` - (Optional) Name of the IP block used to allocate the translated IPs of the default SNAT rules.
- `wait_for_realized` - (Optional) When `true`, create and update operations block until the `Realized` condition of the VPC Connectivity Profile is `True`, or the timeout expires. Set it to `false` to return immediately after the API call. Defaults to `true`.
- `timeouts` - (Optional) How long to wait for the `Realized` condition when `wait_for_realized` is `true`:
  - `create` - (Optional) Defaults to `10m`.
  - `update` - (Optional) Defaults to `10m`.

## Attribute Reference

In addition to the arguments above, the following computed attributes are exported:

- `id` - Internal identifier, which is the name of the VPC Connectivity Profile.
- `is_default` - Whether the profile is the default one of the Region.
- `realized` - Whether the profile is realized in NSX.

## Importing

~> **Note:** The current implementation of Terraform import can only import resources into the state. It does not generate configuration. However, an experimental feature in Terraform 1.5+ allows also code generation. See [Importing resources][importing-resources] for more information.

An existing VPC Connectivity Profile can be [imported][docs-import] into this resource via its name:

```shell
terraform import vcfa_vpc_connectivity_profile.dev "dev-profile"
```

[docs-import]: https://developer.hashicorp.com/terraform/cli/import
[importing-resources]: /providers/vmware/vcfa/latest/docs/guides/importing_resources
