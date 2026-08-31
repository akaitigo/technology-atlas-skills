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
fixture_snapshot="$snapshot_root/fixture-router-atlas"
mkdir -p "$core_snapshot"
git -C "$core_root" archive "$expected_commit" | tar -x -C "$core_snapshot"
cp -R "$fixture_root" "$fixture_snapshot"
# Core v1 Certificate bytes are historical. The current Evidence Dependency
# overlay is audited separately and must not be back-ported into that graph.
rm -f "$fixture_snapshot/evidence/dependency-graph.json"
rm -rf "$fixture_snapshot/evidence/dependency-inputs" "$fixture_snapshot/evidence/scenarios"
certificate_commit="$expected_commit"
if test -f "$repo_root/contracts/release.lock.json"; then
  certificate_commit="$(jq -r '.source_commit' "$repo_root/contracts/release.lock.json")"
  git -C "$repo_root" cat-file -e "$certificate_commit^{commit}"
  git -C "$repo_root" show -s --format=%B "$certificate_commit" | grep -q '^Signed-off-by: '
fi

(
  cd "$core_snapshot"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas validate \
    "$fixture_snapshot/atlas.yaml" \
    "$fixture_snapshot/mastery.yaml" \
    "$fixture_snapshot/coverage.yaml" \
    "$fixture_snapshot/sources.lock.yaml" \
    "$fixture_snapshot/skill.package.yaml" \
    "$fixture_snapshot"/claims/*.claim.json \
    "$fixture_snapshot"/evidence/*.evidence.json \
    "$fixture_snapshot"/evals/*.skill-eval.json \
    "$fixture_snapshot/provenance.yaml" \
    "$fixture_snapshot/third_party/manifest.yaml"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas certificate generate "$fixture_snapshot" \
    --issued-at 2026-08-28T06:04:19Z \
    --commit "$certificate_commit"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas validate "$fixture_snapshot/evidence/completion-certificate.json"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas audit "$fixture_snapshot"
)
cmp "$fixture_snapshot/evidence/completion-certificate.json" "$fixture_root/evidence/completion-certificate.json"
