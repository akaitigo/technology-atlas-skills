#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
python3 "$repo_root/scripts/verify-conflict-preservation-evidence.py" \
  --root "$repo_root" \
  --bundle "$repo_root/evidence/distribution-boundary/conflict-preservation"
