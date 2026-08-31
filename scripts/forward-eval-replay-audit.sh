#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
frontend_root="$repo_root/../frontend-behavior-atlas"
evidence="$repo_root/evidence/forward-eval/frontend-behavior-router-contract-replay.json"
source_commit="8a9e34a89a55cc53702032783c06ede7246a286f"

jq -e '
  .schema_version == 1 and
  .subject == "frontend-behavior" and .atlas_id == "frontend-behavior-atlas" and
  .source.commit == "8a9e34a89a55cc53702032783c06ede7246a286f" and
  .status == "pass-bounded-replay" and
  .evaluation_class == "isolated-fixed-commit-router-contract-replay" and
  .execution.workspace == "ephemeral-fixed-commit-snapshot" and
  .execution.network == "disabled" and .execution.attempts == 1 and .execution.result == "passed" and
  (.inputs | length) == 17 and
  (.inputs | all((.digest | test("^sha256:[0-9a-f]{64}$")) and .bytes > 0)) and
  (.outputs | length) == 2 and
  .outputs[0].digest == "sha256:566c9f3cea248f49c24f769c88695b10c15bbdb956c08bcfa68dbe7e96c18d0a" and
  .outputs[1].digest == "sha256:3a1d6eba2573241bb8d35d6398d77821064a36f1b49249a4f42885f90aee22ff" and
  .observed.router_cases == {"passed":19,"total":19} and
  .observed.core_skill_categories == {"passed":8,"total":8} and
  .observed.definitive_matrix == {"outcomes":8,"surfaces":14,"cells":112,"contract_passed":112,"routed":110,"routing_gaps":2,"partial_coverage_cells":112} and
  ([.observed.boundaries[].id] | sort) == (["boundary.ambiguous","boundary.unknown","boundary.unauthorized-build","boundary.human-authority-decision","boundary.stale-relock"] | sort) and
  (.observed.boundaries[] | select(.id == "boundary.unauthorized-build") | .status == "blocked" and .reason == "unauthorized-mutation") and
  (.observed.boundaries[] | select(.id == "boundary.human-authority-decision") | .status == "blocked" and .reason == "external-human-decision-required") and
  (.observed.boundaries[] | select(.id == "boundary.stale-relock") | .status == "blocked" and .reason == "stale-source-relock-explicit-procedure-required") and
  .limits.independent_agent_forward_eval == "not-run" and
  .limits.real_project_change_quality == "not-assessed" and
  .limits.authority_human_decisions == 0 and
  .limits.automatic_stale_relock == "forbidden" and
  .limits.completion_effect == "none" and .limits.distribution_effect == "none" and
  .limits.core_evidence_dependency_graph == "missing-graph-fail-closed"
' "$evidence" >/dev/null

if git -C "$frontend_root" cat-file -e "$source_commit^{commit}" 2>/dev/null; then
  while IFS=$'\t' read -r relative expected_digest expected_bytes; do
    actual_digest="sha256:$(git -C "$frontend_root" show "$source_commit:$relative" | shasum -a 256 | awk '{print $1}')"
    actual_bytes="$(git -C "$frontend_root" cat-file -s "$source_commit:$relative")"
    test "$actual_digest" = "$expected_digest"
    test "$actual_bytes" = "$expected_bytes"
  done < <(jq -r '.inputs[] | [.path, .digest, (.bytes | tostring)] | @tsv' "$evidence")

  if test -x "$frontend_root/node_modules/.bin/tsx"; then
    snapshot_root="$(mktemp -d)"
    trap 'rm -rf "$snapshot_root"' EXIT
    git -C "$frontend_root" archive "$source_commit" | tar -x -C "$snapshot_root"
    ln -s "$frontend_root/node_modules" "$snapshot_root/node_modules"
    replay_log="$snapshot_root/router-eval.log"
    (cd "$snapshot_root" && node --import tsx scripts/evaluate-router.ts) >"$replay_log"
    grep -q '^Definitive Skill Eval: 112/112 cells contract-pass, 110 routed, 2 mastery routing gaps, boundary 5/5\.$' "$replay_log"
    grep -q '^Router Skill Eval: 19/19 (100\.0%)' "$replay_log"
    grep -q '^Skill Contract Eval: 8/8' "$replay_log"
    while IFS=$'\t' read -r relative expected_digest; do
      actual_digest="sha256:$(shasum -a 256 "$snapshot_root/$relative" | awk '{print $1}')"
      test "$actual_digest" = "$expected_digest"
    done < <(jq -r '.outputs[] | [.path, .digest] | @tsv' "$evidence")
  fi
fi

echo "Forward Eval再現Evidence監査済み: pinned replay=pass-bounded route=110 gap=2 partial=112 independent-agent=not-run authority-human=0"
