#!/usr/bin/env python3
"""Verify that a materialized publication candidate tree exactly matches the live pre-commit repository state."""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import subprocess
import tarfile
from pathlib import Path


def secret_pattern() -> re.Pattern[str]:
    parts = [
        r"gh[pousr]_[A-Za-z0-9_]{20,}",
        "github" + r"_pat_[A-Za-z0-9_]{20,}",
        r"AKIA[0-9A-Z]{16}",
        r"ASIA[0-9A-Z]{16}",
        r"AIza[0-9A-Za-z_-]{30,}",
        r"sk-(proj-)?[0-9A-Za-z_-]{20,}",
        r"xox[baprs]-[0-9A-Za-z-]{10,}",
        "-----BEGIN " + r"[A-Z ]*PRIVATE KEY-----",
        "aws" + r"_secret_access_key[ \t]*[:=]",
        r"_authToken[ \t]*=",
    ]
    return re.compile("(" + "|".join(parts) + ")")


def private_pattern() -> re.Pattern[str]:
    user_root = "/" + "Users" + "/"
    home_root = "/" + "home" + "/"
    workspace = "private" + "-" + "code"
    owner = "nakayama" + "ryuuukei"
    internal = "inter" + "nal"
    corp = "co" + "rp"
    return re.compile(rf"({re.escape(user_root)}|{re.escape(home_root)}[^<\s]+|{owner}|{workspace}|@[A-Za-z0-9.-]+\.({internal}|{corp})([^A-Za-z0-9.-]|$))")


SECRET_RE = secret_pattern()
PRIVATE_RE = private_pattern()
SENSITIVE_NAME_RE = re.compile(r"(^|/)(\.env($|\.)|id_(rsa|ed25519)|credentials?|secrets?|.*\.pem$|.*\.p12$|.*\.key$)", re.IGNORECASE)


def fail(message: str) -> None:
    raise SystemExit(f"publication candidate tree verification failed: {message}")


def load(path: Path) -> dict[str, object]:
    return json.loads(path.read_text(encoding="utf-8"))


def digest_bytes(data: bytes) -> str:
    return "sha256:" + hashlib.sha256(data).hexdigest()


def git_paths(root: Path, *args: str) -> list[str]:
    result = subprocess.run(["git", "-C", str(root), *args], check=True, capture_output=True)
    return [item.decode("utf-8") for item in result.stdout.split(b"\0") if item]


def file_entry(root: Path, relative: str) -> dict[str, object]:
    path = root / relative
    mode = path.lstat().st_mode & 0o777
    if path.is_symlink():
        return {"path": relative, "kind": "symlink", "mode": f"{mode:04o}", "target": os.readlink(path)}
    data = path.read_bytes()
    return {"path": relative, "kind": "file", "mode": f"{mode:04o}", "size_bytes": len(data), "digest": digest_bytes(data)}


def current_source_manifest(root: Path) -> dict[str, object]:
    tracked = sorted(git_paths(root, "ls-files", "-z"))
    untracked = sorted(git_paths(root, "ls-files", "-z", "--others", "--exclude-standard"))
    tracked_present, tracked_deleted = [], []
    for relative in tracked:
        path = root / relative
        if path.exists() or path.is_symlink():
            tracked_present.append(file_entry(root, relative))
        else:
            tracked_deleted.append(relative)
    untracked_present = [file_entry(root, relative) for relative in untracked]
    head = subprocess.run(["git", "-C", str(root), "rev-parse", "HEAD"], check=True, capture_output=True, text=True).stdout.strip()
    return {"schema_version": 1, "source_head": head, "tracked_present": tracked_present, "tracked_deleted": tracked_deleted, "untracked_present": untracked_present}


def current_candidate_manifest(root: Path) -> dict[str, object]:
    tracked = sorted(git_paths(root, "ls-files", "-z"))
    return {"schema_version": 1, "tracked_present": [file_entry(root, relative) for relative in tracked], "tracked_deleted": [], "untracked_present": []}


def same_document(left: object, right: object) -> bool:
    return json.dumps(left, ensure_ascii=False, sort_keys=True, separators=(",", ":")) == json.dumps(right, ensure_ascii=False, sort_keys=True, separators=(",", ":"))


def ensure_text_safe(path: Path, relative: str) -> None:
    data = path.read_bytes()
    if b"\0" in data:
        return
    text = data.decode("utf-8", errors="ignore")
    if SECRET_RE.search(text):
        fail(f"secret pattern detected: {relative}")
    if PRIVATE_RE.search(text):
        fail(f"private pattern detected: {relative}")


def scan_candidate_tree(root: Path) -> None:
    tracked = sorted(git_paths(root, "ls-files", "-z"))
    archives = 0
    for relative in tracked:
        if SENSITIVE_NAME_RE.search(relative):
            fail(f"sensitive filename detected: {relative}")
        path = root / relative
        if path.is_symlink():
            fail(f"symlink tracked in candidate tree: {relative}")
        ensure_text_safe(path, relative)
        if relative.endswith(".tgz"):
            archives += 1
            try:
                with tarfile.open(path, "r:gz") as archive:
                    for member in archive.getmembers():
                        if not member.isfile():
                            continue
                        extracted = archive.extractfile(member)
                        if extracted is None:
                            continue
                        data = extracted.read()
                        if b"\0" in data:
                            continue
                        text = data.decode("utf-8", errors="ignore")
                        if SECRET_RE.search(text) or PRIVATE_RE.search(text):
                            fail(f"archive contains publish-blocking content: {relative}:{member.name}")
            except tarfile.TarError as exc:
                fail(f"invalid tgz archive {relative}: {exc}")
    if archives == 0:
        fail("tracked archive is required")
    index = load(root / "index/packages.json")
    for package in index.get("packages", []):
        artifact = package["artifact"]
        relative = artifact["path"]
        archive = root / "index" / relative
        if not archive.is_file():
            fail(f"indexed archive missing: index/{relative}")
        if digest_bytes(archive.read_bytes()) != artifact["digest"]:
            fail(f"indexed archive digest mismatch: index/{relative}")
        if archive.stat().st_size != artifact["size_bytes"]:
            fail(f"indexed archive size mismatch: index/{relative}")


def verify(source_root: Path, candidate_root: Path, source_manifest_path: Path, candidate_manifest_path: Path) -> None:
    if candidate_root.resolve() == source_root.resolve():
        fail("dirty live root cannot be reused directly as candidate root")
    if source_root.resolve() in candidate_root.resolve().parents or candidate_root.resolve() in source_root.resolve().parents:
        fail("candidate root must be outside the live repository")

    recorded_source = load(source_manifest_path)
    current_source = current_source_manifest(source_root)
    if not same_document(recorded_source, current_source):
        fail("source manifest drifted after materialization")

    recorded_candidate = load(candidate_manifest_path)
    current_candidate = current_candidate_manifest(candidate_root)
    if not same_document(recorded_candidate, current_candidate):
        fail("candidate manifest drifted after materialization")

    subprocess.run(["git", "-C", str(candidate_root), "rev-parse", "--verify", "HEAD"], check=True, capture_output=True)
    status = subprocess.run(["git", "-C", str(candidate_root), "status", "--porcelain"], check=True, capture_output=True, text=True).stdout
    if status.strip():
        fail("candidate root is not clean")

    expected_present = sorted(recorded_source["tracked_present"] + recorded_source["untracked_present"], key=lambda item: item["path"])
    actual_present = sorted(recorded_candidate["tracked_present"], key=lambda item: item["path"])
    if not same_document(expected_present, actual_present):
        fail("candidate root does not match tracked+untracked live content")

    for relative in recorded_source["tracked_deleted"]:
        if (candidate_root / str(relative)).exists():
            fail(f"tracked deletion was materialized unexpectedly: {relative}")

    scan_candidate_tree(candidate_root)


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--source-root", type=Path, required=True)
    parser.add_argument("--candidate-root", type=Path, required=True)
    parser.add_argument("--source-manifest", type=Path, required=True)
    parser.add_argument("--candidate-manifest", type=Path, required=True)
    args = parser.parse_args()
    verify(args.source_root.resolve(), args.candidate_root.resolve(), args.source_manifest.resolve(), args.candidate_manifest.resolve())
    print("Publication candidate tree検証済み: tracked+untracked bound、secret/private/archive checks pass、dirty live root direct scan forbidden")


if __name__ == "__main__":
    main()
