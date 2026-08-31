#!/usr/bin/env python3
"""Verify the Offline Cache miss runtime contract and fail-closed source path."""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path


ADAPTERS = ["codex", "claude-code", "cursor", "generic-agent-skills"]
CASES = [
    "codex-offline-empty-cache-rejected", "claude-code-offline-empty-cache-rejected",
    "cursor-offline-empty-cache-rejected", "generic-agent-skills-offline-empty-cache-rejected",
    "offline-cache-miss-precedes-source-or-network-fetch",
    "offline-cache-miss-preserves-skill-state-and-cache-content",
    "offline-cache-miss-probe-has-no-authorization-distribution-or-completion-effect",
]


def load(path: Path) -> dict:
    return json.loads(path.read_text(encoding="utf-8"))


def verify(root: Path) -> None:
    contract = load(root / "contracts/offline-cache-miss-boundary.v1.json")
    schema = load(root / "schemas/offline-cache-miss-boundary.v1.schema.json")
    suite = load(root / "evals/offline-cache-miss-boundary/cases.json")
    required = ["schema_version", "id", "scope", "status", "adapter_denominator", "implementation_path", "probe_path", "required_operation", "required_failure", "required_non_mutation", "claim_boundary"]
    if schema.get("additionalProperties") is not False or schema.get("required") != required:
        raise ValueError("schema denominator weakened")
    if contract.get("status") != "current-safety-only" or contract.get("adapter_denominator") != ADAPTERS:
        raise ValueError("adapter denominator changed")
    if contract.get("required_operation") != "install-subject-offline-empty-cache" or contract.get("required_failure") != "offline-cache-miss-before-source-or-network-fetch":
        raise ValueError("fail-closed operation changed")
    if contract.get("required_non_mutation") != ["managed-skill-tree", "installer-state-record", "artifact-cache-content"]:
        raise ValueError("non-mutation denominator changed")
    if [item.get("id") for item in suite.get("cases", [])] != CASES or any(item.get("status") != "required" for item in suite["cases"]):
        raise ValueError("eval denominator changed")
    implementation = (root / contract["implementation_path"]).read_text(encoding="utf-8")
    miss = 'if offline {\n\t\treturn "", fmt.Errorf("Offline CacheにArtifactがありません: %s@%s", entry.Subject, entry.Version)\n\t}'
    if miss not in implementation or implementation.index(miss) > implementation.index("temp, err := os.CreateTemp") or implementation.index(miss) > implementation.index("fetchArtifact(indexPath"):
        raise ValueError("offline cache miss no longer returns before Source fetch")
    expected_claim = {
        "behavior_scope": "repository-external-real-cli-probe", "offline_cache_miss_rejected": True,
        "source_fallback": "forbidden-not-attempted", "network_accessed": False,
        "vendor_agent_runtime": "not-run", "public_release_fetch": "not-run", "real_subject_package_distribution": "not-run",
        "authorization_effect": "none", "distribution_effect": "none", "completion_effect": "none", "distribution_complete": False,
    }
    if contract.get("claim_boundary") != expected_claim:
        raise ValueError("claim boundary promoted")


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    args = parser.parse_args()
    try:
        verify(args.root.resolve())
    except (OSError, KeyError, TypeError, ValueError, json.JSONDecodeError) as error:
        print(f"Offline Cache miss境界拒否: {error}", file=sys.stderr)
        return 1
    print("Offline Cache miss契約合格: adapters=4 fail-before-fetch=true non-mutation=3 effects=none")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
