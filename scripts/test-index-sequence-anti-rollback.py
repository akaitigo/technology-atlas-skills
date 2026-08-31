#!/usr/bin/env python3
"""Negative fixtures for the Package Index sequence anti-rollback contract."""

from __future__ import annotations

import json
import shutil
import subprocess
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
VERIFIER = ROOT / "scripts/verify-index-sequence-anti-rollback.py"
FILES = [
    "contracts/index-sequence-anti-rollback.v1.json",
    "schemas/index-sequence-anti-rollback.v1.schema.json",
    "evals/index-sequence-anti-rollback/cases.json",
    "internal/skills/manager.go",
    "cmd/index-sequence-fixture/main.go",
    "scripts/index-sequence-anti-rollback-audit.sh",
]


def write(path: Path, value: object) -> None:
    path.write_text(json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def rejected(name: str, relative: str, mutate) -> None:
    with tempfile.TemporaryDirectory(prefix="atlas-index-anti-rollback-") as temporary:
        root = Path(temporary)
        for item in FILES:
            destination = root / item
            destination.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(ROOT / item, destination)
        target = root / relative
        document = json.loads(target.read_text(encoding="utf-8"))
        mutate(document)
        write(target, document)
        result = subprocess.run(["python3", str(VERIFIER), "--root", str(root)], capture_output=True, text=True)
        if result.returncode == 0:
            raise AssertionError(f"negative fixture accepted: {name}")


def main() -> None:
    contract = "contracts/index-sequence-anti-rollback.v1.json"
    rejected("sequence-equality", contract, lambda value: value.update({"rejected_sequence": 15}))
    rejected("signature-order-removed", contract, lambda value: value["required_order"].pop(0))
    rejected("non-mutation-removed", contract, lambda value: value["required_non_mutation"].pop())
    rejected("production-trust-fabricated", contract, lambda value: value["claim_boundary"].update({"production_trust_store": "verified"}))
    rejected("cli-process-hidden", contract, lambda value: value["claim_boundary"].update({"actual_cli_process": False}))
    rejected("completion-promoted", contract, lambda value: value["claim_boundary"].update({"completion_effect": "complete"}))
    rejected("eval-optional", "evals/index-sequence-anti-rollback/cases.json", lambda value: value["cases"][0].update({"status": "optional"}))
    print("Index sequence anti-rollback negative合格: sequence/order/non-mutation/fixture scope/Eval/completion緩和を拒否")


if __name__ == "__main__":
    main()
