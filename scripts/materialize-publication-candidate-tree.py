#!/usr/bin/env python3
"""Materialize the exact pre-commit publication candidate tree into a temporary clean git root."""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import shutil
import stat
import subprocess
from pathlib import Path


def digest_bytes(data: bytes) -> str:
    return "sha256:" + hashlib.sha256(data).hexdigest()


def git_paths(root: Path, *args: str) -> list[str]:
    result = subprocess.run(
        ["git", "-C", str(root), *args],
        check=True,
        capture_output=True,
        text=False,
    )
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


def build_source_manifest(root: Path) -> dict[str, object]:
    tracked = sorted(git_paths(root, "ls-files", "-z"))
    untracked = sorted(git_paths(root, "ls-files", "-z", "--others", "--exclude-standard"))
    tracked_present: list[dict[str, object]] = []
    tracked_deleted: list[str] = []
    for relative in tracked:
        path = root / relative
        if path.exists() or path.is_symlink():
            tracked_present.append(file_entry(root, relative))
        else:
            tracked_deleted.append(relative)
    untracked_present = [file_entry(root, relative) for relative in untracked]
    return {
        "schema_version": 1,
        "source_head": subprocess.run(
            ["git", "-C", str(root), "rev-parse", "HEAD"],
            check=True,
            capture_output=True,
            text=True,
        ).stdout.strip(),
        "tracked_present": tracked_present,
        "tracked_deleted": tracked_deleted,
        "untracked_present": untracked_present,
    }


def copy_entry(source_root: Path, output_root: Path, relative: str) -> None:
    source = source_root / relative
    destination = output_root / relative
    destination.parent.mkdir(parents=True, exist_ok=True)
    if source.is_symlink():
        os.symlink(os.readlink(source), destination)
    else:
        shutil.copy2(source, destination, follow_symlinks=False)


def build_candidate_manifest(root: Path) -> dict[str, object]:
    tracked = sorted(git_paths(root, "ls-files", "-z"))
    tracked_present = [file_entry(root, relative) for relative in tracked]
    return {
        "schema_version": 1,
        "tracked_present": tracked_present,
        "tracked_deleted": [],
        "untracked_present": [],
    }


def write_json(path: Path, value: object) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2, sort_keys=True) + "\n", encoding="utf-8")


def init_candidate_repo(output_root: Path) -> None:
    subprocess.run(["git", "-C", str(output_root), "init", "-q", "-b", "main"], check=True)
    subprocess.run(["git", "-C", str(output_root), "config", "user.name", "Atlas Publication Candidate"], check=True)
    subprocess.run(["git", "-C", str(output_root), "config", "user.email", "atlas-publication-candidate@example.invalid"], check=True)
    subprocess.run(["git", "-C", str(output_root), "add", "-A"], check=True)
    subprocess.run(["git", "-C", str(output_root), "commit", "-q", "-m", "temporary publication candidate snapshot"], check=True)


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--source-root", type=Path, required=True)
    parser.add_argument("--output-root", type=Path, required=True)
    parser.add_argument("--source-manifest", type=Path, required=True)
    parser.add_argument("--candidate-manifest", type=Path, required=True)
    args = parser.parse_args()

    source_root = args.source_root.resolve()
    output_root = args.output_root.resolve()
    if output_root.exists():
        raise SystemExit("publication candidate tree materialization failed: output root must not already exist")
    if output_root == source_root or source_root in output_root.parents or output_root in source_root.parents:
        raise SystemExit("publication candidate tree materialization failed: output root must be outside the live repository")
    output_root.mkdir(parents=True, exist_ok=True)

    manifest = build_source_manifest(source_root)
    for entry in manifest["tracked_present"]:
        copy_entry(source_root, output_root, str(entry["path"]))
    for entry in manifest["untracked_present"]:
        copy_entry(source_root, output_root, str(entry["path"]))

    init_candidate_repo(output_root)
    candidate_manifest = build_candidate_manifest(output_root)

    write_json(args.source_manifest, manifest)
    write_json(args.candidate_manifest, candidate_manifest)
    print(output_root)


if __name__ == "__main__":
    main()
