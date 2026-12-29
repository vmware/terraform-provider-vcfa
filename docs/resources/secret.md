---
page_title: "VMware Cloud Foundation Automation: vcfa_secret"
subcategory: ""
description: |-
  Provides a resource to manage a Secret with write-only data in a Supervisor Namespace of VMware Cloud Foundation Automation.
---

# vcfa_secret

Provides a resource to manage a Kubernetes `Secret` of type `Opaque` in a Supervisor Namespace of VMware Cloud Foundation Automation. Its data is write-only: it is never stored in the plan or the state.

_Used by: **Tenant**_

-> Write-only arguments need Terraform 1.11 or later, or OpenTofu 1.11 or later.

## Example Usage

```hcl
resource "vcfa_secret" "web_init" {
  context = {
    project   = "team-a"
    namespace = "team-a-x7k2p"
  }
  name            = "web-cloud-init"
  data_wo         = { "user-data" = file("${path.module}/cloud-init.yaml") }
  data_wo_version = 1
}
```

## Argument Reference

The following arguments are supported:

- `context` - (Required) The Supervisor Namespace of the Secret. Changing it forces a new resource to be created:
  - `project` - (Required) Name of the Project.
  - `namespace` - (Required) Name of the Supervisor Namespace.
- `name` - (Required) Name of the Secret, a Kubernetes name. Changing it forces a new resource to be created.
- `data_wo` - (Required) Map of keys to string values. Write-only and sensitive: it is sent on create and whenever `data_wo_version` changes, and never stored. Each update replaces the Secret's whole data, so keys no longer in `data_wo` are removed.
- `data_wo_version` - (Optional) A number to raise whenever `data_wo` changes.

~> **Note:** Terraform cannot compare write-only values, so changing `data_wo` alone plans no change. Raise `data_wo_version` with every change of `data_wo`.

~> **Note:** Changes made to the Secret outside Terraform are not detected: refresh checks only that the Secret exists with the same UID, and never reads its data.

-> Raising `data_wo_version` updates the Secret in place. It never replaces the Secret, nor a [`vcfa_virtual_machine`](/providers/vmware/vcfa/latest/docs/resources/virtual_machine) or anything else that references it.

## Attribute Reference

In addition to the arguments above, the following computed attributes are exported:

- `id` - The Project, Supervisor Namespace and name, joined by the import separator.
- `uid` - Kubernetes UID of the Secret.

## Importing

~> **Note:** The current implementation of Terraform import can only import resources into the state. It does not generate configuration. However, an experimental feature in Terraform 1.5+ allows also code generation. See [Importing resources][importing-resources] for more information.

An existing Secret can be [imported][docs-import] into this resource via its Project, Supervisor Namespace and name, joined by the import separator (`.` by default):

```shell
terraform import vcfa_secret.web_init "team-a.team-a-x7k2p.web-cloud-init"
```

`data_wo` stays empty after an import. The next apply with a raised `data_wo_version` writes the configured data.

[docs-import]: https://developer.hashicorp.com/terraform/cli/import
[importing-resources]: /providers/vmware/vcfa/latest/docs/guides/importing_resources
