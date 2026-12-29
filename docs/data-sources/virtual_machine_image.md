---
page_title: "VMware Cloud Foundation Automation: vcfa_virtual_machine_image"
subcategory: ""
description: |-
  Provides a data source to find a VM image by display name in VMware Cloud Foundation Automation.
---

# vcfa_virtual_machine_image

Provides a data source to find a VM image by its display name, among the Supervisor Namespace's `VirtualMachineImage` objects and the cluster-wide `ClusterVirtualMachineImage` objects. It returns the value to put in `image` of [`vcfa_virtual_machine`](/providers/vmware/vcfa/latest/docs/resources/virtual_machine).

_Used by: **Tenant**_

## Example Usage

```hcl
data "vcfa_virtual_machine_image" "ubuntu" {
  context = {
    project   = "team-a"
    namespace = "team-a-x7k2p"
  }
  display_name = "ubuntu-24.04"
}
```

## Argument Reference

- `context` - (Required) The Supervisor Namespace, with `project` and `namespace`.
- `display_name` - (Required) Display name of the image. Exactly one image, across both scopes, must have it.

No match fails. More than one match fails, listing each match's kind and resource name. If this login may not list cluster-wide images, only the Supervisor Namespace's images are searched, with a warning.

## Attribute Reference

- `id` - The Project, Supervisor Namespace and resource name, joined by the import separator.
- `resource_name` - Name of the image object, such as `vmi-0123456789abcdef0`: the value for `image`.
- `kind` - `VirtualMachineImage` for an image of the Supervisor Namespace, `ClusterVirtualMachineImage` for a cluster-wide image.
