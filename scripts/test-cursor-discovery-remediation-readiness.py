#!/usr/bin/env python3
"""Negative fixtures for Cursor discovery remediation readiness."""

from __future__ import annotations

import json
import shutil
import subprocess
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
VERIFIER = ROOT / "scripts/verify-cursor-discovery-remediation-readiness.py"
FILES = ["contracts/cursor-discovery-remediation-readiness.v1.json", "schemas/cursor-discovery-remediation-readiness.v1.schema.json", "evals/cursor-discovery-remediation-readiness/cases.json", "internal/skills/conflicts.go", "evidence/distribution-boundary/signed-offline-lifecycle/evidence/dependency-graph.json"]


def write(path: Path, value: object) -> None:
    path.write_text(json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def rejected(name: str, relative: str, mutate) -> None:
    with tempfile.TemporaryDirectory(prefix="atlas-cursor-remediation-negative-") as temporary:
        root = Path(temporary)
        for source_path in FILES:
            destination = root / source_path
            destination.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(ROOT / source_path, destination)
        target = root / relative
        value = json.loads(target.read_text(encoding="utf-8"))
        mutate(value)
        write(target, value)
        result = subprocess.run(["python3", str(VERIFIER), "--root", str(root)], capture_output=True, text=True)
        if result.returncode == 0:
            raise AssertionError(f"negative fixture accepted: {name}")


def main() -> None:
    contract = FILES[0]
    rejected("pending-path-removed", contract, lambda value: value["pending_project_conflict_paths"].pop())
    rejected("source-digest-rewritten", contract, lambda value: value["current_source"].update({"digest": "sha256:" + "0" * 64}))
    rejected("evidence-digest-rewritten", contract, lambda value: value["affected_evidence"].update({"digest": "sha256:" + "0" * 64}))
    rejected("closure-step-removed", contract, lambda value: value["atomic_closure_sequence"].pop())
    rejected("heavy-rerun-fabricated", contract, lambda value: value["heavy_rerun"].update({"status": "pass"}))
    rejected("source-fix-fabricated", contract, lambda value: value["claim_boundary"].update({"source_fix_applied": True}))
    rejected("completion-promoted", contract, lambda value: value["claim_boundary"].update({"distribution_complete": True}))
    rejected("eval-optional", FILES[2], lambda value: value["cases"][0].update({"status": "optional"}))
    print("Cursor discovery remediation readiness negative合格: path/digest/sequence/heavy/Eval/completion緩和を拒否")


if __name__ == "__main__":
    main()
