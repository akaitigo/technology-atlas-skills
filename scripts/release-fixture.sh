#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$repo_root"

GOCACHE="$repo_root/.cache/go-build" go run ./cmd/release-fixture
GOCACHE="$repo_root/.cache/go-build" go run ./cmd/eval-fixture \
  --cases evals/cases.json \
  --atlas-root fixtures/fixture-router-atlas \
  --out evals/results/fixture-v1/result.json

echo "Fixture Release生成済み: fixture-router-atlas@v1.0.0"
