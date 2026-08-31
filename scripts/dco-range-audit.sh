#!/usr/bin/env bash
set -euo pipefail

repo_root="${ATLAS_DCO_REPO_ROOT:-$(cd "$(dirname "$0")/.." && pwd)}"
cd "$repo_root"

zero_sha="0000000000000000000000000000000000000000"
event_name="${ATLAS_DCO_EVENT_NAME:-local}"
head="${ATLAS_DCO_HEAD:-${ATLAS_DCO_SHA:-HEAD}}"

resolve_commit() {
  git rev-parse --verify "$1^{commit}" 2>/dev/null
}

head="$(resolve_commit "$head")" || {
  echo "DCO range headをcommitへ解決できません" >&2
  exit 1
}

single_head=false
case "$event_name" in
  pull_request)
    base="${ATLAS_DCO_PR_BASE:-}"
    test -n "$base" || { echo "pull_request DCO baseがありません" >&2; exit 1; }
    ;;
  push)
    base="${ATLAS_DCO_PUSH_BEFORE:-}"
    test -n "$base" || { echo "push DCO beforeがありません" >&2; exit 1; }
    if test "$base" = "$zero_sha"; then
      default_ref="${ATLAS_DCO_DEFAULT_REF:-origin/main}"
      if git rev-parse --verify "$default_ref^{commit}" >/dev/null 2>&1; then
        base="$(git merge-base "$head" "$default_ref")"
        if test "$base" = "$head"; then
          single_head=true
        fi
      else
        single_head=true
      fi
    fi
    ;;
  workflow_dispatch)
    default_ref="${ATLAS_DCO_DEFAULT_REF:-origin/main}"
    default_commit="$(resolve_commit "$default_ref")" || {
      echo "workflow_dispatch DCO default refをcommitへ解決できません: $default_ref" >&2
      exit 1
    }
    base="$(git merge-base "$head" "$default_commit")" || {
      echo "workflow_dispatch DCO headとdefault refにmerge-baseがありません" >&2
      exit 1
    }
    if test "$base" = "$head"; then
      single_head=true
    fi
    ;;
  local)
    if test -n "${ATLAS_DCO_BASE:-}"; then
      base="$ATLAS_DCO_BASE"
    elif git rev-parse --verify '@{upstream}^{commit}' >/dev/null 2>&1; then
      base="$(git merge-base "$head" '@{upstream}')"
      if test "$base" = "$head"; then
        single_head=true
      fi
    elif git rev-parse --verify 'origin/main^{commit}' >/dev/null 2>&1; then
      base="$(git merge-base "$head" origin/main)"
      if test "$base" = "$head"; then
        single_head=true
      fi
    else
      single_head=true
    fi
    ;;
  *)
    echo "不正なDCO eventです: $event_name" >&2
    exit 1
    ;;
esac

if test "$single_head" = false; then
  base="$(resolve_commit "$base")" || {
    echo "DCO range baseをcommitへ解決できません" >&2
    exit 1
  }
  if ! git merge-base --is-ancestor "$base" "$head"; then
    echo "DCO range baseがheadのancestorではありません: base=$base head=$head" >&2
    exit 1
  fi
  range="$base..$head"
  mapfile_command=(git rev-list --reverse "$range")
else
  range="$head^!"
  mapfile_command=(git rev-list "$head" --max-count=1)
fi

commits=()
while IFS= read -r commit; do
  test -n "$commit" && commits+=("$commit")
done < <("${mapfile_command[@]}")
test "${#commits[@]}" -gt 0 || {
  echo "DCO rangeが空です: $range" >&2
  exit 1
}

missing=0
for commit in "${commits[@]}"; do
  if ! git show -s --format=%B "$commit" | grep -q '^Signed-off-by: '; then
    echo "DCO署名がない検証対象Commitです: $commit" >&2
    missing=1
  fi
done
test "$missing" -eq 0

echo "DCO range監査済み: event=$event_name range=$range commits=${#commits[@]}"
