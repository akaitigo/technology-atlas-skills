#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
core_root="$(cd "$repo_root/../reference-atlas-core" && pwd)"
fixture_root="$(mktemp -d)"
trap 'rm -rf "$fixture_root"' EXIT

verify() {
  python3 "$repo_root/scripts/verify-core-definitive-v2.py" \
    --root "$repo_root" --core-root "$core_root" \
    --lock "$fixture_root/core.lock.json" --index "$fixture_root/packages.json" >/dev/null 2>&1
}

cp "$repo_root/contracts/core-definitive-v2.lock.json" "$fixture_root/core.lock.json"
cp "$repo_root/index/packages.json" "$fixture_root/packages.json"
verify

expect_reject() {
  local id="$1"
  if verify; then
    echo "negative fixtureが拒否されませんでした: $id" >&2
    exit 1
  fi
}

jq '(.artifacts[0].digest) = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"' \
  "$repo_root/contracts/core-definitive-v2.lock.json" >"$fixture_root/core.lock.json"
expect_reject "core-artifact-digest-tamper"

cp "$repo_root/contracts/core-definitive-v2.lock.json" "$fixture_root/core.lock.json"
jq '.contract_state = "pending-v2-final"' "$repo_root/contracts/core-definitive-v2.lock.json" >"$fixture_root/core.lock.json"
expect_reject "pending-contract-reintroduction"

cp "$repo_root/contracts/core-definitive-v2.lock.json" "$fixture_root/core.lock.json"
jq '(.packages[0].core_definitive.promotion_policy) = "matrix-pass-is-enough"' \
  "$repo_root/index/packages.json" >"$fixture_root/packages.json"
expect_reject "completion-promotion-relaxation"

cp "$repo_root/index/packages.json" "$fixture_root/packages.json"
jq '(.subjects[] | select(.subject == "frontend-behavior") | .definitive_eval.routing_gaps) = 0' \
  "$repo_root/index/packages.json" >"$fixture_root/packages.json"
expect_reject "frontend-routing-gap-erasure"

cp "$repo_root/index/packages.json" "$fixture_root/packages.json"
jq '(.subjects[] | select(.subject == "frontend-behavior") | .authority_review.human_decisions) = 80' \
  "$repo_root/index/packages.json" >"$fixture_root/packages.json"
expect_reject "machine-human-decision-promotion"

echo "Core Definitive v2 negative fixture監査済み: digest/pending/promotion/gap/human境界を拒否"
