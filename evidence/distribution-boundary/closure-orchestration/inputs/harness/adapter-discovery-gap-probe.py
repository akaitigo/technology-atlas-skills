#!/usr/bin/env python3
"""Reproduce the retained Cursor project compatibility-path conflict gap."""

from __future__ import annotations

import argparse
import os
import subprocess
import tempfile
from pathlib import Path


SUBJECT = "fixture-routing"
ROUTER_ID = "fixture-routing-router"
MISSING_PROJECT_ROOTS = [".claude/skills", ".codex/skills"]


def command(binary: Path, repository: Path, operation: str) -> list[str]:
    return [
        str(binary), "skills", operation, "--yes", "--target", "cursor",
        "--index", str(repository / "index/packages.json"),
        "--trust-store", str(repository / "keys/trusted.json"), SUBJECT,
    ]


def reproduce(binary: Path, repository: Path, missing_root: str) -> None:
    with tempfile.TemporaryDirectory(prefix="atlas-adapter-discovery-gap-") as directory:
        isolated = Path(directory)
        project, home = isolated / "project", isolated / "home"
        project.mkdir()
        home.mkdir()
        (project / ".git").mkdir()
        existing = project / missing_root / ROUTER_ID / "SKILL.md"
        existing.parent.mkdir(parents=True)
        marker = "existing-project-skill-must-remain\n"
        existing.write_text(marker, encoding="utf-8")
        environment = os.environ.copy()
        environment["HOME"] = str(home)
        installed = subprocess.run(command(binary, repository, "install"), cwd=project, env=environment, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        if installed.returncode != 0:
            raise SystemExit(f"known gap no longer reproduced for {missing_root}; migrate the contract after full evidence refresh\n{installed.stdout}")
        user_target = home / ".agents/skills" / ROUTER_ID
        if not user_target.is_dir() or existing.read_text(encoding="utf-8") != marker:
            raise SystemExit(f"unexpected reproduction boundary for {missing_root}")
        removed = subprocess.run(command(binary, repository, "uninstall"), cwd=project, env=environment, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        if removed.returncode != 0 or user_target.exists() or existing.read_text(encoding="utf-8") != marker:
            raise SystemExit(f"cleanup after known-gap reproduction failed for {missing_root}\n{removed.stdout}")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--atlas-bin", type=Path, required=True)
    args = parser.parse_args()
    repository, binary = args.root.resolve(), args.atlas_bin.resolve()
    for missing_root in MISSING_PROJECT_ROOTS:
        reproduce(binary, repository, missing_root)
    print("Adapter discovery conflict Gap再現済み: cursor project .claude/.codex conflict未検出、既存Tree保持、compatibility/distribution/completion=false")


if __name__ == "__main__":
    main()
