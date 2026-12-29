# Create a Project with members

# https://registry.terraform.io/providers/vmware/vcfa/latest/docs/resources/project
resource "vcfa_project" "example" {
  name        = "tf-tenant-example-project"
  description = "Created by Terraform VCFA Provider"

  members = [
    { kind = "User", name = var.username, role = "admin" },
  ]
}

# https://registry.terraform.io/providers/vmware/vcfa/latest/docs/data-sources/project
data "vcfa_project" "example" {
  name = vcfa_project.example.name
}
