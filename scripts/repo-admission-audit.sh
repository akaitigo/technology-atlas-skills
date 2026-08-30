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
  .source_mode == "fixed-commit-git-snapshot" and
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
decision_snapshot="$temp_root/atlas-github-workflow-rollout-authorization.yaml"
git -C "$control_root" show "$decision_commit:decisions/0005-atlas-github-workflow-rollout-authorization.yaml" >"$decision_snapshot"
test "sha256:$(shasum -a 256 "$decision_snapshot" | awk '{print $1}')" = "$(jq -r .decision_digest "$bundle/inputs/profile/rollout-binding.json")"
grep -q '^  id: atlas-github-workflow-rollout-authorization-2026-08-31$' "$decision_snapshot"
grep -q '^    - technology-atlas-skills$' "$decision_snapshot"
grep -q '^    featurePush: true$' "$decision_snapshot"
grep -q '^    pullRequest: true$' "$decision_snapshot"
grep -q '^    mergeAfterPassingCI: true$' "$decision_snapshot"
grep -q '^    ci: true$' "$decision_snapshot"
grep -q '^  forcePush: false$' "$decision_snapshot"
grep -q '^  historyRewrite: false$' "$decision_snapshot"
grep -q '^  - clean-worktree-before-push$' "$decision_snapshot"

mkdir -p "$temp_root/workspace"
git clone -q --shared "$platform_root" "$temp_root/workspace/engineering-platform"
git -C "$temp_root/workspace/engineering-platform" checkout -q --detach "$platform_commit"
git clone -q --shared "$control_root" "$temp_root/workspace/engineering-control-plane"
git -C "$temp_root/workspace/engineering-control-plane" checkout -q --detach "$decision_commit"
pinned_repoctl="$temp_root/workspace/engineering-platform/dev"
pinned_control="$temp_root/workspace/engineering-control-plane"

(
  cd "$temp_root/workspace"
  set +e
  "$pinned_repoctl" repoctl admission evaluate --repo-root "$pinned_control" --operation fleet-write >"$temp_root/fleet-write.json"
  fleet_exit="$?"
  set -e
  test "$fleet_exit" -eq 3
  "$pinned_repoctl" repoctl admission evaluate --repo-root "$repo_root" --operation workspace-write >"$temp_root/workspace-write.json"
  "$pinned_repoctl" repoctl admission evaluate --repo-root "$repo_root" --operation push >"$temp_root/push.json"
  "$pinned_repoctl" repoctl repo validate --repo-root "$repo_root" >"$temp_root/repo-validate.json"
)
cmp <(jq -S . "$temp_root/fleet-write.json") <(jq -S . "$bundle/evidence/reports/fleet-write.json")
cmp <(jq -S . "$temp_root/workspace-write.json") <(jq -S . "$bundle/evidence/reports/workspace-write.json")
cmp <(jq -S . "$temp_root/push.json") <(jq -S . "$bundle/evidence/reports/push.json")
cmp <(jq -S . "$temp_root/repo-validate.json") <(jq -S . "$bundle/evidence/reports/repo-validate.json")

jq -e '
  .schema_version == 1 and .status == "pass" and
  .repository_id == "technology-atlas-skills" and .classification == "platform" and .lifecycle == "active" and
  .fleet_write == "blocked-existing-repositories-denied" and .workspace_write == "allowed" and .push == "allowed" and .repo_validate == "ok" and
  .push_checkpoint_status == "source-authority-checkpoints-verified" and
  .external_writes == {"cloud":"denied","existing_repositories":"denied","github":"allowed"} and
  .completion_effect == "none" and .distribution_gap_effect == "none"
' "$bundle/evidence/reports/summary.json" >/dev/null

jq -e '
  .status == "current" and (.inputs | length) == 4 and (.outputs | length) == 10 and (.runs | length) == 1 and
  ([.inputs[].kind] | sort) == (["source","harness","runtime","profile"] | sort) and
  .policy.transitive_staleness == true and .policy.digest_only_closure_forbidden == true and
  .policy.actual_rerun_required == true and .policy.missing_rerun_targets_fail == true and
  .policy.proof_structure_invariant == true and .policy.closure_plan_structure_invariant == true and
  (.required_outputs | length) == 10 and (.structures | length) == 2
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
  .local_live_gate.push == "allowed" and
  .push_authority_status == "source-authority-checkpoints-verified" and
  (.push_authority_requirements | sort) == (["platform-cryptographic-signature","platform-dco","platform-ci","control-plane-cryptographic-signature","control-plane-dco","control-plane-ci"] | sort) and
  .source_authority_checkpoints.platform == {"ci_run_id":33326031701,"commit":"340e5caf08f5e12530fa63fc1ef06e3f29bbf453","cryptographic_signature":"verified","dco":"present","main_ci":"success"} and
  .source_authority_checkpoints.control_plane == {"ci_run_id":33326036927,"commit":"0a95fec141255dd50203f01207dc9ca721fc4d0c","cryptographic_signature":"verified","dco":"present","main_ci":"success"} and
  (.subject_source_checkpoints | length) == 2 and
  (.subject_source_checkpoints | map(.subject) | sort) == (["argocd","rabbitmq"] | sort) and
  (.subject_source_checkpoints[] | select(.subject == "argocd") | .commit == "9a92d451641c72671322690cbc6548afbab16a0d") and
  (.subject_source_checkpoints[] | select(.subject == "rabbitmq") | .commit == "9c7a9a3a504e68c15554276565e5913a028bd99a") and
  ([.subject_source_checkpoints[] | .status == "fixed-checkpoint-bound-incomplete" and
    .release_status == "not-published" and .evidence_dependency == "stale-fail-closed" and
    .local_source_verification == "required-not-replaced" and .public_source_checkout == "not-requested" and
    .completion_effect == "none" and .distribution_effect == "none"] | all) and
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

echo "Repository admission監査済み: fleet-write=blocked-existing-repositories-denied workspace-write=allowed push=allowed contract=valid graph=current public-attestation=signed completion-effect=none"
