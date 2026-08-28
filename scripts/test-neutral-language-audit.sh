#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
test_root="$(mktemp -d)"
trap 'rm -rf "$test_root"' EXIT

neutral="$test_root/neutral.md"
promotional="$test_root/promotional.md"
author_praise="$test_root/author-praise.md"
technical_namespace="$test_root/technical-namespace.md"
nontechnical_namespace="$test_root/nontechnical-namespace.md"

printf '%s\n' '4 Adapterでinstall/update/verifyを実行し、制約と失敗条件を記録します。' >"$neutral"
printf '%s\n' 'この基盤は世界一です。' >"$promotional"
printf '%s\n' '作者は最高です。' >"$author_praise"
printf '%s\n' 'https://github.com/akaitigo/technology-atlas-skills' 'gh repo clone akaitigo/technology-atlas-skills' >"$technical_namespace"
printf '%s\n' 'akaitigo氏を評価します。' >"$nontechnical_namespace"

"$repo_root/scripts/neutral-language-audit.sh" --files "$neutral" "$technical_namespace"
if "$repo_root/scripts/neutral-language-audit.sh" --files "$promotional" >/dev/null 2>&1; then
  echo "宣伝表現fixtureが拒否されませんでした" >&2
  exit 1
fi
if "$repo_root/scripts/neutral-language-audit.sh" --files "$author_praise" >/dev/null 2>&1; then
  echo "作者称賛fixtureが拒否されませんでした" >&2
  exit 1
fi
if "$repo_root/scripts/neutral-language-audit.sh" --files "$nontechnical_namespace" >/dev/null 2>&1; then
  echo "非技術的namespace fixtureが拒否されませんでした" >&2
  exit 1
fi

echo "中立表現failure fixture検証済み"
