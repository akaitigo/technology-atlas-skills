#!/usr/bin/env python3
"""Negative fixtures for installer filesystem-root safety."""

from __future__ import annotations

import json
import shutil
import subprocess
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
VERIFIER = ROOT / "scripts/verify-installer-root-safety-boundary.py"


def write(path: Path, value: object) -> None:
    path.write_text(json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def rejected(name: str, relative: str, mutate) -> None:
    with tempfile.TemporaryDirectory(prefix="atlas-root-safety-negative-") as temporary:
        root = Path(temporary)
        for source_path in ["contracts/installer-root-safety-boundary.v1.json", "schemas/installer-root-safety-boundary.v1.schema.json", "evals/installer-root-safety-boundary/cases.json"]:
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
    rejected("root-option-removed", "contracts/installer-root-safety-boundary.v1.json", lambda value: value["required_options"].pop())
    rejected("non-mutation-removed", "contracts/installer-root-safety-boundary.v1.json", lambda value: value["required_non_mutation"].pop())
    rejected("gap-observation-removed", "contracts/installer-root-safety-boundary.v1.json", lambda value: value["required_gap_observations"].pop())
    rejected("closure-requirement-removed", "contracts/installer-root-safety-boundary.v1.json", lambda value: value["closure_requirements"].pop())
    rejected("eval-optional", "evals/installer-root-safety-boundary/cases.json", lambda value: value["cases"][0].update({"status": "optional"}))
    rejected("symlink-gap-hidden", "contracts/installer-root-safety-boundary.v1.json", lambda value: value["claim_boundary"].update({"symlink_resolution": "verified"}))
    rejected("overlap-gap-hidden", "contracts/installer-root-safety-boundary.v1.json", lambda value: value["claim_boundary"].update({"path_overlap_detection": "verified"}))
    rejected("source-fix-fabricated", "contracts/installer-root-safety-boundary.v1.json", lambda value: value["claim_boundary"].update({"source_fix_applied": True}))
    rejected("fixed-rerun-fabricated", "contracts/installer-root-safety-boundary.v1.json", lambda value: value["claim_boundary"].update({"fixed_offline_evidence_refreshed": True}))
    rejected("runtime-promoted", "contracts/installer-root-safety-boundary.v1.json", lambda value: value["claim_boundary"].update({"vendor_agent_runtime": "pass"}))
    rejected("distribution-promoted", "contracts/installer-root-safety-boundary.v1.json", lambda value: value["claim_boundary"].update({"distribution_complete": True}))
    rejected("effect-promoted", "contracts/installer-root-safety-boundary.v1.json", lambda value: value["claim_boundary"].update({"completion_effect": "complete"}))
    print("Installer root safety negative合格: option／non-mutation／gap／closure／Eval分母とsource-fix／rerun／runtime／completion偽装を拒否")


if __name__ == "__main__":
    main()
