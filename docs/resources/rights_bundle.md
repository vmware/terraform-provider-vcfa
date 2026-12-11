---
page_title: "VMware Cloud Foundation Automation: vcfa_rights_bundle"
subcategory: ""
description: |-
  Provides a resource to manage Right Bundles in VMware Cloud Foundation Automation.
---

# vcfa_rights_bundle

Provides a resource to manage Right Bundles in VMware Cloud Foundation Automation.

_Used by: **Provider**_

-> If you create a Rights Bundle, and it is not visible in UI (_Provider > Access Control > Rights Bundles_),
be sure to enable the `Advanced Rights Bundle Mode` feature flag in _Provider > Feature Flags_.

~> **Warning:** When `Advanced Rights Bundle Mode` is enabled, modifying rights bundles (including the
default ones, or changing their publishing to organizations) can cause organizations to **lose access to
core rights** needed to operate. Review the rights and the organizations a bundle is published to
before applying changes, and avoid altering the default rights bundles.

## Example Usage

```hcl
data "vcfa_org" "org1" {
  name = "org1"
}

data "vcfa_org" "org2" {
  name = "org2"
}

resource "vcfa_rights_bundle" "new-rights-bundle" {
  name        = "new-rights-bundle"
  description = "new rights bundle from Terraform"
  rights = [
    "Content Library: View",
    "Content Library Item: View",
    "Group / User: View",
    "IP Blocks: View",
  ]
  publish_to_all_orgs = false
  org_ids = [
    data.vcfa_org.org1.id,
    data.vcfa_org.org2.id,
  ]
}
```

## Argument Reference

The following arguments are supported:

- `name` - (Required) The name of the Rights Bundle
- `description` - (Required) A description of the Rights Bundle
- `rights` - (Optional) Set of Rights assigned to this Rights Bundle
- `publish_to_all_orgs` - (Required) When `true`, publishes the Rights Bundle to all [Organizations][vcfa_org]
- `org_ids` - (Optional) Set of IDs of the Organizations to which this Rights Bundle gets published. Ignored if `publish_to_all_orgs` is `true`

## Attribute Reference

- `read_only` - Whether this Rights Bundle is read-only
- `bundle_key` - Key used for internationalization

## Importing

~> **Note:** The current implementation of Terraform import can only import resources into the
state. It does not generate configuration. However, an experimental feature in Terraform 1.5+ allows
also code generation. See [Importing resources][importing-resources] for more information.

An existing Rights Bundle can be [imported][docs-import] into this resource via supplying the Rights Bundle name (the rights
bundle is at the top of the entity hierarchy).
For example, using this structure, representing an existing Rights Bundle that was **not** created using Terraform:

```hcl
resource "vcfa_rights_bundle" "default-set" {
  name = "Default Rights Bundle"
}
```

You can import such Rights Bundle into terraform state using this command

```shell
terraform import vcfa_rights_bundle.default-set "Default Rights Bundle"
```

_NOTE_: The default separator `.` can be changed using provider's `import_separator` argument or environment variable `VCFA_IMPORT_SEPARATOR`

After that, you can expand the configuration file and either update or delete the Rights Bundle as needed. Running `terraform plan`
at this stage will show the difference between the minimal configuration file and the Rights Bundle's stored properties.

## More information

See [Roles management](/providers/vmware/vcfa/latest/docs/guides/roles_management) for a broader description of how roles and
rights work together.

[docs-import]: https://www.terraform.io/docs/import
[importing-resources]: /providers/vmware/vcfa/latest/docs/guides/importing_resources
[vcfa_org]: /providers/vmware/vcfa/latest/docs/resources/org
