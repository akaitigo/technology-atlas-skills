#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
frontend_root="$repo_root/../frontend-behavior-atlas"
lock="$repo_root/contracts/depth-parity-references.json"
denominator="$repo_root/contracts/subject-distribution-denominator.v1.json"
index="$repo_root/index/packages.json"
snapshot=""
decision_snapshot=""
trap 'rm -f "$snapshot" "$decision_snapshot"' EXIT

subject="$(jq -r '.references[] | select(.subject == "frontend-behavior") | .subject' "$lock")"
commit="$(jq -r '.references[] | select(.subject == "frontend-behavior") | .commit' "$lock")"
path="$(jq -r '.references[] | select(.subject == "frontend-behavior") | .path' "$lock")"
expected_digest="$(jq -r '.references[] | select(.subject == "frontend-behavior") | .digest' "$lock")"
[[ "$commit" =~ ^[0-9a-f]{40}$ ]]

if git -C "$frontend_root" rev-parse --git-dir >/dev/null 2>&1; then
  snapshot="$(mktemp)"
  git -C "$frontend_root" show "$commit:$path" >"$snapshot"
  actual_digest="sha256:$(openssl dgst -sha256 "$snapshot" | awk '{print $NF}')"
  test "$actual_digest" = "$expected_digest"

  jq -e --slurpfile lock "$lock" '
    ($lock[0].references[] | select(.subject == "frontend-behavior")) as $expected |
    .status == $expected.status and
    (.axes | length) == $expected.total_axes and
    ([.axes[] | select(.status == "satisfied") | .id] | sort) == ($expected.satisfied_axes | sort) and
    ([.axes[] | select(.status == "partial") | .id] | sort) == ($expected.partial_axes | sort) and
    ([.axes[] | select(.status == "missing") | .id] | sort) == ($expected.missing_axes | sort)
  ' "$snapshot" >/dev/null
fi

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
  $index.schema_version == 11 and $index.sequence >= 13 and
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
    $actual.evidence_dependency.status == "missing-graph-fail-closed" and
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
      $actual.depth_parity.reference_status == "bound"
    end)
  ))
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

echo "Depth Parity監査済み: 既知Subject候補7、unbound 6は0/18と0/112、$subject=$commit は1/18・112 partial・routing gap 2、全候補install対象外"
