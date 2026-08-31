#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
repository="akaitigo/technology-atlas-skills"
tag=""
expected_commit=""
expected_release_id=""
subject=""
production_trust_store=""
output=""

while (($#)); do
  case "$1" in
    --tag) tag="${2:-}"; shift 2 ;;
    --expected-commit) expected_commit="${2:-}"; shift 2 ;;
    --expected-release-id) expected_release_id="${2:-}"; shift 2 ;;
    --subject) subject="${2:-}"; shift 2 ;;
    --production-trust-store) production_trust_store="${2:-}"; shift 2 ;;
    --output) output="${2:-}"; shift 2 ;;
    *) echo "unknown argument: $1" >&2; exit 64 ;;
  esac
done

[[ "$tag" =~ ^[A-Za-z0-9._-]+$ ]] || { echo "--tag must be an explicit release tag" >&2; exit 64; }
[[ "$expected_commit" =~ ^[0-9a-f]{40}$ ]] || { echo "--expected-commit must be 40 lowercase hex characters" >&2; exit 64; }
[[ "$expected_release_id" =~ ^[1-9][0-9]*$ ]] || { echo "--expected-release-id must be a positive integer" >&2; exit 64; }
[[ "$subject" =~ ^[a-z0-9][a-z0-9-]*$ && "$subject" != fixture-* ]] || { echo "--subject must identify a non-fixture Subject" >&2; exit 64; }
[[ "$production_trust_store" = /* && -f "$production_trust_store" ]] || { echo "--production-trust-store must be an existing absolute file" >&2; exit 66; }
[[ "$output" = /* && ! -e "$output" ]] || { echo "--output must be a new absolute repository-external path" >&2; exit 73; }
case "$output/" in "$repo_root/"*) echo "--output must be outside the repository" >&2; exit 73 ;; esac
[[ "$production_trust_store" != "$repo_root/keys/trusted.json" ]] || { echo "fixture trust store cannot be used for public release Evidence" >&2; exit 65; }
if jq -e '.keys[]? | ((.id // "") | contains("fixture")) or ((.purpose // "") | contains("fixture"))' "$production_trust_store" >/dev/null; then
  echo "fixture-scoped key cannot be used as production trust" >&2
  exit 65
fi
[[ -x "$repo_root/bin/atlas" ]] || { echo "bin/atlas is required; build it before the owner-managed live run" >&2; exit 69; }
command -v gh >/dev/null || { echo "gh is required" >&2; exit 69; }
command -v jq >/dev/null || { echo "jq is required" >&2; exit 69; }

mkdir -p "$output/download" "$output/logs" "$output/roots/skills" "$output/roots/state" "$output/roots/cache"
gh release view "$tag" --repo "$repository" --json databaseId,tagName,targetCommitish,isDraft,isPrerelease,publishedAt,url >"$output/release-metadata.json"
jq -e --arg tag "$tag" --arg commit "$expected_commit" --argjson release_id "$expected_release_id" '
  .tagName == $tag and .targetCommitish == $commit and
  .isDraft == false and .isPrerelease == false and
  .databaseId == $release_id and (.publishedAt | type == "string")
' "$output/release-metadata.json" >/dev/null || { echo "release metadata is not bound to the requested published tag and exact commit" >&2; exit 65; }

gh release download "$tag" --repo "$repository" --pattern packages.json --pattern packages.json.sig --dir "$output/download"
[[ -s "$output/download/packages.json" && -s "$output/download/packages.json.sig" ]] || { echo "signed package index assets are missing" >&2; exit 65; }
jq -e --arg subject "$subject" '
  [.packages[] | select(.subject == $subject and .artifact.path != null and (.artifact.path | startswith("https://")) and .evidence_dependency.status == "current-gate-passed")] | length >= 1
' "$output/download/packages.json" >/dev/null || { echo "real Subject is not bound to an HTTPS artifact and current Evidence Dependency graph" >&2; exit 65; }

common=(
  --target generic-agent-skills
  --index "$output/download/packages.json"
  --trust-store "$production_trust_store"
  --skill-root "$output/roots/skills"
  --state-root "$output/roots/state"
  --cache-dir "$output/roots/cache"
)
"$repo_root/bin/atlas" skills install --yes "${common[@]}" "$subject" >"$output/logs/install.txt" 2>&1
"$repo_root/bin/atlas" skills verify "${common[@]}" "$subject" >"$output/logs/verify.txt" 2>&1
"$repo_root/bin/atlas" skills uninstall --yes "${common[@]}" "$subject" >"$output/logs/uninstall.txt" 2>&1

find "$output/download" "$output/roots/cache" -type f -print | LC_ALL=C sort | while IFS= read -r artifact; do
  shasum -a 256 "$artifact"
done >"$output/asset-digests.txt"
jq -n \
  --arg repository "$repository" \
  --arg tag "$tag" \
  --arg expected_commit "$expected_commit" \
  --argjson release_id "$expected_release_id" \
  --arg subject "$subject" \
  '{schema_version:1,id:"public-release-fetch-live-001",status:"pass-public-release-fetch-only",repository:$repository,tag:$tag,expected_commit:$expected_commit,release_id:$release_id,subject:$subject,target:"generic-agent-skills",github_release_fetch:"pass-live",index_signature_verified:true,artifact_signature_and_digest_verified:true,managed_cleanup_probe:"pass",four_adapter_lifecycle:"not-run",offline_lifecycle:"not-run",vendor_agent_runtime:"not-run",subject_definitive:"not-asserted",distribution_complete:false,authorization_effect:"none",distribution_effect:"none",completion_effect:"none"}' \
  >"$output/summary.json"

echo "Public Release Fetch live Evidence captured at $output; this does not complete four-adapter lifecycle, vendor runtime, Subject definitive, or distribution."
