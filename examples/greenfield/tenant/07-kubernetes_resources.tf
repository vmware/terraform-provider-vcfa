# Create Kubernetes resources inside the Supervisor Namespace, using the kubeconfig retrieved from VCFA

# Kubernetes provider scoped to the Supervisor Namespace, configured with the kubeconfig data source of
# '06-supervisor_namespaces.tf'. Read more at:
# https://registry.terraform.io/providers/hashicorp/kubernetes/latest/docs
provider "kubernetes" {
  alias = "supervisor_namespace"

  host     = data.vcfa_kubeconfig.example_supervisor_namespace.host
  insecure = data.vcfa_kubeconfig.example_supervisor_namespace.insecure_skip_tls_verify
  token    = data.vcfa_kubeconfig.example_supervisor_namespace.token
}

# https://registry.terraform.io/providers/hashicorp/kubernetes/latest/docs/resources/config_map_v1
resource "kubernetes_config_map_v1" "example" {
  provider = kubernetes.supervisor_namespace

  metadata {
    name      = "tf-tenant-example-config-map"
    namespace = vcfa_supervisor_namespace.example.name
  }

  data = {
    created_by = "Terraform VCFA Provider"
  }
}
