# Create a Supervisor Namespace Class

# https://registry.terraform.io/providers/vmware/vcfa/latest/docs/resources/supervisor_namespace_class
resource "vcfa_supervisor_namespace_class" "example" {
  name        = "tf-tenant-example-class"
  description = "Created by Terraform VCFA Provider"

  storage_classes = [
    { name = var.storage_class, limit = "100Gi" },
  ]

  vm_classes = ["*"]

  zones = [
    {
      name               = var.supervisor_zone
      cpu_limit          = "20G"
      memory_limit       = "128Gi"
      cpu_reservation    = "8G"
      memory_reservation = "64Gi"
    },
  ]
}
