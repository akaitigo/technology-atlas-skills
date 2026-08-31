#!/usr/bin/env python3
"""Negative fixtures for retained conflict preservation Evidence."""

from __future__ import annotations

import json
import shutil
import subprocess
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
BUNDLE = ROOT / "evidence/distribution-boundary/conflict-preservation"
VERIFIER = ROOT / "scripts/verify-conflict-preservation-evidence.py"


def mutate_json(path: Path, edit) -> None:
    value = json.loads(path.read_text(encoding="utf-8"))
    edit(value)
    path.write_text(json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def rejected(name: str, mutation) -> None:
    with tempfile.TemporaryDirectory(prefix=f"conflict-preservation-negative-{name}-") as temporary:
        copy = Path(temporary) / "bundle"
        shutil.copytree(BUNDLE, copy)
        mutation(copy)
        completed = subprocess.run(["python3", str(VERIFIER), "--root", str(ROOT), "--bundle", str(copy)], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
        if completed.returncode == 0:
            raise SystemExit(f"negative fixture accepted: {name}")


def main() -> None:
    rejected("unmanaged-overwrite", lambda root: mutate_json(root / "evidence/reports/codex.json", lambda value: value["unmanaged_install"].update(tree_preserved=False)))
    rejected("yes-override", lambda root: mutate_json(root / "evidence/reports/claude-code.json", lambda value: value["managed_modified"]["attempts"]["update"].update(exit_code=0)))
    rejected("state-loss", lambda root: mutate_json(root / "evidence/reports/cursor.json", lambda value: value["managed_modified"].update(state_retained=False)))
    rejected("transaction-residue", lambda root: mutate_json(root / "evidence/reports/generic-agent-skills.json", lambda value: value["managed_modified"].update(transaction_residue=[".atlas-transaction-fixture-routing"])))
    rejected("distribution-promotion", lambda root: mutate_json(root / "evidence/reports/summary.json", lambda value: value.update(distribution_complete=True)))
    rejected("real-subject-fabrication", lambda root: mutate_json(root / "evidence/reports/summary.json", lambda value: value.update(real_subject_package_distribution="pass")))
    rejected("remaining-gap-removal", lambda root: mutate_json(root / "evidence/scenarios/closure-plan.json", lambda value: value["remaining_distribution_rows"].pop()))
    rejected("required-output-removal", lambda root: mutate_json(root / "evidence/dependency-graph.json", lambda value: value["required_outputs"].pop()))
    rejected("harness-weakening", lambda root: (root / "inputs/harness/generator.py").write_text("raise SystemExit(0)\n", encoding="utf-8"))
    print("Conflict preservation negative fixtures検証済み: overwrite/yes/state/residue/promotion/subject/gap/output/harness tamper rejected")


if __name__ == "__main__":
    main()
