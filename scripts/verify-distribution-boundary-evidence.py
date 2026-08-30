#!/usr/bin/env python3
"""Verify the retained real-CLI distribution boundary without rerunning it."""

from __future__ import annotations

import argparse
import hashlib
import json
import subprocess
from pathlib import Path


ADAPTERS = ["codex", "claude-code", "cursor", "generic-agent-skills"]
EXPECTED_OPERATIONS = [
    "install-v1.0.0", "verify-v1.0.0", "rollback-v0.9.0", "verify-v0.9.0",
    "update-v1.0.0", "offline-rollback-v0.9.0", "offline-tamper-rejected",
    "uninstall", "subject-cache-cleanup", "transaction-residue-cleanup",
]


def digest(data: bytes) -> str:
    return "sha256:" + hashlib.sha256(data).hexdigest()


def canonical_digest(value: object) -> str:
    return digest(json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":")).encode())


def load(path: Path) -> dict:
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as error:
        raise SystemExit(f"invalid JSON {path}: {error}") from error


def require(condition: bool, message: str) -> None:
    if not condition:
        raise SystemExit(message)


def git_blob(root: Path, commit: str, relative: str) -> bytes:
    completed = subprocess.run(["git", "-C", str(root), "show", f"{commit}:{relative}"], stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    if completed.returncode != 0:
        raise SystemExit(f"fixed source blob unavailable: {commit}:{relative}")
    return completed.stdout


def verify(root: Path, bundle: Path, mode: str) -> None:
    contract = load(root / "contracts/distribution-boundary.v1.json")
    suite = load(root / "evals/distribution-boundary/cases.json")
    summary = load(bundle / "evidence/reports/summary.json")
    graph = load(bundle / "evidence/dependency-graph.json")
    closure = load(bundle / "evidence/scenarios/closure-plan.json")
    checkpoint = load(bundle / "inputs/source/source-checkpoint.json")

    require(contract.get("schema_version") == 1 and contract.get("id") == "signed-offline-lifecycle-001", "distribution contract identity drift")
    require(contract.get("scope") == "signed-fixture-artifact-real-cli-distribution-boundary", "distribution scope was widened")
    require(contract.get("adapters") == ADAPTERS, "adapter denominator drift")
    require(contract.get("required_operations") == EXPECTED_OPERATIONS, "operation denominator drift")
    boundary = contract.get("claim_boundary", {})
    require(boundary == {
        "operation_boundary": "verified", "github_release_fetch": "not-run", "vendor_agent_runtime": "not-run",
        "real_subject_package_distribution": "not-run", "subject_definitive": "not-asserted",
        "distribution_complete": False, "completion_effect": "none",
    }, "distribution claim boundary was promoted or reduced")
    require(contract.get("artifact_policy", {}).get("fixture_key_scope") == "fixture-e2e-only-not-production-release", "fixture signing key was presented as production")
    require([item.get("id") for item in suite.get("cases", [])] == [
        "fixed-public-commit-and-signed-index", "four-adapter-real-cli-lifecycle",
        "offline-cache-signature-and-digest", "rollback-preserves-last-verified-tree",
        "uninstall-removes-only-managed-resources", "evidence-dependency-binds-source-harness-runtime-profile",
        "fixture-operation-proof-does-not-promote-distribution-or-subject",
    ] and all(item.get("status") == "required" for item in suite["cases"]), "distribution eval baseline drift")

    commit = contract["source"]["commit"]
    require(checkpoint.get("commit") == commit and checkpoint.get("commit_signature") == "verified", "source checkpoint signature binding missing")
    require(checkpoint.get("release_channel") == "tracked-archive-no-github-release", "unverified release channel promotion")
    files = checkpoint.get("files", {})
    require(isinstance(files, dict) and len(files) == 5, "source file denominator drift")
    for relative, expected in sorted(files.items()):
        copied = bundle / "inputs/source" / relative
        require(copied.is_file(), f"source input missing: {relative}")
        actual = digest(copied.read_bytes())
        require(actual == expected, f"source input digest mismatch: {relative}")
        require(digest(git_blob(root, commit, relative)) == expected, f"source input is not the fixed commit blob: {relative}")
    if mode == "live":
        verified = subprocess.run(["git", "-C", str(root), "verify-commit", commit], stdout=subprocess.PIPE, stderr=subprocess.PIPE)
        require(verified.returncode == 0, "fixed distribution source commit signature did not verify")
        ancestor = subprocess.run(["git", "-C", str(root), "merge-base", "--is-ancestor", commit, contract["source"]["remote_ref"]])
        require(ancestor.returncode == 0, "fixed distribution source is not on the recorded remote ref")

    require((bundle / "inputs/harness/generator.py").read_bytes() == (root / "scripts/generate-distribution-boundary-evidence.py").read_bytes(), "retained generator differs from current harness")
    manifest = load(bundle / "inputs/harness/cli-source-manifest.json")
    require(isinstance(manifest.get("atlas_binary_digest"), str) and manifest["atlas_binary_digest"].startswith("sha256:"), "runtime binary digest missing")
    for item in manifest.get("files", []):
        path = root / item["path"]
        require(path.is_file() and digest(path.read_bytes()) == item["digest"], f"CLI source drift: {item.get('path')}")
    for relative in [
        "contracts/distribution-boundary.v1.json", "docs/INSTALL_TRANSACTION.md",
        "adapters/codex/adapter.json", "adapters/claude-code/adapter.json",
        "adapters/cursor/adapter.json", "adapters/generic-agent-skills/adapter.json",
    ]:
        require((bundle / "inputs/profile" / relative).read_bytes() == (root / relative).read_bytes(), f"distribution profile drift: {relative}")

    require(summary == {
        "schema_version": 1, "id": "signed-offline-lifecycle-001", "status": "pass",
        "scope": "signed-fixture-artifact-real-cli-distribution-boundary", "source_commit": commit,
        "observed_at": summary.get("observed_at"), "adapters": ADAPTERS, "adapter_passed": 4,
        "operations": EXPECTED_OPERATIONS, "actual_cli_processes": True, "offline_tamper_rejected": True,
        "cleanup_passed": True, "github_release_fetch": "not-run", "vendor_agent_runtime": "not-run",
        "real_subject_package_distribution": "not-run", "fixture_key_scope": "fixture-e2e-only-not-production-release",
        "subject_definitive": "not-asserted", "distribution_complete": False, "completion_effect": "none",
    }, "distribution summary was promoted or drifted")
    require(isinstance(summary["observed_at"], str) and summary["observed_at"].endswith("Z"), "run timestamp is not explicit UTC")

    required_run_operations = [
        "install-v1.0.0", "verify-v1.0.0", "rollback-v0.9.0", "verify-v0.9.0",
        "update-v1.0.0", "verify-updated-v1.0.0", "offline-rollback-v0.9.0",
        "offline-tamper-rejected", "verify-after-rejected-tamper", "uninstall",
    ]
    for adapter in ADAPTERS:
        report = load(bundle / f"evidence/reports/{adapter}.json")
        require(report.get("adapter") == adapter and report.get("verdict") == "pass", f"adapter report failed: {adapter}")
        require(report.get("execution") == "real-atlas-cli-process" and report.get("root_scope") == "repository-external-isolated-temporary-directory", f"adapter runtime boundary drift: {adapter}")
        require([item.get("id") for item in report.get("operations", [])] == required_run_operations, f"adapter operation evidence reduced: {adapter}")
        require(report.get("tampered_cache") == {"rejected": True, "installed_tree_retained": True, "network_fallback": "forbidden-by-offline-flag"}, f"offline tamper boundary drift: {adapter}")
        require(report.get("cleanup") == {
            "managed_tree_removed": True, "subject_cache_removed": True,
            "subject_transaction_residue_removed": True, "state_record_removed": True,
            "shared_state_lock_file": "retained-non-subject-resource",
        }, f"cleanup evidence drift: {adapter}")
        require(report.get("tree_digests", {}).get("v1.0.0", "").startswith("sha256:") and report.get("tree_digests", {}).get("v0.9.0", "").startswith("sha256:"), f"tree digest evidence missing: {adapter}")

    require(closure.get("baseline") == {"distribution_gap_zero": False, "subject_definitive": "not-asserted"}, "closure baseline promoted")
    require([item.get("id") for item in closure.get("completed_tranches", [])] == ["signed-offline-lifecycle-001"], "completed tranche drift")
    require(closure.get("rows") == [
        {"id": "public-release-fetch", "status": "not-run"},
        {"id": "real-subject-package-lifecycle", "status": "not-run"},
        {"id": "vendor-agent-runtime", "status": "not-run"},
    ], "remaining distribution gaps were hidden")

    require(graph.get("status") == "current" and graph.get("atlas_id") == "technology-atlas-skills-distribution-boundary", "distribution Evidence Dependency graph status drift")
    require(sorted(item.get("kind") for item in graph.get("inputs", [])) == ["harness", "profile", "runtime", "source"], "four Evidence Dependency input kinds are required")
    for item in graph.get("inputs", []):
        members = item.get("members", [])
        actual = canonical_digest([{"path": path, "digest": digest((bundle / path).read_bytes())} for path in sorted(members)])
        require(actual == item.get("current_digest") == item.get("baseline_digest"), f"Evidence Dependency input digest mismatch: {item.get('id')}")
    output_paths = []
    for item in graph.get("outputs", []):
        output_paths.append(item.get("path"))
        require(digest((bundle / item["path"]).read_bytes()) == item.get("digest"), f"Evidence output digest mismatch: {item.get('id')}")
        require(item.get("status") == "current" and item.get("run_id") == "signed-offline-lifecycle-run-001", f"Evidence output execution binding missing: {item.get('id')}")
    require(output_paths == graph.get("required_outputs"), "required Evidence set drift")
    require(len(graph.get("runs", [])) == 1 and graph["runs"][0].get("execution_kind") == "runtime" and graph["runs"][0].get("result") == "passed", "actual rerun binding missing")

    print("Distribution boundary Evidence検証済み: adapters=4 real-cli lifecycle=pass offline-tamper=reject cleanup=pass distribution-complete=false")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--bundle", type=Path, required=True)
    parser.add_argument("--mode", choices=("live", "tracked"), default="tracked")
    args = parser.parse_args()
    verify(args.root.resolve(), args.bundle.resolve(), args.mode)


if __name__ == "__main__":
    main()
