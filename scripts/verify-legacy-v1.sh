#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
lock="$repo_root/contracts/legacy-v1.lock.json"
source_commit="$(jq -r '.source_commit' "$lock")"

git -C "$repo_root" cat-file -e "$source_commit^{commit}"

jq -r '.artifacts[] | [.path, .sha256, (.size | tostring)] | @tsv' "$lock" |
while IFS=$'\t' read -r path expected_digest expected_size; do
  history_digest="$(git -C "$repo_root" show "$source_commit:$path" | shasum -a 256 | awk '{print $1}')"
  history_size="$(git -C "$repo_root" cat-file -s "$source_commit:$path")"
  current_digest="$(shasum -a 256 "$repo_root/$path" | awk '{print $1}')"
  current_size="$(wc -c < "$repo_root/$path" | tr -d ' ')"
  test "$history_digest" = "$expected_digest"
  test "$history_size" = "$expected_size"
  test "$current_digest" = "$expected_digest"
  test "$current_size" = "$expected_size"
done

echo "Core v1履歴検証済み: CertificateとPackage bytesを保持、subject-definitive非主張"
