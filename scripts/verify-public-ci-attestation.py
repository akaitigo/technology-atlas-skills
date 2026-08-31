#!/usr/bin/env python3
"""Verify the public-CI admission boundary without reading private or sibling repositories."""

from __future__ import annotations

import argparse
import hashlib
import json
import re
import subprocess
from pathlib import Path


SHA256 = re.compile(r"^sha256:[0-9a-f]{64}$")
COMMIT = re.compile(r"^[0-9a-f]{40}$")
ALLOWED_OPERATIONS = {
    "localWorkspaceWrite", "featureBranch", "dcoCommit", "push", "pullRequest",
    "continuousIntegration", "normalMergeAfterAllGates", "tagAndReleaseAfterAllGates",
}
FORBIDDEN_OPERATIONS = {
    "forcePush", "historyRewrite", "paidServices", "productionOrSharedEnvironment",
    "authorityHumanReview", "baselineReduction", "publicationPublic", "cloudWrite",
}
PUSH_CHECKPOINT_REQUIREMENTS = {
    "platform-cryptographic-signature", "platform-dco", "platform-ci",
    "control-plane-cryptographic-signature", "control-plane-dco", "control-plane-ci",
}
PUSH_CHECKPOINT_STATUS = "source-authority-checkpoints-verified"


def fail(message: str) -> None:
    raise SystemExit(f"public CI attestation verification failed: {message}")


def load(path: Path) -> dict:
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as error:
        fail(f"cannot read {path}: {error}")


def digest(path: Path) -> str:
    return "sha256:" + hashlib.sha256(path.read_bytes()).hexdigest()


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--bundle", type=Path)
    args = parser.parse_args()

    root = args.root.resolve()
    bundle = args.bundle.resolve() if args.bundle else root / "evidence/admission/technology-atlas-skills-rollout"
    attestation_path = bundle / "evidence/reports/public-ci-owner-attestation.json"
    signature_path = Path(str(attestation_path) + ".sig")
    signers = bundle / "inputs/profile/owner-attestation-signers"

    repo_contract = root / "repo.yaml"
    if repo_contract.read_bytes() != (bundle / "inputs/source/repo.yaml").read_bytes():
        fail("repo.yaml drift")
    if (root / "keys/owner-attestation-signers").read_bytes() != signers.read_bytes():
        fail("owner signer drift")

    attestation = load(attestation_path)
    if attestation.get("repository_contract") != {"path": "repo.yaml", "digest": digest(repo_contract)}:
        fail("repo.yaml attestation digest drift")
    principal = attestation.get("signature", {}).get("principal", "")
    verification = subprocess.run(
        ["ssh-keygen", "-Y", "verify", "-f", str(signers), "-I", principal, "-n", "atlas-owner-attestation", "-s", str(signature_path)],
        input=attestation_path.read_bytes(), stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
    )
    if verification.returncode != 0:
        fail("detached signature mismatch")

    trust_boundary = attestation.get("public_ci_trust_boundary", {})
    expected_trust_paths = {
        "validator": "scripts/verify-public-ci-attestation.py",
        "workflow": ".github/workflows/verify.yml",
        "signers": "keys/owner-attestation-signers",
    }
    if set(trust_boundary) != set(expected_trust_paths):
        fail("public CI trust boundary set drift")
    for identifier, relative in expected_trust_paths.items():
        expected = {"path": relative, "digest": digest(root / relative)}
        if trust_boundary.get(identifier) != expected:
            fail(f"public CI trust boundary drift: {identifier}")

    subject_validator_path = root / "scripts/verify-subject-source-checkpoint.py"
    expected_commits = {
        "argocd": "9a92d451641c72671322690cbc6548afbab16a0d",
        "rabbitmq": "9c7a9a3a504e68c15554276565e5913a028bd99a",
    }
    expected_subject_checkpoints = []
    for subject, commit in expected_commits.items():
        contract_relative = f"contracts/{subject}-source-checkpoint.v1.json"
        report_relative = f"evidence/subject-checkpoints/{subject}-source-checkpoint-audit.json"
        contract_path = root / contract_relative
        report_path = root / report_relative
        contract = load(contract_path)
        report = load(report_path)
        expected_subject_checkpoints.append({
            "subject": subject,
            "commit": commit,
            "status": "fixed-checkpoint-bound-incomplete",
            "release_status": "not-published",
            "evidence_dependency": "stale-fail-closed",
            "contract": {"path": contract_relative, "digest": digest(contract_path)},
            "validator": {"path": "scripts/verify-subject-source-checkpoint.py", "digest": digest(subject_validator_path)},
            "report": {"path": report_relative, "digest": digest(report_path)},
            "local_source_verification": "required-not-replaced",
            "public_source_checkout": "not-requested",
            "completion_effect": "none",
            "distribution_effect": "none",
        })
        if (
            contract.get("subject") != subject
            or contract.get("commit") != commit
            or contract.get("release_status") != "not-published"
            or contract.get("install_eligible") is not False
            or contract.get("completion_effect") != "none"
            or contract.get("distribution_effect") != "none"
            or report.get("status") != "pass-bounded-checkpoint-gap-retained"
            or report.get("evidence_dependency") != "stale-fail-closed"
            or report.get("independent_real_change_forward_eval") != "not-run"
        ):
            fail(f"{subject} source checkpoint bounded boundary drift")
    if attestation.get("subject_source_checkpoints") != expected_subject_checkpoints:
        fail("Subject source checkpoint attestation drift")

    binding = load(bundle / "inputs/harness/repoctl-binding.json")
    if binding.get("schema_version") != 1 or binding.get("repository") != "engineering-platform" or binding.get("version") != "dev":
        fail("platform binding identity mismatch")
    if not COMMIT.fullmatch(binding.get("commit", "")):
        fail("platform commit is not exact")
    for field in ("entrypoint_digest", "admission_source_digest", "contract_source_digest"):
        if not SHA256.fullmatch(binding.get(field, "")):
            fail(f"platform {field} is not exact")
    public_harness = attestation.get("public_harness", {})
    for field in ("repository", "commit", "entrypoint_digest", "admission_source_digest", "contract_source_digest"):
        if public_harness.get(field) != binding.get(field):
            fail(f"platform binding drift: {field}")

    profile = load(bundle / "inputs/profile/rollout-binding.json")
    if not COMMIT.fullmatch(attestation.get("decision_commit", "")) or attestation.get("decision_commit") != profile.get("decision_commit"):
        fail("owner decision commit drift")
    if attestation.get("decision_digest") != profile.get("decision_digest"):
        fail("owner decision digest drift")
    if set(profile.get("allowed_operations", [])) != ALLOWED_OPERATIONS:
        fail("owner decision allowed operation set drift")
    if set(profile.get("forbidden_operations", [])) != FORBIDDEN_OPERATIONS:
        fail("owner decision forbidden operation set drift")
    if profile.get("push_checkpoint_status") != PUSH_CHECKPOINT_STATUS:
        fail("push authority checkpoint status drift")
    if set(profile.get("push_checkpoint_requirements", [])) != PUSH_CHECKPOINT_REQUIREMENTS:
        fail("push authority checkpoint requirement set drift")
    expected_checkpoints = {
        "platform": {"commit": binding["commit"], "cryptographic_signature": "verified", "dco": "present", "main_ci": "success", "ci_run_id": 33326031701},
        "control_plane": {"commit": profile["decision_commit"], "cryptographic_signature": "verified", "dco": "present", "main_ci": "success", "ci_run_id": 33326036927},
    }
    if profile.get("source_authority_checkpoints") != expected_checkpoints:
        fail("source authority checkpoint proof drift")

    boundary = attestation.get("public_ci_boundary", {})
    expected_boundary = {
        "private_source_availability": "not-authorized-in-public-ci",
        "live_owner_decision_recheck": "local-gate-required-not-replaced",
        "live_repo_validate": "local-gate-required-not-replaced",
        "synthetic_approval": "forbidden",
        "private_checkout": "not-requested",
        "public_platform_checkout": "not-requested",
        "github_secret": "not-required",
        "verification_mode": "signed-attestation-and-recorded-digests-only",
        "conclusion": "recorded-owner-attestation-valid-not-live-authority-recheck",
    }
    if boundary != expected_boundary:
        fail("public/private authority boundary mismatch")
    if any(attestation.get(field) != "none" for field in ("completion_effect", "distribution_gap_effect", "authorization_effect")):
        fail("attestation effect escalation")
    if attestation.get("push_authority_status") != PUSH_CHECKPOINT_STATUS:
        fail("push authority checkpoint is not fail closed")
    if set(attestation.get("push_authority_requirements", [])) != PUSH_CHECKPOINT_REQUIREMENTS:
        fail("push authority checkpoint requirement attestation drift")
    if attestation.get("source_authority_checkpoints") != expected_checkpoints:
        fail("source authority checkpoint attestation drift")

    reports = bundle / "evidence/reports"
    recorded = attestation.get("local_live_gate", {}).get("report_digests", {})
    for name in ("fleet-write.json", "workspace-write.json", "push.json", "repo-validate.json", "summary.json"):
        path = reports / name
        if recorded.get(name) != digest(path):
            fail(f"local-live report digest drift: {name}")
    repo_validate = load(reports / "repo-validate.json")
    if repo_validate.get("schemaVersion") != 1 or repo_validate.get("command") != "repo validate" or repo_validate.get("status") != "ok" or repo_validate.get("data", {}).get("id") != "technology-atlas-skills":
        fail("recorded repo validate result is not an exact local pass")
    fleet = load(reports / "fleet-write.json")
    if fleet.get("schemaVersion") != 1 or fleet.get("command") != "admission evaluate" or fleet.get("status") != "blocked" or fleet.get("data", {}).get("operation") != "fleet-write" or fleet.get("data", {}).get("allowed") is not False:
        fail("recorded fleet-write denial is not retained")
    push = load(reports / "push.json")
    if push.get("schemaVersion") != 1 or push.get("command") != "admission evaluate" or push.get("status") != "allowed" or push.get("data", {}).get("operation") != "push" or push.get("data", {}).get("githubRemoteMatched") is not True:
        fail("recorded push admission is not an exact allowed remote match")
    if attestation.get("local_live_gate", {}).get("status") != "passed-on-owner-managed-host":
        fail("local-live owner gate is not retained")
    if attestation.get("local_live_gate", {}).get("fleet_write") != "blocked-existing-repositories-denied":
        fail("local-live fleet-write denial is not retained")
    if attestation.get("local_live_gate", {}).get("push") != "allowed":
        fail("local-live push admission is not retained")

    workflow = (root / expected_trust_paths["workflow"]).read_text(encoding="utf-8")
    forbidden_workflow_fragments = (
        "akaitigo/engineering-platform",
        "akaitigo/argocd-reference-atlas",
        "Checkout locked public engineering platform",
        "Checkout subject source",
        "path: engineering-platform",
        "repoctl repo validate",
    )
    if any(fragment in workflow for fragment in forbidden_workflow_fragments):
        fail("public workflow reintroduces platform/private checkout or live repoctl")
    if "make verify-public-ci" not in workflow or "ATLAS_ADMISSION_MODE: public-attestation" not in workflow:
        fail("public workflow does not use the attestation-only gate")

    print("Public CI attestation検証済み: checkout=none live-repoctl=none signature=valid recorded-digests=exact")


if __name__ == "__main__":
    main()
