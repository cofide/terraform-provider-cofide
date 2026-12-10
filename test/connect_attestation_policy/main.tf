data "cofide_connect_organization_v1alpha1" "org" {
  name = "default"
}

resource "cofide_connect_trust_zone_v1alpha1" "trust_zone" {
  name         = "attestation-policy-tz"
  org_id       = data.cofide_connect_organization_v1alpha1.org.id
  trust_domain = "attestation-policy-tz.cofide.dev"
}

resource "cofide_connect_attestation_policy_v1alpha1" "attestation_policy_static" {
  name          = "test-ap-1"
  trust_zone_id = cofide_connect_trust_zone_v1alpha1.trust_zone.id

  static = {
    spiffe_id_path = "test/workload"
    parent_id_path = "test/agent"
    selectors = [
      {
        type  = "k8s"
        value = "ns:test"
      },
      {
        type  = "k8s"
        value = "sa:test-sa"
      }
    ]
    dns_names = [
      "test.workload"
    ]
    store_svid = true
  }
}

resource "cofide_connect_attestation_policy_v1alpha1" "attestation_policy_kubernetes" {
  name          = "test-ap-2"
  trust_zone_id = cofide_connect_trust_zone_v1alpha1.trust_zone.id

  kubernetes = {
    namespace_selector = {
      match_labels = {
        "kubernetes.io/metadata.name" = "test"
      }
    }
    pod_selector = {
      match_labels = {
        "test-label" = "test"
      }
    }
    dns_name_templates      = var.kubernetes_dns_name_templates
    selectors               = var.kubernetes_selectors
    spiffe_id_path_template = "test/workload"
  }
}

resource "cofide_connect_attestation_policy_v1alpha1" "attestation_policy_tpm_node" {
  name          = "test-ap-3"
  trust_zone_id = cofide_connect_trust_zone_v1alpha1.trust_zone.id

  tpm_node = {
    attestation = {
      ek_hash = "5b3e0a049837688b09028ba84be190720bcc8f6cf74a487dc53b2ce9f376b5fb"
    }
    selector_values = var.selector_values
  }
}

# Overridden by the steps in updates/ to exercise changing and removing the
# kubernetes policy's selectors (see run.sh).
variable "kubernetes_selectors" {
  type = list(object({
    type  = string
    value = string
  }))
  default = [
    {
      type  = "k8s"
      value = "container-image:docker.io/example/test:v1"
    }
  ]
}

# Overridden by the steps in updates/ to exercise changing and removing the
# kubernetes policy's DNS name templates (see run.sh). The first template has
# no actions, so it renders to itself.
variable "kubernetes_dns_name_templates" {
  type = list(string)
  default = [
    "test.workload",
    "{{ .PodMeta.Namespace }}.{{ .ClusterName }}.test.workload",
  ]
}

# Use a variable rather than a literal list of strings for selector values to
# cover https://github.com/cofide/terraform-provider-cofide/issues/113.
variable "selector_values" {
  type    = list(string)
  default = ["test-selector"]
}

data "cofide_connect_attestation_policy_v1alpha1" "attestation_policy_static" {
  name   = "test-ap-1"
  org_id = data.cofide_connect_organization_v1alpha1.org.id

  depends_on = [
    cofide_connect_attestation_policy_v1alpha1.attestation_policy_static
  ]
}

data "cofide_connect_attestation_policy_v1alpha1" "attestation_policy_kubernetes" {
  name   = "test-ap-2"
  org_id = data.cofide_connect_organization_v1alpha1.org.id

  depends_on = [
    cofide_connect_attestation_policy_v1alpha1.attestation_policy_kubernetes
  ]
}

data "cofide_connect_attestation_policy_v1alpha1" "attestation_policy_tpm_node" {
  name   = "test-ap-3"
  org_id = data.cofide_connect_organization_v1alpha1.org.id

  depends_on = [
    cofide_connect_attestation_policy_v1alpha1.attestation_policy_tpm_node
  ]
}

output "attestation_policy_static_id" {
  value = data.cofide_connect_attestation_policy_v1alpha1.attestation_policy_static.id
}

output "attestation_policy_kubernetes_id" {
  value = data.cofide_connect_attestation_policy_v1alpha1.attestation_policy_kubernetes.id
}

# store_svid, as read back from the resource state and from the data source.
output "attestation_policy_static_store_svid_resource" {
  value = cofide_connect_attestation_policy_v1alpha1.attestation_policy_static.static.store_svid
}

output "attestation_policy_static_store_svid_data_source" {
  value = data.cofide_connect_attestation_policy_v1alpha1.attestation_policy_static.static.store_svid
}

# The data source previously ignored tpm_node policies altogether.
output "attestation_policy_tpm_node_ek_hash" {
  value = data.cofide_connect_attestation_policy_v1alpha1.attestation_policy_tpm_node.tpm_node.attestation.ek_hash
}

output "attestation_policy_tpm_node_selector_values" {
  value = data.cofide_connect_attestation_policy_v1alpha1.attestation_policy_tpm_node.tpm_node.selector_values
}

# The kubernetes policy, read back through the data source.
output "attestation_policy_kubernetes_spiffe_id_path_template" {
  value = data.cofide_connect_attestation_policy_v1alpha1.attestation_policy_kubernetes.kubernetes.spiffe_id_path_template
}

output "attestation_policy_kubernetes_selectors_resource" {
  value = cofide_connect_attestation_policy_v1alpha1.attestation_policy_kubernetes.kubernetes.selectors
}

output "attestation_policy_kubernetes_selectors_data_source" {
  value = data.cofide_connect_attestation_policy_v1alpha1.attestation_policy_kubernetes.kubernetes.selectors
}

output "attestation_policy_kubernetes_dns_name_templates_resource" {
  value = cofide_connect_attestation_policy_v1alpha1.attestation_policy_kubernetes.kubernetes.dns_name_templates
}

output "attestation_policy_kubernetes_dns_name_templates_data_source" {
  value = data.cofide_connect_attestation_policy_v1alpha1.attestation_policy_kubernetes.kubernetes.dns_name_templates
}
