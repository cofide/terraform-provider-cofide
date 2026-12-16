#!/usr/bin/env bash

set -euo pipefail

dir=${1?Specify test Terraform directory}

outputs=$(terraform -chdir="$dir" output -json)

assert_jq_eq() {
  local filter=$1
  local expected=$2
  local actual
  actual=$(echo "$outputs" | jq -r "$filter")
  if [[ "$actual" != "$expected" ]]; then
    echo "ERROR: '$filter': expected '$expected', got '$actual'" >&2
    return 1
  fi
}

# The kubernetes policy's DNS name templates were replaced in place, as read
# back through both the resource and the data source.
for source in resource data_source; do
  key="attestation_policy_kubernetes_dns_name_templates_${source}"
  assert_jq_eq ".${key}.value | length" "1"
  assert_jq_eq ".${key}.value[0]" \
    '{{ index .PodMeta.Labels "test-label" }}.{{ .PodMeta.Namespace }}.svc.cluster.local'
done
