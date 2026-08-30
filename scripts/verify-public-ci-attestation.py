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

    reports = bundle / "evidence/reports"
    recorded = attestation.get("local_live_gate", {}).get("report_digests", {})
    for name in ("fleet-write.json", "workspace-write.json", "repo-validate.json", "summary.json"):
        path = reports / name
        if recorded.get(name) != digest(path):
            fail(f"local-live report digest drift: {name}")
    repo_validate = load(reports / "repo-validate.json")
    if repo_validate.get("schemaVersion") != 1 or repo_validate.get("command") != "repo validate" or repo_validate.get("status") != "ok" or repo_validate.get("data", {}).get("id") != "technology-atlas-skills":
        fail("recorded repo validate result is not an exact local pass")
    if attestation.get("local_live_gate", {}).get("status") != "passed-on-owner-managed-host":
        fail("local-live owner gate is not retained")

    workflow = (root / expected_trust_paths["workflow"]).read_text(encoding="utf-8")
    forbidden_workflow_fragments = (
        "akaitigo/engineering-platform",
        "Checkout locked public engineering platform",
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
