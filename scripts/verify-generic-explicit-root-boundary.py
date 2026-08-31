#!/usr/bin/env python3
"""Verify the generic Agent Skills explicit-root runtime contract."""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path


ADAPTERS = ["codex", "claude-code", "cursor", "generic-agent-skills"]
COMMANDS = ["list", "install-subject", "install-all", "update", "verify", "rollback", "uninstall"]
CASES = [
    "generic-list-requires-explicit-root", "generic-install-subject-requires-explicit-root",
    "generic-install-all-requires-explicit-root", "generic-update-requires-explicit-root",
    "generic-verify-requires-explicit-root", "generic-rollback-requires-explicit-root",
    "generic-uninstall-requires-explicit-root", "generic-root-rejection-precedes-home-state-cache-or-project-mutation",
    "generic-root-probe-has-no-authorization-distribution-or-completion-effect",
]


def load(path: Path) -> dict:
    return json.loads(path.read_text(encoding="utf-8"))


def verify(root: Path) -> None:
    contract = load(root / "contracts/generic-explicit-root-boundary.v1.json")
    schema = load(root / "schemas/generic-explicit-root-boundary.v1.schema.json")
    suite = load(root / "evals/generic-explicit-root-boundary/cases.json")
    manifest = load(root / "adapters/generic-agent-skills/adapter.json")
    required = ["schema_version", "id", "scope", "status", "target", "adapter_denominator", "manifest_path", "implementation_path", "probe_path", "required_commands", "required_failure", "required_non_mutation", "claim_boundary"]
    if schema.get("additionalProperties") is not False or schema.get("required") != required:
        raise ValueError("schema denominator weakened")
    if contract.get("status") != "current-safety-only" or contract.get("adapter_denominator") != ADAPTERS or contract.get("required_commands") != COMMANDS:
        raise ValueError("contract denominator changed")
    if contract.get("required_failure") != "explicit-skill-root-required-before-index-state-cache-or-skill-mutation" or contract.get("required_non_mutation") != ["home-skill-tree", "project-skill-tree", "installer-state", "artifact-cache"]:
        raise ValueError("fail-closed or non-mutation boundary changed")
    if [item.get("id") for item in suite.get("cases", [])] != CASES or any(item.get("status") != "required" for item in suite["cases"]):
        raise ValueError("eval denominator changed")
    discovery = manifest.get("discovery", {})
    if manifest.get("id") != "generic-agent-skills" or discovery.get("requires_explicit_root") is not True or discovery.get("preferred_user_path") is not None or discovery.get("user_paths") != []:
        raise ValueError("generic adapter explicit-root manifest boundary changed")
    claim = contract.get("claim_boundary", {})
    expected = {
        "behavior_scope": "repository-external-real-cli-probe", "generic_explicit_root_enforced": True,
        "vendor_agent_runtime": "not-run", "public_release_fetch": "not-run", "real_subject_package_distribution": "not-run",
        "authorization_effect": "none", "distribution_effect": "none", "completion_effect": "none", "distribution_complete": False,
    }
    if claim != expected:
        raise ValueError("claim boundary promoted")


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    args = parser.parse_args()
    try:
        verify(args.root.resolve())
    except (OSError, KeyError, TypeError, ValueError, json.JSONDecodeError) as error:
        print(f"Generic explicit-root境界拒否: {error}", file=sys.stderr)
        return 1
    print("Generic explicit-root契約合格: commands=7 explicit-root=true non-mutation=4 effects=none")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
