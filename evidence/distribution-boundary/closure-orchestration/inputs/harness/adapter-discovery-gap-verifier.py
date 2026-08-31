#!/usr/bin/env python3
"""Verify that the Cursor project compatibility conflict gap remains visible."""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path


ADAPTERS = ["codex", "claude-code", "cursor", "generic-agent-skills"]
IMPLEMENTED = [".agents/skills/{skill_id}", ".cursor/skills/{skill_id}"]
MISSING = [".claude/skills/{skill_id}", ".codex/skills/{skill_id}"]
REMEDIATION = [
    "add-both-cursor-project-compatibility-roots-to-conflict-scan",
    "run-real-cli-negative-for-each-compatibility-root",
    "refresh-fixed-offline-distribution-evidence-after-source-change",
    "rerun-core-evidence-dependency-gate",
]
CASES = [
    "all-four-adapters-remain-in-compatibility-denominator",
    "cursor-manifest-declares-project-claude-compatibility-path",
    "cursor-manifest-declares-project-codex-compatibility-path",
    "real-cli-reproduces-missing-project-claude-conflict",
    "real-cli-reproduces-missing-project-codex-conflict",
    "existing-project-skill-remains-byte-preserved",
    "source-fix-requires-fixed-offline-evidence-refresh",
    "known-gap-cannot-promote-compatibility-distribution-or-completion",
]


def load(path: Path) -> dict:
    return json.loads(path.read_text(encoding="utf-8"))


def fail(message: str) -> None:
    raise ValueError(message)


def verify(root: Path) -> None:
    schema = load(root / "schemas/adapter-discovery-conflict-gap.v1.schema.json")
    contract = load(root / "contracts/adapter-discovery-conflict-gap.v1.json")
    suite = load(root / "evals/adapter-discovery-conflict-gap/cases.json")
    required = ["schema_version", "id", "scope", "status", "adapters", "cursor_manifest_path", "implementation_path", "probe_path", "implemented_project_conflict_paths", "missing_required_project_conflict_paths", "required_remediation", "claim_boundary"]
    if schema.get("additionalProperties") is not False or schema.get("required") != required:
        fail("adapter discovery gap schema denominator weakened")
    if contract.get("id") != "adapter-discovery-conflict-coverage-gap-001" or contract.get("scope") != "known-gap-reproduction-not-compatibility-pass" or contract.get("status") != "incomplete-known-gap-reproduced":
        fail("adapter discovery gap identity or status drift")
    if contract.get("adapters") != ADAPTERS or contract.get("implemented_project_conflict_paths") != IMPLEMENTED or contract.get("missing_required_project_conflict_paths") != MISSING or contract.get("required_remediation") != REMEDIATION:
        fail("adapter discovery gap denominator hidden or rewritten")
    if [item.get("id") for item in suite.get("cases", [])] != CASES or any(item.get("status") != "required" for item in suite["cases"]):
        fail("adapter discovery gap Eval removed, aggregated, skipped, disabled, or optionalized")
    manifest = load(root / contract["cursor_manifest_path"])
    compatibility = manifest.get("discovery", {}).get("compatibility_paths", [])
    if any(path not in compatibility for path in MISSING):
        fail("Cursor manifest compatibility denominator was reduced")
    implementation = (root / contract["implementation_path"]).read_text(encoding="utf-8")
    if 'filepath.Join(directory, ".agents", "skills")' not in implementation or 'filepath.Join(directory, ".cursor", "skills")' not in implementation:
        fail("implemented Cursor project conflict roots drift")
    probe = (root / contract["probe_path"]).read_text(encoding="utf-8")
    if any(token not in probe for token in ["MISSING_PROJECT_ROOTS", '"install"', '"uninstall"', "known gap no longer reproduced", "compatibility/distribution/completion=false"]):
        fail("known-gap real CLI probe binding missing")
    claim = contract.get("claim_boundary", {})
    if claim != {"probe_scope": "repository-external-real-cli-known-gap-reproduction", "adapter_compatibility_complete": False, "public_release_fetch": "not-run", "real_subject_package_distribution": "not-run", "vendor_agent_runtime": "not-run", "authorization_effect": "none", "distribution_effect": "none", "completion_effect": "none", "distribution_complete": False}:
        fail("known adapter gap was promoted")


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parents[1])
    args = parser.parse_args()
    try:
        verify(args.root.resolve())
    except (OSError, KeyError, TypeError, ValueError, json.JSONDecodeError) as error:
        print(f"Adapter discovery conflict Gap拒否: {error}", file=sys.stderr)
        return 1
    print("Adapter discovery conflict Gap契約合格: Cursor project互換Path 2件を未実装Gapとして保持、効果none")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
