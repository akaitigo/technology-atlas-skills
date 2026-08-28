#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"

"$repo_root/bin/atlas" skills validate --skill "$repo_root/packages/fixture-routing/v1.0.0/portable"
"$repo_root/bin/atlas" skills validate --skill "$repo_root/fixtures/fixture-router-atlas/.agents/skills/fixture-routing-router"
