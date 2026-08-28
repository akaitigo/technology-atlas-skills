#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
core_root="$(cd "$repo_root/../reference-atlas-core" && pwd)"
fixture_root="$repo_root/fixtures/fixture-router-atlas"

expected_commit="$(jq -r '.commit' "$repo_root/contracts/core.lock.json")"
git -C "$core_root" cat-file -e "$expected_commit^{commit}"
snapshot_root="$(mktemp -d)"
trap 'rm -rf "$snapshot_root"' EXIT
core_snapshot="$snapshot_root/reference-atlas-core"
mkdir -p "$core_snapshot"
git -C "$core_root" archive "$expected_commit" | tar -x -C "$core_snapshot"
certificate_commit="$expected_commit"
if test -f "$repo_root/contracts/release.lock.json"; then
  certificate_commit="$(jq -r '.source_commit' "$repo_root/contracts/release.lock.json")"
  git -C "$repo_root" cat-file -e "$certificate_commit^{commit}"
  git -C "$repo_root" show -s --format=%B "$certificate_commit" | grep -q '^Signed-off-by: '
fi

(
  cd "$core_snapshot"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas validate \
    "$fixture_root/atlas.yaml" \
    "$fixture_root/mastery.yaml" \
    "$fixture_root/coverage.yaml" \
    "$fixture_root/sources.lock.yaml" \
    "$fixture_root/skill.package.yaml" \
    "$fixture_root"/claims/*.claim.json \
    "$fixture_root"/evidence/*.evidence.json \
    "$fixture_root"/evals/*.skill-eval.json \
    "$fixture_root/provenance.yaml" \
    "$fixture_root/third_party/manifest.yaml"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas certificate generate "$fixture_root" \
    --issued-at 2026-08-28T06:04:19Z \
    --commit "$certificate_commit"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas validate "$fixture_root/evidence/completion-certificate.json"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas audit "$fixture_root"
)
