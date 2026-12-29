# Create a Supervisor namespace

# https://registry.terraform.io/providers/vmware/vcfa/latest/docs/resources/supervisor_namespace
resource "vcfa_supervisor_namespace" "example" {
  name_prefix  = "tf-tenant-example-supervisor-ns"
  project_name = vcfa_project.example.name
  class_name   = vcfa_supervisor_namespace_class.example.name
  description  = "Created by Terraform VCFA Provider"
  region_name  = var.region_name
  vpc_name     = vcfa_vpc.example.name

  storage_classes_class_config_overrides {
    limit = "200Mi"
    name  = var.storage_class
  }

  zones_class_config_overrides {
    cpu_limit          = "100M"
    cpu_reservation    = "1M"
    memory_limit       = "200Mi"
    memory_reservation = "2Mi"
    name               = var.supervisor_zone
  }
}

# https://registry.terraform.io/providers/vmware/vcfa/latest/docs/data-sources/supervisor_namespace
data "vcfa_supervisor_namespace" "example" {
  name         = vcfa_supervisor_namespace.example.name
  project_name = vcfa_project.example.name
}

# https://registry.terraform.io/providers/vmware/vcfa/latest/docs/data-sources/kubeconfig
data "vcfa_kubeconfig" "example_supervisor_namespace" {
  project_name              = vcfa_project.example.name
  supervisor_namespace_name = vcfa_supervisor_namespace.example.name
}
