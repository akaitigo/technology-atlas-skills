#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
python3 "$repo_root/scripts/verify-adapter-discovery-conflict-gap.py" --root "$repo_root"
probe_root=$(mktemp -d)
trap 'rm -rf "$probe_root"' EXIT
GOCACHE="${GOCACHE:-$repo_root/.cache/go-build}" go build -trimpath -o "$probe_root/atlas" "$repo_root/cmd/atlas"
python3 "$repo_root/scripts/run-adapter-discovery-conflict-gap.py" --root "$repo_root" --atlas-bin "$probe_root/atlas"
