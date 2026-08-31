#!/usr/bin/env python3
"""Negative fixtures for the Offline Cache miss boundary."""

from __future__ import annotations

import json
import shutil
import subprocess
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
VERIFIER = ROOT / "scripts/verify-offline-cache-miss-boundary.py"
FILES = [
    "contracts/offline-cache-miss-boundary.v1.json", "schemas/offline-cache-miss-boundary.v1.schema.json",
    "evals/offline-cache-miss-boundary/cases.json", "internal/skills/artifact.go",
]


def write(path: Path, value: object) -> None:
    path.write_text(json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def rejected(name: str, relative: str, mutate) -> None:
    with tempfile.TemporaryDirectory(prefix="atlas-offline-cache-negative-") as temporary:
        root = Path(temporary)
        for source_path in FILES:
            destination = root / source_path
            destination.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(ROOT / source_path, destination)
        target = root / relative
        document = json.loads(target.read_text(encoding="utf-8"))
        mutate(document)
        write(target, document)
        result = subprocess.run(["python3", str(VERIFIER), "--root", str(root)], capture_output=True, text=True)
        if result.returncode == 0:
            raise AssertionError(f"negative fixture accepted: {name}")


def main() -> None:
    rejected("adapter-removed", FILES[0], lambda value: value["adapter_denominator"].pop())
    rejected("non-mutation-removed", FILES[0], lambda value: value["required_non_mutation"].pop())
    rejected("source-fallback-allowed", FILES[0], lambda value: value["claim_boundary"].update({"source_fallback": "allowed"}))
    rejected("network-access-promoted", FILES[0], lambda value: value["claim_boundary"].update({"network_accessed": True}))
    rejected("eval-optional", FILES[2], lambda value: value["cases"][0].update({"status": "optional"}))
    rejected("vendor-runtime-promoted", FILES[0], lambda value: value["claim_boundary"].update({"vendor_agent_runtime": "pass"}))
    rejected("distribution-promoted", FILES[0], lambda value: value["claim_boundary"].update({"distribution_complete": True}))
    rejected("effect-promoted", FILES[0], lambda value: value["claim_boundary"].update({"completion_effect": "complete"}))
    print("Offline Cache miss negative合格: adapter／non-mutation分母、fallback／network、Eval、runtime／completion昇格を拒否")


if __name__ == "__main__":
    main()
