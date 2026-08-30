#!/usr/bin/env python3
"""Negative fixtures for the retained distribution boundary."""

from __future__ import annotations

import json
import shutil
import subprocess
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
BUNDLE = ROOT / "evidence/distribution-boundary/signed-offline-lifecycle"
VERIFIER = ROOT / "scripts/verify-distribution-boundary-evidence.py"


def mutate_json(path: Path, edit) -> None:
    document = json.loads(path.read_text(encoding="utf-8"))
    edit(document)
    path.write_text(json.dumps(document, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def rejected(name: str, mutation) -> None:
    with tempfile.TemporaryDirectory(prefix=f"distribution-negative-{name}-") as temporary:
        copy = Path(temporary) / "bundle"
        shutil.copytree(BUNDLE, copy)
        mutation(copy)
        completed = subprocess.run(["python3", str(VERIFIER), "--root", str(ROOT), "--bundle", str(copy), "--mode", "tracked"], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
        if completed.returncode == 0:
            raise SystemExit(f"negative fixture accepted: {name}")


def main() -> None:
    rejected("source-archive", lambda root: (root / "inputs/source/index/artifacts/fixture-routing-v1.0.0.tgz").write_bytes(b"tampered"))
    rejected("adapter-report", lambda root: mutate_json(root / "evidence/reports/codex.json", lambda value: value.update(verdict="fail")))
    rejected("completion-promotion", lambda root: mutate_json(root / "evidence/reports/summary.json", lambda value: value.update(distribution_complete=True)))
    rejected("harness-drift", lambda root: (root / "inputs/harness/generator.py").write_text("# weakened\n", encoding="utf-8"))
    rejected("gap-removal", lambda root: mutate_json(root / "evidence/scenarios/closure-plan.json", lambda value: value["rows"].pop()))
    rejected("required-output-removal", lambda root: mutate_json(root / "evidence/dependency-graph.json", lambda value: value["required_outputs"].pop()))
    print("Distribution boundary negative fixtures検証済み: source/report/promotion/harness/gap/required-output tamper rejected")


if __name__ == "__main__":
    main()
