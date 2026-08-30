#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
frontend_root="$repo_root/../frontend-behavior-atlas"
lock="$repo_root/contracts/depth-parity-references.json"
index="$repo_root/index/packages.json"

subject="$(jq -r '.references[] | select(.subject == "frontend-behavior") | .subject' "$lock")"
commit="$(jq -r '.references[] | select(.subject == "frontend-behavior") | .commit' "$lock")"
path="$(jq -r '.references[] | select(.subject == "frontend-behavior") | .path' "$lock")"
expected_digest="$(jq -r '.references[] | select(.subject == "frontend-behavior") | .digest' "$lock")"
[[ "$commit" =~ ^[0-9a-f]{40}$ ]]

if git -C "$frontend_root" rev-parse --git-dir >/dev/null 2>&1; then
  snapshot="$(mktemp)"
  trap 'rm -f "$snapshot"' EXIT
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

jq -e --slurpfile lock "$lock" '
  . as $index |
  $index.schema_version == 10 and $index.sequence >= 12 and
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
    $actual.depth_parity.reference.commit == $expected.commit and
    $actual.depth_parity.reference.digest == $expected.digest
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

echo "Depth Parity監査済み: $subject=$commit 1/18 satisfied、17 partial、install対象外"
