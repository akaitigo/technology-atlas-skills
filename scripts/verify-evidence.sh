#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$repo_root"

GOCACHE="$repo_root/.cache/go-build" go run ./cmd/verify-evidence --root "$repo_root"
