# Configure networking: IP Blocks, Transit Gateways, VPC Connectivity Profiles and VPCs

# The first IP Space created by the provider in '../provider' (and attached to its Provider Gateway) is shared with
# the tenants as an external IP Block, named after the IP Space with a ':' prefix. Read it to use it for the external
# connectivity
# https://registry.terraform.io/providers/vmware/vcfa/latest/docs/data-sources/ip_block
data "vcfa_ip_block" "external" {
  name = ":tf-example-ip-space-0"
}

# Tenants can create Private IP Blocks
# https://registry.terraform.io/providers/vmware/vcfa/latest/docs/resources/ip_block
resource "vcfa_ip_block" "example" {
  name        = "tf-tenant-example-ip-block"
  region_name = var.region_name
  visibility  = "Private"
  cidrs       = ["10.50.0.0/24"]
}

# https://registry.terraform.io/providers/vmware/vcfa/latest/docs/resources/transit_gateway
resource "vcfa_transit_gateway" "example" {
  name            = "tf-tenant-example-tgw"
  region_name     = var.region_name
  description     = "Created by Terraform VCFA Provider"
  transit_subnets = ["100.80.0.0/21"]
}

# https://registry.terraform.io/providers/vmware/vcfa/latest/docs/resources/vpc_connectivity_profile
resource "vcfa_vpc_connectivity_profile" "example" {
  name        = "tf-tenant-example-vpc-profile"
  region_name = var.region_name

  external_ip_block_names = [data.vcfa_ip_block.external.name]
  default_snat_enabled    = false
}

# https://registry.terraform.io/providers/vmware/vcfa/latest/docs/resources/vpc
resource "vcfa_vpc" "example" {
  name                          = "tf-tenant-example-vpc"
  region_name                   = var.region_name
  description                   = "Created by Terraform VCFA Provider"
  private_ips                   = ["10.20.0.0/24"]
  vpc_connectivity_profile_name = vcfa_vpc_connectivity_profile.example.name
}

# https://registry.terraform.io/providers/vmware/vcfa/latest/docs/data-sources/vpc_connectivity_profile
data "vcfa_vpc_connectivity_profile" "example" {
  name = vcfa_vpc_connectivity_profile.example.name
}

# https://registry.terraform.io/providers/vmware/vcfa/latest/docs/data-sources/vpc
data "vcfa_vpc" "example" {
  name = vcfa_vpc.example.name
}
