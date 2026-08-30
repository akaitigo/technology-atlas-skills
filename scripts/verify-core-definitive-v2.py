#!/usr/bin/env python3
"""固定Core Definitive v2契約とSkills配布境界をtracked inputから検証する。"""

from __future__ import annotations

import argparse
import hashlib
import json
import re
import subprocess
import sys
from pathlib import Path

CORE_COMMIT = "072d7ca77981f51754e824d70c6d4ecd55ea67e5"
SHA256_RE = re.compile(r"^sha256:[0-9a-f]{64}$")
EXPECTED_GAPS = {
    "depth-parity",
    "authority-human-decisions",
    "routing-gaps",
    "partial-coverage-cells",
    "independent-forward-eval",
    "evidence-dependency",
}
FE_GAP_IDS = {
    "skill.operate.foundations-mechanics",
    "skill.troubleshoot.foundations-mechanics",
}


def fail(message: str) -> None:
    raise ValueError(message)


def load_json(path: Path) -> dict:
    with path.open("r", encoding="utf-8") as stream:
        value = json.load(stream)
    if not isinstance(value, dict):
        fail(f"JSON objectではありません: {path}")
    return value


def digest(data: bytes) -> str:
    return "sha256:" + hashlib.sha256(data).hexdigest()


def git_object(core_root: Path, commit: str, relative: str) -> bytes:
    if relative.startswith("/") or ".." in Path(relative).parts:
        fail(f"Core contract pathが不正です: {relative}")
    result = subprocess.run(
        ["git", "-C", str(core_root), "show", f"{commit}:{relative}"],
        check=False,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )
    if result.returncode != 0:
        fail(f"固定Core artifactを取得できません: {relative}")
    return result.stdout


def expected_profile(lock: dict, lock_digest: str) -> dict:
    return {
        "schema_version": 1,
        "contract_state": "main-final",
        "core_commit": CORE_COMMIT,
        "definitive_gate_version": 2,
        "bounded_completion_class": "bounded-complete",
        "subject_definitive_class": "subject-definitive",
        "v1_certificate_handling": "historical-bounded-complete-only",
        "promotion_policy": "fail-closed-unless-core-definitive-gate-passes",
        "required_gap_dimensions": lock["required_gap_dimensions"],
        "reference": {
            "path": "contracts/core-definitive-v2.lock.json",
            "digest": lock_digest,
        },
    }


def verify(root: Path, core_root: Path, lock_path: Path, index_path: Path) -> None:
    lock_data = lock_path.read_bytes()
    lock = load_json(lock_path)
    if (
        lock.get("schema_version") != 1
        or lock.get("repository") != "akaitigo/reference-atlas-core"
        or lock.get("branch") != "main"
        or lock.get("commit") != CORE_COMMIT
        or lock.get("contract_state") != "main-final"
        or lock.get("definitive_gate_version") != 2
        or lock.get("bounded_completion_class") != "bounded-complete"
        or lock.get("subject_definitive_class") != "subject-definitive"
        or lock.get("v1_certificate_handling") != "historical-bounded-complete-only"
        or lock.get("promotion_policy") != "fail-closed-unless-core-definitive-gate-passes"
        or set(lock.get("required_gap_dimensions", [])) != EXPECTED_GAPS
    ):
        fail("Core Definitive v2 lockの意味論が不正です")

    artifacts = lock.get("artifacts")
    if not isinstance(artifacts, list) or len(artifacts) != 30:
        fail("Core Definitive v2 artifact集合が縮小されています")
    paths: set[str] = set()
    for artifact in artifacts:
        relative = artifact.get("path")
        expected = artifact.get("digest")
        if not isinstance(relative, str) or relative in paths or not SHA256_RE.match(str(expected)):
            fail("Core Definitive v2 artifact entryが不正です")
        paths.add(relative)
        if digest(git_object(core_root, CORE_COMMIT, relative)) != expected:
            fail(f"Core Definitive v2 artifact digestが一致しません: {relative}")

    core_lock = load_json(root / "contracts/core.lock.json")
    if (
        core_lock.get("commit") != CORE_COMMIT
        or core_lock.get("contract_state") != "main-final"
        or core_lock.get("definitive_gate_version") != 2
        or set(core_lock.get("contracts", [])) != paths
    ):
        fail("共通Core lockがDefinitive v2 artifact集合と一致しません")

    suite = load_json(root / "evals/definitive-gate-v2-preparation/cases.json")
    cases = suite.get("cases", [])
    if suite.get("core_contract_state") != "main-final" or len(cases) < 6:
        fail("Core Definitive v2 Eval suiteが未確定または縮小されています")
    for case in cases:
        if case.get("status") != "required" or case.get("skip") or case.get("disabled") or case.get("optional"):
            fail(f"Core Definitive v2 Eval caseが無効化されています: {case.get('id')}")

    index = load_json(index_path)
    if index.get("schema_version") != 12 or index.get("sequence", 0) < 14:
        fail("Package IndexがCore Definitive v2 schemaではありません")
    profile = expected_profile(lock, digest(lock_data))
    entries = list(index.get("packages", [])) + list(index.get("subjects", []))
    if len(entries) < 3 or any(entry.get("core_definitive") != profile for entry in entries):
        fail("全Package/Subjectへ同一Core Definitive v2 profileが署名されていません")
    for package in index.get("packages", []):
        completion = package.get("completion", {})
        if (
            completion.get("scope") != "bounded"
            or completion.get("status") != "epoch-complete"
            or completion.get("subject_definitive") != "not-asserted"
        ):
            fail("v1 Packageがbounded-complete履歴境界を越えています")
    frontend = next((item for item in index.get("subjects", []) if item.get("subject") == "frontend-behavior"), None)
    if frontend is None:
        fail("Frontend Behavior Gap entryがありません")
    definitive = frontend.get("definitive_eval", {})
    authority = frontend.get("authority_review", {})
    depth = frontend.get("depth_parity", {})
    dependency = frontend.get("evidence_dependency", {})
    if (
        definitive.get("routing_gaps") != 2
        or set(definitive.get("routing_gap_ids", [])) != FE_GAP_IDS
        or definitive.get("partial_coverage_cells") != 112
        or definitive.get("independent_forward_eval") != "not-run"
        or definitive.get("skill_completion") != "not-asserted"
        or definitive.get("coverage_completion") != "not-asserted"
        or authority.get("human_decisions") != 0
        or depth.get("status") != "incomplete"
        or depth.get("install_eligible") is not False
        or dependency.get("status") != "missing-graph-fail-closed"
    ):
        fail("Core v2 final化によりFE未完Gapが縮小または昇格されています")


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--core-root", type=Path, required=True)
    parser.add_argument("--lock", type=Path)
    parser.add_argument("--index", type=Path)
    args = parser.parse_args()
    root = args.root.resolve()
    try:
        verify(
            root,
            args.core_root.resolve(),
            (args.lock or root / "contracts/core-definitive-v2.lock.json").resolve(),
            (args.index or root / "index/packages.json").resolve(),
        )
    except (OSError, ValueError, json.JSONDecodeError) as error:
        print(f"Core Definitive v2検証拒否: {error}", file=sys.stderr)
        return 1
    print(f"Core Definitive v2検証済み: commit={CORE_COMMIT} state=main-final FE=gap-retained")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
