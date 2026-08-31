#!/usr/bin/env python3
"""Verify the uninstall cleanup isolation contract without widening its claims."""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path


ADAPTERS = ["codex", "claude-code", "cursor", "generic-agent-skills"]
CASES = [
    "selected-subject-cache-is-removed",
    "selected-subject-transaction-residue-is-removed",
    "other-subject-cache-is-preserved",
    "other-subject-transaction-residue-is-preserved",
    "unrelated-user-files-are-preserved",
    "shared-state-lock-is-preserved",
    "cleanup-contract-applies-to-all-four-adapters",
    "real-cli-probe-has-no-authorization-distribution-or-completion-effect",
]
SELECTORS = [
    "cache:{subject}@",
    "skill:.atlas-staging-{subject}-",
    "skill-or-state:.package-work-{subject}-",
    "skill-or-state:.atlas-transaction-{subject}",
    "skill-or-state:.atlas-uninstall-{subject}",
]
REMOVED = [
    "selected-subject-cache-artifacts",
    "selected-subject-staging-directories",
    "selected-subject-package-work-directories",
    "selected-subject-transaction-directory",
    "selected-subject-uninstall-directory",
]
PRESERVED = [
    "other-subject-cache-artifacts",
    "other-subject-transaction-residue",
    "unrelated-user-cache-files",
    "unrelated-user-skill-files",
    "unrelated-user-state-files",
    "shared-state-lock",
]


def load(path: Path) -> dict:
    return json.loads(path.read_text(encoding="utf-8"))


def fail(message: str) -> None:
    raise ValueError(message)


def verify(root: Path) -> None:
    schema = load(root / "schemas/uninstall-cleanup-isolation.v1.schema.json")
    contract = load(root / "contracts/uninstall-cleanup-isolation.v1.json")
    suite = load(root / "evals/uninstall-cleanup-isolation/cases.json")
    required = [
        "schema_version", "id", "scope", "adapters", "implementation_path", "behavior_test_path",
        "subject_cleanup_selectors", "required_removed_resources", "required_preserved_resources", "claim_boundary",
    ]
    if schema.get("additionalProperties") is not False or schema.get("required") != required:
        fail("cleanup schema denominator weakened")
    if contract.get("schema_version") != 1 or contract.get("id") != "four-adapter-uninstall-cleanup-isolation-001" or contract.get("scope") != "targeted-filesystem-safety-contract-and-real-cli-probe":
        fail("cleanup contract identity drift")
    if contract.get("adapters") != ADAPTERS or contract.get("subject_cleanup_selectors") != SELECTORS:
        fail("adapter or cleanup selector denominator drift")
    if contract.get("required_removed_resources") != REMOVED or contract.get("required_preserved_resources") != PRESERVED:
        fail("cleanup remove/preserve denominator drift")
    if [item.get("id") for item in suite.get("cases", [])] != CASES or any(item.get("status") != "required" for item in suite["cases"]):
        fail("cleanup Eval removed, aggregated, skipped, disabled, or made optional")
    claim = contract.get("claim_boundary", {})
    if claim != {
        "behavior_scope": "repository-external-real-cli-probe",
        "public_release_fetch": "not-run",
        "real_subject_package_distribution": "not-run",
        "vendor_agent_runtime": "not-run",
        "subject_definitive": "not-asserted",
        "authorization_effect": "none",
        "distribution_effect": "none",
        "completion_effect": "none",
        "distribution_complete": False,
    }:
        fail("cleanup behavior proof was promoted")
    implementation = (root / contract["implementation_path"]).read_text(encoding="utf-8")
    behavior_test = (root / contract["behavior_test_path"]).read_text(encoding="utf-8")
    implementation_tokens = ['subject+"@"', '".atlas-staging-"+subject+"-"', '".package-work-"+subject+"-"', '".atlas-transaction-"+subject', '".atlas-uninstall-"+subject']
    if any(token not in implementation for token in implementation_tokens):
        fail("cleanup implementation selector binding missing")
    probe_tokens = ["ADAPTERS =", '"real-atlas-cli-process"', '"network_accessed": False', '"install"', '"uninstall"', ".atlas-state.lock"]
    if any(token not in behavior_test for token in probe_tokens):
        fail("cleanup real CLI probe binding missing")


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parents[1])
    args = parser.parse_args()
    try:
        verify(args.root.resolve())
    except (OSError, KeyError, TypeError, ValueError, json.JSONDecodeError) as error:
        print(f"Uninstall cleanup isolation拒否: {error}", file=sys.stderr)
        return 1
    print("Uninstall cleanup isolation契約合格: 対象SubjectのみCleanup、他Subject／利用者Resource保持、効果none")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
