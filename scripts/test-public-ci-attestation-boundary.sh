#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
source_bundle="$repo_root/evidence/admission/technology-atlas-skills-rollout"
temp_root="$(mktemp -d)"
trap 'rm -rf "$temp_root"' EXIT

make_fixture() {
  local name="$1"
  local root="$temp_root/$name"
  mkdir -p "$root/keys" "$root/contracts" "$root/evidence/admission" "$root/evidence/subject-checkpoints" "$root/.github/workflows" "$root/scripts"
  cp "$repo_root/repo.yaml" "$root/repo.yaml"
  cp "$repo_root/.github/workflows/verify.yml" "$root/.github/workflows/verify.yml"
  cp "$repo_root/keys/owner-attestation-signers" "$root/keys/owner-attestation-signers"
  cp "$repo_root/scripts/verify-public-ci-attestation.py" "$root/scripts/verify-public-ci-attestation.py"
  cp "$repo_root/scripts/verify-subject-source-checkpoint.py" "$root/scripts/verify-subject-source-checkpoint.py"
  cp "$repo_root/contracts/argocd-source-checkpoint.v1.json" "$root/contracts/argocd-source-checkpoint.v1.json"
  cp "$repo_root/contracts/rabbitmq-source-checkpoint.v1.json" "$root/contracts/rabbitmq-source-checkpoint.v1.json"
  cp "$repo_root/evidence/subject-checkpoints/argocd-source-checkpoint-audit.json" "$root/evidence/subject-checkpoints/argocd-source-checkpoint-audit.json"
  cp "$repo_root/evidence/subject-checkpoints/rabbitmq-source-checkpoint-audit.json" "$root/evidence/subject-checkpoints/rabbitmq-source-checkpoint-audit.json"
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

push="$(make_fixture push-admission-tamper)"
push_report="$push/evidence/admission/technology-atlas-skills-rollout/evidence/reports/push.json"
jq '.status = "blocked" | .data.allowed = false | .data.githubRemoteMatched = false' "$push_report" >"$push_report.tmp"
mv "$push_report.tmp" "$push_report"
expect_reject push-admission-tamper "$push"

repo="$(make_fixture repo-yaml-drift)"
printf '\n# drift\n' >>"$repo/repo.yaml"
expect_reject repo-yaml-drift "$repo"

platform="$(make_fixture platform-digest-drift)"
binding="$platform/evidence/admission/technology-atlas-skills-rollout/inputs/harness/repoctl-binding.json"
jq '.entrypoint_digest = "sha256:0000000000000000000000000000000000000000000000000000000000000000"' "$binding" >"$binding.tmp"
mv "$binding.tmp" "$binding"
expect_reject platform-digest-drift "$platform"

decision="$(make_fixture decision-commit-drift)"
profile="$decision/evidence/admission/technology-atlas-skills-rollout/inputs/profile/rollout-binding.json"
jq '.decision_commit = "0000000000000000000000000000000000000000"' "$profile" >"$profile.tmp"
mv "$profile.tmp" "$profile"
expect_reject decision-commit-drift "$decision"

operations="$(make_fixture push-operation-removed)"
profile="$operations/evidence/admission/technology-atlas-skills-rollout/inputs/profile/rollout-binding.json"
jq '.allowed_operations -= ["push"]' "$profile" >"$profile.tmp"
mv "$profile.tmp" "$profile"
expect_reject push-operation-removed "$operations"

checkpoint="$(make_fixture source-checkpoint-tamper)"
profile="$checkpoint/evidence/admission/technology-atlas-skills-rollout/inputs/profile/rollout-binding.json"
jq '.source_authority_checkpoints.platform.ci_run_id = 0' "$profile" >"$profile.tmp"
mv "$profile.tmp" "$profile"
expect_reject source-checkpoint-tamper "$checkpoint"

checkout="$(make_fixture private-checkout-reintroduced)"
printf '\n# repository: akaitigo/engineering-platform\n' >>"$checkout/.github/workflows/verify.yml"
expect_reject private-checkout-reintroduced "$checkout"

subject_checkout="$(make_fixture subject-checkout-reintroduced)"
printf '\n# repository: akaitigo/argocd-reference-atlas\n' >>"$subject_checkout/.github/workflows/verify.yml"
expect_reject subject-checkout-reintroduced "$subject_checkout"

rabbitmq_checkout="$(make_fixture rabbitmq-checkout-reintroduced)"
printf '\n# repository: akaitigo/rabbitmq-reference-atlas\n' >>"$rabbitmq_checkout/.github/workflows/verify.yml"
expect_reject rabbitmq-checkout-reintroduced "$rabbitmq_checkout"

subject_contract="$(make_fixture subject-contract-tamper)"
jq '.release_status = "published"' "$subject_contract/contracts/argocd-source-checkpoint.v1.json" >"$subject_contract/contracts/argocd-source-checkpoint.v1.json.tmp"
mv "$subject_contract/contracts/argocd-source-checkpoint.v1.json.tmp" "$subject_contract/contracts/argocd-source-checkpoint.v1.json"
expect_reject subject-contract-tamper "$subject_contract"

subject_report="$(make_fixture subject-report-tamper)"
jq '.evidence_dependency = "current-gate-passed"' "$subject_report/evidence/subject-checkpoints/argocd-source-checkpoint-audit.json" >"$subject_report/evidence/subject-checkpoints/argocd-source-checkpoint-audit.json.tmp"
mv "$subject_report/evidence/subject-checkpoints/argocd-source-checkpoint-audit.json.tmp" "$subject_report/evidence/subject-checkpoints/argocd-source-checkpoint-audit.json"
expect_reject subject-report-tamper "$subject_report"

rabbitmq_contract="$(make_fixture rabbitmq-contract-tamper)"
jq '.forward_eval.source_failed_case_ids = []' "$rabbitmq_contract/contracts/rabbitmq-source-checkpoint.v1.json" >"$rabbitmq_contract/contracts/rabbitmq-source-checkpoint.v1.json.tmp"
mv "$rabbitmq_contract/contracts/rabbitmq-source-checkpoint.v1.json.tmp" "$rabbitmq_contract/contracts/rabbitmq-source-checkpoint.v1.json"
expect_reject rabbitmq-contract-tamper "$rabbitmq_contract"

rabbitmq_report="$(make_fixture rabbitmq-report-tamper)"
jq '.source_forward_eval = "pass-10/10"' "$rabbitmq_report/evidence/subject-checkpoints/rabbitmq-source-checkpoint-audit.json" >"$rabbitmq_report/evidence/subject-checkpoints/rabbitmq-source-checkpoint-audit.json.tmp"
mv "$rabbitmq_report/evidence/subject-checkpoints/rabbitmq-source-checkpoint-audit.json.tmp" "$rabbitmq_report/evidence/subject-checkpoints/rabbitmq-source-checkpoint-audit.json"
expect_reject rabbitmq-report-tamper "$rabbitmq_report"

subject_validator="$(make_fixture subject-validator-relaxed)"
printf '\n# Subject checkpoint validation bypass attempt\n' >>"$subject_validator/scripts/verify-subject-source-checkpoint.py"
expect_reject subject-validator-relaxed "$subject_validator"

signers="$(make_fixture signer-set-added)"
printf '\n84075783+akaitigo@users.noreply.github.com ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIC5bLjqFx6gthYsQdVO+1uVOV2Xwfo4++2f1wzfEAV1n\n' >>"$signers/keys/owner-attestation-signers"
cp "$signers/keys/owner-attestation-signers" "$signers/evidence/admission/technology-atlas-skills-rollout/inputs/profile/owner-attestation-signers"
expect_reject signer-set-added "$signers"

validator="$(make_fixture validator-relaxed)"
printf '\n# validation bypass attempt\n' >>"$validator/scripts/verify-public-ci-attestation.py"
expect_reject validator-relaxed "$validator"

workflow="$(make_fixture workflow-bypass)"
python3 - "$workflow/.github/workflows/verify.yml" <<'PY'
from pathlib import Path
import sys
path = Path(sys.argv[1])
path.write_text(path.read_text().replace("run: make verify-public-ci", "run: make test"), encoding="utf-8")
PY
expect_reject workflow-bypass "$workflow"

echo "Public CI attestation negative fixture合格: signature/report/push/repo.yaml/platform/decision/operation set/authority checkpoint/Argocd/RabbitMQ Subject checkpoint/private checkout/signer set/validator/workflow driftを拒否"
