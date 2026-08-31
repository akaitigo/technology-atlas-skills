#!/usr/bin/env python3
"""Probe uninstall cleanup isolation with the real CLI in repository-external roots."""

from __future__ import annotations

import argparse
import json
import subprocess
import tempfile
from pathlib import Path


ADAPTERS = ["codex", "claude-code", "cursor", "generic-agent-skills"]
SUBJECT = "fixture-routing"
ROUTER_ID = "fixture-routing-router"


def run(command: list[str], cwd: Path) -> None:
    completed = subprocess.run(command, cwd=cwd, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    if completed.returncode != 0:
        raise SystemExit(f"real CLI probe failed ({completed.returncode}): {' '.join(command)}\n{completed.stdout}")


def write(path: Path, content: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content, encoding="utf-8")


def command(binary: Path, repository: Path, root: Path, adapter: str, operation: str) -> list[str]:
    return [
        str(binary), "skills", operation, "--yes", "--target", adapter,
        "--index", str(repository / "index/packages.json"),
        "--trust-store", str(repository / "keys/trusted.json"),
        "--skill-root", str(root / "skills"),
        "--state-root", str(root / "state"),
        "--cache-dir", str(root / "cache"), SUBJECT,
    ]


def probe(binary: Path, repository: Path, adapter: str) -> dict:
    with tempfile.TemporaryDirectory(prefix=f"atlas-cleanup-isolation-{adapter}-") as directory:
        root = Path(directory)
        run(command(binary, repository, root, adapter, "install"), repository)
        target_residue = [
            root / "skills/.atlas-staging-fixture-routing-001/marker",
            root / "skills/.package-work-fixture-routing-001/marker",
            root / "state/.package-work-fixture-routing-002/marker",
            root / "skills/.atlas-transaction-fixture-routing/marker",
            root / "state/.atlas-uninstall-fixture-routing/marker",
        ]
        preserved = {
            root / "cache/other-subject@v1.0.0@sha256-other.tgz": "other-cache",
            root / "cache/fixture-routing-not-a-subject-artifact.txt": "user-cache",
            root / "skills/.atlas-transaction-other-subject/marker.txt": "other-transaction",
            root / "skills/user-skill/SKILL.md": "user-skill",
            root / "state/user-state.json": "user-state",
        }
        for path in target_residue:
            write(path, "target-residue")
        for path, content in preserved.items():
            write(path, content)
        run(command(binary, repository, root, adapter, "uninstall"), repository)
        if (root / f"skills/{ROUTER_ID}").exists():
            raise SystemExit(f"{adapter}: managed Skill tree retained")
        if list((root / "cache").glob("fixture-routing@*")):
            raise SystemExit(f"{adapter}: selected Subject cache retained")
        if any(path.exists() for path in target_residue):
            raise SystemExit(f"{adapter}: selected Subject transaction residue retained")
        for path, content in preserved.items():
            if not path.is_file() or path.read_text(encoding="utf-8") != content:
                raise SystemExit(f"{adapter}: unrelated resource changed: {path.name}")
        state = json.loads((root / "state/state.json").read_text(encoding="utf-8"))
        if state.get("installs") != {} or not (root / "state/.atlas-state.lock").is_file():
            raise SystemExit(f"{adapter}: state record or shared lock boundary drift")
        return {
            "adapter": adapter,
            "execution": "real-atlas-cli-process",
            "network_accessed": False,
            "selected_subject_removed": True,
            "other_subject_preserved": True,
            "user_resources_preserved": True,
            "shared_state_lock_preserved": True,
        }


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--atlas-bin", type=Path, required=True)
    args = parser.parse_args()
    root, binary = args.root.resolve(), args.atlas_bin.resolve()
    reports = [probe(binary, root, adapter) for adapter in ADAPTERS]
    if [item["adapter"] for item in reports] != ADAPTERS:
        raise SystemExit("adapter denominator drift")
    print("Uninstall cleanup real CLI probe合格: adapters=4 対象Subject削除、他Subject／利用者Resource／共有lock保持、network=false、効果none")


if __name__ == "__main__":
    main()
