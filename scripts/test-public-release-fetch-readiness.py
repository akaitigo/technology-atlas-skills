#!/usr/bin/env python3
"""Negative fixtures for the public release fetch readiness boundary."""

from __future__ import annotations

import json
import shutil
import subprocess
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
BUNDLE = ROOT / "evidence/distribution-boundary/public-release-fetch-readiness"
VERIFIER = ROOT / "scripts/verify-public-release-fetch-readiness.py"
LIVE_RUNNER = ROOT / "scripts/run-public-release-fetch-evidence.sh"


def mutate_json(path: Path, edit) -> None:
    value = json.loads(path.read_text(encoding="utf-8"))
    edit(value)
    path.write_text(json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def rejected(name: str, mutation) -> None:
    with tempfile.TemporaryDirectory(prefix=f"public-release-readiness-{name}-") as temporary:
        copy = Path(temporary) / "bundle"
        shutil.copytree(BUNDLE, copy)
        mutation(copy)
        completed = subprocess.run(["python3", str(VERIFIER), "--root", str(ROOT), "--bundle", str(copy)], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
        if completed.returncode == 0:
            raise SystemExit(f"negative fixture accepted: {name}")


def runner_rejected(name: str, arguments: list[str], forbidden_output: Path) -> None:
    completed = subprocess.run([str(LIVE_RUNNER), *arguments], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    if completed.returncode == 0 or forbidden_output.exists():
        raise SystemExit(f"live runner negative fixture accepted or wrote output: {name}")


def main() -> None:
    rejected("signature-tamper", lambda root: (root / "evidence/reports/readiness-attestation.json.sig").write_bytes(b"tampered"))
    rejected("owner-input-removed", lambda root: mutate_json(root / "inputs/source/release-requirements.json", lambda value: value["required_live_inputs"].pop()))
    rejected("release-binding-removed", lambda root: mutate_json(root / "inputs/source/release-requirements.json", lambda value: value["required_release_bindings"].pop()))
    rejected("runtime-requirement-removed", lambda root: mutate_json(root / "inputs/source/release-requirements.json", lambda value: value["required_runtime_requirements"].pop()))
    rejected("schema-required-field-removed", lambda root: mutate_json(root / "inputs/source/release-requirements.schema.json", lambda value: value["required"].pop()))
    rejected("fixture-key-production", lambda root: mutate_json(root / "evidence/reports/readiness-attestation.json", lambda value: value["observation"].update(production_trust_store="keys/trusted.json")))
    rejected("tracked-archive-public-fetch", lambda root: mutate_json(root / "evidence/reports/readiness-attestation.json", lambda value: value["observation"].update(github_release_fetch="tracked-archive")))
    rejected("synthetic-live-success", lambda root: mutate_json(root / "evidence/reports/readiness-attestation.json", lambda value: value["observation"].update(github_release_fetch="pass")))
    rejected("authorization-effect", lambda root: mutate_json(root / "evidence/reports/readiness-attestation.json", lambda value: value.update(authorization_effect="granted")))
    rejected("completion-promotion", lambda root: mutate_json(root / "evidence/reports/readiness-attestation.json", lambda value: value.update(distribution_complete=True)))
    rejected("closure-promotion", lambda root: mutate_json(root / "evidence/scenarios/closure-plan.json", lambda value: value["rows"][0].update(status="complete")))
    rejected("required-case-removal", lambda root: mutate_json(root / "inputs/profile/evals/public-release-fetch-readiness/cases.json", lambda value: value["cases"].pop()))
    rejected("decision-fabrication", lambda root: mutate_json(root / "inputs/source/owner-decision-packet.json", lambda value: value.update(status="approved")))
    rejected("input-boundary-weakened", lambda root: mutate_json(root / "evidence/reports/readiness-attestation.json", lambda value: value["input_boundary"].update(runtime_requirements=[])))
    rejected("live-runner-weakening", lambda root: (root / "inputs/harness/live-runner.sh").write_text("#!/bin/sh\nexit 0\n", encoding="utf-8"))
    rejected("validator-weakening", lambda root: (root / "inputs/harness/verifier.py").write_text("raise SystemExit(0)\n", encoding="utf-8"))
    rejected("signer-addition", lambda root: (root / "inputs/profile/keys/owner-attestation-signers").write_text("untrusted ssh-ed25519 AAAA\n", encoding="utf-8"))
    rejected("graph-output-removal", lambda root: mutate_json(root / "evidence/dependency-graph.json", lambda value: value["required_outputs"].pop()))
    with tempfile.TemporaryDirectory(prefix="public-release-runner-negative-") as temporary:
        outside = Path(temporary) / "must-not-exist"
        common = ["--tag", "v1.0.0", "--expected-commit", "0" * 40, "--expected-release-id", "1", "--subject", "real-subject", "--production-trust-store", str(ROOT / "keys/trusted.json"), "--output", str(outside)]
        runner_rejected("fixture-trust-store", common, outside)
        runner_rejected("fixture-subject", ["--tag", "v1.0.0", "--expected-commit", "0" * 40, "--expected-release-id", "1", "--subject", "fixture-routing", "--production-trust-store", str(ROOT / "keys/trusted.json"), "--output", str(outside)], outside)
        inside = ROOT / "evidence/distribution-boundary/public-release-fetch-readiness-live-must-not-exist"
        runner_rejected("repository-internal-output", ["--tag", "v1.0.0", "--expected-commit", "0" * 40, "--expected-release-id", "1", "--subject", "real-subject", "--production-trust-store", str(ROOT / "keys/trusted.json"), "--output", str(inside)], inside)
    print("Public Release Fetch readiness negative fixtures検証済み: owner-input/release-binding/runtime/schema/attestation/signature/fixture/tracked/synthetic/authorization/completion/closure/case/runner/validator/signer/graph tamper and fail-closed live arguments rejected")


if __name__ == "__main__":
    main()
