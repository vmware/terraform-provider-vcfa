---
page_title: "VMware Cloud Foundation Automation: vcfa_secret"
subcategory: ""
description: |-
  Provides an ephemeral resource to read a Secret in a Supervisor Namespace of VMware Cloud Foundation Automation.
---

# vcfa_secret (Ephemeral Resource)

Provides an ephemeral resource to read any `Secret` in a Supervisor Namespace of VMware Cloud Foundation Automation, as far as the login's permissions allow. It is the only way the provider returns secret values, for example the PostgreSQL admin password or `ca.crt` that a data service generates.

_Used by: **Tenant**_

-> Ephemeral resources need Terraform 1.10 or later, and write-only arguments, where their values usually go, Terraform 1.11 or later (OpenTofu 1.11 or later).

## Example Usage

```hcl
ephemeral "vcfa_secret" "db" {
  context = {
    project   = "team-a"
    namespace = "team-a-x7k2p"
  }
  name = "orders-db-credentials"
}

resource "vcfa_secret" "app_db" {
  context = {
    project   = "team-a"
    namespace = "team-a-x7k2p"
  }
  name            = "orders-app-db"
  data_wo         = { password = ephemeral.vcfa_secret.db.data["password"] }
  data_wo_version = 1
}
```

## Argument Reference

The following arguments are supported:

- `context` - (Required) The Supervisor Namespace of the Secret:
  - `project` - (Required) Name of the Project.
  - `namespace` - (Required) Name of the Supervisor Namespace.
- `name` - (Required) Name of the Secret.

## Attribute Reference

- `data` - Sensitive map of the Secret's keys to their values, each decoded from base64. A value that is not valid UTF-8 is an error naming the key.
- `type` - Type of the Secret, such as `Opaque`.

## Where ephemeral values may go

An ephemeral value is never stored. Terraform lets it go only to:

- write-only arguments, such as `data_wo` of `vcfa_secret`;
- provider configuration;
- other ephemeral resources;
- locals.

It cannot go to a regular resource argument, a data source argument, a root module output or the state. Terraform rejects such a configuration.

A missing Secret (404) and a Secret this login may not read (403) fail with an error naming the Secret and the Supervisor Namespace.
