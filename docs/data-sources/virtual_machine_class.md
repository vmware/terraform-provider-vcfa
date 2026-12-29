---
page_title: "VMware Cloud Foundation Automation: vcfa_virtual_machine_class"
subcategory: ""
description: |-
  Provides a data source to read a VM class available in a Supervisor Namespace of VMware Cloud Foundation Automation.
---

# vcfa_virtual_machine_class

Provides a data source to read a VM class (`vmoperator.vmware.com/v1alpha5` `VirtualMachineClass`) available in a Supervisor Namespace of VMware Cloud Foundation Automation. Its name is the value for `class` in [`vcfa_virtual_machine`](/providers/vmware/vcfa/latest/docs/resources/virtual_machine).

-> This is not [`vcfa_region_vm_class`](/providers/vmware/vcfa/latest/docs/data-sources/region_vm_class), which reads the VM classes of a Region through the VCF Automation API. `vcfa_virtual_machine_class` reads the class through the Supervisor Namespace's Kubernetes API, as a Virtual Machine in that Supervisor Namespace sees it, and fails if the class is not available there.

_Used by: **Tenant**_

## Example Usage

```hcl
data "vcfa_virtual_machine_class" "small" {
  context = {
    project   = "team-a"
    namespace = "team-a-x7k2p"
  }
  name = "best-effort-small"
}
```

## Argument Reference

- `context` - (Required) The Supervisor Namespace, with `project` and `namespace`.
- `name` - (Required) Name of the VM class.

## Attribute Reference

- `id` - The Project, Supervisor Namespace and name, joined by the import separator.
- `cpus` - Number of virtual CPUs.
- `memory` - Memory, as a Kubernetes quantity such as `4Gi`.
- `description` - Description of the class.
