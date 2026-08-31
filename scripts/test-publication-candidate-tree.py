#!/usr/bin/env python3
"""Negative fixtures for exact pre-commit publication candidate tree materialization."""

from __future__ import annotations

import json
import shutil
import subprocess
import tarfile
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
MATERIALIZER = ROOT / "scripts/materialize-publication-candidate-tree.py"
VERIFIER = ROOT / "scripts/verify-publication-candidate-tree.py"


def run(*args: str, cwd: Path | None = None, check: bool = True) -> subprocess.CompletedProcess[str]:
    return subprocess.run(args, cwd=cwd, text=True, capture_output=True, check=check)


def write(path: Path, content: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content, encoding="utf-8")


def make_repo() -> Path:
    root = Path(tempfile.mkdtemp(prefix="atlas-publication-candidate-"))
    run("git", "init", "-q", "-b", "main", cwd=root)
    run("git", "config", "user.name", "Atlas Candidate Fixture", cwd=root)
    run("git", "config", "user.email", "atlas-candidate-fixture@example.invalid", cwd=root)
    write(root / "README.md", "safe tracked file\n")
    archive = root / "index" / "fixture-v1.tgz"
    archive.parent.mkdir(parents=True, exist_ok=True)
    with tarfile.open(archive, "w:gz") as tar:
        payload = root / "payload.txt"
        payload.write_text("safe archive payload\n", encoding="utf-8")
        tar.add(payload, arcname="payload.txt")
        payload.unlink()
    digest = run("openssl", "dgst", "-sha256", str(archive)).stdout.strip().split()[-1]
    packages = {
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
    }
    write(root / "index" / "packages.json", json.dumps(packages, ensure_ascii=False, indent=2) + "\n")
    run("git", "add", "README.md", "index/packages.json", "index/fixture-v1.tgz", cwd=root)
    run("git", "commit", "-q", "-m", "initial fixture commit", cwd=root)
    write(root / "README.md", "safe tracked file updated\n")
    write(root / "EXTRA.txt", "safe untracked file\n")
    return root


def secret_fixture_value() -> str:
    return "github" + "_pat_" + "abcdefghijklmnopqrstuvwxyz123456" + "\n"


def private_path_fixture_value() -> str:
    return "/" + "Users" + "/example/" + "private" + "-" + "code" + "\n"


def materialize(repo: Path) -> tuple[Path, Path, Path, Path]:
    temp = Path(tempfile.mkdtemp(prefix="atlas-publication-candidate-output-"))
    candidate = temp / "candidate"
    source_manifest = temp / "source.json"
    candidate_manifest = temp / "candidate.json"
    run(
        "python3",
        str(MATERIALIZER),
        "--source-root",
        str(repo),
        "--output-root",
        str(candidate),
        "--source-manifest",
        str(source_manifest),
        "--candidate-manifest",
        str(candidate_manifest),
    )
    return temp, candidate, source_manifest, candidate_manifest


def expect_materialize_fail(name: str, repo: Path, output_root: Path, source_manifest: Path, candidate_manifest: Path) -> None:
    result = run(
        "python3",
        str(MATERIALIZER),
        "--source-root",
        str(repo),
        "--output-root",
        str(output_root),
        "--source-manifest",
        str(source_manifest),
        "--candidate-manifest",
        str(candidate_manifest),
        check=False,
    )
    if result.returncode == 0:
        raise AssertionError(f"materializer accepted invalid output root: {name}")


def expect_fail(name: str, repo: Path, candidate: Path, source_manifest: Path, candidate_manifest: Path) -> None:
    result = run(
        "python3",
        str(VERIFIER),
        "--source-root",
        str(repo),
        "--candidate-root",
        str(candidate),
        "--source-manifest",
        str(source_manifest),
        "--candidate-manifest",
        str(candidate_manifest),
        check=False,
    )
    if result.returncode == 0:
        raise AssertionError(f"negative fixture accepted: {name}")


def expect_direct_root_fail(repo: Path, source_manifest: Path, candidate_manifest: Path) -> None:
    result = run(
        "python3",
        str(VERIFIER),
        "--source-root",
        str(repo),
        "--candidate-root",
        str(repo),
        "--source-manifest",
        str(source_manifest),
        "--candidate-manifest",
        str(candidate_manifest),
        check=False,
    )
    if result.returncode == 0:
        raise AssertionError("dirty live root direct scan was not rejected")


def main() -> None:
    repo = make_repo()
    try:
        temp, candidate, source_manifest, candidate_manifest = materialize(repo)
        try:
            run(
                "python3",
                str(VERIFIER),
                "--source-root",
                str(repo),
                "--candidate-root",
                str(candidate),
                "--source-manifest",
                str(source_manifest),
                "--candidate-manifest",
                str(candidate_manifest),
            )
            run("git", "rm", "-q", "EXTRA.txt", cwd=candidate)
            run("git", "commit", "-q", "-m", "omit untracked candidate file", cwd=candidate)
            expect_fail("untracked-omitted", repo, candidate, source_manifest, candidate_manifest)
        finally:
            shutil.rmtree(temp)

        temp, candidate, source_manifest, candidate_manifest = materialize(repo)
        try:
            write(repo / "README.md", "safe tracked file drifted after manifest\n")
            expect_fail("source-drift-after-manifest", repo, candidate, source_manifest, candidate_manifest)
        finally:
            shutil.rmtree(temp)

        write(repo / "README.md", "safe tracked file updated\n")
        write(repo / "EXTRA.txt", secret_fixture_value())
        temp, candidate, source_manifest, candidate_manifest = materialize(repo)
        try:
            expect_fail("secret-pattern", repo, candidate, source_manifest, candidate_manifest)
        finally:
            shutil.rmtree(temp)

        write(repo / "EXTRA.txt", private_path_fixture_value())
        temp, candidate, source_manifest, candidate_manifest = materialize(repo)
        try:
            expect_fail("absolute-path", repo, candidate, source_manifest, candidate_manifest)
        finally:
            expect_direct_root_fail(repo, source_manifest, candidate_manifest)
            shutil.rmtree(temp)

        temp = Path(tempfile.mkdtemp(prefix="atlas-publication-candidate-existing-output-"))
        try:
            existing = temp / "existing-candidate"
            existing.mkdir()
            expect_materialize_fail(
                "existing-output-root",
                repo,
                existing,
                temp / "source.json",
                temp / "candidate.json",
            )
        finally:
            shutil.rmtree(temp)

        temp = Path(tempfile.mkdtemp(prefix="atlas-publication-candidate-inside-repo-"))
        try:
            expect_materialize_fail(
                "nested-output-root",
                repo,
                repo / ".tmp-publication-candidate",
                temp / "source.json",
                temp / "candidate.json",
            )
        finally:
            shutil.rmtree(temp)
    finally:
        shutil.rmtree(repo)

    print("Publication candidate tree negative合格: invalid output root, untracked omission, source drift, secret/private leak, dirty live root direct scan を拒否")


if __name__ == "__main__":
    main()
