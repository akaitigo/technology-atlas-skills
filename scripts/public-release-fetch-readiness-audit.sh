#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
python3 "$repo_root/scripts/verify-public-release-fetch-readiness.py" \
  --root "$repo_root" \
  --bundle "$repo_root/evidence/distribution-boundary/public-release-fetch-readiness"
