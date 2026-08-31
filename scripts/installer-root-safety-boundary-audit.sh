#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
temp_root="$(mktemp -d)"
trap 'rm -rf "$temp_root"' EXIT

python3 "$repo_root/scripts/verify-installer-root-safety-boundary.py" --root "$repo_root"
GOCACHE="$repo_root/.cache/go-build" go build -o "$temp_root/atlas" "$repo_root/cmd/atlas"
python3 "$repo_root/scripts/run-installer-root-safety-boundary.py" --root "$repo_root" --atlas-bin "$temp_root/atlas"
