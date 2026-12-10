# Carried forward from 02-remove-selectors.
kubernetes_selectors = null

kubernetes_dns_name_templates = [
  "{{ index .PodMeta.Labels \"test-label\" }}.{{ .PodMeta.Namespace }}.svc.cluster.local",
]
