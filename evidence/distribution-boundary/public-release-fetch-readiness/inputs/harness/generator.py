#!/usr/bin/env python3
"""Generate signed, network-free preflight Evidence for the public release fetch gap."""

from __future__ import annotations

import argparse
import hashlib
import json
import platform
import shutil
import subprocess
from pathlib import Path


CASES = [
    "owner-managed-live-command-is-not-auto-executed",
    "owner-decision-packet-retains-six-pending-owner-inputs",
    "production-trust-is-outside-release-assets",
    "fixture-key-cannot-satisfy-production-trust",
    "tracked-archive-cannot-satisfy-public-fetch",
    "release-tag-is-bound-to-exact-target-commit",
    "signed-index-and-isolated-runtime-roots-remain-required",
    "release-and-assets-require-live-receipts",
    "real-subject-fetch-probe-cannot-promote-four-adapter-lifecycle",
    "preflight-has-no-authorization-distribution-or-completion-effect",
    "closure-row-remains-not-run-until-live-evidence-is-current",
]


def digest(data: bytes) -> str:
    return "sha256:" + hashlib.sha256(data).hexdigest()


def write_json(path: Path, value: object) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def load(path: Path) -> dict:
    return json.loads(path.read_text(encoding="utf-8"))


def aggregate(bundle: Path, members: list[str]) -> str:
    values = [{"path": path, "digest": digest((bundle / path).read_bytes())} for path in sorted(members)]
    return digest(json.dumps(values, ensure_ascii=False, sort_keys=True, separators=(",", ":")).encode())


def prepare_output_root(root: Path, output: Path) -> None:
    evidence_root = root / "evidence"
    if output == root or output == evidence_root or evidence_root not in output.parents:
        raise SystemExit("readiness evidence output must be a repository-owned subdirectory under evidence/")
    if output.exists():
        shutil.rmtree(output)
    output.mkdir(parents=True, exist_ok=True)


def prune_extraneous(output: Path, allowed: set[Path]) -> None:
    for path in sorted(output.rglob("*"), reverse=True):
        if path in allowed:
            continue
        if path.is_file() or path.is_symlink():
            path.unlink()
            continue
        if path.is_dir():
            try:
                path.rmdir()
            except OSError:
                pass


def closure_structure(value: dict) -> str:
    reduced = {
        "baseline": value["baseline"],
        "policy": value["policy"],
        "row_ids": [item["id"] for item in value["rows"]],
        "row_statuses": [item["status"] for item in value["rows"]],
    }
    return digest(json.dumps(reduced, ensure_ascii=False, sort_keys=True, separators=(",", ":")).encode())


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--attested-at", required=True)
    parser.add_argument("--signing-key", type=Path, required=True)
    args = parser.parse_args()

    root = args.root.resolve()
    output = args.output.resolve()
    prepare_output_root(root, output)
    contract_path = root / "contracts/public-release-fetch-readiness.v1.json"
    schema_path = root / "schemas/public-release-fetch-readiness.v1.schema.json"
    decision_path = root / "contracts/public-release-fetch-decision-packet.v1.json"
    suite_path = root / "evals/public-release-fetch-readiness/cases.json"
    contract = load(contract_path)
    decision = load(decision_path)
    suite = load(suite_path)
    if contract.get("status") != "live-inputs-not-provided":
        raise SystemExit("public release fetch preflight must retain missing live inputs")
    if [item.get("id") for item in suite.get("cases", [])] != CASES or not all(item.get("status") == "required" for item in suite["cases"]):
        raise SystemExit("public release fetch readiness case denominator drift")

    copies = {
        "inputs/source/release-requirements.json": contract_path,
        "inputs/source/release-requirements.schema.json": schema_path,
        "inputs/source/owner-decision-packet.json": decision_path,
        "inputs/harness/generator.py": root / "scripts/generate-public-release-fetch-readiness.py",
        "inputs/harness/verifier.py": root / "scripts/verify-public-release-fetch-readiness.py",
        "inputs/harness/live-runner.sh": root / "scripts/run-public-release-fetch-evidence.sh",
        "inputs/harness/Makefile": root / "Makefile",
        "inputs/harness/verify-workflow.yml": root / ".github/workflows/verify.yml",
        "inputs/profile/contracts/public-release-fetch-readiness.v1.json": contract_path,
        "inputs/profile/schemas/public-release-fetch-readiness.v1.schema.json": schema_path,
        "inputs/profile/contracts/public-release-fetch-decision-packet.v1.json": decision_path,
        "inputs/profile/evals/public-release-fetch-readiness/cases.json": suite_path,
        "inputs/profile/docs/PUBLIC_RELEASE_FETCH.md": root / "docs/PUBLIC_RELEASE_FETCH.md",
        "inputs/profile/keys/owner-attestation-signers": root / "keys/owner-attestation-signers",
    }
    for relative, source in copies.items():
        destination = output / relative
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(source, destination)
    write_json(output / "inputs/runtime/runtime.json", {
        "schema_version": 1,
        "os": platform.system(),
        "architecture": platform.machine(),
        "network_accessed": False,
        "external_write_performed": False,
        "github_release_fetch": "not-run",
        "execution_kind": "network-free-contract-preflight",
    })

    attestation = {
        "schema_version": 1,
        "id": "public-release-fetch-readiness-attestation-001",
        "attested_at": args.attested_at,
        "repository": contract["repository"],
        "closure_row": "public-release-fetch",
        "status": "pass-boundary-only-live-not-run",
        "contract": {"path": "contracts/public-release-fetch-readiness.v1.json", "digest": digest(contract_path.read_bytes())},
        "decision_packet": {"path": "contracts/public-release-fetch-decision-packet.v1.json", "digest": digest(decision_path.read_bytes()), "status": decision["status"]},
        "eval_suite": {"path": "evals/public-release-fetch-readiness/cases.json", "digest": digest(suite_path.read_bytes()), "required_cases": CASES},
        "input_boundary": {
            "owner_decision_inputs": contract["required_live_inputs"],
            "release_bindings": contract["required_release_bindings"],
            "runtime_requirements": contract["required_runtime_requirements"],
        },
        "trust_boundary": {
            "generator": {"path": "scripts/generate-public-release-fetch-readiness.py", "digest": digest((root / "scripts/generate-public-release-fetch-readiness.py").read_bytes())},
            "validator": {"path": "scripts/verify-public-release-fetch-readiness.py", "digest": digest((root / "scripts/verify-public-release-fetch-readiness.py").read_bytes())},
            "negative_audit": {"path": "scripts/test-public-release-fetch-readiness.py", "digest": digest((root / "scripts/test-public-release-fetch-readiness.py").read_bytes())},
            "live_runner": {"path": "scripts/run-public-release-fetch-evidence.sh", "digest": digest((root / "scripts/run-public-release-fetch-evidence.sh").read_bytes())},
            "signers": {"path": "keys/owner-attestation-signers", "digest": digest((root / "keys/owner-attestation-signers").read_bytes())},
            "makefile": {"path": "Makefile", "digest": digest((root / "Makefile").read_bytes())},
            "workflow": {"path": ".github/workflows/verify.yml", "digest": digest((root / ".github/workflows/verify.yml").read_bytes())},
        },
        "observation": {
            "network_accessed": False,
            "external_write_performed": False,
            "github_release_fetch": "not-run",
            "release_metadata_receipt": "missing-required-live-input",
            "release_asset_receipt": "missing-required-live-input",
            "production_trust_store": "missing-required-live-input",
            "real_subject_packages": "missing-required-live-input",
            "owner_managed_live_command": "required-not-run",
        },
        "forbidden_substitutions": contract["forbidden_substitutions"],
        "required_live_evidence": contract["required_live_evidence"],
        "authorization_effect": "none",
        "distribution_effect": "none",
        "completion_effect": "none",
        "distribution_complete": False,
        "subject_definitive": "not-asserted",
        "signature": {"namespace": "atlas-distribution-readiness", "principal": "84075783+akaitigo@users.noreply.github.com"},
    }
    attestation_path = output / "evidence/reports/readiness-attestation.json"
    write_json(attestation_path, attestation)
    signature_path = Path(str(attestation_path) + ".sig")
    if signature_path.exists():
        signature_path.unlink()
    completed = subprocess.run([
        "ssh-keygen", "-Y", "sign", "-f", str(args.signing_key.resolve()),
        "-n", "atlas-distribution-readiness", str(attestation_path),
    ], stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
    if completed.returncode != 0 or not signature_path.is_file():
        raise SystemExit(f"readiness attestation signing failed: {completed.stderr.strip()}")

    proof = {
        "id": "public-release-fetch-readiness-proof",
        "scope": "preflight-only-live-fetch-not-run",
        "target_id": "public-release-fetch",
        "attestation": "evidence/reports/readiness-attestation.json",
        "signature": "evidence/reports/readiness-attestation.json.sig",
        "case_ids": CASES,
        "result": "bounded-pass-live-not-run",
        "authorization_effect": "none",
        "distribution_effect": "none",
        "completion_effect": "none",
    }
    write_json(output / "evidence/scenarios/public-release-fetch-readiness.proof.json", proof)
    write_json(output / "evidence/scenarios/index.json", {
        "id": "public-release-fetch-readiness-proof-index",
        "atlas_id": "technology-atlas-skills-public-release-fetch-readiness",
        "denominator": {"required_rows": 1, "completed_rows": 0},
        "files": [{"id": "public-release-fetch", "status": "preflight-only-live-not-run", "path": "evidence/scenarios/public-release-fetch-readiness.proof.json"}],
    })
    closure = {
        "id": "public-release-fetch-readiness-closure-plan",
        "scope": "distribution-boundary",
        "policy": {"maximum_rows_per_tranche": 1, "failure_retention": "required", "completion_promotion": "forbidden-without-live-evidence"},
        "baseline": {"distribution_gap_zero": False, "subject_definitive": "not-asserted"},
        "completed_tranches": [],
        "rows": [{"id": "public-release-fetch", "status": "not-run", "preflight": "pass-boundary-only"}],
    }
    write_json(output / "evidence/scenarios/closure-plan.json", closure)

    groups = {
        "source": ["inputs/source/release-requirements.json", "inputs/source/release-requirements.schema.json", "inputs/source/owner-decision-packet.json"],
        "harness": ["inputs/harness/generator.py", "inputs/harness/verifier.py", "inputs/harness/live-runner.sh", "inputs/harness/Makefile", "inputs/harness/verify-workflow.yml"],
        "runtime": ["inputs/runtime/runtime.json"],
        "profile": [
            "inputs/profile/contracts/public-release-fetch-readiness.v1.json",
            "inputs/profile/schemas/public-release-fetch-readiness.v1.schema.json",
            "inputs/profile/contracts/public-release-fetch-decision-packet.v1.json",
            "inputs/profile/evals/public-release-fetch-readiness/cases.json",
            "inputs/profile/docs/PUBLIC_RELEASE_FETCH.md",
            "inputs/profile/keys/owner-attestation-signers",
        ],
    }
    inputs = []
    for kind, members in groups.items():
        value = aggregate(output, members)
        inputs.append({"id": f"{kind}-inputs", "kind": kind, "members": members, "baseline_digest": value, "current_digest": value, "observed_at": args.attested_at})
    output_specs = [
        ("readiness-attestation", "derived-evidence", "evidence/reports/readiness-attestation.json"),
        ("readiness-attestation-signature", "derived-evidence", "evidence/reports/readiness-attestation.json.sig"),
        ("scenario-proof-index", "scenario-proof", "evidence/scenarios/index.json"),
        ("scenario-proof", "scenario-proof", "evidence/scenarios/public-release-fetch-readiness.proof.json"),
        ("closure-plan", "closure-plan", "evidence/scenarios/closure-plan.json"),
    ]
    outputs = [{
        "id": identifier,
        "kind": kind,
        "path": path,
        "digest": digest((output / path).read_bytes()),
        "depends_on": ["source-inputs", "harness-inputs", "runtime-inputs", "profile-inputs"],
        "run_id": "public-release-fetch-readiness-run-001",
        "status": "current",
    } for identifier, kind, path in output_specs]
    graph = {
        "schema_version": 1,
        "atlas_id": "technology-atlas-skills-public-release-fetch-readiness",
        "status": "current-preflight-live-not-run",
        "generated_at": args.attested_at,
        "inputs": inputs,
        "outputs": outputs,
        "required_outputs": [path for _, _, path in output_specs],
        "runs": [{
            "id": "public-release-fetch-readiness-run-001",
            "execution_kind": "network-free-contract-preflight",
            "command": "python3 scripts/generate-public-release-fetch-readiness.py --root . --output evidence/distribution-boundary/public-release-fetch-readiness --attested-at <explicit-utc> --signing-key .git/atlas-signing-key",
            "started_at": args.attested_at,
            "completed_at": args.attested_at,
            "attempts": 1,
            "result": "bounded-pass-live-not-run",
            "input_bindings": [{"input_id": item["id"], "digest": item["current_digest"]} for item in inputs],
            "output_ids": [item["id"] for item in outputs],
        }],
        "structures": [
            {"id": "readiness-proof-structure", "kind": "scenario-proof-index", "path": "evidence/scenarios/index.json", "baseline_digest": digest((output / "evidence/scenarios/index.json").read_bytes())},
            {"id": "readiness-closure-structure", "kind": "scenario-closure-plan", "path": "evidence/scenarios/closure-plan.json", "baseline_digest": closure_structure(closure)},
        ],
        "policy": {
            "actual_live_rerun_required_for_closure": True,
            "digest_only_closure_forbidden": True,
            "missing_live_receipts_fail": True,
            "fixture_substitution_forbidden": True,
            "transitive_staleness": True,
        },
    }
    write_json(output / "evidence/dependency-graph.json", graph)
    allowed = {output / relative for relative in copies}
    allowed.update({
        output / "inputs/runtime/runtime.json",
        output / "evidence/reports/readiness-attestation.json",
        output / "evidence/reports/readiness-attestation.json.sig",
        output / "evidence/scenarios/public-release-fetch-readiness.proof.json",
        output / "evidence/scenarios/index.json",
        output / "evidence/scenarios/closure-plan.json",
        output / "evidence/dependency-graph.json",
    })
    prune_extraneous(output, allowed)
    print(output)


if __name__ == "__main__":
    main()
