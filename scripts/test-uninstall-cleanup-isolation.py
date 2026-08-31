#!/usr/bin/env python3
"""Negative fixtures for uninstall cleanup isolation."""

from __future__ import annotations

import json
import shutil
import subprocess
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
VERIFIER = ROOT / "scripts/verify-uninstall-cleanup-isolation.py"


def isolated_root() -> Path:
    root = Path(tempfile.mkdtemp(prefix="atlas-cleanup-isolation-"))
    for relative in [
        "schemas/uninstall-cleanup-isolation.v1.schema.json",
        "contracts/uninstall-cleanup-isolation.v1.json",
        "evals/uninstall-cleanup-isolation/cases.json",
        "internal/skills/manager.go",
        "scripts/run-uninstall-cleanup-isolation.py",
    ]:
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
    rejected("schema-preserved-denominator-removed", lambda root: mutate_json(root, "schemas/uninstall-cleanup-isolation.v1.schema.json", lambda value: value["required"].remove("required_preserved_resources")))
    rejected("adapter-removed", lambda root: mutate_json(root, "contracts/uninstall-cleanup-isolation.v1.json", lambda value: value["adapters"].pop()))
    rejected("other-subject-cache-preservation-removed", lambda root: mutate_json(root, "contracts/uninstall-cleanup-isolation.v1.json", lambda value: value["required_preserved_resources"].remove("other-subject-cache-artifacts")))
    rejected("shared-lock-preservation-removed", lambda root: mutate_json(root, "contracts/uninstall-cleanup-isolation.v1.json", lambda value: value["required_preserved_resources"].remove("shared-state-lock")))
    rejected("cleanup-selector-widened", lambda root: mutate_json(root, "contracts/uninstall-cleanup-isolation.v1.json", lambda value: value["subject_cleanup_selectors"].__setitem__(0, "cache:{subject}")))
    rejected("eval-optionalized", lambda root: mutate_json(root, "evals/uninstall-cleanup-isolation/cases.json", lambda value: value["cases"][0].update({"status": "optional"})))
    rejected("vendor-runtime-fabricated", lambda root: mutate_json(root, "contracts/uninstall-cleanup-isolation.v1.json", lambda value: value["claim_boundary"].update({"vendor_agent_runtime": "verified"})))
    rejected("completion-promoted", lambda root: mutate_json(root, "contracts/uninstall-cleanup-isolation.v1.json", lambda value: value["claim_boundary"].update({"completion_effect": "complete"})))
    print("Uninstall cleanup isolation negative合格: 分母縮小／selector拡大／効果昇格を拒否")


if __name__ == "__main__":
    main()
