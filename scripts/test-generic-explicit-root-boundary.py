#!/usr/bin/env python3
"""Negative fixtures for the generic Agent Skills explicit-root boundary."""

from __future__ import annotations

import json
import shutil
import subprocess
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
VERIFIER = ROOT / "scripts/verify-generic-explicit-root-boundary.py"


def write(path: Path, value: object) -> None:
    path.write_text(json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def rejected(name: str, relative: str, mutate) -> None:
    with tempfile.TemporaryDirectory(prefix="atlas-generic-root-negative-") as temporary:
        root = Path(temporary)
        for source_path in [
            "contracts/generic-explicit-root-boundary.v1.json", "schemas/generic-explicit-root-boundary.v1.schema.json",
            "evals/generic-explicit-root-boundary/cases.json", "adapters/generic-agent-skills/adapter.json",
        ]:
            source = ROOT / source_path
            destination = root / source_path
            destination.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(source, destination)
        target = root / relative
        document = json.loads(target.read_text(encoding="utf-8"))
        mutate(document)
        write(target, document)
        result = subprocess.run(["python3", str(VERIFIER), "--root", str(root)], capture_output=True, text=True)
        if result.returncode == 0:
            raise AssertionError(f"negative fixture accepted: {name}")


def main() -> None:
    rejected("command-removed", "contracts/generic-explicit-root-boundary.v1.json", lambda value: value["required_commands"].pop())
    rejected("non-mutation-removed", "contracts/generic-explicit-root-boundary.v1.json", lambda value: value["required_non_mutation"].pop())
    rejected("manifest-explicit-root-disabled", "adapters/generic-agent-skills/adapter.json", lambda value: value["discovery"].update({"requires_explicit_root": False}))
    rejected("implicit-user-root-added", "adapters/generic-agent-skills/adapter.json", lambda value: value["discovery"].update({"preferred_user_path": "~/.agents/skills/{skill_id}", "user_paths": ["~/.agents/skills/{skill_id}"]}))
    rejected("eval-optional", "evals/generic-explicit-root-boundary/cases.json", lambda value: value["cases"][0].update({"status": "optional"}))
    rejected("vendor-runtime-promoted", "contracts/generic-explicit-root-boundary.v1.json", lambda value: value["claim_boundary"].update({"vendor_agent_runtime": "pass"}))
    rejected("distribution-promoted", "contracts/generic-explicit-root-boundary.v1.json", lambda value: value["claim_boundary"].update({"distribution_complete": True}))
    rejected("effect-promoted", "contracts/generic-explicit-root-boundary.v1.json", lambda value: value["claim_boundary"].update({"completion_effect": "complete"}))
    print("Generic explicit-root negative合格: command／non-mutation分母、manifest、Eval、runtime／completion昇格を拒否")


if __name__ == "__main__":
    main()
