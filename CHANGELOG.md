## 1.3.0 (December 30, 2026)

### FEATURES
- **New Data Source:** `vcfa_virtual_network_appliance_cluster` to read a Virtual Network Appliance Cluster ([#279](https://github.com/vmware/terraform-provider-vcfa/pull/279))
- **New Resource:** `vcfa_org_external_user` to import a user from an identity provider (LDAP, OAuth or SAML) into an Organization ([#281](https://github.com/vmware/terraform-provider-vcfa/pull/281))
- **New Data Source:** `vcfa_org_external_user` to read an Organization user imported from an identity provider ([#281](https://github.com/vmware/terraform-provider-vcfa/pull/281))
- **New Resource:** `vcfa_org_external_group` to import a group from an identity provider (LDAP or SAML) into an Organization ([#281](https://github.com/vmware/terraform-provider-vcfa/pull/281))
- **New Data Source:** `vcfa_org_external_group` to read an Organization group imported from an identity provider ([#281](https://github.com/vmware/terraform-provider-vcfa/pull/281))
- **New Resource:** `vcfa_project` to manage a Project and the users and groups that have access to it ([#282](https://github.com/vmware/terraform-provider-vcfa/pull/282))
- **New Data Source:** `vcfa_project` to read a Project and the users and groups that have access to it ([#282](https://github.com/vmware/terraform-provider-vcfa/pull/282))
- **New Resource:** `vcfa_supervisor_namespace_class` to manage a Supervisor Namespace Class, combining its class and its configuration ([#283](https://github.com/vmware/terraform-provider-vcfa/pull/283))
- **New Data Source:** `vcfa_supervisor_namespace_class` to read a Supervisor Namespace Class, combining its class and its configuration ([#283](https://github.com/vmware/terraform-provider-vcfa/pull/283))
- **New Resource:** `vcfa_transit_gateway` to manage a Transit Gateway ([#291](https://github.com/vmware/terraform-provider-vcfa/pull/291))
- **New Data Source:** `vcfa_transit_gateway` to read a Transit Gateway ([#291](https://github.com/vmware/terraform-provider-vcfa/pull/291))
- **New Resource:** `vcfa_vpc_connectivity_profile` to manage a VPC Connectivity Profile ([#292](https://github.com/vmware/terraform-provider-vcfa/pull/292))
- **New Data Source:** `vcfa_vpc_connectivity_profile` to read a VPC Connectivity Profile ([#292](https://github.com/vmware/terraform-provider-vcfa/pull/292))
- **New Resource:** `vcfa_vpc` to manage a VPC ([#310](https://github.com/vmware/terraform-provider-vcfa/pull/310))
- **New Data Source:** `vcfa_vpc` to read a VPC ([#310](https://github.com/vmware/terraform-provider-vcfa/pull/310))
- **New Resource:** `vcfa_ip_block` to manage an IP Block ([#311](https://github.com/vmware/terraform-provider-vcfa/pull/311))
- **New Data Source:** `vcfa_ip_block` to read an IP Block ([#311](https://github.com/vmware/terraform-provider-vcfa/pull/311))

### IMPROVEMENTS
- Add `kubernetes_compliant_name` and `is_restricted` attributes to `vcfa_region_storage_policy` and `vcfa_storage_class` data sources ([#278](https://github.com/vmware/terraform-provider-vcfa/pull/278))
- Add `storage_capacity_mib` and `storage_consumed_mib` attributes to `vcfa_region_storage_policy` data source ([#278](https://github.com/vmware/terraform-provider-vcfa/pull/278))
- Add `size_bytes` and `placeholder` attributes to `vcfa_content_library_item` resource and data source ([#278](https://github.com/vmware/terraform-provider-vcfa/pull/278))
- Add `load_balancer_type` attribute to `vcfa_region` resource and data source ([#278](https://github.com/vmware/terraform-provider-vcfa/pull/278))
- Add `nsx_manager_id`, `load_balancer_type` and `is_dedicated_for_classic_tenants` attributes to `vcfa_supervisor` data source ([#278](https://github.com/vmware/terraform-provider-vcfa/pull/278))
- Add `max_namespace_cpu_reservation_mhz`, `max_namespace_memory_reservation_mib` and `network_stack` attributes to `vcfa_region_zone` data source ([#278](https://github.com/vmware/terraform-provider-vcfa/pull/278))
- Add `distributed_vlan_connection_id`, `distributed_vxlan_connection_id` and `virtual_network_appliance_cluster_id` attributes to `vcfa_org_regional_networking` resource and data source, and make `provider_gateway_id` optional in the resource ([#278](https://github.com/vmware/terraform-provider-vcfa/pull/278))
- Add `default_vpc_private_subnet_cidr_override` and `project_tgw_private_subnet_cidr_override` attributes to `vcfa_org_regional_networking` resource ([#278](https://github.com/vmware/terraform-provider-vcfa/pull/278))
- Add `is_full_allocation` attribute to `vcfa_org_region_quota` resource and data source ([#278](https://github.com/vmware/terraform-provider-vcfa/pull/278))
- Add `type`, `org_id` and `dedicated_distributed_vlan_connection_id` attributes to `vcfa_ip_space` resource and data source ([#278](https://github.com/vmware/terraform-provider-vcfa/pull/278))
- Add `sub_provider_org_id` attribute to `vcfa_provider_gateway` resource and data source ([#278](https://github.com/vmware/terraform-provider-vcfa/pull/278))
- Improve the reliability of the acceptance tests: retry the refresh of the shared vCenter, and fail fast, instead of running dependent tests, when the shared vCenter and NSX Manager setup fails ([#290](https://github.com/vmware/terraform-provider-vcfa/pull/290))

### BUG FIXES
- Show the plain-text error body (e.g. gateway timeouts) instead of an `invalid character` JSON parsing error ([#307](https://github.com/vmware/terraform-provider-vcfa/pull/307))
- Run the Org acceptance tests sequentially to avoid Tenant Manager deadlocks between concurrent Org operations ([#307](https://github.com/vmware/terraform-provider-vcfa/pull/307))
- Fix `vcfa_project` `members` containing duplicates when the backend lists the role binding of a group twice ([#308](https://github.com/vmware/terraform-provider-vcfa/pull/308))
- Fix `vcfa_project` `members` mismatching the state when the backend lists the role binding of a group twice ([#309](https://github.com/vmware/terraform-provider-vcfa/pull/309))
- `vcfa_transit_gateway` and `vcfa_vpc_connectivity_profile` do not show `is_default` and `realized` as known after apply when updating them ([#310](https://github.com/vmware/terraform-provider-vcfa/pull/310))
- Fix the `vcfa_version` data source documentation, which referred to the non-existent `tm_version` and `tm_api_version` attributes instead of `version` and `api_version` ([#316](https://github.com/vmware/terraform-provider-vcfa/pull/316))
- Fix `vcfa_global_role` and `vcfa_rights_bundle` leaving an orphan object that blocks later applies when adding rights or publishing to Organizations fails on creation. The resource is now saved as tainted and replaced on the next apply ([#317](https://github.com/vmware/terraform-provider-vcfa/pull/317))
- Fix `vcfa_global_role` failing on creation with `Id urn:vcloud:globalRole:... is not a valid URN` on some VCFA servers when `org_ids` is set, by publishing with the replace endpoint ([#317](https://github.com/vmware/terraform-provider-vcfa/pull/317))
- Fix the `vcfa_supervisor_namespace_class` documentation, which showed CPU quantities with the wrong format and units. They are `<number><unit>`, with `M` (MHz) or `G` (GHz) ([#317](https://github.com/vmware/terraform-provider-vcfa/pull/317))

### DEPRECATIONS
- Deprecate `storage_capacity_mb` and `storage_consumed_mb` in `vcfa_region_storage_policy` data source in favor of `storage_capacity_mib` and `storage_consumed_mib`, as the values are expressed in mebibytes ([#278](https://github.com/vmware/terraform-provider-vcfa/pull/278))

### NOTES
- Accept both `redirect_uri` formats in vcfa_org_oidc acceptance test ([#266](https://github.com/vmware/terraform-provider-vcfa/pull/266))
- Bump github.com/hashicorp/terraform-plugin-framework-jsontypes to v0.2.0 ([#267](https://github.com/vmware/terraform-provider-vcfa/pull/267))
- Bump k8s.io/api to v0.37.1 ([#267](https://github.com/vmware/terraform-provider-vcfa/pull/267))
- Bump k8s.io/apiextensions-apiserver to v0.37.1 ([#267](https://github.com/vmware/terraform-provider-vcfa/pull/267))
- Bump k8s.io/apimachinery to v0.37.1 ([#267](https://github.com/vmware/terraform-provider-vcfa/pull/267))
- Bump k8s.io/client-go to v0.37.1 ([#267](https://github.com/vmware/terraform-provider-vcfa/pull/267))
- Speed up functional tests: optional shared region, shorter VcenterInvalid ([#268](https://github.com/vmware/terraform-provider-vcfa/pull/268))
- Bump k8s.io/api to v0.37.2 ([#276](https://github.com/vmware/terraform-provider-vcfa/pull/276))
- Bump k8s.io/apiextensions-apiserver to v0.37.2 ([#276](https://github.com/vmware/terraform-provider-vcfa/pull/276))
- Bump k8s.io/apimachinery to v0.37.2 ([#276](https://github.com/vmware/terraform-provider-vcfa/pull/276))
- Bump k8s.io/client-go to v0.37.2 ([#276](https://github.com/vmware/terraform-provider-vcfa/pull/276))
- Bump go-vcloud-director to v3.2.0-alpha.6 ([#277](https://github.com/vmware/terraform-provider-vcfa/pull/277))
- Retry project deletion in tests on 409 Conflict ([#277](https://github.com/vmware/terraform-provider-vcfa/pull/277))
- Bump go-vcloud-director to v3.2.0-alpha.7 ([#281](https://github.com/vmware/terraform-provider-vcfa/pull/281))
- Bump github.com/hashicorp/terraform-plugin-sdk/v2 to v2.41.1 ([#285](https://github.com/vmware/terraform-provider-vcfa/pull/285))
- Bump k8s.io/api to v0.37.3 ([#287](https://github.com/vmware/terraform-provider-vcfa/pull/287))
- Bump k8s.io/apiextensions-apiserver to v0.37.3 ([#287](https://github.com/vmware/terraform-provider-vcfa/pull/287))
- Bump k8s.io/apimachinery to v0.37.3 ([#287](https://github.com/vmware/terraform-provider-vcfa/pull/287))
- Bump k8s.io/client-go to v0.37.3 ([#287](https://github.com/vmware/terraform-provider-vcfa/pull/287))
- Move the test helpers that build the HCL of the vCenter, NSX Manager, Region, IP Space, Provider Gateway and Edge Cluster to `internal/testutils`, so they can be reused by the framework-based tests ([#291](https://github.com/vmware/terraform-provider-vcfa/pull/291))
- Warn in the `vcfa_rights_bundle` documentation that using `Advanced Rights Bundle Mode` and modifying rights bundles can lead to organizations losing access to core rights ([#294](https://github.com/vmware/terraform-provider-vcfa/pull/294))
- Bump k8s.io/api to v0.37.4 ([#301](https://github.com/vmware/terraform-provider-vcfa/pull/301))
- Bump k8s.io/apiextensions-apiserver to v0.37.4 ([#301](https://github.com/vmware/terraform-provider-vcfa/pull/301))
- Bump k8s.io/apimachinery to v0.37.4 ([#301](https://github.com/vmware/terraform-provider-vcfa/pull/301))
- Bump k8s.io/client-go to v0.37.4 ([#301](https://github.com/vmware/terraform-provider-vcfa/pull/301))
- Bump github.com/golang-jwt/jwt/v5 to v5.4.0 ([#301](https://github.com/vmware/terraform-provider-vcfa/pull/301))
- Bump golang.org/x/net to v0.62.0 ([#301](https://github.com/vmware/terraform-provider-vcfa/pull/301))
- Add `scripts/build-test-binaries.sh` and `make test-binaries` to build the test binaries of `vcfa` and `internal/acceptance` with a manifest to run them ([#306](https://github.com/vmware/terraform-provider-vcfa/pull/306))
- Set `TF_ACC` from the test configuration (`tfAcceptanceTests`) in the acceptance tests of `internal` ([#306](https://github.com/vmware/terraform-provider-vcfa/pull/306))
- Create the vCenter, NSX Manager and Region once per test binary of `internal`, instead of once per test, and reuse them in its acceptance tests ([#306](https://github.com/vmware/terraform-provider-vcfa/pull/306))
- Move the acceptance tests of `internal/provider` to the `internal/acceptance` package, so that they run in a single test binary ([#306](https://github.com/vmware/terraform-provider-vcfa/pull/306))
- Bump go-vcloud-director to v3.2.0-alpha.8 ([#307](https://github.com/vmware/terraform-provider-vcfa/pull/307))
- Disable the default SNAT in `vcfa_vpc_connectivity_profile` acceptance test, as NSX requires external IP blocks to enable it ([#308](https://github.com/vmware/terraform-provider-vcfa/pull/308))
- Update the provider and tenant examples with the resources and data sources added in v1.2.0 and v1.3.0, and fix their dependencies and ordering ([#316](https://github.com/vmware/terraform-provider-vcfa/pull/316))

## 1.2.3 (September 26, 2026)

### IMPROVEMENTS
- `vcfa_vks_cluster` `cluster_class.name` can now be changed in-place (ClusterClass rebase) instead of forcing a replacement of the cluster, so `cluster_class` and `version` can be upgraded together in a single apply. Changing `cluster_class.namespace` still forces replacement ([#258](https://github.com/vmware/terraform-provider-vcfa/pull/258))

### BUG FIXES
- Fix panic in vcfa_vks_cluster ModifyPlan when namespace is unknown ([#255](https://github.com/vmware/terraform-provider-vcfa/pull/255))
- Fix `vcfa_vks_cluster` perpetual drift on `os_image.version` in `control_plane` and `machine_deployments`, caused by the version being dropped when reading the OS image annotation back from the cluster ([#257](https://github.com/vmware/terraform-provider-vcfa/pull/257))
- Fix `vcfa_vks_cluster` failing with "Provider produced inconsistent result after apply" and then forcing a replacement when upgrading `version` caused VKS to automatically rebase the cluster onto a newer compatible ClusterClass (e.g. `builtin-generic-v3.6.0` to `builtin-generic-v3.7.0`). The provider now emits a warning asking to update `cluster_class.name` instead ([#258](https://github.com/vmware/terraform-provider-vcfa/pull/258))

### NOTES
- Bump golang.org/x/crypto to v0.57.0 ([#253](https://github.com/vmware/terraform-provider-vcfa/pull/253))
- Bump golang.org/x/mod to v0.41.0 ([#253](https://github.com/vmware/terraform-provider-vcfa/pull/253))
- Bump golang.org/x/net to v0.59.0 ([#253](https://github.com/vmware/terraform-provider-vcfa/pull/253))
- Bump golang.org/x/sync to v0.23.0 ([#253](https://github.com/vmware/terraform-provider-vcfa/pull/253))
- Bump golang.org/x/sys to v0.48.0 ([#253](https://github.com/vmware/terraform-provider-vcfa/pull/253))
- Bump golang.org/x/term to v0.46.0 ([#253](https://github.com/vmware/terraform-provider-vcfa/pull/253))
- Bump golang.org/x/text to v0.42.0 ([#253](https://github.com/vmware/terraform-provider-vcfa/pull/253))
- Bump golang.org/x/tools to v0.49.0 ([#253](https://github.com/vmware/terraform-provider-vcfa/pull/253))
- Bump google.golang.org/genproto/googleapis/rpc to v0.0.0-20260908043556-f8649ddbbfe6 ([#253](https://github.com/vmware/terraform-provider-vcfa/pull/253))
- Bump google.golang.org/grpc to v1.83.2 ([#253](https://github.com/vmware/terraform-provider-vcfa/pull/253))
- Bump google.golang.org/protobuf to v1.36.12 ([#253](https://github.com/vmware/terraform-provider-vcfa/pull/253))
- Explicity remove RegionalNetworkingSettings when cleaning up from test ([#254](https://github.com/vmware/terraform-provider-vcfa/pull/254))
- Add unit tests for the `vcfa_vks_cluster` resource, and run `internal/...` unit tests as part of `make testunit` ([#259](https://github.com/vmware/terraform-provider-vcfa/pull/259))

## 1.2.2 (September 1, 2026)

### BUG FIXES
- Fix `vcfa_supervisor_namespace` schema: `storage_classes_class_config_overrides`/`storage_classes_initial_class_config_overrides` and `zones_class_config_overrides`/`zones_initial_class_config_overrides` no longer require at least one of each pair to be set ([#245](https://github.com/vmware/terraform-provider-vcfa/pull/245))

### NOTES
- Bump k8s.io golang dependencies to v0.37.0 ([#249](https://github.com/vmware/terraform-provider-vcfa/pull/249))

## 1.2.1 (August 19, 2026)

### BUG FIXES
- Fix provider `org`/`url` schemas inconsistent issue ([#236](https://github.com/vmware/terraform-provider-vcfa/pull/236))

### NOTES
- Do not verify org_ids at global_role import tests ([#230](https://github.com/vmware/terraform-provider-vcfa/pull/230))
- Upgrade k8s.io/api to v0.36.3 ([#231](https://github.com/vmware/terraform-provider-vcfa/pull/231))
- Upgrade k8s.io/apiextensions-apiserver to v0.36.3 ([#231](https://github.com/vmware/terraform-provider-vcfa/pull/231))
- Upgrade k8s.io/apimachinery to v0.36.3 ([#231](https://github.com/vmware/terraform-provider-vcfa/pull/231))
- Upgrade k8s.io/client-go to v0.36.3 ([#231](https://github.com/vmware/terraform-provider-vcfa/pull/231))
- Upgrade sigs.k8s.io/cluster-api to v1.13.4 ([#231](https://github.com/vmware/terraform-provider-vcfa/pull/231))
- Update `vcfa_kubeconfig` datasource documentation ([#232](https://github.com/vmware/terraform-provider-vcfa/pull/232))
- Fix `vcfa_content_library_item` resource example ([#232](https://github.com/vmware/terraform-provider-vcfa/pull/232))
- Update `vcfa_content_library_item` tests: only check for the `status` attribute to be set instead of checking if it has a specific value.([#233](https://github.com/vmware/terraform-provider-vcfa/pull/233))

## 1.2.0 (July 14, 2026)

### FEATURES
- **New Resource:** `vcfa_vks_cluster` to manage VKS Clusters ([#213](https://github.com/vmware/terraform-provider-vcfa/pull/213))
- **New Data Source:** `vcfa_vks_cluster` to read VKS Clusters ([#213](https://github.com/vmware/terraform-provider-vcfa/pull/213))
- **New Data Source:** `vcfa_vks_cluster_kubeconfig` to read the Kubeconfig of VKS Clusters ([#213](https://github.com/vmware/terraform-provider-vcfa/pull/213))
- **New Data Source:** `vcfa_vks_kubernetes_release` to read VKS Kubernetes Releases ([#213](https://github.com/vmware/terraform-provider-vcfa/pull/213))
- **New Data Source:** `vcfa_vks_cluster_class` to read VKS ClusterClasses ([#213](https://github.com/vmware/terraform-provider-vcfa/pull/213))

### BUG FIXES
- Fix `vcfa_vks_cluster` resource import ([#217](https://github.com/vmware/terraform-provider-vcfa/pull/217))

### NOTES
- Add new Terraform Plugin Framework provider ([#203](https://github.com/vmware/terraform-provider-vcfa/pull/203))
- Bump golang and dependencies ([#219](https://github.com/vmware/terraform-provider-vcfa/pull/219))
- Move common test utils to an internal common package ([#221](https://github.com/vmware/terraform-provider-vcfa/pull/221))
- Add acceptance tests for VKS resources ([#221](https://github.com/vmware/terraform-provider-vcfa/pull/221))


## 1.1.1 (June 17, 2026)

### BUG FIXES
- Update the documentation to clarify that version v1.1.x of the provider requires VCFA 9.1+ ([#208](https://github.com/vmware/terraform-provider-vcfa/pull/208))

### NOTES
- Bump go-vcloud-director to v3.1.1 and k8s.io/apimachinery and k8s.io/client-go to v0.36.2 ([#207](https://github.com/vmware/terraform-provider-vcfa/pull/207))

## 1.1.0 (May 19, 2026)

### FEATURES
- Add support for VCFA 9.1 ([#129](https://github.com/vmware/terraform-provider-vcfa/pull/129))
- Add support for vcfa_supervisor_namespace resource updates ([#156](https://github.com/vmware/terraform-provider-vcfa/pull/156))
- **New Data Source:** `vcfa_shared_subnet` to read Shared Subnets ([#168](https://github.com/vmware/terraform-provider-vcfa/pull/168))
- **New Resource:** `vcfa_shared_subnet` to manage Shared Subnets ([#168](https://github.com/vmware/terraform-provider-vcfa/pull/168))
- **New Data Source:** `vcfa_distributed_vlan_connection` to read Distributed VLAN Connections ([#170](https://github.com/vmware/terraform-provider-vcfa/pull/170))
- **New Resource:** `vcfa_distributed_vlan_connection` to manage Distributed VLAN Connections ([#170](https://github.com/vmware/terraform-provider-vcfa/pull/170))

### IMPROVEMENTS
- Update `vcfa_supervisor_namespace` resource and datasource to support the latest `v1alpha3` CCI changes [[#153](https://github.com/vmware/terraform-provider-vcfa/pull/153)]. Added the new attributes `conditions`, `content_libraries`, `content_sources_class_config_overrides`, `infra_policies`, `infra_policy_names`, `seg_name`, `shared_subnet_names`, `storage_classes`, `vm_classes`, `vm_classes_class_config_overrides`, and `zones`.
- Update `vcfa_ip_space` datasource and resource [[#165](https://github.com/vmware/terraform-provider-vcfa/pull/165)]. Added the new attributes `cidr_blocks`, `ip_address_ranges`, `provider_visibility_only`, `reserved_ip_address_ranges`, `backing_id`, `is_imported_ip_block`, and `subnet_exclusive`.
- Update `vcfa_provider_gateway` datasource and resource [[#165](https://github.com/vmware/terraform-provider-vcfa/pull/165)]. Added the new attributes `inbound_remote_networks`, `allow_advertising_private_ip_blocks`, `nat_config_enabled`, `nat_config_ip_space_id`, `nat_config_logging`, and `gateway_connection_backing_id`.
- Add an example at the `vcfa_org_oidc` resource on how to auto-generate signature keys for the OIDC flow ([#167](https://github.com/vmware/terraform-provider-vcfa/pull/167))
- Update `vcfa_org_settings` datasource and resource properties to add the new optional attribute `can_subscribe_to_third_party_libraries` ([#173](https://github.com/vmware/terraform-provider-vcfa/pull/173))
- Update `vcfa_content_library` datasource and resource to allow reading and managing Project Scoped Content Libraries [[#180](https://github.com/vmware/terraform-provider-vcfa/pull/180)]. Added the new attributes `is_project_scoped`. `all_projects_permission`, and `project_permissions`.

### BUG FIXES
- Fix filtering by `region_id` at the `vcfa_region_storage_policy` and `vcfa_storage_class` datasources ([#166](https://github.com/vmware/terraform-provider-vcfa/pull/166))

### DEPRECATIONS
- Deprecate `storage_classes_initial_class_config_overrides` in favor of `storage_classes_class_config_overrides` and `zones_initial_class_config_overrides` in favor of `zones_class_config_overrides` in `vcfa_supervisor_namespace` resource and datasource ([#153](https://github.com/vmware/terraform-provider-vcfa/pull/153))
- Deprecate `internal_scope` in favor of `cidr_blocks` and `external_scope` in favor of `inbound_remote_networks` in `vcfa_ip_space` resource and datasource [[#165](https://github.com/vmware/terraform-provider-vcfa/pull/165)].

### NOTES
- Increase sleep for `TestAccVcfaSupervisorNamespace` test so it does not fail intermittently ([#104](https://github.com/vmware/terraform-provider-vcfa/pull/104), [#105](https://github.com/vmware/terraform-provider-vcfa/pull/105))
- Amend IP Space names in tests to be compatible with Kubernetes naming convention ([#118](https://github.com/vmware/terraform-provider-vcfa/pull/118), [#119](https://github.com/vmware/terraform-provider-vcfa/pull/119))
- Fix Supervisor Namespace tests by setting the proper dependency on region network settings ([#144](https://github.com/vmware/terraform-provider-vcfa/pull/144))
- Make VPC name configurable in SupervisorNamespace tests ([#146](https://github.com/vmware/terraform-provider-vcfa/pull/146))
- Update tests to dynamically get the Edge Cluster name ([#157](https://github.com/vmware/terraform-provider-vcfa/pull/157))
- Bump golang and dependencies ([#192](https://github.com/vmware/terraform-provider-vcfa/pull/192))

## 1.0.0 (June 18, 2025)

### FEATURES

- **New Data Source:** `vcfa_version` to read version details from VCFA ([#1](https://github.com/vmware/terraform-provider-vcfa/pull/1), [#66](https://github.com/vmware/terraform-provider-vcfa/pull/66))
- **New Resource:** `vcfa_org` to manage Organizations ([#3](https://github.com/vmware/terraform-provider-vcfa/pull/3))
- **New Data Source:** `vcfa_org` to read Organizations ([#3](https://github.com/vmware/terraform-provider-vcfa/pull/3))
- **New Resource:** `vcfa_nsx_manager` to manage VMware Cloud Foundation Automation NSX Managers
  ([#4](https://github.com/vmware/terraform-provider-vcfa/pull/4), [#33](https://github.com/vmware/terraform-provider-vcfa/pull/33), [#55](https://github.com/vmware/terraform-provider-vcfa/pull/55))
- **New Data Source:** `vcfa_nsx_manager` to read VMware Cloud Foundation Automation NSX Managers
  ([#4](https://github.com/vmware/terraform-provider-vcfa/pull/4), [#33](https://github.com/vmware/terraform-provider-vcfa/pull/33))
- **New Resource:** `vcfa_region` to manage Regions ([#5](https://github.com/vmware/terraform-provider-vcfa/pull/5), [#11](https://github.com/vmware/terraform-provider-vcfa/pull/11), [#34](https://github.com/vmware/terraform-provider-vcfa/pull/34), [#51](https://github.com/vmware/terraform-provider-vcfa/pull/51))
- **New Data Source:** `vcfa_region` to read Regions ([#5](https://github.com/vmware/terraform-provider-vcfa/pull/5))
- **New Data Source:** `vcfa_supervisor` to read Supervisors ([#5](https://github.com/vmware/terraform-provider-vcfa/pull/5))
- **New Data Source:** `vcfa_supervisor_zone` to read Supervisor Zones ([#5](https://github.com/vmware/terraform-provider-vcfa/pull/5))
- **New Resource:** `vcfa_ip_space` to manage IP Spaces ([#8](https://github.com/vmware/terraform-provider-vcfa/pull/8), [#39](https://github.com/vmware/terraform-provider-vcfa/pull/39), [#40](https://github.com/vmware/terraform-provider-vcfa/pull/40), [#51](https://github.com/vmware/terraform-provider-vcfa/pull/51))
- **New Data Source:** `vcfa_ip_space` to read IP Spaces ([#8](https://github.com/vmware/terraform-provider-vcfa/pull/8))
- **New Resource:** `vcfa_org_region_quota` to manage Organization Region Quotas ([#9](https://github.com/vmware/terraform-provider-vcfa/pull/9), [#30](https://github.com/vmware/terraform-provider-vcfa/pull/30), [#31](https://github.com/vmware/terraform-provider-vcfa/pull/31))
- **New Data Source:** `vcfa_org_region_quota` to read Organization Region Quotas ([#9](https://github.com/vmware/terraform-provider-vcfa/pull/9), [#31](https://github.com/vmware/terraform-provider-vcfa/pull/31))
- **New Data Source:** `vcfa_region_zone` to read Region Zones ([#9](https://github.com/vmware/terraform-provider-vcfa/pull/9))
- **New Resource:** `vcfa_provider_gateway` to manage Provider Gateways ([#10](https://github.com/vmware/terraform-provider-vcfa/pull/10), [#69](https://github.com/vmware/terraform-provider-vcfa/pull/69), [#99](https://github.com/vmware/terraform-provider-vcfa/pull/99))
- **New Data Source:** `vcfa_provider_gateway` to read Provider Gateways ([#10](https://github.com/vmware/terraform-provider-vcfa/pull/10), [#69](https://github.com/vmware/terraform-provider-vcfa/pull/69))
- **New Data Source:** `vcfa_tier0_gateway` to read available Tier-0 Gateways from NSX ([#10](https://github.com/vmware/terraform-provider-vcfa/pull/10))
- **New Data Source:** `vcfa_edge_cluster` to read and sync Edge Clusters ([#11](https://github.com/vmware/terraform-provider-vcfa/pull/11), [#66](https://github.com/vmware/terraform-provider-vcfa/pull/66))
- **New Resource:** `vcfa_edge_cluster_qos` to manage QoS settings for Edge Clusters ([#11](https://github.com/vmware/terraform-provider-vcfa/pull/11), [#66](https://github.com/vmware/terraform-provider-vcfa/pull/66))
- **New Data Source:** `vcfa_edge_cluster_qos` to read QoS settings for Edge Clusters ([#11](https://github.com/vmware/terraform-provider-vcfa/pull/11), [#66](https://github.com/vmware/terraform-provider-vcfa/pull/66))
- **New Resource:** `vcfa_content_library` to manage Content Libraries ([#12](https://github.com/vmware/terraform-provider-vcfa/pull/12), [#42](https://github.com/vmware/terraform-provider-vcfa/pull/42), [#43](https://github.com/vmware/terraform-provider-vcfa/pull/43), [#50](https://github.com/vmware/terraform-provider-vcfa/pull/50), [#53](https://github.com/vmware/terraform-provider-vcfa/pull/53), [#62](https://github.com/vmware/terraform-provider-vcfa/pull/62), [#69](https://github.com/vmware/terraform-provider-vcfa/pull/69), [#72](https://github.com/vmware/terraform-provider-vcfa/pull/72))
- **New Data Source:** `vcfa_content_library` to read Content Libraries ([#12](https://github.com/vmware/terraform-provider-vcfa/pull/12), [#42](https://github.com/vmware/terraform-provider-vcfa/pull/42), [#50](https://github.com/vmware/terraform-provider-vcfa/pull/50), [#53](https://github.com/vmware/terraform-provider-vcfa/pull/53), [#62](https://github.com/vmware/terraform-provider-vcfa/pull/62), [#69](https://github.com/vmware/terraform-provider-vcfa/pull/69), [#70](https://github.com/vmware/terraform-provider-vcfa/pull/70), [#72](https://github.com/vmware/terraform-provider-vcfa/pull/72))
- **New Data Source:** `vcfa_region_storage_policy` to read Region Storage Policies ([#12](https://github.com/vmware/terraform-provider-vcfa/pull/12))
- **New Data Source:** `vcfa_storage_class` to read Storage Classes ([#12](https://github.com/vmware/terraform-provider-vcfa/pull/12))
- **New Resource:** `vcfa_content_library_item` to manage Content Library Items ([#13](https://github.com/vmware/terraform-provider-vcfa/pull/13), [#46](https://github.com/vmware/terraform-provider-vcfa/pull/46), [#50](https://github.com/vmware/terraform-provider-vcfa/pull/50), [#53](https://github.com/vmware/terraform-provider-vcfa/pull/53), [#66](https://github.com/vmware/terraform-provider-vcfa/pull/66), [#75](https://github.com/vmware/terraform-provider-vcfa/pull/75))
- **New Data Source:** `vcfa_content_library_item` to read Content Library Items ([#13](https://github.com/vmware/terraform-provider-vcfa/pull/13), [#66](https://github.com/vmware/terraform-provider-vcfa/pull/66))
- **New Resource:** `vcfa_org_oidc` to manage OpenID Connect settings for an Organization ([#14](https://github.com/vmware/terraform-provider-vcfa/pull/14))
- **New Data Source:** `vcfa_org_oidc` to read OpenID Connect settings from an Organization ([#14](https://github.com/vmware/terraform-provider-vcfa/pull/14))
- **New Resource:** `vcfa_org_networking` to manage Org Networking Settings ([#15](https://github.com/vmware/terraform-provider-vcfa/pull/15))
- **New Data Source:** `vcfa_org_networking` to read Org Networking Settings ([#15](https://github.com/vmware/terraform-provider-vcfa/pull/15))
- **New Data Source:** `vcfa_right` to read existing Rights ([#16](https://github.com/vmware/terraform-provider-vcfa/pull/16))
- **New Resource:** `vcfa_rights_bundle` to manage Rights Bundles ([#17](https://github.com/vmware/terraform-provider-vcfa/pull/17), [#66](https://github.com/vmware/terraform-provider-vcfa/pull/66))
- **New Data Source:** `vcfa_rights_bundle` to read existing Rights Bundles ([#17](https://github.com/vmware/terraform-provider-vcfa/pull/17), [#66](https://github.com/vmware/terraform-provider-vcfa/pull/66))
- **New Resource:** `vcfa_org_regional_networking` to manage Org Regional Networking Settings ([#18](https://github.com/vmware/terraform-provider-vcfa/pull/18), [#70](https://github.com/vmware/terraform-provider-vcfa/pull/70))
- **New Data Source:** `vcfa_org_regional_networking` to read Org Regional Networking Settings ([#18](https://github.com/vmware/terraform-provider-vcfa/pull/18))
- **New Resource:** `vcfa_role` to manage Roles ([#19](https://github.com/vmware/terraform-provider-vcfa/pull/19))
- **New Data Source:** `vcfa_role` to read existing Roles ([#19](https://github.com/vmware/terraform-provider-vcfa/pull/19))
- **New Resource:** `vcfa_org_regional_networking_vpc_qos` to manage Org Regional Networking VPC QoS ([#20](https://github.com/vmware/terraform-provider-vcfa/pull/20))
- **New Data Source:** `vcfa_org_regional_networking_vpc_qos` to read Org Regional Networking VPC QoS ([#20](https://github.com/vmware/terraform-provider-vcfa/pull/20))
- **New Resource:** `vcfa_global_role` to manage Global Roles ([#21](https://github.com/vmware/terraform-provider-vcfa/pull/21), [#66](https://github.com/vmware/terraform-provider-vcfa/pull/66))
- **New Data Source:** `vcfa_global_role` to read existing Global Roles ([#21](https://github.com/vmware/terraform-provider-vcfa/pull/21), [#66](https://github.com/vmware/terraform-provider-vcfa/pull/66))
- **New Resource:** `vcfa_api_token` to manage API Tokens ([#22](https://github.com/vmware/terraform-provider-vcfa/pull/22), [#62](https://github.com/vmware/terraform-provider-vcfa/pull/62))
- **New Resource:** `vcfa_certificate` to manage Certificates from the Certificates Library ([#23](https://github.com/vmware/terraform-provider-vcfa/pull/23), [#62](https://github.com/vmware/terraform-provider-vcfa/pull/62))
- **New Data Source:** `vcfa_certificate` to read Certificates from the Certificates Library ([#23](https://github.com/vmware/terraform-provider-vcfa/pull/23), [#62](https://github.com/vmware/terraform-provider-vcfa/pull/62))
- **New Resource:** `vcfa_org_local_user` to manage Org Local users ([#25](https://github.com/vmware/terraform-provider-vcfa/pull/25), [#40](https://github.com/vmware/terraform-provider-vcfa/pull/40))
- **New Data Source:** `vcfa_org_local_user` to read Org Local users ([#25](https://github.com/vmware/terraform-provider-vcfa/pull/25), [#40](https://github.com/vmware/terraform-provider-vcfa/pull/40))
- **New Resource:** `vcfa_org_ldap` to manage LDAP settings of Organizations ([#26](https://github.com/vmware/terraform-provider-vcfa/pull/26), [#28](https://github.com/vmware/terraform-provider-vcfa/pull/28), [#50](https://github.com/vmware/terraform-provider-vcfa/pull/50), [#61](https://github.com/vmware/terraform-provider-vcfa/pull/61), [#65](https://github.com/vmware/terraform-provider-vcfa/pull/65))
- **New Data Source:** `vcfa_org_ldap` to read LDAP settings of Organizations ([#26](https://github.com/vmware/terraform-provider-vcfa/pull/26), [#28](https://github.com/vmware/terraform-provider-vcfa/pull/28), [#50](https://github.com/vmware/terraform-provider-vcfa/pull/50), [#61](https://github.com/vmware/terraform-provider-vcfa/pull/61), [#65](https://github.com/vmware/terraform-provider-vcfa/pull/65))
- **New Resource:** `vcfa_provider_ldap` to manage global Provider LDAP settings ([#28](https://github.com/vmware/terraform-provider-vcfa/pull/28), [#65](https://github.com/vmware/terraform-provider-vcfa/pull/65))
- **New Data Source:** `vcfa_provider_ldap` to read global Provider LDAP settings ([#28](https://github.com/vmware/terraform-provider-vcfa/pull/28), [#65](https://github.com/vmware/terraform-provider-vcfa/pull/65))
- **New Data Source:** `vcfa_region_vm_class` to read Region VM Classes ([#31](https://github.com/vmware/terraform-provider-vcfa/pull/31))
- **New Resource:** `vcfa_supervisor_namespace` to manage Supervisor Namespaces ([#35](https://github.com/vmware/terraform-provider-vcfa/pull/35), [#58](https://github.com/vmware/terraform-provider-vcfa/pull/58), [#59](https://github.com/vmware/terraform-provider-vcfa/pull/59), [#80](https://github.com/vmware/terraform-provider-vcfa/pull/80), [#81](https://github.com/vmware/terraform-provider-vcfa/pull/81), [#98](https://github.com/vmware/terraform-provider-vcfa/pull/98))
- **New Data Source:** `vcfa_supervisor_namespace` to read Supervisor Namespaces ([#35](https://github.com/vmware/terraform-provider-vcfa/pull/35), [#58](https://github.com/vmware/terraform-provider-vcfa/pull/58), [#59](https://github.com/vmware/terraform-provider-vcfa/pull/59))
- **New Data Source:** `vcfa_kubeconfig` to get Kubeconfig ([#35](https://github.com/vmware/terraform-provider-vcfa/pull/35), [#59](https://github.com/vmware/terraform-provider-vcfa/pull/59))
- **New Resource:** `vcfa_org_settings` to manage Organization general settings ([#50](https://github.com/vmware/terraform-provider-vcfa/pull/50), [#61](https://github.com/vmware/terraform-provider-vcfa/pull/61))
- **New Data Source:** `vcfa_org_settings` to read Organization general settings ([#50](https://github.com/vmware/terraform-provider-vcfa/pull/50), [#61](https://github.com/vmware/terraform-provider-vcfa/pull/61))

### IMPROVEMENTS

- The `url` field in `provider` configuration does not require specifying API endpoint `/api/`
  ([#47](https://github.com/vmware/terraform-provider-vcfa/pull/47))

### NOTES

- Initialize the VCFA Provider repository ([#1](https://github.com/vmware/terraform-provider-vcfa/pull/1))
- Add generic resource management functionality in `resource_generic_crud.go` ([#2](https://github.com/vmware/terraform-provider-vcfa/pull/2))
- Add leftover removal mechanism that makes `make cleanup` work ([#2](https://github.com/vmware/terraform-provider-vcfa/pull/2))
- Use only API v40+ ([#6](https://github.com/vmware/terraform-provider-vcfa/pull/6))
- Add GitHub Action to detect replaced go-vcloud-director SDK in `go.mod` in PRs ([#27](https://github.com/vmware/terraform-provider-vcfa/pull/27))
- Use `ClientContainer` to store provider SDK Clients, including `govcd.VCDClient` ([#29](https://github.com/vmware/terraform-provider-vcfa/pull/29))
- Bump github.com/hashicorp/yamux from v0.1.1 to v0.1.2 ([#30](https://github.com/vmware/terraform-provider-vcfa/pull/30))
- Add scripts to run Binary tests, that run HCL files generated by the regular Acceptance tests with a real
  Terraform executable ([#48](https://github.com/vmware/terraform-provider-vcfa/pull/48))
- Artifact cleanup will be attempted immediately after a failed test ([#52](https://github.com/vmware/terraform-provider-vcfa/pull/52))
- Add [`TROUBLESHOOTING.md`](./TROUBLESHOOTING.md) document to help diagnosing common issues ([#57](https://github.com/vmware/terraform-provider-vcfa/pull/57), [#63](https://github.com/vmware/terraform-provider-vcfa/pull/63))
- Reuse vCenter and NSX Manager in tests to performance and reliability ([#60](https://github.com/vmware/terraform-provider-vcfa/pull/60))
- New guide to [Import resources](https://registry.terraform.io/providers/vmware/vcfa/latest/docs/guides/importing_resources) ([#62](https://github.com/vmware/terraform-provider-vcfa/pull/62))
- New guide for [Roles management](https://registry.terraform.io/providers/vmware/vcfa/latest/docs/guides/roles_management) ([#71](https://github.com/vmware/terraform-provider-vcfa/pull/71))
- Add Broadcom licenses to .go files and `make licensecheck` command that is run in GitHub actions
  ([#73](https://github.com/vmware/terraform-provider-vcfa/pull/73))
- Change documentation to follow the modern Terraform layout for providers ([#74](https://github.com/vmware/terraform-provider-vcfa/pull/74), [#79](https://github.com/vmware/terraform-provider-vcfa/pull/79))
- Add examples of how to use the VMware Cloud Foundation Automation Terraform Provider, that can be found [here](examples) ([#81](https://github.com/vmware/terraform-provider-vcfa/pull/81))
- Migrate tests to `hashicorp/terraform-plugin-testing` ([#83](https://github.com/vmware/terraform-provider-vcfa/pull/83))
- Consume go-vcloud-director v3.0.0 (SDK this provider uses for low level access to Tenant Manager side of VCFA) ([#100](https://github.com/vmware/terraform-provider-vcfa/pull/100))
