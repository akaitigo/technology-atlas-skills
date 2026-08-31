#!/usr/bin/env python3
"""Exercise broad filesystem-root rejection with the real installer CLI."""

from __future__ import annotations

import argparse
import os
import subprocess
import tempfile
from pathlib import Path


CASES = {
    "skill-root": ["--skill-root", os.path.sep],
    "state-root": ["--state-root", os.path.sep],
    "cache-dir": ["--cache-dir", os.path.sep],
}
ERROR = "Root Directoryは使用できません"


def install_command(binary: Path, root: Path, project: Path, environment: dict[str, str], skill: Path, state: Path, cache: Path) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        [
            str(binary), "skills", "install", "--yes", "--target", "codex",
            "--index", str(root / "index/packages.json"), "--trust-store", str(root / "keys/trusted.json"),
            "--skill-root", str(skill), "--state-root", str(state), "--cache-dir", str(cache),
            "fixture-routing",
        ],
        cwd=project,
        env=environment,
        text=True,
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
    )


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--atlas-bin", type=Path, required=True)
    args = parser.parse_args()
    root = args.root.resolve()
    binary = args.atlas_bin.resolve()
    with tempfile.TemporaryDirectory(prefix="atlas-installer-root-safety-") as temporary:
        isolated = Path(temporary)
        home = isolated / "home"
        project = isolated / "project"
        safe_skill = isolated / "skill-root"
        safe_state = isolated / "state-root"
        safe_cache = isolated / "cache-root"
        home.mkdir()
        project.mkdir()
        (project / ".git").mkdir()
        environment = dict(os.environ)
        environment["HOME"] = str(home)
        for option, override in CASES.items():
            command = [
                str(binary), "skills", "install", "--yes", "--target", "codex",
                "--index", str(root / "index/packages.json"), "--trust-store", str(root / "keys/trusted.json"),
                "--skill-root", str(safe_skill), "--state-root", str(safe_state), "--cache-dir", str(safe_cache),
                *override, "fixture-routing",
            ]
            result = subprocess.run(command, cwd=project, env=environment, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
            if result.returncode != 1 or ERROR not in result.stdout:
                raise SystemExit(f"{option}: filesystem-root rejection mismatch\n{result.stdout}")
        if list(home.iterdir()) or sorted(path.name for path in project.iterdir()) != [".git"]:
            raise SystemExit("filesystem-root rejection mutated isolated HOME or Project")
        for path in [safe_skill, safe_state, safe_cache]:
            if path.exists():
                raise SystemExit(f"filesystem-root rejection created installer path: {path.name}")

        exact_shared = isolated / "exact-shared-root"
        exact_shared.mkdir()
        result = install_command(binary, root, project, environment, exact_shared, exact_shared, exact_shared)
        if result.returncode != 0:
            raise SystemExit(f"exact shared root gap was not reproduced\n{result.stdout}")
        if not (exact_shared / "fixture-routing-router" / "SKILL.md").is_file() or not (exact_shared / "state.json").is_file():
            raise SystemExit("exact shared root did not mix Skill and State resources as observed")
        if not list(exact_shared.glob("fixture-routing@v1.0.0@*.tgz")):
            raise SystemExit("exact shared root did not mix Cache resource as observed")

        symlink_real = isolated / "symlink-real-root"
        symlink_alias = isolated / "symlink-state-alias"
        symlink_cache = isolated / "symlink-cache"
        symlink_real.mkdir()
        symlink_alias.symlink_to(symlink_real, target_is_directory=True)
        result = install_command(binary, root, project, environment, symlink_real, symlink_alias, symlink_cache)
        if result.returncode != 0:
            raise SystemExit(f"symlink alias root gap was not reproduced\n{result.stdout}")
        if not (symlink_real / "fixture-routing-router" / "SKILL.md").is_file() or not (symlink_alias / "state.json").is_file():
            raise SystemExit("symlink alias root did not mix Skill and State resources as observed")
        if symlink_alias.resolve() != symlink_real.resolve():
            raise SystemExit("symlink alias did not resolve to the observed shared root")
    print("Installer root safety確認済み: filesystem-root拒否 mutation=none、exact-overlap=accepted、symlink-alias=accepted、known gaps retained、effects=none")


if __name__ == "__main__":
    main()
