#!/usr/bin/env python3
"""Negative fixtures for clean post-commit replay of a recorded publication candidate manifest."""

from __future__ import annotations

import json
import shutil
import subprocess
import tarfile
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
MATERIALIZER = ROOT / "scripts/materialize-publication-candidate-tree.py"
REPLAY = ROOT / "scripts/verify-publication-post-commit-replay.py"


def run(*args: str, cwd: Path | None = None, check: bool = True) -> subprocess.CompletedProcess[str]:
    return subprocess.run(args, cwd=cwd, text=True, capture_output=True, check=check)


def write(path: Path, content: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content, encoding="utf-8")


def make_repo() -> Path:
    root = Path(tempfile.mkdtemp(prefix="atlas-publication-replay-"))
    run("git", "init", "-q", "-b", "main", cwd=root)
    run("git", "config", "user.name", "Atlas Replay Fixture", cwd=root)
    run("git", "config", "user.email", "atlas-replay-fixture@example.invalid", cwd=root)
    write(root / "README.md", "tracked file\n")
    archive = root / "index" / "fixture-v1.tgz"
    archive.parent.mkdir(parents=True, exist_ok=True)
    with tarfile.open(archive, "w:gz") as tar:
        payload = root / "payload.txt"
        payload.write_text("safe payload\n", encoding="utf-8")
        tar.add(payload, arcname="payload.txt")
        payload.unlink()
    digest = run("openssl", "dgst", "-sha256", str(archive)).stdout.strip().split()[-1]
    write(
        root / "index" / "packages.json",
        json.dumps(
            {
                "schema_version": 1,
                "packages": [
                    {
                        "artifact": {
                            "path": "fixture-v1.tgz",
                            "digest": f"sha256:{digest}",
                            "size_bytes": archive.stat().st_size,
                        }
                    }
                ],
            },
            ensure_ascii=False,
            indent=2,
        )
        + "\n",
    )
    run("git", "add", "README.md", "index/packages.json", "index/fixture-v1.tgz", cwd=root)
    run("git", "commit", "-q", "-m", "initial fixture commit", cwd=root)
    write(root / "README.md", "tracked file updated\n")
    write(root / "EXTRA.txt", "new untracked file\n")
    return root


def materialize(repo: Path) -> tuple[Path, Path]:
    temp = Path(tempfile.mkdtemp(prefix="atlas-publication-replay-output-"))
    candidate_manifest = temp / "candidate.json"
    run(
        "python3",
        str(MATERIALIZER),
        "--source-root",
        str(repo),
        "--output-root",
        str(temp / "candidate"),
        "--source-manifest",
        str(temp / "source.json"),
        "--candidate-manifest",
        str(candidate_manifest),
    )
    return temp, candidate_manifest


def verify(repo: Path, candidate_manifest: Path) -> subprocess.CompletedProcess[str]:
    return run(
        "python3",
        str(REPLAY),
        "--repo-root",
        str(repo),
        "--candidate-manifest",
        str(candidate_manifest),
        check=False,
    )


def main() -> None:
    repo = make_repo()
    try:
        temp, candidate_manifest = materialize(repo)
        try:
            run("git", "add", "-A", cwd=repo)
            run("git", "commit", "-q", "-m", "commit candidate snapshot", cwd=repo)
            if verify(repo, candidate_manifest).returncode != 0:
                raise AssertionError("clean replay should pass after committing the candidate snapshot")

            write(repo / "README.md", "dirty after commit\n")
            if verify(repo, candidate_manifest).returncode == 0:
                raise AssertionError("dirty clean-tree replay was not rejected")
            run("git", "add", "README.md", cwd=repo)
            run("git", "commit", "-q", "-m", "drift after candidate audit", cwd=repo)
            if verify(repo, candidate_manifest).returncode == 0:
                raise AssertionError("content drift after candidate audit was not rejected")
        finally:
            shutil.rmtree(temp)

        temp, candidate_manifest = materialize(repo)
        try:
            data = json.loads(candidate_manifest.read_text(encoding="utf-8"))
            data["tracked_present"] = data["tracked_present"][:-1]
            candidate_manifest.write_text(json.dumps(data, ensure_ascii=False, indent=2, sort_keys=True) + "\n", encoding="utf-8")
            if verify(repo, candidate_manifest).returncode == 0:
                raise AssertionError("tampered candidate manifest was not rejected")
        finally:
            shutil.rmtree(temp)
    finally:
        shutil.rmtree(repo)

    print("Publication post-commit replay negative合格: dirty replay, content drift, candidate manifest tampering を拒否")


if __name__ == "__main__":
    main()
