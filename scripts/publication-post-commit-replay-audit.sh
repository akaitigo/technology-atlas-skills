#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
candidate_manifest=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --candidate-manifest)
      candidate_manifest="${2:-}"
      shift 2
      ;;
    *)
      echo "不明な引数です: $1" >&2
      exit 1
      ;;
  esac
done

if [[ -z "$candidate_manifest" ]]; then
  echo "usage: $0 --candidate-manifest /absolute/path/to/candidate-manifest.json" >&2
  exit 1
fi

python3 "$repo_root/scripts/verify-publication-post-commit-replay.py" \
  --repo-root "$repo_root" \
  --candidate-manifest "$candidate_manifest" >/dev/null

"$repo_root/scripts/publication-audit.sh" >/dev/null

echo "Publication post-commit replay監査済み: recorded candidate manifest matched clean tree、publication-audit再実行済み"
