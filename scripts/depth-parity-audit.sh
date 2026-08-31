#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
lock="$repo_root/contracts/depth-parity-references.json"
denominator="$repo_root/contracts/subject-distribution-denominator.v1.json"
index="$repo_root/index/packages.json"
suite="$repo_root/evals/depth-parity/cases.json"
snapshot_root="$(mktemp -d)"
decision_snapshot=""
trap 'rm -rf "$snapshot_root"; rm -f "$decision_snapshot"' EXIT

jq -e '
  (.cases | length) == 14 and ([.cases[].id] | unique | length) == 14 and
  ([.cases[].id] | index("argocd-fixed-checkpoint-depth-reference-is-locked")) != null and
  ([.cases[].id] | index("argocd-checkpoint-is-not-release-or-installable")) != null and
  ([.cases[].id] | index("rabbitmq-fixed-checkpoint-depth-reference-is-locked")) != null and
  ([.cases[].id] | index("rabbitmq-checkpoint-is-not-release-or-installable")) != null
' "$suite" >/dev/null

while IFS=$'\t' read -r subject repository commit path expected_digest; do
  [[ "$commit" =~ ^[0-9a-f]{40}$ ]]
  source_root="$repo_root/../${repository#*/}"
  if git -C "$source_root" cat-file -e "$commit^{commit}" 2>/dev/null; then
    snapshot="$snapshot_root/$subject.snapshot"
    git -C "$source_root" show "$commit:$path" >"$snapshot"
    actual_digest="sha256:$(openssl dgst -sha256 "$snapshot" | awk '{print $NF}')"
    test "$actual_digest" = "$expected_digest"
    GOCACHE="$repo_root/.cache/go-build" go run ./scripts/.tools/verify-depth-reference.go --lock "$lock" --snapshot "$snapshot" --subject "$subject" >/dev/null
  fi
done < <(jq -r '.references[] | [.subject,.repository,.commit,.path,.digest] | @tsv' "$lock")

denominator_digest="sha256:$(openssl dgst -sha256 "$denominator" | awk '{print $NF}')"
jq -e '
  .schema_version == 1 and
  .catalog_scope == "owner-authorized-existing-subject-atlas-repositories" and
  .global_subject_universe == "not-asserted" and .completion_effect == "none" and
  .authority.repository == "akaitigo/engineering-control-plane" and
  .authority.commit == "0a95fec141255dd50203f01207dc9ca721fc4d0c" and
  .authority.path == "decisions/0005-atlas-github-workflow-rollout-authorization.yaml" and
  .authority.digest == "sha256:ce5d9f2040ce5082d2d4562975f5234698b1b77ecbb5ff1d559cc67fc9dbd21e" and
  (.required_depth_axes | length) == 18 and (.required_depth_axes | unique | length) == 18 and
  (.subjects | length) == 7 and (.subjects | map(.subject) | unique | length) == 7 and
  (.subjects | map(.subject) | sort) == ["argocd","flutter","frontend-behavior","kotlin","postgresql","rabbitmq","zero-trust"] and
  (.selection.excluded_repositories | sort) == ["atlas-interoperability-lab","executable-technology-atlas","reference-atlas-core","technology-atlas-skills"]
' "$denominator" >/dev/null

control_root="$repo_root/../engineering-control-plane"
if git -C "$control_root" cat-file -e "0a95fec141255dd50203f01207dc9ca721fc4d0c^{commit}" 2>/dev/null; then
  decision_snapshot="$(mktemp)"
  git -C "$control_root" show "0a95fec141255dd50203f01207dc9ca721fc4d0c:decisions/0005-atlas-github-workflow-rollout-authorization.yaml" >"$decision_snapshot"
  test "sha256:$(openssl dgst -sha256 "$decision_snapshot" | awk '{print $NF}')" = "$(jq -r '.authority.digest' "$denominator")"
  while IFS= read -r repository; do
    grep -Eq "^[[:space:]]+- ${repository}$" "$decision_snapshot"
  done < <(jq -r '.subjects[].repository | split("/")[1]' "$denominator")
fi

jq -e --slurpfile lock "$lock" --slurpfile denominator "$denominator" --arg denominator_digest "$denominator_digest" '
  . as $index |
  $index.schema_version == 13 and $index.sequence >= 15 and
  $index.subject_denominator.path == "contracts/subject-distribution-denominator.v1.json" and
  $index.subject_denominator.digest == $denominator_digest and
  ($index.packages | length > 0) and
  ($index.packages | all(
    .depth_parity.schema_version == 1 and
    .depth_parity.routing_mode == "satisfied-only" and
    .depth_parity.subject_definitive == "not-asserted" and
    .depth_parity.install_eligible == true and
    ((.depth_parity.satisfied_axes | length) + (.depth_parity.partial_axes | length) + (.depth_parity.missing_axes | length) == .depth_parity.total_axes)
  )) and
  ($lock[0].references | all(. as $expected |
    ($index.subjects[] | select(.subject == $expected.subject)) as $actual |
    $actual.atlas_id == $expected.atlas_id and
    $actual.depth_parity.status == $expected.status and
    $actual.depth_parity.total_axes == $expected.total_axes and
    $actual.depth_parity.satisfied_axes == $expected.satisfied_axes and
    $actual.depth_parity.partial_axes == $expected.partial_axes and
    $actual.depth_parity.missing_axes == $expected.missing_axes and
    $actual.depth_parity.install_eligible == false and
    $actual.depth_parity.subject_definitive == "not-asserted" and
    $actual.depth_parity.schema_version == 2 and
    $actual.depth_parity.reference_status == "bound" and
    $actual.depth_parity.reference.commit == $expected.commit and
    $actual.depth_parity.reference.digest == $expected.digest
  )) and
  ($index.subjects | length) == ($denominator[0].subjects | length) and
  ($denominator[0].subjects | all(. as $candidate |
    ($index.subjects[] | select(.subject == $candidate.subject)) as $actual |
    $actual.atlas_id == $candidate.atlas_id and
    $actual.router_id == $candidate.router_id and
    $actual.source_status == $candidate.source_status and
    ($actual.source | startswith($candidate.repository)) and
    $actual.depth_parity.install_eligible == false and
    $actual.depth_parity.subject_definitive == "not-asserted" and
    $actual.definitive_eval.independent_forward_eval == "not-run" and
    $actual.definitive_eval.skill_completion == "not-asserted" and
    $actual.definitive_eval.coverage_completion == "not-asserted" and
    $actual.evidence_dependency.status == (if ($candidate.subject == "argocd" or $candidate.subject == "rabbitmq") then "stale-fail-closed" else "missing-graph-fail-closed" end) and
    $actual.evidence_dependency.completion_answer == "fail-closed" and
    $actual.evidence_dependency.recommendation_answer == "fail-closed" and
    (if $candidate.source_status == "release-unbound-fail-closed" then
      $actual.source == $candidate.repository and
      $actual.depth_parity.schema_version == 2 and
      $actual.depth_parity.reference_status == "missing-fail-closed" and
      ($actual.depth_parity | has("reference") | not) and
      ($actual.depth_parity.satisfied_axes | length) == 0 and
      ($actual.depth_parity.partial_axes | length) == 0 and
      ($actual.depth_parity.missing_axes | length) == 18 and
      $actual.definitive_eval.contract_passed == 0 and
      $actual.definitive_eval.routed_cells == 0 and
      $actual.definitive_eval.routing_gaps == 112
    else
      $actual.depth_parity.reference_status == "bound" and
      ($actual.source | startswith($candidate.repository + "@")) and
      (($actual.source | split("@")[-1]) | test("^[0-9a-f]{40}$"))
    end)
  )) and
  ($index.subjects[] | select(.subject == "argocd") |
    .depth_parity.satisfied_axes == ["non-regression-gate"] and
    (.depth_parity.partial_axes | length) == 15 and (.depth_parity.missing_axes | length) == 2 and
    .definitive_eval.contract_passed == 112 and .definitive_eval.routed_cells == 111 and .definitive_eval.routing_gaps == 1 and
    .definitive_eval.routing_gap_ids == ["skill.build.failure-recovery"] and
    .definitive_eval.partial_coverage_cells == 48 and .definitive_eval.independent_forward_eval == "not-run" and
    .evidence_dependency.status == "stale-fail-closed") and
  ($index.subjects[] | select(.subject == "frontend-behavior") |
    .source == "akaitigo/frontend-behavior-atlas@8a9e34a89a55cc53702032783c06ede7246a286f" and
    .depth_parity.reference.commit == "4a0b2df8e2091a963bd0e0e1bbccef9c84b49a45") and
  ($index.subjects[] | select(.subject == "rabbitmq") |
    .source == "akaitigo/rabbitmq-reference-atlas@9c7a9a3a504e68c15554276565e5913a028bd99a" and
    .source_status == "fixed-digest-bound" and
    .depth_parity.satisfied_axes == ["non-regression-gate"] and
    (.depth_parity.partial_axes | length) == 14 and (.depth_parity.missing_axes | length) == 3 and
    .definitive_eval.contract_passed == 20 and .definitive_eval.routed_cells == 20 and .definitive_eval.routing_gaps == 92 and
    (.definitive_eval.routing_gap_ids | length) == 92 and .definitive_eval.independent_forward_eval == "not-run" and
    .evidence_dependency.status == "stale-fail-closed")
' "$index" >/dev/null

jq -e '
  .status == "satisfied" and .install_eligible == true and
  (.satisfied_axes | length) == .total_axes and
  (.partial_axes | length) == 0 and (.missing_axes | length) == 0 and
  .routing_mode == "satisfied-only" and .subject_definitive == "not-asserted"
' "$repo_root/fixtures/fixture-router-atlas/DEPTH_PARITY_MATRIX.json" >/dev/null

fixture_commit="$(jq -r '.reference.commit' "$repo_root/fixtures/fixture-router-atlas/DEPTH_PARITY_MATRIX.json")"
fixture_path="$(jq -r '.reference.path' "$repo_root/fixtures/fixture-router-atlas/DEPTH_PARITY_MATRIX.json")"
fixture_digest="$(jq -r '.reference.digest' "$repo_root/fixtures/fixture-router-atlas/DEPTH_PARITY_MATRIX.json")"
actual_fixture_digest="sha256:$(git -C "$repo_root" show "$fixture_commit:$fixture_path" | openssl dgst -sha256 | awk '{print $NF}')"
test "$actual_fixture_digest" = "$fixture_digest"

echo "Depth Parity監査済み: 既知Subject候補7、fixed 3/unbound 4、RabbitMQ=1/18・20/92・forward fail・stale、Argocd=1/18・111/1・stale、FE=1/18・110/2、全候補install対象外"
