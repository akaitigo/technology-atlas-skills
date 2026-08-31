#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
bundle="$repo_root/evidence/distribution-boundary/signed-offline-lifecycle"
core_root="$repo_root/../reference-atlas-core"
core_commit="072d7ca77981f51754e824d70c6d4ecd55ea67e5"
mode="${ATLAS_DISTRIBUTION_EVIDENCE_MODE:-live}"
temp_root="$(mktemp -d)"
trap 'rm -rf "$temp_root"' EXIT

python3 "$repo_root/scripts/verify-distribution-boundary-evidence.py" --root "$repo_root" --bundle "$bundle" --mode "$mode"

git -C "$core_root" cat-file -e "$core_commit^{commit}"
mkdir -p "$temp_root/core"
git -C "$core_root" archive "$core_commit" | tar -x -C "$temp_root/core"
(
  cd "$temp_root/core"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas validate "$bundle/evidence/dependency-graph.json"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas audit "$bundle" --gate evidence-dependency
)
