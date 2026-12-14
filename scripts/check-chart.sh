#!/usr/bin/env bash
# Validates the Helm chart against the baseline values in ci/ and checks that
# invalid input is rejected. Needs helm and kubeconform on PATH.
set -euo pipefail

chart="${1:-deploy/helm/atu-ekartoteka}"
k8s_version="${KUBE_VERSION:-1.30.0}"
out_dir="$(mktemp -d)"
trap 'rm -rf "$out_dir"' EXIT

# CRDs used by the chart (Gateway API) come from the datreeio catalog. Kinds
# without a schema are skipped; everything else must validate.
schema_location='https://raw.githubusercontent.com/datreeio/CRDs-catalog/main/{{.Group}}/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json'

failures=0
fail() { echo "FAIL: $*" >&2; failures=$((failures + 1)); }

# 1. Baseline values: strict lint, render, and schema validation of the output.
for values in "$chart"/ci/*-values.yaml; do
  name="$(basename "$values" -values.yaml)"
  echo "== baseline: $name"
  helm lint --strict --kube-version "$k8s_version" "$chart" -f "$values" || { fail "lint $name"; continue; }
  if ! helm template ekartoteka "$chart" -f "$values" --namespace ci --kube-version "$k8s_version" >"$out_dir/$name.yaml"; then
    fail "render $name"; continue
  fi
  if ! kubeconform -strict -summary -kubernetes-version "$k8s_version" \
      -schema-location default -schema-location "$schema_location" \
      "$out_dir/$name.yaml"; then
    fail "schema $name"
  fi
done

# 2. Minimal baseline renders exactly the workload resources; the full baseline
# also renders the Ingress.
if grep -q '^kind: Ingress$' "$out_dir/full.yaml"; then :; else fail "full baseline has no Ingress"; fi
kinds="$(grep '^kind:' "$out_dir/minimal.yaml" | awk '{print $2}' | sort | tr '\n' ' ')"
if [ "$kinds" != "ConfigMap Deployment Service ServiceAccount " ]; then
  fail "minimal baseline rendered unexpected kinds: $kinds"
fi

# 3. Invalid input must be rejected.
expect_rejected() {
  local description="$1"; shift
  if helm template x "$chart" --kube-version "$k8s_version" "$@" >/dev/null 2>&1; then
    fail "accepted invalid input: $description"
  else
    echo "ok: rejected $description"
  fi
}
expect_rejected "HTTPRoute without parentRefs" --set 'httpRoutes[0].name=r'
expect_rejected "database without secretName" --set database.writeHost=db
expect_rejected "malformed image digest" --set image.digest=sha256:abc
expect_rejected "unknown service type" --set service.type=Bogus
expect_rejected "replicaCount below zero" --set replicaCount=-1
expect_rejected "ingress enabled without hosts" --set ingress.enabled=true
expect_rejected "PodDisruptionBudget type" --set podDisruptionBudget.enabled=true --set-string podDisruptionBudget.minAvailable=many

if [ "$failures" -gt 0 ]; then
  echo "$failures check(s) failed" >&2
  exit 1
fi
echo "all chart checks passed"
