#!/usr/bin/env python3
"""Verify that a clean committed tree matches a recorded pre-commit publication candidate manifest."""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import stat
import subprocess
from pathlib import Path


def fail(message: str) -> None:
    raise SystemExit(f"publication post-commit replay verification failed: {message}")


def digest_bytes(data: bytes) -> str:
    return "sha256:" + hashlib.sha256(data).hexdigest()


def canonical_digest(value: object) -> str:
    return digest_bytes(json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":")).encode())


def git_paths(root: Path, *args: str) -> list[str]:
    result = subprocess.run(["git", "-C", str(root), *args], check=True, capture_output=True)
    return [item.decode("utf-8") for item in result.stdout.split(b"\0") if item]


def file_entry(root: Path, relative: str) -> dict[str, object]:
    path = root / relative
    mode = stat.S_IMODE(path.lstat().st_mode)
    if path.is_symlink():
        return {
            "path": relative,
            "kind": "symlink",
            "mode": f"{mode:04o}",
            "target": os.readlink(path),
        }
    data = path.read_bytes()
    return {
        "path": relative,
        "kind": "file",
        "mode": f"{mode:04o}",
        "size_bytes": len(data),
        "digest": digest_bytes(data),
    }


def current_clean_manifest(root: Path) -> dict[str, object]:
    tracked = sorted(git_paths(root, "ls-files", "-z"))
    return {
        "schema_version": 1,
        "tracked_present": [file_entry(root, relative) for relative in tracked],
        "tracked_deleted": [],
        "untracked_present": [],
    }


def load(path: Path) -> dict[str, object]:
    return json.loads(path.read_text(encoding="utf-8"))


def verify(repo_root: Path, candidate_manifest_path: Path) -> str:
    subprocess.run(["git", "-C", str(repo_root), "rev-parse", "--verify", "HEAD"], check=True, capture_output=True)
    status = subprocess.run(["git", "-C", str(repo_root), "status", "--porcelain"], check=True, capture_output=True, text=True).stdout
    if status.strip():
        fail("clean committed tree is required")
    recorded_candidate = load(candidate_manifest_path)
    current = current_clean_manifest(repo_root)
    if recorded_candidate != current:
        fail("clean tree manifest does not match recorded pre-commit candidate manifest")
    digest = canonical_digest(current)
    return digest


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--repo-root", type=Path, required=True)
    parser.add_argument("--candidate-manifest", type=Path, required=True)
    args = parser.parse_args()
    digest = verify(args.repo_root.resolve(), args.candidate_manifest.resolve())
    print(f"Publication post-commit replay検証済み: clean tracked manifest matches recorded candidate manifest digest={digest}")


if __name__ == "__main__":
    main()
