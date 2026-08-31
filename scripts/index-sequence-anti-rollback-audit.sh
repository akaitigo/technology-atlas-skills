#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
python3 "$repo_root/scripts/verify-index-sequence-anti-rollback.py" --root "$repo_root"
run_root="$(mktemp -d)"
trap 'rm -rf "$run_root"' EXIT
mkdir -p "$run_root/home" "$run_root/project" "$run_root/state"
mkdir "$run_root/project/.git"

(cd "$repo_root" && GOCACHE="$repo_root/.cache/go-build" go build -trimpath -o "$run_root/atlas" ./cmd/atlas)
(cd "$repo_root" && GOCACHE="$repo_root/.cache/go-build" go build -trimpath -o "$run_root/index-sequence-fixture" ./cmd/index-sequence-fixture)
"$run_root/index-sequence-fixture" \
  --source "$repo_root/index/packages.json" \
  --output "$run_root/packages.json" \
  --sequence 14

# First prove that the downgraded document and detached signature are valid in isolation.
HOME="$run_root/home" "$run_root/atlas" skills list \
  --target codex \
  --index "$run_root/packages.json" \
  --trust-store "$repo_root/keys/trusted.json" \
  --skill-root "$run_root/validation-skills" \
  --state-root "$run_root/validation-state" \
  --cache-dir "$run_root/validation-cache" >"$run_root/signature-validation.out"

jq -n '{schema_version:1,highest_index_sequence:15,installs:{}}' >"$run_root/state/state.json"
state_before="$(shasum -a 256 "$run_root/state/state.json" | awk '{print $1}')"
if HOME="$run_root/home" "$run_root/atlas" skills list \
  --target codex \
  --index "$run_root/packages.json" \
  --trust-store "$repo_root/keys/trusted.json" \
  --skill-root "$run_root/skills" \
  --state-root "$run_root/state" \
  --cache-dir "$run_root/cache" >"$run_root/rejection.out" 2>&1; then
  echo "正しく署名された低sequence Indexが拒否されませんでした" >&2
  exit 1
fi
grep -q '署名済みIndexのRollbackを拒否しました: highest=15 current=14' "$run_root/rejection.out"
test ! -e "$run_root/skills"
test ! -e "$run_root/cache"
test "$state_before" = "$(shasum -a 256 "$run_root/state/state.json" | awk '{print $1}')"
jq -e '.highest_index_sequence == 15 and .installs == {}' "$run_root/state/state.json" >/dev/null

echo "Index sequence anti-rollback監査済み: real-cli signed sequence 14 rejected below persisted 15、mutation=none、fixture scope、effects=none"
