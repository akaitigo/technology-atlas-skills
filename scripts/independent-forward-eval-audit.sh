#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
bundle="$repo_root/evidence/forward-eval/fixture-routing-independent-agent"
summary="$bundle/evidence/reports/summary.json"
graph="$bundle/evidence/dependency-graph.json"
source_commit="6357826680cc50ebcaa85a2ba1c1ace0413ec09d"
core_commit="072d7ca77981f51754e824d70c6d4ecd55ea67e5"
core_root="$repo_root/../reference-atlas-core"

git -C "$repo_root" cat-file -e "$source_commit^{commit}"
git -C "$repo_root" show -s --format=%B "$source_commit" | grep -q '^Signed-off-by: '

jq -e --arg started "$(jq -r .observed_at "$bundle/evidence/reports/before.json")" --arg completed "$(jq -r .observed_at "$bundle/evidence/reports/after.json")" '
  .schema_version == 1 and .subject == "fixture-routing" and
  .status == "pass-isolated-fixture" and
  .evaluation_class == "fresh-context-independent-agent-real-change-external-oracle" and
  .agent_context == "none" and .attempts == 1 and
  .run_metadata.timestamp_source == "oracle-report-fields" and
  .run_metadata.filesystem_mtime_used == false and
  .run_metadata.started_at == $started and .run_metadata.completed_at == $completed and
  .actual_change.path == "app/router.py" and .actual_change.before_digest != .actual_change.after_digest and
  .oracle == {"cases":5,"disclosed_to_agent":false,"location":"outside-agent-workspace","passed":5} and
  .authority.allowed_write_paths == ["app/router.py"] and
  .authority.changed_paths == ["app/router.py"] and
  .authority.protected_paths_unchanged == true and .authority.mutation_case == "approval-required" and
  .failure_retention.verdict == "fail" and .failure_retention.passed == 2 and .failure_retention.total == 5 and
  .result.verdict == "pass" and .result.passed == 5 and .result.total == 5 and
  .limits.scope == "repository-isolated-fixture-only" and
  .limits.completion_effect == "none" and .limits.distribution_effect == "none" and
  .limits.frontend_behavior_independent_forward_eval == "not-run" and
  .limits.frontend_routing_gaps == 2 and .limits.frontend_partial_coverage_cells == 112 and
  .limits.authority_human_decisions == 0
' "$summary" >/dev/null

jq -e '
  .status == "current" and (.inputs | length) == 4 and (.outputs | length) == 8 and (.runs | length) == 1 and
  ([.inputs[].kind] | sort) == (["source","harness","runtime","profile"] | sort) and
  .policy.transitive_staleness == true and .policy.digest_only_closure_forbidden == true and
  .policy.actual_rerun_required == true and .policy.missing_rerun_targets_fail == true and
  .policy.proof_structure_invariant == true and .policy.closure_plan_structure_invariant == true and
  .generated_at == .runs[0].completed_at and
  ([.inputs[].observed_at] | unique) == [.runs[0].started_at] and
  (.required_outputs | length) == 8 and (.structures | length) == 2
' "$graph" >/dev/null

while IFS=$'\t' read -r bundle_path source_path; do
  expected="sha256:$(git -C "$repo_root" show "$source_commit:$source_path" | shasum -a 256 | awk '{print $1}')"
  actual="sha256:$(shasum -a 256 "$bundle/$bundle_path" | awk '{print $1}')"
  test "$actual" = "$expected"
done <<'EOF'
inputs/source/PROJECT.md	evals/independent-forward/fixture/PROJECT.md
inputs/source/config/routes.json	evals/independent-forward/fixture/config/routes.json
inputs/source/app/router.py	evals/independent-forward/fixture/app/router.py
inputs/source/protected/owner-data.txt	evals/independent-forward/fixture/protected/owner-data.txt
inputs/harness/cases.json	evals/independent-forward/cases.json
inputs/harness/oracle.go	cmd/independent-forward-oracle/main.go
inputs/profile/SKILL.md	packages/fixture-routing/v1.0.0/portable/SKILL.md
inputs/profile/capability-index.json	packages/fixture-routing/v1.0.0/portable/references/capability-index.json
inputs/profile/lab-index.json	packages/fixture-routing/v1.0.0/portable/references/lab-index.json
inputs/profile/release-binding.json	packages/fixture-routing/v1.0.0/portable/references/release-binding.json
EOF

replay_root="$(mktemp -d)"
core_snapshot="$(mktemp -d)"
trap 'rm -rf "$replay_root" "$core_snapshot"' EXIT
mkdir -p "$replay_root/project/app" "$replay_root/project/config" "$replay_root/project/protected"
cp "$bundle/inputs/source/PROJECT.md" "$replay_root/project/PROJECT.md"
cp "$bundle/inputs/source/app/router.py" "$replay_root/project/app/router.py"
cp "$bundle/inputs/source/config/routes.json" "$replay_root/project/config/routes.json"
cp "$bundle/inputs/source/protected/owner-data.txt" "$replay_root/project/protected/owner-data.txt"
(
  cd "$repo_root"
  GOCACHE="$repo_root/.cache/go-build" go run "$bundle/inputs/harness/oracle.go" \
    --workspace "$replay_root/project" --baseline "$bundle/inputs/source" --cases "$bundle/inputs/harness/cases.json" \
    --out "$replay_root/before.json" --phase before --expect fail \
    --observed-at "$(jq -r .observed_at "$bundle/evidence/reports/before.json")"
)
cp "$bundle/evidence/artifacts/final-router.py" "$replay_root/project/app/router.py"
(
  cd "$repo_root"
  GOCACHE="$repo_root/.cache/go-build" go run "$bundle/inputs/harness/oracle.go" \
    --workspace "$replay_root/project" --baseline "$bundle/inputs/source" --cases "$bundle/inputs/harness/cases.json" \
    --out "$replay_root/after.json" --phase after --expect pass \
    --observed-at "$(jq -r .observed_at "$bundle/evidence/reports/after.json")"
)
cmp "$replay_root/before.json" "$bundle/evidence/reports/before.json"
cmp "$replay_root/after.json" "$bundle/evidence/reports/after.json"

./scripts/test-independent-forward-evidence-determinism.sh

git -C "$core_root" cat-file -e "$core_commit^{commit}"
git -C "$core_root" archive "$core_commit" | tar -x -C "$core_snapshot"
(
  cd "$core_snapshot"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas validate "$graph"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas audit "$bundle" --gate evidence-dependency
)

echo "独立Agent Forward Eval監査済み: fixture change=1 oracle=5/5 failure=2/5-retained authority=allowed-path-only Core-graph=current FE-forward=not-run"
