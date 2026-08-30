#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
fixture="$repo_root/fixtures/fixture-router-atlas"
graph="$fixture/evidence/dependency-graph.json"
index="$repo_root/index/packages.json"
core_root="$repo_root/../reference-atlas-core"
core_commit="072d7ca77981f51754e824d70c6d4ecd55ea67e5"
temp_root="$(mktemp -d)"
trap 'rm -rf "$temp_root"' EXIT

jq -e '
  .schema_version == 1 and .atlas_id == "fixture-router-atlas" and .status == "current" and
  ([.inputs[].kind] | sort) == (["source","harness","runtime","profile"] | sort) and
  (.inputs | length) == 4 and (.runs | length) == 1 and (.structures | length) == 2 and
  (.outputs | length) == (.required_outputs | length) and (.outputs | length) >= 20 and
  .policy.transitive_staleness == true and .policy.digest_only_closure_forbidden == true and
  .policy.actual_rerun_required == true and .policy.missing_rerun_targets_fail == true and
  .policy.proof_structure_invariant == true and .policy.closure_plan_structure_invariant == true
' "$graph" >/dev/null

graph_digest="sha256:$(shasum -a 256 "$graph" | awk '{print $1}')"
jq -e --arg digest "$graph_digest" '
  .schema_version == 13 and .sequence == 15 and
  ([.packages[], .subjects[]] | length) == 9 and
  ([.packages[], .subjects[]] | map(select(.evidence_dependency.status == "current-gate-passed")) | length) == 1 and
  ([.packages[], .subjects[]] | map(select(.evidence_dependency.status == "missing-graph-fail-closed")) | length) == 6 and
  ([.packages[], .subjects[]] | map(select(.evidence_dependency.status == "stale-fail-closed")) | length) == 2 and
  (.packages[] | select(.version == "v1.0.0") |
    .evidence_dependency.status == "current-gate-passed" and
    .evidence_dependency.graph.path == "fixtures/fixture-router-atlas/evidence/dependency-graph.json" and
    .evidence_dependency.graph.digest == $digest and
    .evidence_dependency.completion_answer == "fail-closed" and
    .evidence_dependency.recommendation_answer == "fail-closed" and
    .completion.subject_definitive == "not-asserted" and
    .definitive_eval.skill_completion == "not-asserted" and
    .definitive_eval.coverage_completion == "not-asserted") and
  (.packages[] | select(.version == "v0.9.0") |
    .evidence_dependency.status == "missing-graph-fail-closed" and
    (.evidence_dependency.graph == null)) and
  (.subjects[] | select(.subject == "frontend-behavior") |
    .evidence_dependency.status == "missing-graph-fail-closed" and
    .definitive_eval.independent_forward_eval == "not-run" and
    .definitive_eval.routing_gaps == 2 and
    .definitive_eval.partial_coverage_cells == 112) and
  (.subjects[] | select(.subject == "argocd") |
    .evidence_dependency.status == "stale-fail-closed" and
    .definitive_eval.independent_forward_eval == "not-run" and
    .definitive_eval.routing_gaps == 1 and
    .definitive_eval.partial_coverage_cells == 48)
' "$index" >/dev/null

git -C "$core_root" cat-file -e "$core_commit^{commit}"
mkdir -p "$temp_root/core"
git -C "$core_root" archive "$core_commit" | tar -x -C "$temp_root/core"
(
  cd "$temp_root/core"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas validate "$graph"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas audit "$fixture" --gate evidence-dependency
)

cp -R "$fixture" "$temp_root/fixture-stale"
perl -0pi -e 's/"request-routing"/"request-routing-stale-fixture"/' "$temp_root/fixture-stale/atlas/capabilities/request-routing.json"
if (
  cd "$temp_root/core"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas audit "$temp_root/fixture-stale" --gate evidence-dependency
) >"$temp_root/stale.log" 2>&1; then
  echo "Source変更後のstale graphが受理されました" >&2
  exit 1
fi
grep -q 'current_digest' "$temp_root/stale.log"

echo "Fixture Subject Evidence Dependency監査済み: current=1 stale=2 missing=6 actual-rerun=bound stale-source=fail-closed completion=not-asserted"
