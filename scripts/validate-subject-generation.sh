#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
test_root="$(mktemp -d)"
trap 'rm -rf "$test_root"' EXIT

package_root="$test_root/fixture-routing-router"
"$repo_root/bin/atlas" skills generate \
  --atlas "$repo_root/fixtures/fixture-router-atlas" \
  --subject fixture-routing \
  --out "$package_root"
"$repo_root/bin/atlas" skills validate \
  --atlas "$repo_root/fixtures/fixture-router-atlas" \
  --package "$package_root"

materialized="$test_root/materialized/fixture-routing-router"
mkdir -p "$materialized"
cp -R "$package_root/portable/." "$materialized/"
cp -R "$package_root/adapters/codex/." "$materialized/"
"$repo_root/bin/atlas" skills validate --skill "$materialized"
python3 "$package_root/portable/scripts/route.py" capability request-routing >/dev/null
jq -e '
  .schema_version == 1 and
  (.outcome_ids | length) == 8 and (.surface_ids | length) == 14 and
  (.matrix_cells | length) == 112 and
  (.matrix_cells | all(
    .status == "unassessed" and .completion_effect == "none" and
    .required_bindings == ["target", "variant", "authority", "runtime-evidence"]
  )) and
  (.fail_closed_conditions | length) == 5 and
  .mutation_authorization == "explicit-authorization-required-for-mutation" and
  .source_digest_binding == "required" and
  .independent_forward_eval == "not-run" and
  .reproducible_replay == {"status":"not-run","independent_agent_forward_eval":"not-run","completion_effect":"none","distribution_effect":"none"} and
  .skill_completion == "not-asserted" and .coverage_completion == "not-asserted" and
  .distribution_decision == "not-derived-from-contract-pass"
' "$package_root/portable/references/definitive-eval-contract.json" >/dev/null
jq -e '
  .schema_version == 1 and .contract_state == "main-final" and
  .core_commit == "072d7ca77981f51754e824d70c6d4ecd55ea67e5" and
  .trigger_input_kinds == ["source","harness","runtime","profile"] and
  .fail_closed_outputs == ["completion-answer","recommendation-answer"] and
  .rerun_route_requirement.resource == "references/evidence-dependency-rerun.json"
' "$package_root/portable/references/evidence-dependency-contract.json" >/dev/null
grep -q 'Matrix contract passはRouter契約適合であり、Skill完成、Coverage完成、配布可否ではない' "$package_root/portable/SKILL.md"

marker="$test_root/user-owned"
mkdir -p "$marker"
printf '%s\n' preserve >"$marker/marker.txt"
if "$repo_root/bin/atlas" skills generate --atlas "$repo_root/fixtures/fixture-router-atlas" --subject fixture-routing --out "$marker" >/dev/null 2>&1; then
  echo "既存出力先が拒否されませんでした" >&2
  exit 1
fi
grep -q '^preserve$' "$marker/marker.txt"
echo "Subject Skill生成検証済み: fixed release, 5 route indexes, 8x14 definitive template, no overwrite"
