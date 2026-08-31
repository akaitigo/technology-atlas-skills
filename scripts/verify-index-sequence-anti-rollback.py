#!/usr/bin/env python3
"""Verify the signed Package Index sequence anti-rollback boundary."""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path


CASES = [
    "lower-index-is-validly-signed-before-rejection",
    "persisted-highest-sequence-is-the-comparison-authority",
    "lower-sequence-is-rejected-before-skill-or-cache-mutation",
    "state-highest-sequence-and-install-records-remain-unchanged",
    "fixture-key-does-not-substitute-production-trust",
    "real-cli-probe-does-not-promote-release-runtime-distribution-or-completion",
]
ORDER = ["detached-signature-verifies", "persisted-highest-sequence-loads", "lower-sequence-rejected-before-operation"]
NON_MUTATION = ["skill-root", "cache-root", "state-highest-sequence", "install-records"]


def load(path: Path) -> dict:
    return json.loads(path.read_text(encoding="utf-8"))


def verify(root: Path) -> None:
    contract = load(root / "contracts/index-sequence-anti-rollback.v1.json")
    schema = load(root / "schemas/index-sequence-anti-rollback.v1.schema.json")
    suite = load(root / "evals/index-sequence-anti-rollback/cases.json")
    required = ["schema_version", "id", "scope", "status", "implementation_path", "fixture_builder_path", "probe_path", "current_sequence", "rejected_sequence", "required_order", "required_non_mutation", "fixture_key_scope", "claim_boundary"]
    if schema.get("additionalProperties") is not False or schema.get("required") != required:
        raise ValueError("schema denominator weakened")
    if contract.get("status") != "targeted-real-cli-current" or contract.get("current_sequence") != 15 or contract.get("rejected_sequence") != 14:
        raise ValueError("anti-rollback sequence boundary changed")
    if contract.get("required_order") != ORDER or contract.get("required_non_mutation") != NON_MUTATION:
        raise ValueError("anti-rollback order or non-mutation denominator changed")
    if contract.get("fixture_key_scope") != "fixture-e2e-only-not-production-trust":
        raise ValueError("fixture key scope promoted")
    if [item.get("id") for item in suite.get("cases", [])] != CASES or any(item.get("status") != "required" for item in suite["cases"]):
        raise ValueError("eval denominator changed")
    claim = contract.get("claim_boundary", {})
    if claim != {
        "actual_cli_process": True, "public_release_fetch": "not-run", "production_trust_store": "not-provided",
        "real_subject_package_distribution": "not-run", "vendor_agent_runtime": "not-run",
        "authorization_effect": "none", "distribution_effect": "none", "completion_effect": "none",
        "distribution_complete": False,
    }:
        raise ValueError("claim boundary promoted")
    implementation = (root / contract["implementation_path"]).read_text(encoding="utf-8")
    fixture_source = (root / contract["fixture_builder_path"]).read_text(encoding="utf-8")
    probe_source = (root / contract["probe_path"]).read_text(encoding="utf-8")
    for token in ["state.HighestIndexSequence > index.Sequence", "署名済みIndexのRollbackを拒否しました"]:
        if token not in implementation:
            raise ValueError(f"anti-rollback implementation binding missing: {token}")
    for token in ["ed25519.Sign(privateKey, indexData)", "fixture-release-key-v1", "if *sequence >= index.Sequence"]:
        if token not in fixture_source:
            raise ValueError(f"anti-rollback fixture builder binding missing: {token}")
    for token in ["skills list", "highest_index_sequence", "署名済みIndexのRollbackを拒否しました", "mutation=none"]:
        if token not in probe_source:
            raise ValueError(f"anti-rollback real CLI probe binding missing: {token}")


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parents[1])
    args = parser.parse_args()
    try:
        verify(args.root.resolve())
    except (OSError, KeyError, TypeError, ValueError, json.JSONDecodeError) as error:
        print(f"Index sequence anti-rollback拒否: {error}", file=sys.stderr)
        return 1
    print("Index sequence anti-rollback契約合格: real-cli signed lower sequence=reject non-mutation=4 fixture-scope effects=none")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
