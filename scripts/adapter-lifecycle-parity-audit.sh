#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd "$(dirname "$0")/.." && pwd)
python3 "$repo_root/scripts/verify-adapter-lifecycle-parity.py" --root "$repo_root"
