#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
workspace_root="$(dirname "$repo_root")"
platform_root="$workspace_root/engineering-platform"
control_root="$workspace_root/engineering-control-plane"
bundle="$repo_root/evidence/admission/technology-atlas-skills-rollout"
core_root="$workspace_root/reference-atlas-core"
core_commit="072d7ca77981f51754e824d70c6d4ecd55ea67e5"
temp_root="$(mktemp -d)"
trap 'rm -rf "$temp_root"' EXIT

cmp "$repo_root/repo.yaml" "$bundle/inputs/source/repo.yaml"
cmp "$repo_root/keys/owner-attestation-signers" "$bundle/inputs/profile/owner-attestation-signers"

jq -e '
  .schema_version == 1 and .repository == "engineering-platform" and .version == "dev" and
  .worktree_clean == true and
  (.commit | test("^[0-9a-f]{40}$")) and
  (.entrypoint_digest | test("^sha256:[0-9a-f]{64}$")) and
  (.admission_source_digest | test("^sha256:[0-9a-f]{64}$")) and
  (.contract_source_digest | test("^sha256:[0-9a-f]{64}$"))
' "$bundle/inputs/harness/repoctl-binding.json" >/dev/null

platform_commit="$(jq -r .commit "$bundle/inputs/harness/repoctl-binding.json")"
git -C "$platform_root" cat-file -e "$platform_commit^{commit}"
test "sha256:$(git -C "$platform_root" show "$platform_commit:dev" | shasum -a 256 | awk '{print $1}')" = "$(jq -r .entrypoint_digest "$bundle/inputs/harness/repoctl-binding.json")"
test "sha256:$(git -C "$platform_root" show "$platform_commit:internal/cli/admission.go" | shasum -a 256 | awk '{print $1}')" = "$(jq -r .admission_source_digest "$bundle/inputs/harness/repoctl-binding.json")"
test "sha256:$(git -C "$platform_root" show "$platform_commit:internal/repocontract/contract.go" | shasum -a 256 | awk '{print $1}')" = "$(jq -r .contract_source_digest "$bundle/inputs/harness/repoctl-binding.json")"

decision_commit="$(jq -r .decision_commit "$bundle/inputs/profile/rollout-binding.json")"
git -C "$control_root" cat-file -e "$decision_commit^{commit}"
decision_snapshot="$temp_root/atlas-rollout-authorization.yaml"
git -C "$control_root" show "$decision_commit:decisions/0003-atlas-rollout-authorization.yaml" >"$decision_snapshot"
test "sha256:$(shasum -a 256 "$decision_snapshot" | awk '{print $1}')" = "$(jq -r .decision_digest "$bundle/inputs/profile/rollout-binding.json")"
grep -q '^  id: atlas-rollout-authorization$' "$decision_snapshot"
grep -q '^    technology-atlas-skills: approved$' "$decision_snapshot"
grep -q '^    preserveDirtyWorktrees: true$' "$decision_snapshot"
grep -q '^    preserveNonRegression: true$' "$decision_snapshot"
grep -q '^    requireRuntimeEvidence: true$' "$decision_snapshot"

mkdir -p "$temp_root/workspace"
git clone -q --shared "$platform_root" "$temp_root/workspace/engineering-platform"
git -C "$temp_root/workspace/engineering-platform" checkout -q --detach "$platform_commit"
git clone -q --shared "$control_root" "$temp_root/workspace/engineering-control-plane"
git -C "$temp_root/workspace/engineering-control-plane" checkout -q --detach "$decision_commit"
pinned_repoctl="$temp_root/workspace/engineering-platform/dev"
pinned_control="$temp_root/workspace/engineering-control-plane"

(
  cd "$temp_root/workspace"
  "$pinned_repoctl" repoctl admission evaluate --repo-root "$pinned_control" --operation fleet-write >"$temp_root/fleet-write.json"
  "$pinned_repoctl" repoctl admission evaluate --repo-root "$repo_root" --operation workspace-write >"$temp_root/workspace-write.json"
  "$pinned_repoctl" repoctl repo validate --repo-root "$repo_root" >"$temp_root/repo-validate.json"
)
cmp <(jq -S . "$temp_root/fleet-write.json") <(jq -S . "$bundle/evidence/reports/fleet-write.json")
cmp <(jq -S . "$temp_root/workspace-write.json") <(jq -S . "$bundle/evidence/reports/workspace-write.json")
cmp <(jq -S . "$temp_root/repo-validate.json") <(jq -S . "$bundle/evidence/reports/repo-validate.json")

jq -e '
  .schema_version == 1 and .status == "pass" and
  .repository_id == "technology-atlas-skills" and .classification == "platform" and .lifecycle == "active" and
  .fleet_write == "allowed" and .workspace_write == "allowed" and .repo_validate == "ok" and
  .external_writes == {"cloud":"denied","existing_repositories":"denied","github":"allowed"} and
  .completion_effect == "none" and .distribution_gap_effect == "none"
' "$bundle/evidence/reports/summary.json" >/dev/null

jq -e '
  .status == "current" and (.inputs | length) == 4 and (.outputs | length) == 9 and (.runs | length) == 1 and
  ([.inputs[].kind] | sort) == (["source","harness","runtime","profile"] | sort) and
  .policy.transitive_staleness == true and .policy.digest_only_closure_forbidden == true and
  .policy.actual_rerun_required == true and .policy.missing_rerun_targets_fail == true and
  .policy.proof_structure_invariant == true and .policy.closure_plan_structure_invariant == true and
  (.required_outputs | length) == 9 and (.structures | length) == 2
' "$bundle/evidence/dependency-graph.json" >/dev/null

attestation="$bundle/evidence/reports/public-ci-owner-attestation.json"
principal="$(jq -r .signature.principal "$attestation")"
ssh-keygen -Y verify -f "$bundle/inputs/profile/owner-attestation-signers" -I "$principal" -n atlas-owner-attestation -s "$attestation.sig" <"$attestation" >/dev/null
jq -e '
  .public_ci_trust_boundary.validator.path == "scripts/verify-public-ci-attestation.py" and
  (.public_ci_trust_boundary.validator.digest | test("^sha256:[0-9a-f]{64}$")) and
  .public_ci_trust_boundary.workflow.path == ".github/workflows/verify.yml" and
  (.public_ci_trust_boundary.workflow.digest | test("^sha256:[0-9a-f]{64}$")) and
  .public_ci_trust_boundary.signers.path == "keys/owner-attestation-signers" and
  (.public_ci_trust_boundary.signers.digest | test("^sha256:[0-9a-f]{64}$")) and
  .public_ci_boundary.private_source_availability == "not-authorized-in-public-ci" and
  .public_ci_boundary.live_owner_decision_recheck == "local-gate-required-not-replaced" and
  .public_ci_boundary.live_repo_validate == "local-gate-required-not-replaced" and
  .public_ci_boundary.synthetic_approval == "forbidden" and
  .public_ci_boundary.private_checkout == "not-requested" and
  .public_ci_boundary.public_platform_checkout == "not-requested" and
  .public_ci_boundary.verification_mode == "signed-attestation-and-recorded-digests-only" and
  .completion_effect == "none" and .distribution_gap_effect == "none" and .authorization_effect == "none"
' "$attestation" >/dev/null
python3 "$repo_root/scripts/verify-public-ci-attestation.py" --root "$repo_root" --bundle "$bundle"

git -C "$core_root" cat-file -e "$core_commit^{commit}"
mkdir -p "$temp_root/core"
git -C "$core_root" archive "$core_commit" | tar -x -C "$temp_root/core"
(
  cd "$temp_root/core"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas validate "$bundle/evidence/dependency-graph.json"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas audit "$bundle" --gate evidence-dependency
)

echo "Repository admission監査済み: fleet-write=allowed workspace-write=allowed contract=valid graph=current public-attestation=signed completion-effect=none"
