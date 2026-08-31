#!/usr/bin/env python3
"""Verify the installer filesystem-root safety contract."""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path


OPTIONS = ["skill-root", "state-root", "cache-dir"]
CASES = [
    "filesystem-root-is-rejected-as-skill-root", "filesystem-root-is-rejected-as-state-root",
    "filesystem-root-is-rejected-as-cache-directory", "root-rejection-precedes-index-state-cache-or-skill-mutation",
    "exact-shared-root-acceptance-is-retained-as-known-gap",
    "symlink-alias-root-acceptance-is-retained-as-known-gap",
    "root-safety-gap-does-not-promote-runtime-distribution-or-completion",
]
GAPS = ["exact-shared-root-accepted", "symlink-alias-root-accepted"]
CLOSURE = [
    "reject-equal-or-overlapping-roots-before-mutation", "canonicalize-existing-symlink-components",
    "path-specific-negative-fixtures", "regenerate-fixed-signed-offline-lifecycle", "evidence-dependency-gate",
]


def load(path: Path) -> dict:
    return json.loads(path.read_text(encoding="utf-8"))


def verify(root: Path) -> None:
    contract = load(root / "contracts/installer-root-safety-boundary.v1.json")
    schema = load(root / "schemas/installer-root-safety-boundary.v1.schema.json")
    suite = load(root / "evals/installer-root-safety-boundary/cases.json")
    required = ["schema_version", "id", "scope", "status", "implementation_path", "probe_path", "protected_root", "required_options", "required_failure", "required_non_mutation", "required_gap_observations", "closure_requirements", "claim_boundary"]
    if schema.get("additionalProperties") is not False or schema.get("required") != required:
        raise ValueError("schema denominator weakened")
    if contract.get("status") != "filesystem-root-rejected-overlap-gaps-reproduced-incomplete" or contract.get("required_options") != OPTIONS or contract.get("protected_root") != "filesystem-root":
        raise ValueError("root safety denominator changed")
    if contract.get("required_failure") != "reject-before-index-state-cache-or-skill-mutation" or contract.get("required_non_mutation") != ["isolated-home", "isolated-project", "installer-state", "artifact-cache"]:
        raise ValueError("root safety non-mutation boundary changed")
    if contract.get("required_gap_observations") != GAPS or contract.get("closure_requirements") != CLOSURE:
        raise ValueError("root overlap gap or closure requirement changed")
    if [item.get("id") for item in suite.get("cases", [])] != CASES or any(item.get("status") != "required" for item in suite["cases"]):
        raise ValueError("eval denominator changed")
    claim = contract.get("claim_boundary", {})
    expected = {
        "behavior_scope": "repository-external-real-cli-probe", "filesystem_root_rejected": True,
        "symlink_resolution": "known-gap-reproduced-incomplete", "path_overlap_detection": "known-gap-reproduced-incomplete",
        "source_fix_applied": False, "fixed_offline_evidence_refreshed": False, "vendor_agent_runtime": "not-run",
        "public_release_fetch": "not-run", "real_subject_package_distribution": "not-run", "authorization_effect": "none",
        "distribution_effect": "none", "completion_effect": "none", "distribution_complete": False,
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
        print(f"Installer root safety拒否: {error}", file=sys.stderr)
        return 1
    print("Installer root safety契約合格: filesystem-root=reject overlap-gaps=2 source-fix=false fixed-rerun=false effects=none")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
