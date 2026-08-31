#!/usr/bin/env python3
"""Fail-closed verifier for the static four-adapter lifecycle contract."""

from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path
from typing import Any


ADAPTERS = ["codex", "claude-code", "cursor", "generic-agent-skills"]
OPERATIONS = ["list", "install-subject", "install-all", "install-target-selection", "update", "verify", "rollback", "uninstall"]
SAFETY = [
    "explicit-approval-before-mutation",
    "atomic-install-per-subject",
    "unmanaged-conflict-fail-closed",
    "modified-managed-tree-fail-closed",
    "offline-network-fallback-forbidden",
    "rollback-retains-last-verified-tree-on-failure",
    "uninstall-preserves-unmanaged-content",
    "transaction-residue-cleanup",
]
CASES = [
    "all-four-adapter-manifests-satisfy-schema",
    "source-and-packaged-adapter-manifests-remain-identical",
    "all-required-cli-operations-remain-present",
    "all-safety-invariants-remain-required",
    "generic-user-install-remains-explicit-root-only",
    "cursor-compatibility-paths-remain-conflict-inputs",
    "skill-manifest-cannot-grant-host-authorization",
    "offline-and-live-substitutions-remain-forbidden",
    "vendor-runtime-and-real-distribution-remain-not-run",
    "contract-pass-has-no-authorization-distribution-or-completion-effect",
]
ROOT_REQUIRED = [
    "schema_version", "id", "display_name", "support_level", "discovery", "ui_metadata",
    "invocation", "tool_mapping", "sandbox", "resource_support", "portable_exclusions", "verification",
]


def fail(message: str) -> None:
    raise ValueError(message)


def load(path: Path) -> Any:
    with path.open(encoding="utf-8") as handle:
        return json.load(handle)


def type_matches(value: Any, expected: str) -> bool:
    return {
        "object": isinstance(value, dict),
        "array": isinstance(value, list),
        "string": isinstance(value, str),
        "null": value is None,
        "boolean": isinstance(value, bool),
        "integer": isinstance(value, int) and not isinstance(value, bool),
    }.get(expected, False)


def validate_schema(value: Any, schema: dict[str, Any], root_schema: dict[str, Any], location: str) -> None:
    if "$ref" in schema:
        prefix = "#/$defs/"
        reference = schema["$ref"]
        if not reference.startswith(prefix):
            fail(f"unsupported schema reference at {location}: {reference}")
        schema = root_schema["$defs"][reference[len(prefix):]]
    expected_type = schema.get("type")
    if expected_type is not None:
        candidates = expected_type if isinstance(expected_type, list) else [expected_type]
        if not any(type_matches(value, candidate) for candidate in candidates):
            fail(f"schema type mismatch at {location}")
    if "const" in schema and value != schema["const"]:
        fail(f"schema const mismatch at {location}")
    if "enum" in schema and value not in schema["enum"]:
        fail(f"schema enum mismatch at {location}")
    if isinstance(value, str):
        if len(value) < schema.get("minLength", 0):
            fail(f"schema minLength mismatch at {location}")
        if "pattern" in schema and re.search(schema["pattern"], value) is None:
            fail(f"schema pattern mismatch at {location}")
    if isinstance(value, list):
        if len(value) < schema.get("minItems", 0):
            fail(f"schema minItems mismatch at {location}")
        if schema.get("uniqueItems") and len({json.dumps(item, sort_keys=True) for item in value}) != len(value):
            fail(f"schema uniqueItems mismatch at {location}")
        if "items" in schema:
            for index, item in enumerate(value):
                validate_schema(item, schema["items"], root_schema, f"{location}[{index}]")
    if isinstance(value, dict):
        required = schema.get("required", [])
        missing = [key for key in required if key not in value]
        if missing:
            fail(f"schema required field missing at {location}: {','.join(missing)}")
        properties = schema.get("properties", {})
        if schema.get("additionalProperties") is False:
            extra = sorted(set(value) - set(properties))
            if extra:
                fail(f"schema additional property at {location}: {','.join(extra)}")
        for key, subschema in properties.items():
            if key in value:
                validate_schema(value[key], subschema, root_schema, f"{location}.{key}")


def verify_schema_is_fail_closed(schema: dict[str, Any]) -> None:
    if schema.get("$schema") != "https://json-schema.org/draft/2020-12/schema":
        fail("adapter schema draft is not fixed")
    if schema.get("additionalProperties") is not False or schema.get("required") != ROOT_REQUIRED:
        fail("adapter schema root denominator was weakened")
    properties = schema.get("properties", {})
    if properties.get("id", {}).get("enum") != ADAPTERS:
        fail("adapter schema id denominator changed")
    if properties.get("schema_version", {}).get("const") != 1:
        fail("adapter schema version is not fixed")
    discovery = properties.get("discovery", {})
    expected_discovery = ["preferred_project_path", "project_paths", "preferred_user_path", "user_paths", "requires_explicit_root", "notes_ja"]
    if discovery.get("additionalProperties") is not False or discovery.get("required") != expected_discovery:
        fail("adapter discovery schema was weakened")
    if properties.get("verification", {}).get("required") != ["required_checks"]:
        fail("adapter verification denominator was weakened")
    if properties.get("resource_support", {}).get("properties", {}).get("skill_md", {}).get("const") != "supported":
        fail("SKILL.md support was made optional")


def safe_install_path(value: str) -> bool:
    return "{skill_id}" in value and not value.startswith("/") and ".." not in Path(value).parts


def verify(root: Path) -> None:
    contract = load(root / "contracts/adapter-lifecycle-parity.v1.json")
    schema = load(root / contract["adapter_schema_path"])
    suite = load(root / "evals/adapter-lifecycle-parity/cases.json")
    verify_schema_is_fail_closed(schema)

    if contract.get("schema_version") != 1 or contract.get("scope") != "static-distribution-contract-only":
        fail("adapter lifecycle contract identity is invalid")
    if contract.get("required_cli_operations") != OPERATIONS or contract.get("required_safety_invariants") != SAFETY:
        fail("adapter lifecycle operation or safety denominator changed")
    entries = contract.get("adapters", [])
    if [entry.get("id") for entry in entries] != ADAPTERS:
        fail("adapter denominator changed")
    cases = suite.get("cases", [])
    if [case.get("id") for case in cases] != CASES or any(case.get("status") != "required" for case in cases):
        fail("adapter lifecycle eval was removed, aggregated, skipped, disabled, or made optional")

    manifests: dict[str, dict[str, Any]] = {}
    for entry in entries:
        adapter_id = entry["id"]
        source_path = root / entry["manifest_path"]
        packaged_path = root / entry["packaged_manifest_path"]
        source_bytes = source_path.read_bytes()
        if source_bytes != packaged_path.read_bytes():
            fail(f"source/package adapter manifest drift: {adapter_id}")
        manifest = json.loads(source_bytes)
        validate_schema(manifest, schema, schema, adapter_id)
        if manifest["id"] != adapter_id or manifest["support_level"] != entry["support_level"]:
            fail(f"adapter identity/support drift: {adapter_id}")
        discovery = manifest["discovery"]
        if discovery["preferred_project_path"] != entry["preferred_project_path"] or discovery["requires_explicit_root"] != entry["requires_explicit_root"]:
            fail(f"adapter discovery contract drift: {adapter_id}")
        all_paths = discovery["project_paths"] + discovery["user_paths"] + discovery.get("compatibility_paths", [])
        if not all(safe_install_path(path) for path in all_paths):
            fail(f"unsafe or unscoped adapter install path: {adapter_id}")
        manifests[adapter_id] = manifest

    generic = manifests["generic-agent-skills"]
    if generic["discovery"]["preferred_user_path"] is not None or generic["discovery"]["user_paths"] or not generic["discovery"]["requires_explicit_root"]:
        fail("generic adapter user install must remain explicit-root only")
    cursor = manifests["cursor"]
    if not cursor["discovery"].get("compatibility_paths") or "detect-compatibility-path-conflict" not in cursor["verification"]["required_checks"]:
        fail("Cursor compatibility paths are not fail-closed conflict inputs")
    for adapter_id in ["codex", "cursor", "generic-agent-skills"]:
        if manifests[adapter_id]["sandbox"]["skill_can_grant_permissions"] != "never":
            fail(f"adapter manifest claims host permission grant: {adapter_id}")
    claude = manifests["claude-code"]["sandbox"]
    if claude["skill_can_grant_permissions"] != "conditional" or claude["preapproved_tool_field"] != "allowed-tools" or "迂回しない" not in "".join(claude["notes_ja"]):
        fail("Claude allowed-tools boundary no longer preserves host policy")

    substitutions = contract.get("substitution_policy", {})
    if set(substitutions.values()) != {"forbidden"} or set(substitutions) != {
        "fixture_key_for_production_trust", "tracked_archive_for_public_release",
        "local_cache_for_public_release", "synthetic_receipt_for_live_distribution",
    }:
        fail("live distribution substitution policy was weakened")
    claim = contract.get("claim_boundary", {})
    if claim != {
        "schema_and_static_contract": "verified",
        "actual_fixture_cli_lifecycle": "separate-evidence-only",
        "public_release_fetch": "not-run",
        "real_subject_package_distribution": "not-run",
        "vendor_agent_runtime": "not-run",
        "subject_definitive": "not-asserted",
        "authorization_effect": "none",
        "distribution_effect": "none",
        "completion_effect": "none",
        "distribution_complete": False,
    }:
        fail("adapter contract claim boundary was promoted")

    cli = (root / contract["cli_implementation_path"]).read_text(encoding="utf-8")
    manager = (root / contract["manager_implementation_path"]).read_text(encoding="utf-8")
    cli_tokens = ['case "list"', 'case "install"', 'case "update"', 'case "verify"', 'case "rollback"', 'case "uninstall"', '"target"', 'InstallAll()']
    manager_tokens = ["ErrApprovalRequired", "withStateLock", "unmanaged-existing-skill", "managed-skill-modified", "os.Rename", "cleanupSubject"]
    if any(token not in cli for token in cli_tokens) or any(token not in manager for token in manager_tokens):
        fail("CLI lifecycle or transaction safety implementation binding is missing")


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parents[1])
    args = parser.parse_args()
    try:
        verify(args.root.resolve())
    except (OSError, KeyError, TypeError, ValueError, json.JSONDecodeError) as error:
        print(f"Adapter lifecycle parity拒否: {error}", file=sys.stderr)
        return 1
    print("Adapter lifecycle parity合格: 4 manifest/schema/CLI分母を固定、実Vendor/Release/Subject配布はnot-run、効果none")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
