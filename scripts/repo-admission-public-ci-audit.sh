#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
workspace_root="$(dirname "$repo_root")"
platform_root="$workspace_root/engineering-platform"
bundle="$repo_root/evidence/admission/technology-atlas-skills-rollout"
core_root="$workspace_root/reference-atlas-core"
core_commit="072d7ca77981f51754e824d70c6d4ecd55ea67e5"
attestation="$bundle/evidence/reports/public-ci-owner-attestation.json"
signature="$attestation.sig"
signers="$bundle/inputs/profile/owner-attestation-signers"
temp_root="$(mktemp -d)"
trap 'rm -rf "$temp_root"' EXIT

cmp "$repo_root/repo.yaml" "$bundle/inputs/source/repo.yaml"
cmp "$repo_root/keys/owner-attestation-signers" "$signers"

expected_platform_commit="$(jq -r .commit "$bundle/inputs/harness/repoctl-binding.json")"
test "$(git -C "$platform_root" rev-parse HEAD)" = "$expected_platform_commit"
test -z "$(git -C "$platform_root" status --porcelain)"
test "sha256:$(shasum -a 256 "$platform_root/dev" | awk '{print $1}')" = "$(jq -r .entrypoint_digest "$bundle/inputs/harness/repoctl-binding.json")"
test "sha256:$(shasum -a 256 "$platform_root/internal/cli/admission.go" | awk '{print $1}')" = "$(jq -r .admission_source_digest "$bundle/inputs/harness/repoctl-binding.json")"
test "sha256:$(shasum -a 256 "$platform_root/internal/repocontract/contract.go" | awk '{print $1}')" = "$(jq -r .contract_source_digest "$bundle/inputs/harness/repoctl-binding.json")"

principal="$(jq -r .signature.principal "$attestation")"
ssh-keygen -Y verify -f "$signers" -I "$principal" -n atlas-owner-attestation -s "$signature" <"$attestation" >/dev/null

jq -e '
  .schema_version == 1 and .repository_id == "technology-atlas-skills" and
  .decision_id == "atlas-rollout-authorization" and
  (.decision_digest | test("^sha256:[0-9a-f]{64}$")) and
  .local_live_gate.status == "passed-on-owner-managed-host" and
  .local_live_gate.fleet_write == "allowed" and .local_live_gate.workspace_write == "allowed" and
  .local_live_gate.repo_validate == "ok" and
  .public_ci_boundary.private_source_availability == "not-authorized-in-public-ci" and
  .public_ci_boundary.live_owner_decision_recheck == "local-gate-required-not-replaced" and
  .public_ci_boundary.synthetic_approval == "forbidden" and
  .public_ci_boundary.private_checkout == "not-requested" and
  .public_ci_boundary.github_secret == "not-required" and
  .public_ci_boundary.conclusion == "recorded-owner-attestation-valid-not-live-authority-recheck" and
  .completion_effect == "none" and .distribution_gap_effect == "none" and .authorization_effect == "none"
' "$attestation" >/dev/null

test "$(jq -r .decision_digest "$attestation")" = "$(jq -r .decision_digest "$bundle/inputs/profile/rollout-binding.json")"
for report in fleet-write workspace-write repo-validate summary; do
  expected="$(jq -r --arg name "$report.json" '.local_live_gate.report_digests[$name]' "$attestation")"
  actual="sha256:$(shasum -a 256 "$bundle/evidence/reports/$report.json" | awk '{print $1}')"
  test "$actual" = "$expected"
done

(
  cd "$workspace_root"
  engineering-platform/dev repoctl repo validate --repo-root "$repo_root" >"$temp_root/repo-validate.json"
)
cmp <(jq -S . "$temp_root/repo-validate.json") <(jq -S . "$bundle/evidence/reports/repo-validate.json")

jq -e '
  .status == "current" and (.inputs | length) == 4 and (.outputs | length) == 9 and
  (.required_outputs | length) == 9 and (.runs | length) == 1 and (.structures | length) == 2
' "$bundle/evidence/dependency-graph.json" >/dev/null

git -C "$core_root" cat-file -e "$core_commit^{commit}"
mkdir -p "$temp_root/core"
git -C "$core_root" archive "$core_commit" | tar -x -C "$temp_root/core"
(
  cd "$temp_root/core"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas validate "$bundle/evidence/dependency-graph.json"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas audit "$bundle" --gate evidence-dependency
)

echo "Public CI admission監査済み: platform=exact owner-attestation=signed private-live-gate=local-required-not-replaced completion-effect=none"
