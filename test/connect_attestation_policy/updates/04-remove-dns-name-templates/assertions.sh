#!/usr/bin/env bash

set -euo pipefail

dir=${1?Specify test Terraform directory}

outputs=$(terraform -chdir="$dir" output -json)

# Removing dns_name_templates from the configuration clears them in Connect.
# Terraform leaves a null output out of `terraform output -json` entirely.
for source in resource data_source; do
  key="attestation_policy_kubernetes_dns_name_templates_${source}"
  actual=$(echo "$outputs" | jq -c ".${key}.value")
  if [[ "$actual" != "null" ]]; then
    echo "ERROR: output '$key': expected no DNS name templates, got '$actual'" >&2
    exit 1
  fi
done
