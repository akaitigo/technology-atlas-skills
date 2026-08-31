#!/usr/bin/env python3
"""Verify retained four-adapter conflict preservation Evidence."""

from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path


ADAPTERS = ["codex", "claude-code", "cursor", "generic-agent-skills"]
CASES = [
    "unmanaged-install-conflict-preserves-user-tree", "yes-does-not-override-unmanaged-conflict",
    "modified-managed-tree-fails-verify", "yes-does-not-override-update-conflict",
    "yes-does-not-override-rollback-conflict", "yes-does-not-override-uninstall-conflict",
    "rejected-operations-retain-tree-and-state", "rejected-operations-leave-no-transaction-residue",
    "all-four-adapters-have-independent-reports", "fixture-proof-has-no-completion-or-distribution-effect",
]
SOURCE_FILES = [
    "index/packages.json", "index/packages.json.sig",
    "index/artifacts/fixture-routing-v0.9.0.tgz", "index/artifacts/fixture-routing-v1.0.0.tgz",
    "keys/trusted.json",
]


def fail(message: str) -> None:
    raise SystemExit(f"conflict preservation verification failed: {message}")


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
    bundle = args.bundle.resolve() if args.bundle else root / "evidence/distribution-boundary/conflict-preservation"
    contract_path = root / "contracts/conflict-preservation-boundary.v1.json"
    suite_path = root / "evals/conflict-preservation/cases.json"
    contract = load(contract_path)
    suite = load(suite_path)
    if contract.get("id") != "four-adapter-conflict-preservation-001" or contract.get("scope") != "fixture-operation-safety-only-not-distribution-completion" or contract.get("adapters") != ADAPTERS:
        fail("contract identity or adapter denominator drift")
    if [item.get("id") for item in suite.get("cases", [])] != CASES or not all(item.get("status") == "required" for item in suite.get("cases", [])):
        fail("required cases were removed, reordered, or made optional")
    policy = contract.get("preservation_policy", {})
    if policy != {"existing_tree_bytes": "unchanged", "managed_state": "retained-on-rejection", "transaction_residue": "absent", "yes_flag": "approval-only-never-conflict-override", "repository_external_roots": "required", "network_access": "forbidden"}:
        fail("preservation policy drift")
    boundary = contract.get("claim_boundary", {})
    if boundary != {"fixture_key_scope": "fixture-e2e-only-not-production-release", "real_subject_package_distribution": "not-run", "public_release_fetch": "not-run", "vendor_agent_runtime": "not-run", "subject_definitive": "not-asserted", "authorization_effect": "none", "distribution_effect": "none", "completion_effect": "none", "distribution_complete": False}:
        fail("claim boundary promoted")

    bindings = {f"inputs/source/{path}": root / path for path in SOURCE_FILES}
    bindings.update({
        "inputs/harness/generator.py": root / "scripts/generate-conflict-preservation-evidence.py",
        "inputs/harness/verifier.py": root / "scripts/verify-conflict-preservation-evidence.py",
        "inputs/profile/contracts/conflict-preservation-boundary.v1.json": contract_path,
        "inputs/profile/evals/conflict-preservation/cases.json": suite_path,
        "inputs/profile/docs/CONFLICT_PRESERVATION.md": root / "docs/CONFLICT_PRESERVATION.md",
    })
    for adapter in ADAPTERS:
        bindings[f"inputs/profile/adapters/{adapter}/adapter.json"] = root / f"adapters/{adapter}/adapter.json"
    for relative, source in bindings.items():
        try:
            if (bundle / relative).read_bytes() != source.read_bytes():
                fail(f"retained input differs from current source: {relative}")
        except OSError as error:
            fail(f"retained input missing: {relative}: {error}")

    runtime = load(bundle / "inputs/runtime/runtime.json")
    if runtime.get("execution_kind") != "real-cli-local-conflict-safety" or runtime.get("network_accessed") is not False or not str(runtime.get("binary_digest", "")).startswith("sha256:"):
        fail("runtime binding drift")
    for adapter in ADAPTERS:
        report = load(bundle / f"evidence/reports/{adapter}.json")
        if report.get("adapter") != adapter or report.get("verdict") != "pass-transaction-safety-only" or report.get("execution") != "real-atlas-cli-process" or report.get("root_scope") != "repository-external-isolated-temporary-directory" or report.get("network_accessed") is not False or report.get("temporary_roots_removed_after_capture") is not True:
            fail(f"adapter report boundary drift: {adapter}")
        unmanaged = report.get("unmanaged_install", {})
        if unmanaged.get("exit_code") == 0 or unmanaged.get("conflict_unmanaged") is not True or unmanaged.get("refusal_visible") is not True or unmanaged.get("tree_preserved") is not True or unmanaged.get("tree_digest_before") != unmanaged.get("tree_digest_after") or unmanaged.get("transaction_residue") != []:
            fail(f"unmanaged conflict preservation failed: {adapter}")
        managed = report.get("managed_modified", {})
        if managed.get("tree_preserved") is not True or managed.get("state_retained") is not True or managed.get("tree_digest_before") != managed.get("tree_digest_after") or managed.get("transaction_residue") != []:
            fail(f"managed tree preservation failed: {adapter}")
        attempts = managed.get("attempts", {})
        if set(attempts) != {"verify", "update", "rollback", "uninstall"} or any(item.get("exit_code") == 0 for item in attempts.values()):
            fail(f"managed conflict operation denominator drift: {adapter}")
        for operation in ("update", "rollback", "uninstall"):
            if attempts[operation].get("conflict_managed_modified") is not True or attempts[operation].get("refusal_visible") is not True:
                fail(f"managed conflict was not disclosed: {adapter}/{operation}")
        if report.get("fixture_key_scope") != "fixture-e2e-only-not-production-release" or any(report.get(field) != "none" for field in ("authorization_effect", "distribution_effect", "completion_effect")):
            fail(f"fixture operation proof was promoted: {adapter}")

    summary = load(bundle / "evidence/reports/summary.json")
    if summary.get("status") != "pass-transaction-safety-only" or summary.get("adapters") != ADAPTERS or summary.get("adapter_passed") != 4 or summary.get("actual_cli_processes") is not True or summary.get("network_accessed") is not False or summary.get("yes_conflict_override") != "forbidden-and-rejected" or summary.get("public_release_fetch") != "not-run" or summary.get("real_subject_package_distribution") != "not-run" or summary.get("vendor_agent_runtime") != "not-run" or summary.get("subject_definitive") != "not-asserted" or summary.get("distribution_complete") is not False or any(summary.get(field) != "none" for field in ("authorization_effect", "distribution_effect", "completion_effect")):
        fail("summary was promoted or reduced")
    closure = load(bundle / "evidence/scenarios/closure-plan.json")
    if closure.get("baseline") != {"distribution_gap_zero": False, "subject_definitive": "not-asserted"} or closure.get("remaining_distribution_rows") != ["public-release-fetch", "real-subject-package-lifecycle", "vendor-agent-runtime"]:
        fail("remaining distribution gaps were hidden")
    if [item.get("status") for item in closure.get("rows", [])] != ["verified-operation-safety-only", "verified-operation-safety-only"] or closure.get("completed_tranches", [{}])[0].get("distribution_gap_effect") != "none":
        fail("operation safety proof was promoted to distribution closure")

    graph = load(bundle / "evidence/dependency-graph.json")
    if graph.get("status") != "current-operation-safety-only" or graph.get("atlas_id") != "technology-atlas-skills-conflict-preservation" or sorted(item.get("kind") for item in graph.get("inputs", [])) != ["harness", "profile", "runtime", "source"]:
        fail("Evidence Dependency graph boundary drift")
    for item in graph.get("inputs", []):
        members = item.get("members", [])
        actual = canonical_digest([{"path": path, "digest": digest((bundle / path).read_bytes())} for path in sorted(members)])
        if actual != item.get("baseline_digest") or actual != item.get("current_digest"):
            fail(f"Evidence Dependency input digest mismatch: {item.get('id')}")
    output_paths = []
    for item in graph.get("outputs", []):
        output_paths.append(item.get("path"))
        if item.get("status") != "current" or item.get("run_id") != "conflict-preservation-run-001" or digest((bundle / item["path"]).read_bytes()) != item.get("digest"):
            fail(f"Evidence output binding mismatch: {item.get('id')}")
    if output_paths != graph.get("required_outputs"):
        fail("required output set drift")
    runs = graph.get("runs", [])
    if len(runs) != 1 or runs[0].get("execution_kind") != "real-cli-local-conflict-safety" or runs[0].get("result") != "pass-transaction-safety-only":
        fail("actual CLI rerun binding missing")
    if not all(graph.get("policy", {}).get(field) is True for field in ("actual_rerun_required", "digest_only_closure_forbidden", "required_set_cannot_shrink", "fixture_distribution_promotion_forbidden", "transitive_staleness")):
        fail("Evidence Dependency policy reduced")
    print("Conflict preservation Evidence検証済み: adapters=4 real-cli conflicts=reject trees=preserved distribution-effect=none completion-effect=none")


if __name__ == "__main__":
    main()
