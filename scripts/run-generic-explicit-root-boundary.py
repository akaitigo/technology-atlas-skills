#!/usr/bin/env python3
"""Exercise the generic Agent Skills explicit-root boundary with the real CLI."""

from __future__ import annotations

import argparse
import os
import subprocess
import tempfile
from pathlib import Path


COMMANDS = {
    "list": ["list"],
    "install-subject": ["install", "--yes", "fixture-routing"],
    "install-all": ["install", "--yes", "--all"],
    "update": ["update", "--yes"],
    "verify": ["verify", "fixture-routing"],
    "rollback": ["rollback", "--yes", "fixture-routing", "v1.0.0"],
    "uninstall": ["uninstall", "--yes", "fixture-routing"],
}
ERROR = "generic-agent-skillsは探索Directoryを規定しないため--skill-rootが必要です"


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--atlas-bin", type=Path, required=True)
    args = parser.parse_args()
    root = args.root.resolve()
    binary = args.atlas_bin.resolve()
    with tempfile.TemporaryDirectory(prefix="atlas-generic-explicit-root-") as temporary:
        isolated = Path(temporary)
        home = isolated / "home"
        project = isolated / "project"
        home.mkdir()
        project.mkdir()
        (project / ".git").mkdir()
        environment = dict(os.environ)
        environment["HOME"] = str(home)
        for command_id, command in COMMANDS.items():
            invocation = [
                str(binary), "skills", command[0], "--target", "generic-agent-skills",
                "--index", str(root / "index/packages.json"),
                "--trust-store", str(root / "keys/trusted.json"),
                *command[1:],
            ]
            result = subprocess.run(invocation, cwd=project, env=environment, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
            if result.returncode != 1 or ERROR not in result.stdout:
                raise SystemExit(f"{command_id}: explicit-root rejection mismatch\n{result.stdout}")
        if list(home.iterdir()):
            raise SystemExit("generic explicit-root rejection mutated isolated HOME")
        if sorted(path.name for path in project.iterdir()) != [".git"]:
            raise SystemExit("generic explicit-root rejection mutated isolated Project")
    print("Generic explicit-root境界確認済み: commands=7 rejection=fail-closed home/state/cache/project mutation=none effects=none")


if __name__ == "__main__":
    main()
