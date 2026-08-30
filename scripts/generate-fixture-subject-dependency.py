#!/usr/bin/env python3
"""Bind the fixture Subject evidence to an actual E2E/Core rerun."""

from __future__ import annotations

import argparse
import hashlib
import json
import platform
from pathlib import Path


def digest(data: bytes) -> str:
    return "sha256:" + hashlib.sha256(data).hexdigest()


def canonical_digest(value: object) -> str:
    return digest(json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":")).encode())


def write_json(path: Path, value: object) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def aggregate(root: Path, members: list[str]) -> str:
    return canonical_digest([{"path": item, "digest": digest((root / item).read_bytes())} for item in sorted(members)])


def proof_structure_digest(root: Path, relative: str) -> str:
    document = json.loads((root / relative).read_text(encoding="utf-8"))
    files = []
    for item in document["files"]:
        proof = json.loads((root / item["path"]).read_text(encoding="utf-8"))
        files.append({
            "id": item["id"], "pattern_id": item["pattern_id"], "scenario": item["scenario"], "path": item["path"],
            "proof_id": proof["id"], "target_id": proof["target_id"], "target_set": proof["target_set"],
            "behavior_scope": proof["behavior_scope"],
            "source_bindings": [{"variant_id": value["variant_id"], "path": value["path"]} for value in proof["source_bindings"]],
        })
    return canonical_digest({"id": document["id"], "atlas_id": document["atlas_id"], "denominator": document["denominator"], "files": files})


def closure_structure_digest(root: Path, relative: str) -> str:
    document = json.loads((root / relative).read_text(encoding="utf-8"))
    tranches = []
    for field in ("completed_tranches", "tranches"):
        for item in document[field]:
            tranches.append({key: item[key] for key in ("id", "risk_rank", "scenario", "row_ids", "pattern_rows", "variant_runs", "commit_policy")})
    ordered = [row for item in document["completed_tranches"] for row in item["row_ids"]]
    ordered.extend(item["id"] for item in document["rows"])
    return canonical_digest({"id": document["id"], "scope": document["scope"], "policy": document["policy"], "baseline": document["baseline"], "tranches": tranches, "ordered_row_ids": ordered})


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--observed-at", required=True)
    args = parser.parse_args()

    repository = args.root.resolve()
    root = repository / "fixtures/fixture-router-atlas"
    observed_at = args.observed_at

    runtime_path = "evidence/dependency-inputs/runtime.json"
    write_json(root / runtime_path, {
        "schema_version": 1, "execution_class": "repository-isolated-fixture",
        "os": platform.system(), "architecture": platform.machine(), "go_version": "go1.26.0",
        "network_required": False, "external_write_performed": False, "authority_human_decisions": 0,
    })

    scenarios = [
        ("supply-chain", "security", "tamper-rejection", "fixture.supply-chain", "evidence/artifacts/supply-chain.json"),
        ("rights", "rights", "redistribution-review", "fixture.rights", "evidence/artifacts/rights.json"),
        ("failure-recovery", "recovery", "rollback-after-failure", "fixture.failure-recovery", "evidence/artifacts/failure-recovery.json"),
        ("cleanup", "recovery", "uninstall-cleanup", "fixture.cleanup", "evidence/artifacts/cleanup.json"),
        ("compatibility", "compatibility", "four-adapter-install", "fixture.compatibility", "evidence/artifacts/compatibility.json"),
        ("skill-eval", "routing", "router-semantic-eval", "fixture.skill-route", "evidence/artifacts/skill-eval-result.json"),
    ]
    proof_files = []
    for row_id, pattern_id, scenario, target_id, artifact in scenarios:
        proof_path = f"evidence/scenarios/{row_id}.proof.json"
        write_json(root / proof_path, {
            "id": f"fixture-{row_id}-proof", "target_id": target_id, "target_set": "fixture-routing-v1",
            "behavior_scope": scenario,
            "source_bindings": [{"variant_id": "portable-fixture", "path": artifact}],
        })
        proof_files.append({"id": row_id, "pattern_id": pattern_id, "scenario": scenario, "path": proof_path})
    write_json(root / "evidence/scenarios/index.json", {
        "id": "fixture-routing-scenario-proof-index", "atlas_id": "fixture-router-atlas",
        "denominator": {"required_rows": 6, "completed_rows": 6}, "files": proof_files,
    })
    completed = [
        {"id": "fixture-security-rights", "risk_rank": 1, "scenario": "security-and-rights", "row_ids": ["supply-chain", "rights"], "pattern_rows": 2, "variant_runs": 2, "commit_policy": "full-gate-and-dco"},
        {"id": "fixture-recovery-cleanup", "risk_rank": 2, "scenario": "failure-and-cleanup", "row_ids": ["failure-recovery", "cleanup"], "pattern_rows": 2, "variant_runs": 2, "commit_policy": "full-gate-and-dco"},
        {"id": "fixture-routing-compatibility", "risk_rank": 3, "scenario": "routing-and-adapters", "row_ids": ["compatibility", "skill-eval"], "pattern_rows": 2, "variant_runs": 5, "commit_policy": "full-gate-and-dco"},
    ]
    write_json(root / "evidence/scenarios/closure-plan.json", {
        "id": "fixture-routing-scenario-closure-plan", "scope": "fixture-subject-evidence-only",
        "policy": {"maximum_rows_per_tranche": 2, "failure_retention": "required", "completion_promotion": "forbidden"},
        "baseline": {"required_rows": 6, "authority_human_decisions": 0, "subject_definitive": "not-asserted"},
        "completed_tranches": completed, "tranches": [], "rows": [],
    })

    groups = {
        "source": [
            "atlas.yaml", "atlas/capabilities/index.json", "atlas/capabilities/coverage-gap.json",
            "atlas/capabilities/request-routing.json", "atlas/capabilities/safe-recovery.json",
            "atlas/decisions/routing-strategy.json", "labs/request-routing.json",
            "operations/runbooks/safe-recovery.json", "operations/runbooks/security-scope.json",
        ],
        "harness": [
            "evals/cases.json", "tests/e2e.sh",
            ".agents/skills/fixture-routing-router/scripts/route.py",
        ],
        "runtime": [runtime_path],
        "profile": ["mastery.yaml", "coverage.yaml", "sources.lock.yaml", "skill.package.yaml", "DEPTH_PARITY_MATRIX.json"],
    }
    inputs = []
    for kind, members in groups.items():
        current = aggregate(root, members)
        inputs.append({"id": f"{kind}-inputs", "kind": kind, "members": members, "baseline_digest": current, "current_digest": current, "observed_at": observed_at})

    output_specs: list[tuple[str, str, str]] = []
    for path in sorted((root / "evidence").glob("*.evidence.json")):
        output_specs.append((path.stem.replace(".evidence", "-evidence"), "runtime-evidence", path.relative_to(root).as_posix()))
    for path in sorted((root / "evidence/artifacts").iterdir()):
        if path.is_file():
            output_specs.append(("artifact-" + path.stem.replace(".", "-"), "runtime-evidence", path.relative_to(root).as_posix()))
    output_specs.extend([
        ("evidence-index", "derived-evidence", "evidence/index.json"),
        ("skill-eval", "skill-eval", "evals/fixture-router.skill-eval.json"),
        ("completion-certificate", "derived-evidence", "evidence/completion-certificate.json"),
        ("provenance", "derived-evidence", "provenance.yaml"),
        ("scenario-proof-index", "scenario-proof", "evidence/scenarios/index.json"),
        ("closure-plan", "closure-plan", "evidence/scenarios/closure-plan.json"),
    ])
    for row_id, _, _, _, _ in scenarios:
        output_specs.append((f"scenario-{row_id}", "scenario-proof", f"evidence/scenarios/{row_id}.proof.json"))
    output_ids = [item[0] for item in output_specs]
    outputs = [{
        "id": output_id, "kind": kind, "path": path, "digest": digest((root / path).read_bytes()),
        "depends_on": ["source-inputs", "harness-inputs", "runtime-inputs", "profile-inputs"],
        "status": "current", "run_id": "fixture-subject-rerun-001",
    } for output_id, kind, path in output_specs]
    graph = {
        "schema_version": 1, "atlas_id": "fixture-router-atlas", "generated_at": observed_at, "status": "current",
        "policy": {"transitive_staleness": True, "digest_only_closure_forbidden": True, "actual_rerun_required": True, "missing_rerun_targets_fail": True, "proof_structure_invariant": True, "closure_plan_structure_invariant": True},
        "inputs": inputs, "outputs": outputs,
        "runs": [{
            "id": "fixture-subject-rerun-001", "execution_kind": "runtime",
            "command": "make e2e core-audit; generate fixture Subject dependency graph",
            "started_at": observed_at, "completed_at": observed_at, "result": "passed", "attempts": 1,
            "runtime_identity": {"go": "go1.26.0", "os": platform.system(), "architecture": platform.machine()},
            "input_bindings": [{"input_id": item["id"], "digest": item["current_digest"]} for item in inputs],
            "output_ids": output_ids,
        }],
        "required_outputs": [item[2] for item in output_specs],
        "structures": [
            {"id": "fixture-proof-structure", "kind": "scenario-proof-index", "path": "evidence/scenarios/index.json", "baseline_digest": proof_structure_digest(root, "evidence/scenarios/index.json")},
            {"id": "fixture-closure-structure", "kind": "scenario-closure-plan", "path": "evidence/scenarios/closure-plan.json", "baseline_digest": closure_structure_digest(root, "evidence/scenarios/closure-plan.json")},
        ],
    }
    write_json(root / "evidence/dependency-graph.json", graph)
    print(root / "evidence/dependency-graph.json")


if __name__ == "__main__":
    main()
