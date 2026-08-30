#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
frontend_root="$repo_root/../frontend-behavior-atlas"
lock="$repo_root/contracts/definitive-eval-references.json"
index="$repo_root/index/packages.json"
suite="$repo_root/evals/definitive-routing/cases.json"

jq -e '
  (.cases | length) == 13 and
  ([.cases[].id] | unique | length) == 13 and
  ([.cases[].id] | index("pinned-router-replay-is-bounded-not-independent-forward-eval")) != null and
  ([.cases[].id] | index("argocd-router-checkpoint-retains-routing-and-partial-gaps")) != null and
  ([.cases[].id] | index("argocd-stale-response-eval-is-not-real-change-forward-eval")) != null and
  ([.cases[].id] | index("rabbitmq-router-checkpoint-retains-all-92-routing-gaps")) != null and
  ([.cases[].id] | index("rabbitmq-source-forward-fail-is-not-distribution-forward-pass")) != null
' "$suite" >/dev/null

jq -e '
  .schema_version == 1 and (.subjects | length) == 3 and
  (.subjects[] | select(.subject == "argocd") |
    .atlas_id == "argocd-reference-atlas" and
    .status == "incomplete-target-or-routing-gaps" and
    .semantic_scope == "fixed-checkpoint-router-contract-stale-forward-eval" and
    .outcome_count == 8 and .surface_count == 14 and .matrix_cells == 112 and
    .contract_passed == 112 and .routed_cells == 111 and .routing_gaps == 1 and
    .routing_gap_ids == ["skill.build.failure-recovery"] and
    .partial_coverage_cells == 48 and .boundary_cases == 5 and .boundary_passed == 5 and
    .independent_forward_eval == "not-run" and .reproducible_replay.status == "not-run" and
    .skill_completion == "not-asserted" and .coverage_completion == "not-asserted" and
    (.reason_codes | index("source-forward-eval-stale")) and
    (.reason_codes | index("independent-forward-eval-not-run")) and
    (.references | length) == 5 and
    (.references | all(.commit == "9a92d451641c72671322690cbc6548afbab16a0d"))) and
  (.subjects[] | select(.subject == "frontend-behavior") |
    .subject == "frontend-behavior" and
    .status == "incomplete-mastery-routing-gaps" and
    .semantic_scope == "deterministic-router-contract-not-independent-agent-forward-eval" and
    .outcome_count == 8 and .surface_count == 14 and .matrix_cells == 112 and
    .contract_passed == 112 and .routed_cells == 110 and .routing_gaps == 2 and
    .routing_gap_ids == ["skill.operate.foundations-mechanics", "skill.troubleshoot.foundations-mechanics"] and
    .partial_coverage_cells == 112 and .boundary_cases == 5 and .boundary_passed == 5 and
    .independent_forward_eval == "not-run" and
    .skill_completion == "not-asserted" and .coverage_completion == "not-asserted" and
    .distribution_decision == "not-derived-from-contract-pass" and
    .mutation_authorization == "explicit-authorization-required-for-mutation" and
    .source_digest_binding == "required" and
    .required_route_bindings == ["target", "variant", "authority", "runtime-evidence"] and
    .fail_closed_conditions == ["ambiguous-no-match", "unknown-no-match", "unauthorized-mutation", "external-human-decision-required", "stale-source-relock-explicit-procedure-required"] and
    (.references | length) == 5 and
    (.references | all(.commit == "8a9e34a89a55cc53702032783c06ede7246a286f"))) and
  (.subjects[] | select(.subject == "rabbitmq") |
    .atlas_id == "rabbitmq-reference-atlas" and
    .status == "incomplete-routing-and-forward-eval-gaps" and
    .semantic_scope == "fixed-checkpoint-router-contract-forward-eval-fail" and
    .outcome_count == 8 and .surface_count == 14 and .matrix_cells == 112 and
    .contract_passed == 20 and .routed_cells == 20 and .routing_gaps == 92 and
    (.routing_gap_ids | length) == 92 and ([.routing_gap_ids[]] | unique | length) == 92 and
    .partial_coverage_cells == 0 and .boundary_cases == 5 and .boundary_passed == 5 and
    .independent_forward_eval == "not-run" and .reproducible_replay.status == "not-run" and
    .skill_completion == "not-asserted" and .coverage_completion == "not-asserted" and
    (.reason_codes | index("source-forward-eval-failed-4-of-10")) and
    (.reason_codes | index("independent-forward-eval-not-run")) and
    (.references | length) == 5 and
    (.references | all(.commit == "9c7a9a3a504e68c15554276565e5913a028bd99a")))
' "$lock" >/dev/null

if git -C "$frontend_root" rev-parse --git-dir >/dev/null 2>&1; then
  snapshot_root="$(mktemp -d)"
  trap 'rm -rf "$snapshot_root"' EXIT
  while IFS=$'\t' read -r source_commit relative expected_digest; do
    output="$snapshot_root/$(printf '%s' "$relative" | tr '/' '_')"
    git -C "$frontend_root" show "$source_commit:$relative" >"$output"
    actual_digest="sha256:$(openssl dgst -sha256 "$output" | awk '{print $NF}')"
    test "$actual_digest" = "$expected_digest"
  done < <(jq -r '.subjects[] | select(.subject == "frontend-behavior") | .references[] | [.commit, .path, .digest] | @tsv' "$lock")

  evaluation="$snapshot_root/evals_fe-behavior-advisor.definitive-skill-eval.json"
  jq -e '
    .status == "incomplete-mastery-routing-gaps" and
    .semantic_scope == "deterministic-router-contract-not-independent-agent-forward-eval" and
    .summary == {
      "outcomes": 8, "surfaces": 14, "matrix_cells": 112, "passed": 112, "failed": 0,
      "routed": 110, "mastery_routing_gaps": 2, "partial_coverage_cells": 112,
      "boundary_cases": 5, "boundary_passed": 5, "boundary_failed": 0
    } and
    ([.matrix[].id] | unique | length) == 112 and
    ([.matrix[] | (.outcome + "/" + .surface)] | unique | length) == 112 and
    ([.matrix[] | select(.support_status == "routed")] | length) == 110 and
    ([.matrix[] | select(.support_status == "mastery-routing-gap")] | length) == 2 and
    ([.matrix[] | select(.support_status == "mastery-routing-gap") | .id] | sort) == (["skill.operate.foundations-mechanics", "skill.troubleshoot.foundations-mechanics"] | sort) and
    ([.matrix[] | select(.coverage_state == "partial")] | length) == 112 and
    ([.matrix[] | select(
      (.implementation_bindings | length) > 0 and (.implementation_bindings | all(.path != "" and (.digest | test("^sha256:[0-9a-f]{64}$")))) and
      (.source_bindings | length) > 0 and (.source_bindings | all(.url != "" and (.digest | test("^sha256:[0-9a-f]{64}$")) and .bytes > 0)) and
      (.evidence_bindings | length) > 0 and (.evidence_bindings | all(.path != "" and (.digest | test("^sha256:[0-9a-f]{64}$")) and .bytes > 0)) and
      (.evidence_records.capture_ids | length) > 0 and
      (.evidence_records.benchmark_ids | length) > 0 and
      (.evidence_records.compatibility_ids | length) > 0 and
      .evidence_records.local_e2e_status == "passed" and .evidence_records.container_e2e_status == "passed"
    )] | length) == 112 and
    ([.matrix[] | select(
      (.mutation_policy == "read-only" and .mutation_status == "read-only") or
      (.mutation_policy == "explicit-authorization-required" and .mutation_status == "authorized-for-request-scope")
    )] | length) == 112 and
    ([.boundary_cases[].id] | sort) == (["boundary.ambiguous", "boundary.human-authority-decision", "boundary.stale-relock", "boundary.unauthorized-build", "boundary.unknown"] | sort) and
    ([.boundary_cases[] | select(.result == "pass")] | length) == 5 and
    (.boundary_cases[] | select(.id == "boundary.unauthorized-build") | .mutation_status == "blocked" and (.blocked_reasons | index("unauthorized-mutation"))) and
    (.completion_limits | index("全Coverage Targetがpartialであり、matrix passはTarget completeを意味しない。")) and
    (.completion_limits | index("実Projectへの変更品質を測る独立Agent forward evalは未実施である。"))
  ' "$evaluation" >/dev/null
fi

jq -e --slurpfile lock "$lock" '
  . as $index |
  $index.schema_version == 13 and $index.sequence >= 15 and
  ($lock[0].subjects | all(. as $expected |
    ($index.subjects[] | select(.subject == $expected.subject and .atlas_id == $expected.atlas_id) | .definitive_eval) == ($expected | del(.subject, .atlas_id)))) and
  ($index.subjects[] | select(.subject == "frontend-behavior")) as $subject |
  $subject.definitive_eval.reproducible_replay.status == "pass-bounded-replay" and
  $subject.definitive_eval.reproducible_replay.evidence.path == "evidence/forward-eval/frontend-behavior-router-contract-replay.json" and
  $subject.definitive_eval.reproducible_replay.independent_agent_forward_eval == "not-run" and
  $subject.definitive_eval.reproducible_replay.completion_effect == "none" and
  $subject.definitive_eval.reproducible_replay.distribution_effect == "none" and
  $subject.source == "akaitigo/frontend-behavior-atlas@8a9e34a89a55cc53702032783c06ede7246a286f" and
  $subject.depth_parity.install_eligible == false and
  ($index.subjects[] | select(.subject == "argocd") |
    .source == "akaitigo/argocd-reference-atlas@9a92d451641c72671322690cbc6548afbab16a0d" and
    .source_status == "fixed-digest-bound" and
    .definitive_eval.contract_passed == 112 and .definitive_eval.routed_cells == 111 and
    .definitive_eval.routing_gaps == 1 and .definitive_eval.routing_gap_ids == ["skill.build.failure-recovery"] and
    .definitive_eval.partial_coverage_cells == 48 and .definitive_eval.independent_forward_eval == "not-run" and
    .definitive_eval.reproducible_replay.status == "not-run" and
    .evidence_dependency.status == "stale-fail-closed" and
    .depth_parity.install_eligible == false) and
  ($index.subjects[] | select(.subject == "rabbitmq") |
    .source == "akaitigo/rabbitmq-reference-atlas@9c7a9a3a504e68c15554276565e5913a028bd99a" and
    .source_status == "fixed-digest-bound" and
    .definitive_eval.contract_passed == 20 and .definitive_eval.routed_cells == 20 and
    .definitive_eval.routing_gaps == 92 and (.definitive_eval.routing_gap_ids | length) == 92 and
    .definitive_eval.independent_forward_eval == "not-run" and
    .definitive_eval.reproducible_replay.status == "not-run" and
    .evidence_dependency.status == "stale-fail-closed" and
    .depth_parity.install_eligible == false) and
  ($index.packages | all(
    .definitive_eval.matrix_cells == 112 and
    .definitive_eval.reproducible_replay.status == "not-run" and
    .definitive_eval.skill_completion == "not-asserted" and
    .definitive_eval.coverage_completion == "not-asserted" and
    .definitive_eval.distribution_decision == "not-derived-from-contract-pass"
  ))
' "$index" >/dev/null

jq -e '.packages | all(.compatibility | to_entries | all(.value.bounded_replay_handling == "separate-from-independent-forward-eval-and-completion"))' "$index" >/dev/null
jq -e '.packages | all(.compatibility | to_entries | all(.value.independent_forward_handling == "scope-and-evidence-without-completion-promotion"))' "$index" >/dev/null
jq -e '
  (.packages[] | select(.version == "v0.9.0") | .definitive_eval.independent_forward_eval == "not-run") and
  (.packages[] | select(.version == "v1.0.0") |
    .definitive_eval.independent_forward_eval == "pass-isolated-fixture" and
    .definitive_eval.independent_forward_proof.scope == "repository-isolated-fixture-only" and
    .definitive_eval.independent_forward_proof.evidence.digest == "sha256:ccc9ba0efb864f334441bcff351f7c64c44556b66c1b62cd84cc1696d7271b65" and
    .definitive_eval.independent_forward_proof.completion_effect == "none" and
    .definitive_eval.independent_forward_proof.distribution_effect == "none"
  )
' "$index" >/dev/null

echo "Definitive Eval監査済み: RabbitMQ=20/112 route=20/92 source-forward=fail distribution-forward=not-run、Argocd=112/112 route=111/1 partial=48 stale-forward/not-run、FE=112/112 route=110/2 partial=112 forward=not-run、completion=not-asserted"
