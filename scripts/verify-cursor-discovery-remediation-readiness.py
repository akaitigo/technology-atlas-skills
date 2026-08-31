#!/usr/bin/env python3
"""Verify the pre-change Cursor discovery remediation and stale-Evidence boundary."""

from __future__ import annotations

import argparse
import hashlib
import json
import sys
from pathlib import Path


REQUIRED = [".agents/skills/{skill_id}", ".cursor/skills/{skill_id}", ".claude/skills/{skill_id}", ".codex/skills/{skill_id}"]
IMPLEMENTED = REQUIRED[:2]
PENDING = REQUIRED[2:]
CASES = ["current-conflict-source-digest-is-pinned", "both-cursor-project-compatibility-paths-remain-pending", "fixed-offline-graph-is-current-only-for-pre-fix-source", "source-change-makes-fixed-offline-evidence-stale", "atomic-closure-requires-real-cli-rerun-and-core-gate", "readiness-does-not-promote-compatibility-distribution-or-completion"]
SEQUENCE = ["add-both-cursor-project-compatibility-roots-to-conflict-scan", "run-real-cli-negative-for-each-compatibility-root", "build-real-cli-from-current-source", "regenerate-fixed-offline-distribution-evidence", "run-core-evidence-dependency-gate"]


def load(path: Path) -> dict:
    return json.loads(path.read_text(encoding="utf-8"))


def digest(path: Path) -> str:
    return "sha256:" + hashlib.sha256(path.read_bytes()).hexdigest()


def verify(root: Path) -> None:
    contract = load(root / "contracts/cursor-discovery-remediation-readiness.v1.json")
    schema = load(root / "schemas/cursor-discovery-remediation-readiness.v1.schema.json")
    suite = load(root / "evals/cursor-discovery-remediation-readiness/cases.json")
    expected_required = ["schema_version", "id", "scope", "status", "current_source", "affected_evidence", "required_project_conflict_paths", "implemented_project_conflict_paths", "pending_project_conflict_paths", "atomic_closure_sequence", "heavy_rerun", "claim_boundary"]
    if schema.get("additionalProperties") is not False or schema.get("required") != expected_required:
        raise ValueError("readiness schema denominator weakened")
    if contract.get("status") != "heavy-rerun-required-before-gap-closure" or contract.get("required_project_conflict_paths") != REQUIRED or contract.get("implemented_project_conflict_paths") != IMPLEMENTED or contract.get("pending_project_conflict_paths") != PENDING:
        raise ValueError("Cursor discovery gap denominator changed")
    if [item.get("id") for item in suite.get("cases", [])] != CASES or any(item.get("status") != "required" for item in suite["cases"]):
        raise ValueError("readiness Eval denominator changed")
    source, evidence = contract["current_source"], contract["affected_evidence"]
    if source != {"path": "internal/skills/conflicts.go", "digest": digest(root / "internal/skills/conflicts.go"), "state": "project-compatibility-paths-missing"}:
        raise ValueError("current conflict source binding stale")
    if evidence != {"path": "evidence/distribution-boundary/signed-offline-lifecycle/evidence/dependency-graph.json", "digest": digest(root / "evidence/distribution-boundary/signed-offline-lifecycle/evidence/dependency-graph.json"), "current_state": "current-for-pre-fix-source", "state_after_source_change": "stale-rerun-required"}:
        raise ValueError("affected fixed-offline Evidence binding stale")
    if contract.get("atomic_closure_sequence") != SEQUENCE:
        raise ValueError("atomic closure sequence weakened")
    rerun = contract.get("heavy_rerun", {})
    if rerun.get("status") != "prohibited-current-session-not-run" or rerun.get("minimum_free_disk") != "2GiB" or rerun.get("docker_required") is not False or len(rerun.get("commands", [])) != 3 or len(rerun.get("expected_artifacts", [])) != 6 or "--refresh-existing" not in rerun["commands"][1]:
        raise ValueError("heavy rerun boundary changed")
    expected_claim = {"source_fix_applied": False, "fixed_offline_evidence_refreshed": False, "adapter_compatibility_complete": False, "public_release_fetch": "not-run", "production_trust_store": "not-provided", "real_subject_package_distribution": "not-run", "vendor_agent_runtime": "not-run", "authorization_effect": "none", "distribution_effect": "none", "completion_effect": "none", "distribution_complete": False}
    if contract.get("claim_boundary") != expected_claim:
        raise ValueError("readiness claim promoted")


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    args = parser.parse_args()
    try:
        verify(args.root.resolve())
    except (OSError, KeyError, TypeError, ValueError, json.JSONDecodeError) as error:
        print(f"Cursor discovery remediation readiness拒否: {error}", file=sys.stderr)
        return 1
    print("Cursor discovery remediation readiness合格: pending paths=2 source-fix=false fixed-offline-rerun=not-run effects=none")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
