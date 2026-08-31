#!/usr/bin/env python3
"""Negative fixtures for the retained adapter discovery conflict gap."""

from __future__ import annotations

import json
import shutil
import subprocess
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
VERIFIER = ROOT / "scripts/verify-adapter-discovery-conflict-gap.py"
FILES = [
    "schemas/adapter-discovery-conflict-gap.v1.schema.json",
    "contracts/adapter-discovery-conflict-gap.v1.json",
    "evals/adapter-discovery-conflict-gap/cases.json",
    "adapters/cursor/adapter.json",
    "internal/skills/conflicts.go",
    "scripts/run-adapter-discovery-conflict-gap.py",
]


def isolated_root() -> Path:
    root = Path(tempfile.mkdtemp(prefix="atlas-adapter-discovery-gap-"))
    for relative in FILES:
        destination = root / relative
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(ROOT / relative, destination)
    return root


def mutate_json(root: Path, relative: str, mutation) -> None:
    path = root / relative
    value = json.loads(path.read_text(encoding="utf-8"))
    mutation(value)
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


def rejected(name: str, mutation) -> None:
    root = isolated_root()
    try:
        mutation(root)
        result = subprocess.run(["python3", str(VERIFIER), "--root", str(root)], capture_output=True, text=True)
        if result.returncode == 0:
            raise AssertionError(f"negative fixture accepted: {name}")
    finally:
        shutil.rmtree(root)


def main() -> None:
    rejected("schema-gap-field-removed", lambda root: mutate_json(root, "schemas/adapter-discovery-conflict-gap.v1.schema.json", lambda value: value["required"].remove("missing_required_project_conflict_paths")))
    rejected("adapter-denominator-reduced", lambda root: mutate_json(root, "contracts/adapter-discovery-conflict-gap.v1.json", lambda value: value["adapters"].pop()))
    rejected("missing-path-hidden", lambda root: mutate_json(root, "contracts/adapter-discovery-conflict-gap.v1.json", lambda value: value["missing_required_project_conflict_paths"].pop()))
    rejected("gap-falsely-completed", lambda root: mutate_json(root, "contracts/adapter-discovery-conflict-gap.v1.json", lambda value: value.update({"status": "complete"})))
    rejected("evidence-refresh-removed", lambda root: mutate_json(root, "contracts/adapter-discovery-conflict-gap.v1.json", lambda value: value["required_remediation"].remove("refresh-fixed-offline-distribution-evidence-after-source-change")))
    rejected("compatibility-promoted", lambda root: mutate_json(root, "contracts/adapter-discovery-conflict-gap.v1.json", lambda value: value["claim_boundary"].update({"adapter_compatibility_complete": True})))
    rejected("completion-promoted", lambda root: mutate_json(root, "contracts/adapter-discovery-conflict-gap.v1.json", lambda value: value["claim_boundary"].update({"completion_effect": "complete"})))
    rejected("eval-optionalized", lambda root: mutate_json(root, "evals/adapter-discovery-conflict-gap/cases.json", lambda value: value["cases"][0].update({"status": "optional"})))
    print("Adapter discovery conflict Gap negative合格: Gap隠蔽／分母縮小／Evidence refresh削除／昇格を拒否")


if __name__ == "__main__":
    main()
