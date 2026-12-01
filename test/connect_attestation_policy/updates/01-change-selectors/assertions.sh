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

# The kubernetes policy's selectors were replaced in place, as read back
# through both the resource and the data source.
for source in resource data_source; do
  key="attestation_policy_kubernetes_selectors_${source}"
  assert_jq_eq ".${key}.value | length" "2"
  assert_jq_eq ".${key}.value[0].type" "k8s"
  assert_jq_eq ".${key}.value[0].value" "container-image:docker.io/example/test:v2"
  assert_jq_eq ".${key}.value[1].type" "unix"
  assert_jq_eq ".${key}.value[1].value" "uid:1000"
done
