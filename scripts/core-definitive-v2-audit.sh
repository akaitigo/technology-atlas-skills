#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
core_root="$(cd "$repo_root/../reference-atlas-core" && pwd)"

python3 "$repo_root/scripts/verify-core-definitive-v2.py" \
  --root "$repo_root" \
  --core-root "$core_root"

list_output="$(mktemp)"
trap 'rm -f "$list_output"' EXIT
"$repo_root/bin/atlas" skills list \
  --index "$repo_root/index/packages.json" \
  --trust-store "$repo_root/keys/trusted.json" \
  --target generic-agent-skills \
  --skill-root "$(mktemp -d)" \
  --state-root "$(mktemp -d)" \
  --cache-dir "$(mktemp -d)" >"$list_output"
grep -q $'COMPLETION\tSUBJECT_DEFINITIVE\tCORE_DEFINITIVE_GATE' "$list_output"
grep -q $'bounded-complete\tnot-asserted\tv2-main-final' "$list_output"
grep -q $'frontend-behavior\t-\t-\tgeneric-agent-skills\tunavailable\tincomplete\tnot-asserted\tv2-main-final' "$list_output"

echo "Core Definitive v2 CLI監査済み: bounded-complete/subject-definitive分離、FE Gap保持"
