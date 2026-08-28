#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
promotion_pattern='世界一|唯一|決定版|最高|最強|究極|圧倒的|称賛|天才|best[ -]in[ -]class|world[ -]class|unmatched|ultimate|revolutionary'
author_praise_pattern='(作者|akaitigo(氏|さん|様)).*(優秀|素晴ら|偉大|称賛|天才|最高)'

audit_file() {
  file="$1"
  test -f "$file" || return 0
  if LC_ALL=C grep -nEi "$promotion_pattern|$author_praise_pattern" "$file"; then
    echo "中立表現監査: 宣伝・最上級・作者称賛の候補があります: $file" >&2
    return 1
  fi
  while IFS= read -r line; do
    test -z "$line" && continue
    if ! printf '%s\n' "$line" | grep -Eq 'github\.com/akaitigo(/|$)|(^|[^[:alnum:]_])akaitigo/[A-Za-z0-9_.-]+'; then
      echo "中立表現監査: akaitigoは技術的namespace/URL/Command以外で使用できません: $file:$line" >&2
      return 1
    fi
  done < <(grep -nE 'akaitigo' "$file" || true)
}

if test "${1:-}" = "--files"; then
  shift
  for file in "$@"; do
    audit_file "$file"
  done
  exit 0
fi

audit_file "$repo_root/README.md"
while IFS= read -r file; do audit_file "$file"; done < <(find "$repo_root/docs" -type f -name '*.md' -print | LC_ALL=C sort)
while IFS= read -r file; do audit_file "$file"; done < <(find "$repo_root/packages" "$repo_root/fixtures" -type f -name 'SKILL.md' -print | LC_ALL=C sort)
while IFS= read -r file; do audit_file "$file"; done < <(find "$repo_root/adapters" "$repo_root/packages" -type f \( -name 'adapter.json' -o -name 'openai.yaml' \) -print | LC_ALL=C sort)
while IFS= read -r file; do audit_file "$file"; done < <(find "$repo_root/cmd" -mindepth 2 -maxdepth 2 -type f -name 'main.go' -print | LC_ALL=C sort)
while IFS= read -r file; do audit_file "$file"; done < <(find "$repo_root/internal/skills" -type f -name '*.go' ! -name '*_test.go' -print | LC_ALL=C sort)

echo "中立表現監査済み: 能力・条件・制約・Eval・操作手順を事実ベースで記述"
