#!/usr/bin/env bash
# Validates the Helm chart against the baseline values in ci/, compares the
# rendered manifests with the committed snapshots and checks that invalid
# input is rejected. helm, kubeconform and helm-docs run with `go tool` from
# tools/go.mod (versions tracked by Renovate).
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
tools_mod="$root/tools/go.mod"
helm() { go tool -modfile="$tools_mod" helm "$@"; }
kubeconform() { go tool -modfile="$tools_mod" kubeconform "$@"; }
helm_docs() { go tool -modfile="$tools_mod" helm-docs "$@"; }

chart="${1:-deploy/helm/atu-ekartoteka}"
# renovate: datasource=github-releases depName=kubernetes/kubernetes extractVersion=^v(?<version>.+)$
default_k8s_version="1.38.0"
k8s_version="${KUBE_VERSION:-$default_k8s_version}"
out_dir="$(mktemp -d)"
trap 'rm -rf "$out_dir"' EXIT

# CRDs used by the chart (Gateway API) come from the datreeio catalog. Kinds
# without a schema are skipped; everything else must validate.
schema_location='https://raw.githubusercontent.com/datreeio/CRDs-catalog/main/{{.Group}}/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json'

failures=0
fail() { echo "FAIL: $*" >&2; failures=$((failures + 1)); }

# kubeconform downloads every schema over HTTPS on each run. A download that
# gives up (a raw.githubusercontent.com hiccup, a rate limit on the shared CI
# runner) is a network failure, not a defect in the chart, so it is retried;
# the schemas that did arrive stay in the cache folder for the next attempt.
# Invalid manifests fail on the first attempt, without a retry.
schema_cache="$out_dir/schemas"
mkdir -p "$schema_cache"
schema_attempts=3
validate_schema() {
  local file="$1" result attempt
  for ((attempt = 1; attempt <= schema_attempts; attempt++)); do
    if result="$(kubeconform -strict -summary -cache "$schema_cache" \
        -kubernetes-version "$k8s_version" \
        -schema-location default -schema-location "$schema_location" \
        "$file" 2>&1)"; then
      printf '%s\n' "$result"
      return 0
    fi
    printf '%s\n' "$result"
    grep -q 'failed downloading schema' <<<"$result" || return 1
    [ "$attempt" -lt "$schema_attempts" ] || break
    echo "retrying the schema download (attempt $attempt of $schema_attempts)" >&2
    sleep $((attempt * 5))
  done
  return 1
}

# 0. README: regenerate it from values.yaml comments in a copy of the chart and
# require the committed file to match.
echo "== README"
docs_dir="$out_dir/docs"
mkdir -p "$docs_dir"
cp -r "$chart" "$docs_dir/chart"
if ! helm_docs --chart-search-root "$docs_dir/chart" >/dev/null; then
  fail "helm-docs could not render the chart"
elif ! cmp -s "$chart/README.md" "$docs_dir/chart/README.md"; then
  fail "README.md is out of date; run helm-docs in $chart and commit the result"
  diff -u "$chart/README.md" "$docs_dir/chart/README.md" >&2 || true
fi

# 1. Baseline values: strict lint, render, and schema validation of the output.
for values in "$chart"/ci/*-values.yaml; do
  name="$(basename "$values" -values.yaml)"
  echo "== baseline: $name"
  helm lint --strict --kube-version "$k8s_version" "$chart" -f "$values" || { fail "lint $name"; continue; }
  if ! helm template ekartoteka "$chart" -f "$values" --namespace ci --kube-version "$k8s_version" >"$out_dir/$name.yaml"; then
    fail "render $name"; continue
  fi
  if ! validate_schema "$out_dir/$name.yaml"; then
    fail "schema $name"
  fi
done

# 2. Rendered output matches the committed snapshots, so every change to the
# rendered manifests surfaces as a diff. Regenerate with
# UPDATE_SNAPSHOTS=1 ./scripts/check-chart.sh and review the diff before
# committing. The render is deterministic: the release name, namespace and
# kube version are fixed, the chart keeps the 0.0.0 version placeholder and
# the templates use no lookup or Capabilities fields.
snapshots_dir="$chart/tests/snapshots"
for values in "$chart"/ci/*-values.yaml; do
  name="$(basename "$values" -values.yaml)"
  rendered="$out_dir/$name.yaml"
  snapshot="$snapshots_dir/$name.yaml"
  [ -f "$rendered" ] || continue
  echo "== snapshot: $name"
  if [ "${UPDATE_SNAPSHOTS:-0}" = "1" ]; then
    mkdir -p "$snapshots_dir"
    cp "$rendered" "$snapshot"
    echo "updated $snapshot"
  elif [ ! -f "$snapshot" ]; then
    fail "missing snapshot $snapshot; run UPDATE_SNAPSHOTS=1 ./scripts/check-chart.sh"
  elif ! cmp -s "$rendered" "$snapshot"; then
    fail "snapshot $snapshot is out of date; run UPDATE_SNAPSHOTS=1 ./scripts/check-chart.sh and commit the result"
    diff -u "$snapshot" "$rendered" >&2 || true
  fi
done

# 3. Minimal baseline renders exactly the workload resources; the full baseline
# also renders the Ingress.
if grep -q '^kind: Ingress$' "$out_dir/full.yaml"; then :; else fail "full baseline has no Ingress"; fi
kinds="$(grep '^kind:' "$out_dir/minimal.yaml" | awk '{print $2}' | sort | tr '\n' ' ')"
if [ "$kinds" != "ConfigMap Deployment Service ServiceAccount " ]; then
  fail "minimal baseline rendered unexpected kinds: $kinds"
fi
# The ServiceAccount is a PreSync hook only when migrations render, since the
# migrations Job needs it before the sync applies normal resources.
if ! grep -q 'argocd.argoproj.io/hook-weight: "-1"' "$out_dir/full.yaml"; then
  fail "full baseline ServiceAccount is not a PreSync hook"
fi
if grep -q 'argocd.argoproj.io/hook' "$out_dir/minimal.yaml"; then
  fail "minimal baseline renders a hook it should not"
fi

# 4. Invalid input must be rejected.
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
