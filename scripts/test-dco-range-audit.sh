#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
fixture_root="$(mktemp -d)"
trap 'rm -rf "$fixture_root"' EXIT

git -C "$fixture_root" init -q -b main
git -C "$fixture_root" config user.name "Atlas DCO Fixture"
git -C "$fixture_root" config user.email "atlas-dco-fixture@example.invalid"

touch "$fixture_root/old"
git -C "$fixture_root" add old
git -C "$fixture_root" commit -q -m "legacy commit without signoff"
legacy="$(git -C "$fixture_root" rev-parse HEAD)"

git -C "$fixture_root" branch -M main
git -C "$fixture_root" checkout -q -b feature/range
touch "$fixture_root/good"
git -C "$fixture_root" add good
git -C "$fixture_root" commit -q -s -m "new signed-off commit"
good="$(git -C "$fixture_root" rev-parse HEAD)"

ATLAS_DCO_REPO_ROOT="$fixture_root" ATLAS_DCO_EVENT_NAME=pull_request \
  ATLAS_DCO_PR_BASE="$legacy" ATLAS_DCO_HEAD="$good" \
  "$repo_root/scripts/dco-range-audit.sh" >/dev/null

ATLAS_DCO_REPO_ROOT="$fixture_root" ATLAS_DCO_EVENT_NAME=workflow_dispatch \
  ATLAS_DCO_DEFAULT_REF=main ATLAS_DCO_HEAD="$good" \
  "$repo_root/scripts/dco-range-audit.sh" >/dev/null

touch "$fixture_root/bad"
git -C "$fixture_root" add bad
git -C "$fixture_root" commit -q -m "new commit without signoff"
bad="$(git -C "$fixture_root" rev-parse HEAD)"
if ATLAS_DCO_REPO_ROOT="$fixture_root" ATLAS_DCO_EVENT_NAME=push \
  ATLAS_DCO_PUSH_BEFORE="$good" ATLAS_DCO_HEAD="$bad" \
  "$repo_root/scripts/dco-range-audit.sh" >/dev/null 2>&1; then
  echo "range内missing signoffが拒否されませんでした" >&2
  exit 1
fi

git -C "$fixture_root" checkout -q main
touch "$fixture_root/unrelated"
git -C "$fixture_root" add unrelated
git -C "$fixture_root" commit -q -s -m "unrelated signed-off commit"
unrelated="$(git -C "$fixture_root" rev-parse HEAD)"
ATLAS_DCO_REPO_ROOT="$fixture_root" ATLAS_DCO_EVENT_NAME=workflow_dispatch \
  ATLAS_DCO_DEFAULT_REF=main ATLAS_DCO_HEAD="$unrelated" \
  "$repo_root/scripts/dco-range-audit.sh" >/dev/null
if ATLAS_DCO_REPO_ROOT="$fixture_root" ATLAS_DCO_EVENT_NAME=pull_request \
  ATLAS_DCO_PR_BASE="$unrelated" ATLAS_DCO_HEAD="$bad" \
  "$repo_root/scripts/dco-range-audit.sh" >/dev/null 2>&1; then
  echo "ancestorでないrange境界が拒否されませんでした" >&2
  exit 1
fi

if ATLAS_DCO_REPO_ROOT="$fixture_root" ATLAS_DCO_EVENT_NAME=workflow_dispatch \
  ATLAS_DCO_DEFAULT_REF=refs/heads/does-not-exist ATLAS_DCO_HEAD="$unrelated" \
  "$repo_root/scripts/dco-range-audit.sh" >/dev/null 2>&1; then
  echo "workflow_dispatchのdefault ref欠如が拒否されませんでした" >&2
  exit 1
fi

tree="$(git -C "$fixture_root" write-tree)"
unrelated_root="$(printf '%s\n' 'unrelated root' | git -C "$fixture_root" commit-tree "$tree")"
if ATLAS_DCO_REPO_ROOT="$fixture_root" ATLAS_DCO_EVENT_NAME=workflow_dispatch \
  ATLAS_DCO_DEFAULT_REF="$unrelated_root" ATLAS_DCO_HEAD="$unrelated" \
  "$repo_root/scripts/dco-range-audit.sh" >/dev/null 2>&1; then
  echo "workflow_dispatchのmerge-baseなし境界が拒否されませんでした" >&2
  exit 1
fi

git -C "$fixture_root" checkout -q feature/range
git -C "$fixture_root" branch -f main "$legacy"
ATLAS_DCO_REPO_ROOT="$fixture_root" ATLAS_DCO_EVENT_NAME=push \
  ATLAS_DCO_PUSH_BEFORE=0000000000000000000000000000000000000000 \
  ATLAS_DCO_DEFAULT_REF=main ATLAS_DCO_HEAD="$good" \
  "$repo_root/scripts/dco-range-audit.sh" >/dev/null

echo "DCO range negative/self-test済み: PR/push/manual feature/manual main、legacy除外、range内欠如、非ancestor、default欠如、merge-baseなし、zero-beforeを検証"
