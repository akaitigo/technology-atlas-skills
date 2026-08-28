#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
test_root="$(mktemp -d)"
trap 'rm -rf "$test_root"' EXIT

package_root="$test_root/fixture-routing-router"
"$repo_root/bin/atlas" skills generate \
  --atlas "$repo_root/fixtures/fixture-router-atlas" \
  --subject fixture-routing \
  --out "$package_root"
"$repo_root/bin/atlas" skills validate \
  --atlas "$repo_root/fixtures/fixture-router-atlas" \
  --package "$package_root"

materialized="$test_root/materialized/fixture-routing-router"
mkdir -p "$materialized"
cp -R "$package_root/portable/." "$materialized/"
cp -R "$package_root/adapters/codex/." "$materialized/"
python3 "${CODEX_HOME:-$HOME/.codex}/skills/.system/skill-creator/scripts/quick_validate.py" "$materialized"
python3 "$package_root/portable/scripts/route.py" capability request-routing >/dev/null

marker="$test_root/user-owned"
mkdir -p "$marker"
printf '%s\n' preserve >"$marker/marker.txt"
if "$repo_root/bin/atlas" skills generate --atlas "$repo_root/fixtures/fixture-router-atlas" --subject fixture-routing --out "$marker" >/dev/null 2>&1; then
  echo "既存出力先が拒否されませんでした" >&2
  exit 1
fi
grep -q '^preserve$' "$marker/marker.txt"
echo "Subject Skill生成検証済み: fixed release, 5 route indexes, no overwrite"
