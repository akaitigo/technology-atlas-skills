#!/usr/bin/env python3
"""Create a public-safe binding to a locally verified private owner decision."""

from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path


def digest(data: bytes) -> str:
    return "sha256:" + hashlib.sha256(data).hexdigest()


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--attested-at", required=True)
    args = parser.parse_args()

    root = args.root.resolve()
    bundle = root / "evidence/admission/technology-atlas-skills-rollout"
    reports = bundle / "evidence/reports"
    summary = json.loads((reports / "summary.json").read_text(encoding="utf-8"))
    profile = json.loads((bundle / "inputs/profile/rollout-binding.json").read_text(encoding="utf-8"))
    harness = json.loads((bundle / "inputs/harness/repoctl-binding.json").read_text(encoding="utf-8"))
    subject_validator_path = root / "scripts/verify-subject-source-checkpoint.py"
    if summary["status"] != "pass" or summary["completion_effect"] != "none" or summary["distribution_gap_effect"] != "none":
        raise SystemExit("local admission summary is not a bounded pass")
    subject_checkpoints = []
    for subject in ("argocd", "rabbitmq"):
        contract_relative = f"contracts/{subject}-source-checkpoint.v1.json"
        report_relative = f"evidence/subject-checkpoints/{subject}-source-checkpoint-audit.json"
        contract_path = root / contract_relative
        report_path = root / report_relative
        contract = json.loads(contract_path.read_text(encoding="utf-8"))
        report = json.loads(report_path.read_text(encoding="utf-8"))
        if (
            contract["subject"] != subject
            or contract["release_status"] != "not-published"
            or contract["install_eligible"] is not False
            or contract["completion_effect"] != "none"
            or contract["distribution_effect"] != "none"
            or report["status"] != "pass-bounded-checkpoint-gap-retained"
            or report["evidence_dependency"] != "stale-fail-closed"
            or report["independent_real_change_forward_eval"] != "not-run"
        ):
            raise SystemExit(f"{subject} checkpoint is not a bounded fail-closed record")
        subject_checkpoints.append({
            "subject": subject,
            "commit": contract["commit"],
            "status": contract["source_status"],
            "release_status": contract["release_status"],
            "evidence_dependency": contract["evidence_dependency"]["distribution_status"],
            "contract": {"path": contract_relative, "digest": digest(contract_path.read_bytes())},
            "validator": {
                "path": "scripts/verify-subject-source-checkpoint.py",
                "digest": digest(subject_validator_path.read_bytes()),
            },
            "report": {"path": report_relative, "digest": digest(report_path.read_bytes())},
            "local_source_verification": "required-not-replaced",
            "public_source_checkout": "not-requested",
            "completion_effect": "none",
            "distribution_effect": "none",
        })

    report_bindings = {}
    for name in ("fleet-write.json", "workspace-write.json", "push.json", "repo-validate.json", "summary.json"):
        report_bindings[name] = digest((reports / name).read_bytes())
    document = {
        "schema_version": 1,
        "id": "technology-atlas-skills-public-ci-owner-attestation-001",
        "attested_at": args.attested_at,
        "repository_id": "technology-atlas-skills",
        "repository_contract": {"path": "repo.yaml", "digest": digest((root / "repo.yaml").read_bytes())},
        "decision_id": profile["decision_id"],
        "decision_commit": profile["decision_commit"],
        "decision_digest": profile["decision_digest"],
        "local_live_gate": {
            "status": "passed-on-owner-managed-host",
            "fleet_write": summary["fleet_write"],
            "workspace_write": summary["workspace_write"],
            "push": summary["push"],
            "repo_validate": summary["repo_validate"],
            "report_digests": report_bindings,
        },
        "public_harness": {
            "repository": harness["repository"],
            "commit": harness["commit"],
            "entrypoint_digest": harness["entrypoint_digest"],
            "admission_source_digest": harness["admission_source_digest"],
            "contract_source_digest": harness["contract_source_digest"],
        },
        "public_ci_trust_boundary": {
            "validator": {
                "path": "scripts/verify-public-ci-attestation.py",
                "digest": digest((root / "scripts/verify-public-ci-attestation.py").read_bytes()),
            },
            "workflow": {
                "path": ".github/workflows/verify.yml",
                "digest": digest((root / ".github/workflows/verify.yml").read_bytes()),
            },
            "signers": {
                "path": "keys/owner-attestation-signers",
                "digest": digest((root / "keys/owner-attestation-signers").read_bytes()),
            },
        },
        "subject_source_checkpoints": subject_checkpoints,
        "public_ci_boundary": {
            "private_source_availability": "not-authorized-in-public-ci",
            "live_owner_decision_recheck": "local-gate-required-not-replaced",
            "live_repo_validate": "local-gate-required-not-replaced",
            "synthetic_approval": "forbidden",
            "private_checkout": "not-requested",
            "public_platform_checkout": "not-requested",
            "github_secret": "not-required",
            "verification_mode": "signed-attestation-and-recorded-digests-only",
            "conclusion": "recorded-owner-attestation-valid-not-live-authority-recheck",
        },
        "push_authority_status": summary["push_checkpoint_status"],
        "push_authority_requirements": profile["push_checkpoint_requirements"],
        "source_authority_checkpoints": profile["source_authority_checkpoints"],
        "completion_effect": "none",
        "distribution_gap_effect": "none",
        "authorization_effect": "none",
        "signature": {"namespace": "atlas-owner-attestation", "principal": "84075783+akaitigo@users.noreply.github.com"},
    }
    destination = reports / "public-ci-owner-attestation.json"
    destination.write_text(json.dumps(document, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")
    print(destination)


if __name__ == "__main__":
    main()
