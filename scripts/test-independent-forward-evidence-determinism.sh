#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
bundle="$repo_root/evidence/forward-eval/fixture-routing-independent-agent"
source_commit="6357826680cc50ebcaa85a2ba1c1ace0413ec09d"
temp_root="$(mktemp -d)"
trap 'rm -rf "$temp_root"' EXIT

mkdir -p "$temp_root/run/project/app"
cp "$bundle/evidence/artifacts/final-router.py" "$temp_root/run/project/app/router.py"
jq '.observed_at = "2026-08-31T01:02:03Z"' "$bundle/evidence/reports/before.json" >"$temp_root/run/before.json"
jq '.observed_at = "2026-08-31T01:04:05Z"' "$bundle/evidence/reports/after.json" >"$temp_root/run/after.json"

python3 "$repo_root/scripts/generate-independent-forward-evidence.py" \
  --root "$repo_root" --run-root "$temp_root/run" --source-commit "$source_commit" --out "$temp_root/first" >/dev/null

touch -t 200101010101 "$temp_root/run/before.json"
touch -t 204012312359 "$temp_root/run/after.json"
python3 "$repo_root/scripts/generate-independent-forward-evidence.py" \
  --root "$repo_root" --run-root "$temp_root/run" --source-commit "$source_commit" --out "$temp_root/second" >/dev/null

diff -ru "$temp_root/first" "$temp_root/second"
jq -e '
  .generated_at == "2026-08-31T01:04:05Z" and
  .runs[0].started_at == "2026-08-31T01:02:03Z" and
  .runs[0].completed_at == "2026-08-31T01:04:05Z" and
  ([.inputs[].observed_at] | unique) == ["2026-08-31T01:02:03Z"]
' "$temp_root/first/evidence/dependency-graph.json" >/dev/null
jq -e '
  .run_metadata.timestamp_source == "oracle-report-fields" and
  .run_metadata.filesystem_mtime_used == false
' "$temp_root/first/evidence/reports/summary.json" >/dev/null

echo "独立Forward Evidence決定性検証済み: oracle timestamp固定、filesystem mtime非依存"
