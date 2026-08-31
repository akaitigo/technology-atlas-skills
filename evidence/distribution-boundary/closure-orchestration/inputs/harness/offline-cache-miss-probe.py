#!/usr/bin/env python3
"""Exercise empty Offline Cache failure for every adapter with the real CLI."""

from __future__ import annotations

import argparse
import os
import subprocess
import tempfile
from pathlib import Path


ADAPTERS = ["codex", "claude-code", "cursor", "generic-agent-skills"]
ERROR = "Offline CacheにArtifactがありません: fixture-routing@v1.0.0"


def entries(root: Path) -> list[str]:
    return sorted(path.relative_to(root).as_posix() for path in root.rglob("*") if path.is_file() or path.is_symlink())


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--atlas-bin", type=Path, required=True)
    args = parser.parse_args()
    root, binary = args.root.resolve(), args.atlas_bin.resolve()
    with tempfile.TemporaryDirectory(prefix="atlas-offline-cache-miss-") as temporary:
        isolated = Path(temporary)
        for adapter in ADAPTERS:
            adapter_root = isolated / adapter
            home = adapter_root / "home"
            project = adapter_root / "project"
            skill = adapter_root / "skills"
            state = adapter_root / "state"
            cache = adapter_root / "cache"
            for directory in [home, project, skill, state, cache]:
                directory.mkdir(parents=True)
            (project / ".git").mkdir()
            before = {"skill": entries(skill), "state": entries(state), "cache": entries(cache)}
            environment = dict(os.environ)
            environment["HOME"] = str(home)
            invocation = [
                str(binary), "skills", "install", "--yes", "--offline", "--target", adapter,
                "--index", str(root / "index/packages.json"),
                "--trust-store", str(root / "keys/trusted.json"),
                "--skill-root", str(skill), "--state-root", str(state), "--cache-dir", str(cache),
                "fixture-routing",
            ]
            result = subprocess.run(invocation, cwd=project, env=environment, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
            if result.returncode != 1 or ERROR not in result.stdout:
                raise SystemExit(f"{adapter}: Offline Cache miss rejection mismatch\n{result.stdout}")
            after = {"skill": entries(skill), "state": entries(state), "cache": entries(cache)}
            if after["skill"] != before["skill"] or after["cache"] != before["cache"] or (state / "state.json").exists():
                raise SystemExit(f"{adapter}: Offline Cache miss mutated skill/state record/cache content: before={before} after={after}")
            if any(path != ".atlas-state.lock" for path in after["state"]):
                raise SystemExit(f"{adapter}: Offline Cache miss left unexpected state residue: {after['state']}")
    print("Offline Cache miss境界確認済み: adapters=4 source/network fallback=none skill/state-record/cache-content mutation=none effects=none")


if __name__ == "__main__":
    main()
