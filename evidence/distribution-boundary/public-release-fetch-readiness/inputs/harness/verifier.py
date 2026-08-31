#!/usr/bin/env python3
"""Verify the signed public-release-fetch preflight without network access."""

from __future__ import annotations

import argparse
import hashlib
import json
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


def fail(message: str) -> None:
    raise SystemExit(f"public release fetch readiness verification failed: {message}")


def load(path: Path) -> dict:
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as error:
        fail(f"cannot read {path}: {error}")


def digest(data: bytes) -> str:
    return "sha256:" + hashlib.sha256(data).hexdigest()


def canonical_digest(value: object) -> str:
    return digest(json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":")).encode())


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--bundle", type=Path)
    args = parser.parse_args()
    root = args.root.resolve()
    bundle = args.bundle.resolve() if args.bundle else root / "evidence/distribution-boundary/public-release-fetch-readiness"

    contract_path = root / "contracts/public-release-fetch-readiness.v1.json"
    schema_path = root / "schemas/public-release-fetch-readiness.v1.schema.json"
    decision_path = root / "contracts/public-release-fetch-decision-packet.v1.json"
    suite_path = root / "evals/public-release-fetch-readiness/cases.json"
    schema = load(schema_path)
    contract = load(contract_path)
    decision = load(decision_path)
    suite = load(suite_path)
    if schema.get("additionalProperties") is not False or schema.get("required") != [
        "schema_version",
        "id",
        "scope",
        "repository",
        "closure_row",
        "status",
        "decision_packet",
        "live_command",
        "required_live_inputs",
        "required_release_bindings",
        "required_runtime_requirements",
        "required_live_evidence",
        "forbidden_substitutions",
        "claim_boundary",
    ]:
        fail("readiness schema denominator weakened")
    if contract.get("schema_version") != 1 or contract.get("id") != "public-release-fetch-readiness-001":
        fail("contract identity drift")
    if contract.get("scope") != "owner-managed-public-release-fetch-preflight-only" or contract.get("status") != "live-inputs-not-provided":
        fail("preflight scope or missing-live-input status was promoted")
    if contract.get("repository") != "akaitigo/technology-atlas-skills" or contract.get("closure_row") != "public-release-fetch":
        fail("repository or closure row drift")
    command = contract.get("live_command", {})
    if command.get("owner_managed") is not True or command.get("automatic_execution") != "forbidden" or command.get("network_required") is not True:
        fail("owner-managed live command boundary drift")
    if contract.get("decision_packet") != "contracts/public-release-fetch-decision-packet.v1.json":
        fail("owner decision packet route drift")
    if command.get("command") != "scripts/run-public-release-fetch-evidence.sh --tag <immutable-tag> --expected-commit <40-hex-commit> --expected-release-id <positive-integer> --subject <real-subject-id> --production-trust-store <owner-managed-path> --output <repository-external-evidence-root>":
        fail("live command contract drift")
    if decision.get("schema_version") != 1 or decision.get("status") != "pending-owner-inputs" or [item.get("status") for item in decision.get("decisions", [])] != ["pending"] * 6:
        fail("owner decision packet was fabricated or promoted")
    owner_inputs = [item.get("id") for item in decision.get("decisions", [])]
    if owner_inputs != ["immutable-release-tag", "exact-target-commit", "published-release-id", "production-trust-store", "real-subject", "evidence-output"]:
        fail("owner decision denominator drift")
    if contract.get("required_live_inputs") != owner_inputs:
        fail("contract owner input denominator drift")
    if contract.get("required_release_bindings") != ["signed-package-index", "detached-index-signature", "real-subject-package-artifacts"]:
        fail("release binding denominator drift")
    if contract.get("required_runtime_requirements") != ["repository-external-isolated-install-roots"]:
        fail("runtime prerequisite denominator drift")
    license_boundary = decision.get("license_boundary", {})
    secret_boundary = decision.get("secret_boundary", {})
    authority_boundary = decision.get("authority_boundary", {})
    if license_boundary.get("decision_effect") != "none-until-owner-review" or "review-required-redistribution" not in license_boundary.get("forbidden", []):
        fail("license boundary drift")
    if secret_boundary.get("private_signing_key") != "forbidden-as-input-or-evidence" or secret_boundary.get("github_token") != "must-not-be-recorded" or secret_boundary.get("environment_dump") != "forbidden":
        fail("secret boundary drift")
    if authority_boundary.get("automatic_execution") != "forbidden" or any(authority_boundary.get(field) != "none" for field in ("authorization_effect", "distribution_effect", "completion_effect")) or not {"create-release", "edit-release", "upload-release-asset", "mutate-production-trust"}.issubset(set(authority_boundary.get("forbidden", []))):
        fail("authority boundary drift")
    if decision["decisions"][1].get("constraints") != ["matches-release-targetCommitish", "cryptographically-signed-source-checkpoint"]:
        fail("exact target commit constraints drift")
    if decision["decisions"][2].get("constraints") != ["non-draft", "non-prerelease", "matches-live-release-metadata"]:
        fail("release id constraints drift")
    if decision["decisions"][3].get("constraints") != ["outside-release-assets", "outside-repository-fixture-store", "no-private-key-material", "no-fixture-purpose-or-key-id"]:
        fail("production trust store constraints drift")
    if decision["decisions"][4].get("constraints") != ["https-artifact", "source-checkpoint-current", "evidence-dependency-current-gate-passed", "license-cleared"]:
        fail("real subject constraints drift")
    if decision["decisions"][5].get("constraints") != ["owner-managed-host", "not-shared-or-production", "contains-no-token-or-private-key"]:
        fail("evidence output constraints drift")
    forbidden = set(contract.get("forbidden_substitutions", []))
    if not {"fixture-signing-key-as-production-trust", "tracked-repository-archive-as-public-release-fetch", "local-cache-as-public-release-fetch", "synthetic-release-or-download-receipt", "matrix-pass-as-distribution-completion"}.issubset(forbidden):
        fail("forbidden substitution denominator reduced")
    expected_boundary = {
        "github_release_fetch": "not-run",
        "release_assets_observed": "not-run",
        "production_trust_verified": "not-run",
        "real_subject_package_distribution": "not-run",
        "owner_managed_live_command": "required-not-run",
        "authorization_effect": "none",
        "distribution_effect": "none",
        "completion_effect": "none",
        "distribution_complete": False,
        "subject_definitive": "not-asserted",
    }
    if contract.get("claim_boundary") != expected_boundary:
        fail("claim boundary promoted or reduced")
    if [item.get("id") for item in suite.get("cases", [])] != CASES or not all(item.get("status") == "required" for item in suite.get("cases", [])):
        fail("required eval cases were removed, reordered, or made optional")

    bindings = {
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
    for relative, source in bindings.items():
        try:
            if (bundle / relative).read_bytes() != source.read_bytes():
                fail(f"retained input differs from current source: {relative}")
        except OSError as error:
            fail(f"retained input missing: {relative}: {error}")

    runtime = load(bundle / "inputs/runtime/runtime.json")
    if runtime.get("network_accessed") is not False or runtime.get("external_write_performed") is not False or runtime.get("github_release_fetch") != "not-run" or runtime.get("execution_kind") != "network-free-contract-preflight":
        fail("runtime preflight boundary drift")

    attestation_path = bundle / "evidence/reports/readiness-attestation.json"
    signature_path = Path(str(attestation_path) + ".sig")
    attestation = load(attestation_path)
    principal = attestation.get("signature", {}).get("principal", "")
    verified = subprocess.run([
        "ssh-keygen", "-Y", "verify",
        "-f", str(bundle / "inputs/profile/keys/owner-attestation-signers"),
        "-I", principal,
        "-n", "atlas-distribution-readiness",
        "-s", str(signature_path),
    ], input=attestation_path.read_bytes(), stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    if verified.returncode != 0:
        fail("readiness attestation detached signature mismatch")
    expected_observation = {
        "network_accessed": False,
        "external_write_performed": False,
        "github_release_fetch": "not-run",
        "release_metadata_receipt": "missing-required-live-input",
        "release_asset_receipt": "missing-required-live-input",
        "production_trust_store": "missing-required-live-input",
        "real_subject_packages": "missing-required-live-input",
        "owner_managed_live_command": "required-not-run",
    }
    if attestation.get("status") != "pass-boundary-only-live-not-run" or attestation.get("observation") != expected_observation:
        fail("attestation live status was promoted")
    if attestation.get("contract") != {"path": "contracts/public-release-fetch-readiness.v1.json", "digest": digest(contract_path.read_bytes())}:
        fail("attestation contract binding drift")
    if attestation.get("decision_packet") != {"path": "contracts/public-release-fetch-decision-packet.v1.json", "digest": digest(decision_path.read_bytes()), "status": "pending-owner-inputs"}:
        fail("attestation owner decision packet binding drift")
    eval_binding = attestation.get("eval_suite", {})
    if eval_binding.get("path") != "evals/public-release-fetch-readiness/cases.json" or eval_binding.get("digest") != digest(suite_path.read_bytes()) or eval_binding.get("required_cases") != CASES:
        fail("attestation eval denominator binding drift")
    input_boundary = attestation.get("input_boundary", {})
    expected_input_boundary = {
        "owner_decision_inputs": owner_inputs,
        "release_bindings": ["signed-package-index", "detached-index-signature", "real-subject-package-artifacts"],
        "runtime_requirements": ["repository-external-isolated-install-roots"],
    }
    if input_boundary != expected_input_boundary:
        fail("attestation input boundary drift")
    trust_paths = {
        "generator": "scripts/generate-public-release-fetch-readiness.py",
        "validator": "scripts/verify-public-release-fetch-readiness.py",
        "negative_audit": "scripts/test-public-release-fetch-readiness.py",
        "live_runner": "scripts/run-public-release-fetch-evidence.sh",
        "signers": "keys/owner-attestation-signers",
        "makefile": "Makefile",
        "workflow": ".github/workflows/verify.yml",
    }
    trust = attestation.get("trust_boundary", {})
    if set(trust) != set(trust_paths):
        fail("attested trust boundary set drift")
    for identifier, relative in trust_paths.items():
        if trust.get(identifier) != {"path": relative, "digest": digest((root / relative).read_bytes())}:
            fail(f"attested trust boundary drift: {identifier}")
    if (
        attestation.get("forbidden_substitutions") != contract.get("forbidden_substitutions")
        or attestation.get("required_live_evidence") != contract.get("required_live_evidence")
    ):
        fail("attestation requirement binding drift")
    if any(attestation.get(field) != "none" for field in ("authorization_effect", "distribution_effect", "completion_effect")) or attestation.get("distribution_complete") is not False or attestation.get("subject_definitive") != "not-asserted":
        fail("preflight effect escalation")

    closure = load(bundle / "evidence/scenarios/closure-plan.json")
    if closure.get("baseline") != {"distribution_gap_zero": False, "subject_definitive": "not-asserted"} or closure.get("completed_tranches") != []:
        fail("closure baseline promoted")
    if closure.get("rows") != [{"id": "public-release-fetch", "status": "not-run", "preflight": "pass-boundary-only"}]:
        fail("public release fetch gap hidden or promoted")
    proof = load(bundle / "evidence/scenarios/public-release-fetch-readiness.proof.json")
    if proof.get("result") != "bounded-pass-live-not-run" or proof.get("case_ids") != CASES or any(proof.get(field) != "none" for field in ("authorization_effect", "distribution_effect", "completion_effect")):
        fail("scenario proof scope escalation")
    index = load(bundle / "evidence/scenarios/index.json")
    if index.get("denominator") != {"required_rows": 1, "completed_rows": 0}:
        fail("proof index presented preflight as completed live row")

    graph = load(bundle / "evidence/dependency-graph.json")
    if graph.get("status") != "current-preflight-live-not-run" or graph.get("atlas_id") != "technology-atlas-skills-public-release-fetch-readiness":
        fail("Evidence Dependency graph boundary drift")
    if sorted(item.get("kind") for item in graph.get("inputs", [])) != ["harness", "profile", "runtime", "source"]:
        fail("four Evidence Dependency input kinds are required")
    for item in graph.get("inputs", []):
        members = item.get("members", [])
        actual = canonical_digest([{"path": path, "digest": digest((bundle / path).read_bytes())} for path in sorted(members)])
        if actual != item.get("current_digest") or actual != item.get("baseline_digest"):
            fail(f"Evidence Dependency input digest mismatch: {item.get('id')}")
    output_paths = []
    for item in graph.get("outputs", []):
        output_paths.append(item.get("path"))
        if item.get("status") != "current" or item.get("run_id") != "public-release-fetch-readiness-run-001" or digest((bundle / item["path"]).read_bytes()) != item.get("digest"):
            fail(f"Evidence output binding mismatch: {item.get('id')}")
    if output_paths != graph.get("required_outputs"):
        fail("required Evidence output set drift")
    runs = graph.get("runs", [])
    if len(runs) != 1 or runs[0].get("execution_kind") != "network-free-contract-preflight" or runs[0].get("result") != "bounded-pass-live-not-run":
        fail("preflight execution binding missing")
    policy = graph.get("policy", {})
    if not all(policy.get(field) is True for field in ("actual_live_rerun_required_for_closure", "digest_only_closure_forbidden", "missing_live_receipts_fail", "fixture_substitution_forbidden", "transitive_staleness")):
        fail("Evidence Dependency fail-closed policy reduced")

    print("Public Release Fetch readiness検証済み: signed-preflight=pass live-fetch=not-run authorization-effect=none distribution-effect=none completion-effect=none")


if __name__ == "__main__":
    main()
