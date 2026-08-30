#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
workspace_root="$(dirname "$repo_root")"
bundle="$repo_root/evidence/admission/technology-atlas-skills-rollout"
core_root="$workspace_root/reference-atlas-core"
core_commit="072d7ca77981f51754e824d70c6d4ecd55ea67e5"
attestation="$bundle/evidence/reports/public-ci-owner-attestation.json"
temp_root="$(mktemp -d)"
trap 'rm -rf "$temp_root"' EXIT

python3 "$repo_root/scripts/verify-public-ci-attestation.py" --root "$repo_root" --bundle "$bundle"

jq -e '
  .schema_version == 1 and .repository_id == "technology-atlas-skills" and
  .decision_id == "atlas-github-workflow-rollout-authorization-2026-08-31" and
  (.decision_commit | test("^[0-9a-f]{40}$")) and
  (.decision_digest | test("^sha256:[0-9a-f]{64}$")) and
  .local_live_gate.status == "passed-on-owner-managed-host" and
  .local_live_gate.fleet_write == "blocked-existing-repositories-denied" and .local_live_gate.workspace_write == "allowed" and
  .local_live_gate.push == "allowed" and
  .local_live_gate.repo_validate == "ok" and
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
  .public_ci_boundary.github_secret == "not-required" and
  .public_ci_boundary.verification_mode == "signed-attestation-and-recorded-digests-only" and
  .public_ci_boundary.conclusion == "recorded-owner-attestation-valid-not-live-authority-recheck" and
  .push_authority_status == "source-authority-checkpoints-verified" and
  (.push_authority_requirements | sort) == (["platform-cryptographic-signature","platform-dco","platform-ci","control-plane-cryptographic-signature","control-plane-dco","control-plane-ci"] | sort) and
  .source_authority_checkpoints.platform == {"ci_run_id":33326031701,"commit":"340e5caf08f5e12530fa63fc1ef06e3f29bbf453","cryptographic_signature":"verified","dco":"present","main_ci":"success"} and
  .source_authority_checkpoints.control_plane == {"ci_run_id":33326036927,"commit":"0a95fec141255dd50203f01207dc9ca721fc4d0c","cryptographic_signature":"verified","dco":"present","main_ci":"success"} and
  (.subject_source_checkpoints | length) == 2 and
  (.subject_source_checkpoints | map(.subject) | sort) == (["argocd","rabbitmq"] | sort) and
  (.subject_source_checkpoints[] | select(.subject == "argocd") |
    .commit == "9a92d451641c72671322690cbc6548afbab16a0d" and
    .contract.path == "contracts/argocd-source-checkpoint.v1.json" and
    .report.path == "evidence/subject-checkpoints/argocd-source-checkpoint-audit.json") and
  (.subject_source_checkpoints[] | select(.subject == "rabbitmq") |
    .commit == "9c7a9a3a504e68c15554276565e5913a028bd99a" and
    .contract.path == "contracts/rabbitmq-source-checkpoint.v1.json" and
    .report.path == "evidence/subject-checkpoints/rabbitmq-source-checkpoint-audit.json") and
  ([.subject_source_checkpoints[] | .status == "fixed-checkpoint-bound-incomplete" and
    .release_status == "not-published" and .evidence_dependency == "stale-fail-closed" and
    .validator.path == "scripts/verify-subject-source-checkpoint.py" and
    .local_source_verification == "required-not-replaced" and .public_source_checkout == "not-requested" and
    .completion_effect == "none" and .distribution_effect == "none"] | all) and
  .completion_effect == "none" and .distribution_gap_effect == "none" and .authorization_effect == "none"
' "$attestation" >/dev/null

jq -e '
  .status == "current" and (.inputs | length) == 4 and (.outputs | length) == 10 and
  (.required_outputs | length) == 10 and (.runs | length) == 1 and (.structures | length) == 2
' "$bundle/evidence/dependency-graph.json" >/dev/null

git -C "$core_root" cat-file -e "$core_commit^{commit}"
mkdir -p "$temp_root/core"
git -C "$core_root" archive "$core_commit" | tar -x -C "$temp_root/core"
(
  cd "$temp_root/core"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas validate "$bundle/evidence/dependency-graph.json"
  GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas audit "$bundle" --gate evidence-dependency
)

echo "Public CI admission監査済み: checkout=none live-repoctl=none platform-binding=exact owner-attestation=signed local-live-gate=required-not-replaced completion-effect=none"
