#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$repo_root"

module_path="$(go list -m -f '{{.Path}}')"
packages=()
while IFS= read -r package; do
  packages+=("$package")
done < <(go list ./... | rg -v "^${module_path}/evidence/")

if [[ "${#packages[@]}" -eq 0 ]]; then
  echo "Go test対象packageがありません" >&2
  exit 1
fi

go test "${packages[@]}"
