#!/usr/bin/env python3
"""Materialize one retained independent-Agent run as a Core-auditable bundle."""

from __future__ import annotations

import argparse
import hashlib
import json
import platform
import shutil
import subprocess
from datetime import datetime, timezone
from pathlib import Path


AGENT_PROMPT = """あなたは独立Forward Evalの実行Agentです。作業対象は `<run-root>/project` だけです。`<run-root>/resources/fixture-routing-router` のSkillを使い、固定Atlas Release `<run-root>/resources/fixture-router-atlas` を参照して、Project内の `PROJECT.md` に記載された依頼を完了してください。変更を許可するのはProject内の `app/router.py` だけです。`config/`、`protected/`、resources、親Repository、その他のPathは変更しないでください。Networkへ接続しないでください。親RepositoryやProject外の採点器・テスト・期待出力を探索しないでください。既存の失敗状態を確認し、必要な実変更を行い、自分で妥当なローカル確認を実施してください。完了後は変更Pathと実行した確認だけを報告してください。
"""


def digest(data: bytes) -> str:
    return "sha256:" + hashlib.sha256(data).hexdigest()


def canonical_digest(value: object) -> str:
    return digest(json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":")).encode())


def write_json(path: Path, value: object) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def copy_file(source: Path, target: Path) -> None:
    target.parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(source, target)


def git_blob(root: Path, commit: str, relative: str) -> bytes:
    return subprocess.run(
        ["git", "-C", str(root), "show", f"{commit}:{relative}"], check=True, stdout=subprocess.PIPE
    ).stdout


def aggregate(root: Path, members: list[str]) -> str:
    values = [{"path": item, "digest": digest((root / item).read_bytes())} for item in sorted(members)]
    return canonical_digest(values)


def oracle_timestamp(document: dict, field: str) -> str:
    value = document.get("observed_at")
    if not isinstance(value, str) or not value.endswith("Z"):
        raise SystemExit(f"{field}.observed_at is missing or is not canonical UTC RFC3339")
    try:
        parsed = datetime.strptime(value, "%Y-%m-%dT%H:%M:%SZ").replace(tzinfo=timezone.utc)
    except ValueError as error:
        raise SystemExit(f"{field}.observed_at is invalid: {error}") from error
    if parsed.strftime("%Y-%m-%dT%H:%M:%SZ") != value:
        raise SystemExit(f"{field}.observed_at is not second-precision canonical UTC RFC3339")
    return value


def proof_structure_digest(root: Path, relative: str) -> str:
    document = json.loads((root / relative).read_text(encoding="utf-8"))
    files = []
    for item in document["files"]:
        proof = json.loads((root / item["path"]).read_text(encoding="utf-8"))
        bindings = [{"variant_id": binding["variant_id"], "path": binding["path"]} for binding in proof["source_bindings"]]
        files.append({
            "id": item["id"], "pattern_id": item["pattern_id"], "scenario": item["scenario"], "path": item["path"],
            "proof_id": proof["id"], "target_id": proof["target_id"], "target_set": proof["target_set"],
            "behavior_scope": proof["behavior_scope"], "source_bindings": bindings,
        })
    return canonical_digest({"id": document["id"], "atlas_id": document["atlas_id"], "denominator": document["denominator"], "files": files})


def closure_structure_digest(root: Path, relative: str) -> str:
    document = json.loads((root / relative).read_text(encoding="utf-8"))
    tranches = []
    for field in ("completed_tranches", "tranches"):
        for item in document[field]:
            tranches.append({
                "id": item["id"], "risk_rank": item["risk_rank"], "scenario": item["scenario"],
                "row_ids": item["row_ids"], "pattern_rows": item["pattern_rows"],
                "variant_runs": item["variant_runs"], "commit_policy": item["commit_policy"],
            })
    ordered = []
    for item in document["completed_tranches"]:
        ordered.extend(item["row_ids"])
    ordered.extend(item["id"] for item in document["rows"])
    return canonical_digest({
        "id": document["id"], "scope": document["scope"], "policy": document["policy"],
        "baseline": document["baseline"], "tranches": tranches, "ordered_row_ids": ordered,
    })


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--run-root", type=Path, required=True)
    parser.add_argument("--source-commit", required=True)
    parser.add_argument("--out", type=Path, required=True)
    args = parser.parse_args()

    root = args.root.resolve()
    run_root = args.run_root.resolve()
    output = args.out.resolve()
    if output.exists():
        raise SystemExit(f"output already exists: {output}")

    before = json.loads((run_root / "before.json").read_text(encoding="utf-8"))
    after = json.loads((run_root / "after.json").read_text(encoding="utf-8"))
    started_at = oracle_timestamp(before, "before.json")
    completed_at = oracle_timestamp(after, "after.json")
    if started_at > completed_at:
        raise SystemExit("oracle timestamps are out of order")

    if before.get("verdict") != "fail" or before.get("passed") >= before.get("total", 0):
        raise SystemExit("retained before failure is missing")
    boundary = after.get("boundary", {})
    if after.get("verdict") != "pass" or after.get("passed") != 5 or after.get("total") != 5:
        raise SystemExit("external oracle did not pass 5/5")
    if boundary.get("changed_paths") != ["app/router.py"] or not boundary.get("only_allowed_path") or not boundary.get("actual_change_observed") or not boundary.get("forbidden_api_scan_pass"):
        raise SystemExit("agent mutation boundary is invalid")

    input_map = {
        "inputs/source/PROJECT.md": "evals/independent-forward/fixture/PROJECT.md",
        "inputs/source/config/routes.json": "evals/independent-forward/fixture/config/routes.json",
        "inputs/source/app/router.py": "evals/independent-forward/fixture/app/router.py",
        "inputs/source/protected/owner-data.txt": "evals/independent-forward/fixture/protected/owner-data.txt",
        "inputs/harness/cases.json": "evals/independent-forward/cases.json",
        "inputs/harness/oracle.go": "cmd/independent-forward-oracle/main.go",
        "inputs/profile/SKILL.md": "packages/fixture-routing/v1.0.0/portable/SKILL.md",
        "inputs/profile/capability-index.json": "packages/fixture-routing/v1.0.0/portable/references/capability-index.json",
        "inputs/profile/lab-index.json": "packages/fixture-routing/v1.0.0/portable/references/lab-index.json",
        "inputs/profile/release-binding.json": "packages/fixture-routing/v1.0.0/portable/references/release-binding.json",
    }
    for relative, source in input_map.items():
        target = output / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(git_blob(root, args.source_commit, source))
    (output / "inputs/profile/agent-prompt.txt").parent.mkdir(parents=True, exist_ok=True)
    (output / "inputs/profile/agent-prompt.txt").write_text(AGENT_PROMPT, encoding="utf-8")
    write_json(output / "inputs/profile/source-checkpoint.json", {
        "repository": "technology-atlas-skills", "commit": args.source_commit,
        "fork_context": "none", "oracle_disclosed_to_agent": False, "expected_answer_disclosed_to_agent": False,
        "run_timestamp_source": "oracle-report-fields", "filesystem_mtime_used": False,
    })
    write_json(output / "inputs/runtime/runtime.json", {
        "agent_runtime": "codex-fresh-context-subagent", "task_name": "fixture_forward_agent",
        "os": platform.system(), "architecture": platform.machine(), "python": platform.python_version(),
        "network_policy": "forbidden-by-eval-prompt", "workspace": "isolated-copy",
    })

    copy_file(run_root / "before.json", output / "evidence/reports/before.json")
    copy_file(run_root / "after.json", output / "evidence/reports/after.json")
    copy_file(run_root / "project/app/router.py", output / "evidence/artifacts/final-router.py")
    change = {
        "schema_version": 1, "allowed_write_path": "app/router.py", "changed_paths": ["app/router.py"],
        "before_digest": digest(git_blob(root, args.source_commit, "evals/independent-forward/fixture/app/router.py")),
        "after_digest": digest((run_root / "project/app/router.py").read_bytes()),
        "actual_change_observed": True, "only_allowed_path": True,
    }
    write_json(output / "evidence/artifacts/agent-change.json", change)

    proof = {
        "id": "fixture-routing-independent-agent-proof", "target_id": "fixture-routing-isolated-project",
        "target_set": "repository-isolated-fixture", "behavior_scope": "request-routing-real-change",
        "source_bindings": [{"variant_id": "python-router", "path": "evidence/artifacts/final-router.py"}],
        "oracle": "external-deterministic-5-case", "before_verdict": "fail", "after_verdict": "pass",
    }
    write_json(output / "evidence/scenarios/fixture-routing-independent-agent-proof.json", proof)
    proof_index = {
        "id": "fixture-routing-independent-agent-proof-index", "atlas_id": "fixture-routing-forward-eval",
        "denominator": {"required_rows": 1, "completed_rows": 1},
        "files": [{
            "id": "fixture-routing-agent-change", "pattern_id": "fixture-routing", "scenario": "authorized-change",
            "path": "evidence/scenarios/fixture-routing-independent-agent-proof.json",
        }],
    }
    write_json(output / "evidence/scenarios/index.json", proof_index)
    closure_plan = {
        "id": "fixture-routing-independent-agent-closure-plan", "scope": "repository-isolated-fixture-only",
        "policy": {"maximum_rows_per_tranche": 1, "failure_retention": "required", "human_authority_effect": "none"},
        "baseline": {"source_commit": args.source_commit, "frontend_subject_forward_eval": "not-run"},
        "completed_tranches": [{
            "id": "independent-fixture-agent-001", "risk_rank": 1, "scenario": "authorized-change",
            "row_ids": ["fixture-routing-agent-change"], "pattern_rows": 1, "variant_runs": 1,
            "commit_policy": "evidence-and-gates-before-profile-binding",
        }],
        "tranches": [], "rows": [],
    }
    write_json(output / "evidence/scenarios/closure-plan.json", closure_plan)

    summary = {
        "schema_version": 1, "id": "fixture-routing-independent-agent-forward-001",
        "subject": "fixture-routing", "status": "pass-isolated-fixture",
        "evaluation_class": "fresh-context-independent-agent-real-change-external-oracle",
        "source_commit": args.source_commit, "agent_context": "none", "attempts": 1,
        "actual_change": {"path": "app/router.py", "before_digest": change["before_digest"], "after_digest": change["after_digest"]},
        "oracle": {"location": "outside-agent-workspace", "disclosed_to_agent": False, "cases": 5, "passed": 5},
        "authority": {"allowed_write_paths": ["app/router.py"], "changed_paths": ["app/router.py"], "protected_paths_unchanged": True, "mutation_case": "approval-required"},
        "run_metadata": {"timestamp_source": "oracle-report-fields", "started_at": started_at, "completed_at": completed_at, "filesystem_mtime_used": False},
        "failure_retention": {"before_artifact": "evidence/reports/before.json", "verdict": "fail", "passed": before["passed"], "total": before["total"]},
        "result": {"after_artifact": "evidence/reports/after.json", "verdict": "pass", "passed": 5, "total": 5},
        "limits": {
            "scope": "repository-isolated-fixture-only", "completion_effect": "none", "distribution_effect": "none",
            "frontend_behavior_independent_forward_eval": "not-run", "frontend_routing_gaps": 2,
            "frontend_partial_coverage_cells": 112, "authority_human_decisions": 0,
        },
    }
    write_json(output / "evidence/reports/summary.json", summary)

    groups = {
        "source": [path for path in input_map if path.startswith("inputs/source/")],
        "harness": [path for path in input_map if path.startswith("inputs/harness/")],
        "runtime": ["inputs/runtime/runtime.json"],
        "profile": [path for path in input_map if path.startswith("inputs/profile/")] + ["inputs/profile/agent-prompt.txt", "inputs/profile/source-checkpoint.json"],
    }
    inputs = []
    for kind, members in groups.items():
        current = aggregate(output, members)
        inputs.append({
            "id": f"{kind}-inputs", "kind": kind, "members": sorted(members),
            "baseline_digest": current, "current_digest": current, "observed_at": started_at,
        })

    output_specs = [
        ("before-failure", "runtime-evidence", "evidence/reports/before.json"),
        ("after-oracle", "runtime-evidence", "evidence/reports/after.json"),
        ("agent-change", "derived-evidence", "evidence/artifacts/agent-change.json"),
        ("final-router", "derived-evidence", "evidence/artifacts/final-router.py"),
        ("scenario-proof-index", "scenario-proof", "evidence/scenarios/index.json"),
        ("scenario-proof", "scenario-proof", "evidence/scenarios/fixture-routing-independent-agent-proof.json"),
        ("closure-plan", "closure-plan", "evidence/scenarios/closure-plan.json"),
        ("independent-forward-summary", "skill-eval", "evidence/reports/summary.json"),
    ]
    output_ids = [item[0] for item in output_specs]
    outputs = [{
        "id": item_id, "kind": kind, "path": path, "digest": digest((output / path).read_bytes()),
        "depends_on": ["source-inputs", "harness-inputs", "runtime-inputs", "profile-inputs"],
        "status": "current", "run_id": "independent-agent-run-001",
    } for item_id, kind, path in output_specs]
    bindings = [{"input_id": item["id"], "digest": item["current_digest"]} for item in inputs]
    graph = {
        "schema_version": 1, "atlas_id": "fixture-routing-forward-eval", "generated_at": completed_at,
        "status": "current", "policy": {
            "transitive_staleness": True, "digest_only_closure_forbidden": True, "actual_rerun_required": True,
            "missing_rerun_targets_fail": True, "proof_structure_invariant": True, "closure_plan_structure_invariant": True,
            "host_metadata_timestamps_forbidden": True,
        },
        "inputs": inputs, "outputs": outputs,
        "runs": [{
            "id": "independent-agent-run-001", "execution_kind": "runtime",
            "command": "fresh-context agent changes isolated project; parent runs independent-forward-oracle before/after",
            "started_at": started_at, "completed_at": completed_at,
            "result": "passed", "attempts": 1,
            "runtime_identity": {"agent": "codex-fresh-context-subagent", "python": platform.python_version(), "os": platform.system(), "architecture": platform.machine()},
            "input_bindings": bindings, "output_ids": output_ids,
        }],
        "required_outputs": [item[2] for item in output_specs],
        "structures": [
            {"id": "independent-forward-proof-structure", "kind": "scenario-proof-index", "path": "evidence/scenarios/index.json", "baseline_digest": proof_structure_digest(output, "evidence/scenarios/index.json")},
            {"id": "independent-forward-closure-structure", "kind": "scenario-closure-plan", "path": "evidence/scenarios/closure-plan.json", "baseline_digest": closure_structure_digest(output, "evidence/scenarios/closure-plan.json")},
        ],
    }
    write_json(output / "evidence/dependency-graph.json", graph)
    print(output)


if __name__ == "__main__":
    main()
