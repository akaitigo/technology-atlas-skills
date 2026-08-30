#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
source_bundle="$repo_root/evidence/admission/technology-atlas-skills-rollout"
temp_root="$(mktemp -d)"
trap 'rm -rf "$temp_root"' EXIT

make_fixture() {
  local name="$1"
  local root="$temp_root/$name"
  mkdir -p "$root/keys" "$root/evidence/admission" "$root/.github/workflows"
  cp "$repo_root/repo.yaml" "$root/repo.yaml"
  cp "$repo_root/.github/workflows/verify.yml" "$root/.github/workflows/verify.yml"
  cp "$repo_root/keys/owner-attestation-signers" "$root/keys/owner-attestation-signers"
  cp -R "$source_bundle" "$root/evidence/admission/technology-atlas-skills-rollout"
  printf '%s\n' "$root"
}

expect_reject() {
  local name="$1"
  local root="$2"
  if python3 "$repo_root/scripts/verify-public-ci-attestation.py" --root "$root" >"$temp_root/$name.out" 2>&1; then
    echo "negative fixtureが拒否されませんでした: $name" >&2
    exit 1
  fi
}

control="$(make_fixture control)"
python3 "$repo_root/scripts/verify-public-ci-attestation.py" --root "$control" >/dev/null

signature="$(make_fixture signature-tamper)"
printf '\n' >>"$signature/evidence/admission/technology-atlas-skills-rollout/evidence/reports/public-ci-owner-attestation.json"
expect_reject signature-tamper "$signature"

report="$(make_fixture report-digest-tamper)"
printf '\n' >>"$report/evidence/admission/technology-atlas-skills-rollout/evidence/reports/repo-validate.json"
expect_reject report-digest-tamper "$report"

repo="$(make_fixture repo-yaml-drift)"
printf '\n# drift\n' >>"$repo/repo.yaml"
expect_reject repo-yaml-drift "$repo"

platform="$(make_fixture platform-digest-drift)"
binding="$platform/evidence/admission/technology-atlas-skills-rollout/inputs/harness/repoctl-binding.json"
jq '.entrypoint_digest = "sha256:0000000000000000000000000000000000000000000000000000000000000000"' "$binding" >"$binding.tmp"
mv "$binding.tmp" "$binding"
expect_reject platform-digest-drift "$platform"

checkout="$(make_fixture private-checkout-reintroduced)"
printf '\n# repository: akaitigo/engineering-platform\n' >>"$checkout/.github/workflows/verify.yml"
expect_reject private-checkout-reintroduced "$checkout"

echo "Public CI attestation negative fixture合格: signature/report/repo.yaml/platform digest/private checkout driftを拒否"
