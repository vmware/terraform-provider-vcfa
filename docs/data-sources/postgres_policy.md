---
page_title: "VMware Cloud Foundation Automation: vcfa_postgres_policy"
subcategory: ""
description: |-
  Provides a data source to read the Effective policy for PostgreSQL clusters in a Supervisor Namespace of VMware Cloud Foundation Automation.
---

# vcfa_postgres_policy

Provides a data source to read the Effective policy for PostgreSQL clusters in a Supervisor Namespace: what the Data Services Manager (DSM) policies applied to that Supervisor Namespace allow. It reads the Supervisor Namespace's `DataServicePolicyBinding` named `binding` (`infrastructure.dataservices.vmware.com/v1alpha1`), which DSM keeps up to date with the logical AND of every matching policy.

Use it to choose the version, infrastructure policy, storage policy and VM class of a PostgreSQL cluster, and to check the policy's rules at plan time instead of failing at apply.

~> The policy is advisory input. Nothing in this Terraform provider enforces it: the API enforces the policy when a PostgreSQL cluster is created or changed.

_Used by: **Tenant**_

## Example Usage

Read the policy, and fail early when it permits no PostgreSQL cluster:

```hcl
data "vcfa_postgres_policy" "team_a" {
  context = local.team_a_ns

  lifecycle {
    postcondition {
      condition     = self.backups != "not_permitted" && self.maintenance_window != "not_permitted"
      error_message = "The Effective policy permits no PostgreSQL clusters in this Supervisor namespace."
    }
  }
}

output "postgres_versions" {
  value = data.vcfa_postgres_policy.team_a.versions
}
```

## Argument Reference

- `context` - (Required) The Supervisor Namespace, with `project` and `namespace`. There is no name argument: every Supervisor Namespace has exactly one policy binding.

## Attribute Reference

- `id` - The Project and Supervisor Namespace, joined by the import separator.
- `versions` - PostgreSQL versions available in the Supervisor Namespace, in the server's order. These are the versions the policy allows that are enabled in DSM. Empty when there are none.
- `allowed_version_prefixes` - Version prefixes the policy allows, as the policy states them. See [Translations](#translations).
- `infrastructure_policies` - Infrastructure policies the PostgreSQL policy allows, in the server's order. They are not filtered by status. Each has:
  - `name` - Name of the infrastructure policy.
  - `status` - Status of the infrastructure policy, as the server reports it (the reason of its `Ready` condition).
  - `zone_count` - Number of zones of the infrastructure policy.
  - `storage_policies` - Storage policies of the infrastructure policy.
  - `vm_classes` - VM classes of the infrastructure policy, each with `name`, `cpu` (number of vCPUs) and `memory_gib` (memory in GiB).
- `allowed_replicas` - Replica counts the policy allows, sorted.
- `backup_locations` - Backup locations the policy allows by name. Empty when `any_backup_location` is true.
- `any_backup_location` - Whether the policy allows any backup location.
- `storage_space_min` - Smallest storage space the policy allows, as a Kubernetes quantity such as `20Gi`. Null when there is no limit.
- `storage_space_max` - Largest storage space the policy allows, as a Kubernetes quantity. Null when there is no limit.
- `backups` - Whether backups must be configured. One of the [states](#states).
- `maintenance_window` - Whether a maintenance window must be configured. One of the [states](#states).
- `backup_retention_days_min` - Shortest backup retention the policy allows, in days. Null when there is no limit.
- `backup_retention_days_max` - Longest backup retention the policy allows, in days. Null when there is no limit.
- `required_backup_schedules` - Backup schedules the policy requires, in the server's order, each with `name`, `type` (`full` or `incremental`) and `cron` (a cron expression).

## Translations

DSM states each rule as a list or a range, where an absent value means "allow all" or "no limit". This data source translates them as follows:

- **Wildcards.** `allowed_version_prefixes` keeps `["*"]` as stated; an absent list also becomes `["*"]`. For infrastructure policies, an absent list or `"*"` means every infrastructure policy the binding lists. For backup locations, an absent list or `"*"` sets `any_backup_location` to true and leaves `backup_locations` empty.
- **Replicas.** An absent list, or a list containing `-1`, means every replica count is allowed, so `allowed_replicas` is `[0, 1]`.
- **Empty lists.** An empty list allows nothing and stays empty: no version, no replica count, no infrastructure policy, or no backup location.
- **Limits.** An absent limit is null.
- **No matching policy.** A Supervisor Namespace that no policy matches is not an error: every rule takes its default, as above.

Compare storage sizes with `storage_space_min` and `storage_space_max` only where your configuration already holds the size as a number, for example in a `precondition`. Terraform has no built-in comparison of Kubernetes quantities.

### States

`backups` and `maintenance_window` take one of four values:

| Value | Policy states | Meaning |
|---|---|---|
| `optional` | absent, `*`, or both `on` and `off` | may be configured or left out |
| `required` | `on` | must be configured |
| `forbidden` | `off` | must be left out |
| `not_permitted` | an empty list | no option is allowed, so the policy permits no PostgreSQL cluster at all |

## Errors

- If the policy binding answers 403 or 404, reading fails with an error saying the Effective policy is not readable in the Supervisor Namespace. This Terraform provider has no Provider admin fallback.
- If the Supervisor Namespace does not serve `infrastructure.dataservices.vmware.com/v1alpha1`, Data Services Manager may not be enabled for the region.
- A value that cannot be converted, such as a VM class `cpu` that is not an integer, fails the read. It never becomes a zero.
