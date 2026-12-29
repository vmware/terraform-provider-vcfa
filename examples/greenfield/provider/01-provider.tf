# Configure the VMware Cloud Foundation Automation Terraform Provider

terraform {
  required_providers {
    vcfa = {
      source  = "vmware/vcfa"
      version = "~> 1.3.0"
    }
  }
}

provider "vcfa" {
  user                 = var.username
  password             = var.password
  url                  = var.url
  org                  = "System" # Login in the Provider (System) org
  allow_unverified_ssl = "true"
  logging              = true # Generates the log file for troubleshooting
}

# https://registry.terraform.io/providers/vmware/vcfa/latest/docs/data-sources/org
data "vcfa_org" "system" {
  name = "System"
}

# https://registry.terraform.io/providers/vmware/vcfa/latest/docs/data-sources/version
data "vcfa_version" "example" {
  condition         = ">= 9.1"
  fail_if_not_match = false
}

output "vcfa_version" {
  value = data.vcfa_version.example.version
}
