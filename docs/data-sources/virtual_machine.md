---
page_title: "VMware Cloud Foundation Automation: vcfa_virtual_machine"
subcategory: ""
description: |-
  Provides a data source to read a Virtual Machine in a Supervisor Namespace of VMware Cloud Foundation Automation.
---

# vcfa_virtual_machine

Provides a data source to read a Virtual Machine (`vmoperator.vmware.com/v1alpha5` `VirtualMachine`) in a Supervisor Namespace of VMware Cloud Foundation Automation. It never waits.

_Used by: **Tenant**_

## Example Usage

```hcl
data "vcfa_virtual_machine" "web" {
  context = {
    project   = "team-a"
    namespace = "team-a-x7k2p"
  }
  name = "web-1"
}

output "web_ip" {
  value = data.vcfa_virtual_machine.web.primary_ip4
}
```

## Argument Reference

- `context` - (Required) The Supervisor Namespace, with `project` and `namespace`.
- `name` - (Required) Name of the Virtual Machine.

## Attribute Reference

All the arguments and attributes of the [`vcfa_virtual_machine`](/providers/vmware/vcfa/latest/docs/resources/virtual_machine) resource are exported, except `wait_for_ip` and `timeouts`. `network_interfaces` is always filled from the Virtual Machine's interfaces, including a defaulted `eth0`.
