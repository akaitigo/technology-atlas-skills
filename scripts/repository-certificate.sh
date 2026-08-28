#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
source_commit="$(jq -r '.source_commit' "$repo_root/contracts/repository-release.lock.json")"
GOCACHE="$repo_root/.cache/go-build" go run ./cmd/repository-certificate \
  --root "$repo_root" \
  --source-commit "$source_commit" \
  --issued-at 2026-08-28T06:04:19Z
echo "Repository Completion Certificate生成済み: source_commit=$source_commit"
