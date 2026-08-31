#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
if test "$#" -ne 1; then
  echo "usage: $0 <new-output-directory>" >&2
  exit 2
fi

output="$1"
if test -e "$output"; then
  echo "出力先が既に存在します: $output" >&2
  exit 2
fi

mkdir -p "$output/project" "$output/resources"
cp -R "$repo_root/evals/independent-forward/fixture/." "$output/project/"
cp -R "$repo_root/packages/fixture-routing/v1.0.0/portable" "$output/resources/fixture-routing-router"
cp -R "$repo_root/fixtures/fixture-router-atlas" "$output/resources/fixture-router-atlas"

echo "$output"
