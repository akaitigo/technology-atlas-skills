#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
tmp_root="$(mktemp -d)"
trap 'rm -rf "$tmp_root"' EXIT

candidate_root="$tmp_root/candidate-root"
source_manifest="$tmp_root/source-manifest.json"
candidate_manifest="$tmp_root/candidate-manifest.json"

python3 "$repo_root/scripts/materialize-publication-candidate-tree.py" \
  --source-root "$repo_root" \
  --output-root "$candidate_root" \
  --source-manifest "$source_manifest" \
  --candidate-manifest "$candidate_manifest" >/dev/null

python3 "$repo_root/scripts/verify-publication-candidate-tree.py" \
  --source-root "$repo_root" \
  --candidate-root "$candidate_root" \
  --source-manifest "$source_manifest" \
  --candidate-manifest "$candidate_manifest" >/dev/null

ATLAS_PUBLICATION_REPO_ROOT="$candidate_root" \
ATLAS_ADMISSION_MODE="${ATLAS_ADMISSION_MODE:-local-live}" \
  "$repo_root/scripts/publication-content-audit.sh" >/dev/null

echo "Publication candidate tree監査済み: exact tracked+untracked snapshot、secret/private/archive scan、dirty live root direct scan禁止"
