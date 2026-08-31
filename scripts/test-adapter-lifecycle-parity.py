#!/usr/bin/env python3
"""Negative fixtures for adapter lifecycle contract parity."""

from __future__ import annotations

import json
import shutil
import subprocess
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
VERIFIER = ROOT / "scripts/verify-adapter-lifecycle-parity.py"


def write_json(path: Path, value: object) -> None:
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


def isolated_root() -> Path:
    target = Path(tempfile.mkdtemp(prefix="atlas-adapter-parity-"))
    for directory in ["schemas", "contracts", "evals/adapter-lifecycle-parity", "adapters", "packages/fixture-routing/v1.0.0/adapters", "cmd/atlas", "internal/skills"]:
        (target / directory).mkdir(parents=True, exist_ok=True)
    files = [
        "schemas/adapter-manifest.v1.schema.json",
        "contracts/adapter-lifecycle-parity.v1.json",
        "evals/adapter-lifecycle-parity/cases.json",
        "cmd/atlas/main.go",
        "internal/skills/manager.go",
    ]
    for adapter in ["codex", "claude-code", "cursor", "generic-agent-skills"]:
        files.extend([f"adapters/{adapter}/adapter.json", f"packages/fixture-routing/v1.0.0/adapters/{adapter}/adapter.json"])
    for relative in files:
        destination = target / relative
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(ROOT / relative, destination)
    return target


def mutate_json(root: Path, relative: str, mutation) -> None:
    path = root / relative
    value = json.loads(path.read_text(encoding="utf-8"))
    mutation(value)
    write_json(path, value)


def mutate_adapter_pair(root: Path, adapter: str, mutation) -> None:
    mutate_json(root, f"adapters/{adapter}/adapter.json", mutation)
    mutate_json(root, f"packages/fixture-routing/v1.0.0/adapters/{adapter}/adapter.json", mutation)


def rejected(name: str, mutation) -> None:
    root = isolated_root()
    try:
        mutation(root)
        completed = subprocess.run(["python3", str(VERIFIER), "--root", str(root)], text=True, capture_output=True)
        if completed.returncode == 0:
            raise AssertionError(f"negative fixture accepted: {name}")
    finally:
        shutil.rmtree(root)


def main() -> None:
    rejected("schema-required-field-removal", lambda root: mutate_json(root, "schemas/adapter-manifest.v1.schema.json", lambda value: value["required"].remove("sandbox")))
    rejected("adapter-denominator-removal", lambda root: mutate_json(root, "contracts/adapter-lifecycle-parity.v1.json", lambda value: value["adapters"].pop()))
    rejected("packaged-manifest-drift", lambda root: mutate_json(root, "packages/fixture-routing/v1.0.0/adapters/codex/adapter.json", lambda value: value.update({"display_name": "drift"})))
    rejected("operation-optionalization", lambda root: mutate_json(root, "contracts/adapter-lifecycle-parity.v1.json", lambda value: value["required_cli_operations"].remove("rollback")))
    rejected("unsafe-install-root", lambda root: mutate_adapter_pair(root, "claude-code", lambda value: value["discovery"].update({"preferred_project_path": "/tmp/{skill_id}"})))
    rejected("generic-implicit-user-root", lambda root: mutate_adapter_pair(root, "generic-agent-skills", lambda value: value["discovery"].update({"requires_explicit_root": False})))
    rejected("cursor-conflict-check-removal", lambda root: mutate_adapter_pair(root, "cursor", lambda value: value["verification"]["required_checks"].remove("detect-compatibility-path-conflict")))
    rejected("host-authorization-promotion", lambda root: mutate_adapter_pair(root, "codex", lambda value: value["sandbox"].update({"skill_can_grant_permissions": "conditional"})))
    rejected("synthetic-receipt-substitution", lambda root: mutate_json(root, "contracts/adapter-lifecycle-parity.v1.json", lambda value: value["substitution_policy"].update({"synthetic_receipt_for_live_distribution": "allowed"})))
    rejected("vendor-runtime-fabrication", lambda root: mutate_json(root, "contracts/adapter-lifecycle-parity.v1.json", lambda value: value["claim_boundary"].update({"vendor_agent_runtime": "verified"})))
    rejected("effect-promotion", lambda root: mutate_json(root, "contracts/adapter-lifecycle-parity.v1.json", lambda value: value["claim_boundary"].update({"distribution_effect": "granted"})))
    rejected("eval-optionalization", lambda root: mutate_json(root, "evals/adapter-lifecycle-parity/cases.json", lambda value: value["cases"][0].update({"status": "optional"})))
    print("Adapter lifecycle parity negative合格: schema/adapter/operation/path/permission/substitution/effectの緩和を拒否")


if __name__ == "__main__":
    main()
