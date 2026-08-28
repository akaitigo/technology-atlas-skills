#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
validator="${CODEX_HOME:-$HOME/.codex}/skills/.system/skill-creator/scripts/quick_validate.py"

python3 "$validator" "$repo_root/packages/fixture-routing/v1.0.0/portable"
python3 "$validator" "$repo_root/fixtures/fixture-router-atlas/.agents/skills/fixture-routing-router"
