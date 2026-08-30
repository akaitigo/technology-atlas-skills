#!/usr/bin/env python3
"""Verify a fixed Subject source checkpoint without promoting it to a release."""

from __future__ import annotations

import argparse
import hashlib
import json
import re
import subprocess
from pathlib import Path


SHA256 = re.compile(r"^sha256:[0-9a-f]{64}$")
COMMIT = re.compile(r"^[0-9a-f]{40}$")
EXPECTED_SUBJECT = "argocd"
EXPECTED_ATLAS = "argocd-reference-atlas"
EXPECTED_REPOSITORY = "akaitigo/argocd-reference-atlas"
EXPECTED_COMMIT = "9a92d451641c72671322690cbc6548afbab16a0d"
EXPECTED_REF = "refs/heads/feat/definitive-core-v2"
EXPECTED_ROUTER = ".agents/skills/argocd-atlas-router/scripts/argocd_router.py"
EXPECTED_GAP = "skill.build.failure-recovery"
REQUIRED_ROLES = {
    "router-skill",
    "router-implementation",
    "mastery-contract",
    "depth-parity",
    "definitive-skill-eval",
    "independent-routing-response-eval",
    "evidence-dependency-graph",
    "scenario-proof-index",
    "scenario-closure-plan",
}

RABBITMQ_SUBJECT = "rabbitmq"
RABBITMQ_ATLAS = "rabbitmq-reference-atlas"
RABBITMQ_REPOSITORY = "akaitigo/rabbitmq-reference-atlas"
RABBITMQ_COMMIT = "9c7a9a3a504e68c15554276565e5913a028bd99a"
RABBITMQ_REF = "refs/heads/feature/definitive-coverage-v2"
RABBITMQ_ROUTER = ".agents/skills/rabbitmq-reference-router/scripts/route.py"
RABBITMQ_FAILED_FORWARD_IDS = {
    "forward.choose.queue-type",
    "forward.verify.stomp",
    "forward.operate.metrics",
    "forward.troubleshoot.partition",
}


def fail(message: str) -> None:
    raise SystemExit(f"Subject source checkpoint verification failed: {message}")


def load(path: Path) -> dict:
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as error:
        fail(f"cannot read {path}: {error}")


def digest_bytes(data: bytes) -> str:
    return "sha256:" + hashlib.sha256(data).hexdigest()


def git(source: Path, *args: str, input_data: bytes | None = None) -> bytes:
    result = subprocess.run(
        ["git", "-C", str(source), *args],
        input=input_data,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )
    if result.returncode != 0:
        fail(f"git {' '.join(args)} failed: {result.stderr.decode(errors='replace').strip()}")
    return result.stdout


def source_blob(source: Path, commit: str, relative: str) -> bytes:
    return git(source, "show", f"{commit}:{relative}")


def validate_contract(document: dict) -> None:
    if document.get("schema_version") != 1 or document.get("subject") != EXPECTED_SUBJECT:
        fail("schema or Subject identity drift")
    if document.get("atlas_id") != EXPECTED_ATLAS or document.get("repository") != EXPECTED_REPOSITORY:
        fail("Atlas or repository identity drift")
    if document.get("commit") != EXPECTED_COMMIT or not COMMIT.fullmatch(document.get("commit", "")):
        fail("source commit drift")
    if document.get("source_status") != "fixed-checkpoint-bound-incomplete":
        fail("source checkpoint status escalation")
    if document.get("release_status") != "not-published" or document.get("install_eligible") is not False:
        fail("unpublished checkpoint was promoted to an installable release")
    if any(document.get(field) != "none" for field in ("completion_effect", "distribution_effect")):
        fail("checkpoint changed Completion or distribution status")

    checkpoint = document.get("checkpoint_verification", {})
    expected_checkpoint = {
        "cryptographic_signature": "verified-ed25519",
        "dco": "present",
        "remote_ref": EXPECTED_REF,
        "remote_ref_at_observation": EXPECTED_COMMIT,
        "same_sha_ci": "success",
        "ci_run_id": 33327023613,
        "ci_workflow": "atlas-validate",
        "ci_event": "pull_request",
        "ci_url": "https://github.com/akaitigo/argocd-reference-atlas/actions/runs/33327023613",
    }
    for key, value in expected_checkpoint.items():
        if checkpoint.get(key) != value:
            fail(f"checkpoint verification drift: {key}")
    if not re.fullmatch(r"\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z", checkpoint.get("observed_at", "")):
        fail("checkpoint observed_at is not an explicit run timestamp")

    artifacts = document.get("artifacts", [])
    if len(artifacts) != len(REQUIRED_ROLES):
        fail("required source artifact count drift")
    by_role: dict[str, dict] = {}
    paths: set[str] = set()
    for item in artifacts:
        role = item.get("role", "")
        path = item.get("path", "")
        if role in by_role or role not in REQUIRED_ROLES:
            fail(f"source artifact role is missing or duplicated: {role}")
        if not path or path.startswith("/") or ".." in Path(path).parts or path in paths:
            fail(f"unsafe or duplicate source artifact path: {path}")
        if not SHA256.fullmatch(item.get("digest", "")) or not isinstance(item.get("size_bytes"), int) or item["size_bytes"] < 1:
            fail(f"source artifact digest or size is invalid: {path}")
        by_role[role] = item
        paths.add(path)
    if by_role["router-implementation"]["path"] != EXPECTED_ROUTER:
        fail("Router implementation path drift")

    depth = document.get("depth_parity", {})
    if (
        depth.get("status") != "incomplete"
        or depth.get("reference_role") != "depth-parity"
        or depth.get("total_axes") != 18
        or len(depth.get("satisfied_axes", [])) != 1
        or len(depth.get("partial_axes", [])) != 15
        or len(depth.get("missing_axes", [])) != 2
        or set(depth.get("missing_axes", [])) != {"scenario-performance", "integrated-reference-system"}
        or depth.get("subject_definitive") != "not-asserted"
    ):
        fail("Depth Parity incomplete boundary drift")

    evaluation = document.get("definitive_eval", {})
    if (
        evaluation.get("status") != "incomplete-target-or-routing-gaps"
        or evaluation.get("matrix_cells") != 112
        or evaluation.get("contract_passed") != 112
        or evaluation.get("routed_cells") != 111
        or evaluation.get("routing_gaps") != 1
        or evaluation.get("routing_gap_ids") != [EXPECTED_GAP]
        or evaluation.get("covered_cells") != 64
        or evaluation.get("partial_coverage_cells") != 48
        or evaluation.get("source_boundary_cases") != 7
        or evaluation.get("required_fail_closed_boundaries") != 5
        or evaluation.get("skill_completion") != "not-asserted"
        or evaluation.get("coverage_completion") != "not-asserted"
    ):
        fail("Definitive Eval bounded result drift")

    forward = document.get("forward_eval", {})
    current_router = by_role["router-implementation"]["digest"]
    if (
        forward.get("source_reported_result") != "pass-10-of-10-independent-routing-responses"
        or forward.get("distribution_status") != "not-run"
        or forward.get("reason") != "stale-router-digest-mismatch-and-no-real-change-external-oracle-proof"
        or forward.get("recorded_router_digest") == current_router
        or forward.get("current_router_digest") != current_router
        or not SHA256.fullmatch(forward.get("recorded_router_digest", ""))
        or forward.get("actual_change") is not False
        or forward.get("external_oracle") is not False
        or forward.get("failure_retained") != "not-demonstrated"
    ):
        fail("stale Forward Eval boundary drift")

    dependency = document.get("evidence_dependency", {})
    if (
        dependency.get("source_graph_declared_status") != "current"
        or dependency.get("distribution_status") != "stale-fail-closed"
        or dependency.get("graph_role") != "evidence-dependency-graph"
        or dependency.get("required_router_input") != EXPECTED_ROUTER
        or dependency.get("missing_required_inputs") != [EXPECTED_ROUTER]
        or dependency.get("completion_answer") != "fail-closed"
        or dependency.get("recommendation_answer") != "fail-closed"
        or dependency.get("core_gate") != "not-run-by-distributor"
        or dependency.get("actual_rerun_required") is not True
    ):
        fail("Evidence Dependency fail-closed boundary drift")

    boundary = document.get("verification_boundary", {})
    if boundary != {
        "local_source_verification": "required-not-replaced",
        "public_ci_source_checkout": "not-requested",
        "public_ci_verification": "signed-record-and-tracked-digests-only",
        "authorization_effect": "none",
    }:
        fail("local/public source verification boundary drift")


def validate_live(document: dict, source: Path) -> None:
    commit = document["commit"]
    git(source, "cat-file", "-e", f"{commit}^{{commit}}")
    git(source, "verify-commit", commit)
    message = git(source, "show", "-s", "--format=%B", commit).decode("utf-8", errors="replace")
    if "Signed-off-by:" not in message:
        fail("source checkpoint DCO is absent")
    remote_ref = "refs/remotes/origin/" + document["checkpoint_verification"]["remote_ref"].removeprefix("refs/heads/")
    remote_commit = git(source, "rev-parse", remote_ref).decode().strip()
    ancestry = subprocess.run(
        ["git", "-C", str(source), "merge-base", "--is-ancestor", commit, remote_commit],
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    if ancestry.returncode != 0:
        fail("source checkpoint is not retained by the recorded remote branch")

    by_role = {item["role"]: item for item in document["artifacts"]}
    for item in document["artifacts"]:
        data = source_blob(source, commit, item["path"])
        if digest_bytes(data) != item["digest"] or len(data) != item["size_bytes"]:
            fail(f"source artifact drift: {item['path']}")

    forward = json.loads(source_blob(source, commit, by_role["independent-routing-response-eval"]["path"]))
    recorded_router = forward.get("source_bindings", {}).get("router", {}).get("digest")
    if recorded_router != document["forward_eval"]["recorded_router_digest"]:
        fail("Forward Eval recorded Router digest drift")
    if recorded_router == by_role["router-implementation"]["digest"]:
        fail("Forward Eval is no longer stale; contract must be regenerated from an actual rerun")

    graph = json.loads(source_blob(source, commit, by_role["evidence-dependency-graph"]["path"]))
    harness = next((item for item in graph.get("inputs", []) if item.get("id") == "harness.skill-eval"), None)
    if harness is None or EXPECTED_ROUTER in harness.get("members", []):
        fail("graph Router-input gap changed; contract must be regenerated")
    output = next((item for item in graph.get("outputs", []) if item.get("path") == by_role["independent-routing-response-eval"]["path"]), None)
    if output is None or output.get("digest") != by_role["independent-routing-response-eval"]["digest"]:
        fail("graph Forward Eval output binding drift")
    structure_kinds = {item.get("kind") for item in graph.get("structures", [])}
    if not {"scenario-proof-index", "scenario-closure-plan"}.issubset(structure_kinds):
        fail("graph proof or Closure Plan structure is missing")


def validate_rabbitmq_contract(document: dict) -> None:
    if document.get("schema_version") != 1 or document.get("subject") != RABBITMQ_SUBJECT:
        fail("RabbitMQ schema or Subject identity drift")
    if document.get("atlas_id") != RABBITMQ_ATLAS or document.get("repository") != RABBITMQ_REPOSITORY:
        fail("RabbitMQ Atlas or repository identity drift")
    if document.get("commit") != RABBITMQ_COMMIT or not COMMIT.fullmatch(document.get("commit", "")):
        fail("RabbitMQ source commit drift")
    if document.get("source_status") != "fixed-checkpoint-bound-incomplete":
        fail("RabbitMQ source checkpoint status escalation")
    if document.get("release_status") != "not-published" or document.get("install_eligible") is not False:
        fail("RabbitMQ unpublished checkpoint was promoted to an installable release")
    if any(document.get(field) != "none" for field in ("completion_effect", "distribution_effect")):
        fail("RabbitMQ checkpoint changed Completion or distribution status")

    checkpoint = document.get("checkpoint_verification", {})
    expected_checkpoint = {
        "cryptographic_signature": "verified-ed25519",
        "dco": "present",
        "remote_ref": RABBITMQ_REF,
        "remote_ref_at_observation": RABBITMQ_COMMIT,
        "same_sha_ci": "success",
        "ci_run_id": 33331332623,
        "ci_workflow": "validate",
        "ci_event": "pull_request",
        "ci_url": "https://github.com/akaitigo/rabbitmq-reference-atlas/actions/runs/33331332623",
    }
    for key, value in expected_checkpoint.items():
        if checkpoint.get(key) != value:
            fail(f"RabbitMQ checkpoint verification drift: {key}")
    if checkpoint.get("observed_at") != "2026-08-30T19:47:18Z":
        fail("RabbitMQ checkpoint observed_at drift")

    artifacts = document.get("artifacts", [])
    if len(artifacts) != len(REQUIRED_ROLES):
        fail("RabbitMQ required source artifact count drift")
    by_role: dict[str, dict] = {}
    paths: set[str] = set()
    for item in artifacts:
        role = item.get("role", "")
        path = item.get("path", "")
        if role in by_role or role not in REQUIRED_ROLES:
            fail(f"RabbitMQ source artifact role is missing or duplicated: {role}")
        if not path or path.startswith("/") or ".." in Path(path).parts or path in paths:
            fail(f"unsafe or duplicate RabbitMQ source artifact path: {path}")
        if not SHA256.fullmatch(item.get("digest", "")) or not isinstance(item.get("size_bytes"), int) or item["size_bytes"] < 1:
            fail(f"RabbitMQ source artifact digest or size is invalid: {path}")
        by_role[role] = item
        paths.add(path)
    if by_role["router-implementation"]["path"] != RABBITMQ_ROUTER:
        fail("RabbitMQ Router implementation path drift")

    depth = document.get("depth_parity", {})
    if (
        depth.get("status") != "incomplete"
        or depth.get("reference_role") != "depth-parity"
        or depth.get("total_axes") != 18
        or len(depth.get("satisfied_axes", [])) != 1
        or len(depth.get("partial_axes", [])) != 14
        or len(depth.get("missing_axes", [])) != 3
        or set(depth.get("missing_axes", [])) != {"scenario-migration", "scenario-performance", "integrated-reference-system"}
        or depth.get("total_gaps") != 4225
        or depth.get("subject_definitive") != "not-asserted"
    ):
        fail("RabbitMQ Depth Parity incomplete boundary drift")

    evaluation = document.get("definitive_eval", {})
    gap_ids = evaluation.get("routing_gap_ids", [])
    if (
        evaluation.get("status") != "incomplete-routing-and-forward-eval-gaps"
        or evaluation.get("matrix_cells") != 112
        or evaluation.get("contract_passed") != 20
        or evaluation.get("routed_cells") != 20
        or evaluation.get("routing_gaps") != 92
        or len(gap_ids) != 92
        or len(set(gap_ids)) != 92
        or any(not item.startswith("matrix.") for item in gap_ids)
        or evaluation.get("partial_coverage_cells") != 0
        or evaluation.get("source_case_count") != 125
        or evaluation.get("source_boundary_cases") != 5
        or evaluation.get("required_fail_closed_boundaries") != 5
        or evaluation.get("skill_completion") != "not-asserted"
        or evaluation.get("coverage_completion") != "not-asserted"
    ):
        fail("RabbitMQ Definitive Eval gap boundary drift")

    forward = document.get("forward_eval", {})
    if (
        forward.get("source_reported_result") != "fail-6-of-10-independent-routing-responses"
        or set(forward.get("source_failed_case_ids", [])) != RABBITMQ_FAILED_FORWARD_IDS
        or forward.get("distribution_status") != "not-run"
        or forward.get("reason") != "source-forward-eval-failed-and-no-fresh-real-change-external-oracle-proof"
        or forward.get("actual_change") is not False
        or forward.get("external_oracle") is not False
        or forward.get("failure_retained") != "4-of-10-retained"
    ):
        fail("RabbitMQ Forward Eval failure boundary drift")

    dependency = document.get("evidence_dependency", {})
    if (
        dependency.get("source_graph_declared_status") != "current"
        or dependency.get("distribution_status") != "stale-fail-closed"
        or dependency.get("graph_role") != "evidence-dependency-graph"
        or dependency.get("required_router_input") != RABBITMQ_ROUTER
        or dependency.get("missing_required_inputs") != [RABBITMQ_ROUTER]
        or dependency.get("completion_answer") != "fail-closed"
        or dependency.get("recommendation_answer") != "fail-closed"
        or dependency.get("core_gate") != "not-run-by-distributor"
        or dependency.get("actual_rerun_required") is not True
    ):
        fail("RabbitMQ Evidence Dependency fail-closed boundary drift")
    if document.get("verification_boundary") != {
        "local_source_verification": "required-not-replaced",
        "public_ci_source_checkout": "not-requested",
        "public_ci_verification": "signed-record-and-tracked-digests-only",
        "authorization_effect": "none",
    }:
        fail("RabbitMQ local/public source verification boundary drift")


def validate_rabbitmq_live(document: dict, source: Path) -> None:
    commit = document["commit"]
    git(source, "cat-file", "-e", f"{commit}^{{commit}}")
    git(source, "verify-commit", commit)
    message = git(source, "show", "-s", "--format=%B", commit).decode("utf-8", errors="replace")
    if "Signed-off-by:" not in message:
        fail("RabbitMQ source checkpoint DCO is absent")
    remote_ref = "refs/remotes/origin/" + RABBITMQ_REF.removeprefix("refs/heads/")
    remote_commit = git(source, "rev-parse", remote_ref).decode().strip()
    ancestry = subprocess.run(["git", "-C", str(source), "merge-base", "--is-ancestor", commit, remote_commit])
    if ancestry.returncode != 0:
        fail("RabbitMQ source checkpoint is not retained by the recorded remote branch")

    by_role = {item["role"]: item for item in document["artifacts"]}
    for item in document["artifacts"]:
        data = source_blob(source, commit, item["path"])
        if digest_bytes(data) != item["digest"] or len(data) != item["size_bytes"]:
            fail(f"RabbitMQ source artifact drift: {item['path']}")

    evaluation = json.loads(source_blob(source, commit, by_role["definitive-skill-eval"]["path"]))
    matrix = [item for item in evaluation.get("cases", []) if item.get("id", "").startswith("matrix.")]
    gaps = [item["id"] for item in matrix if item.get("result") != "pass"]
    boundaries = [item for item in evaluation.get("cases", []) if item.get("id", "").startswith("boundary.")]
    if len(evaluation.get("cases", [])) != 125 or len(matrix) != 112 or len(gaps) != 92 or set(gaps) != set(document["definitive_eval"]["routing_gap_ids"]) or len(boundaries) != 5 or any(item.get("result") != "pass" for item in boundaries):
        fail("RabbitMQ source Definitive Eval case denominator drift")

    forward = json.loads(source_blob(source, commit, by_role["independent-routing-response-eval"]["path"]))
    failed = {item["id"] for item in forward.get("cases", []) if item.get("result") == "fail"}
    if forward.get("status") != "fail" or len(forward.get("cases", [])) != 10 or failed != RABBITMQ_FAILED_FORWARD_IDS:
        fail("RabbitMQ source Forward Eval failure retention drift")

    graph = json.loads(source_blob(source, commit, by_role["evidence-dependency-graph"]["path"]))
    harness = next((item for item in graph.get("inputs", []) if item.get("id") == "harness.skill-router-eval"), None)
    if harness is None or RABBITMQ_ROUTER in harness.get("members", []):
        fail("RabbitMQ graph Router-input gap changed; contract must be regenerated")
    output = next((item for item in graph.get("outputs", []) if item.get("path") == by_role["independent-routing-response-eval"]["path"]), None)
    if output is None or output.get("digest") != by_role["independent-routing-response-eval"]["digest"]:
        fail("RabbitMQ graph Forward Eval output binding drift")
    structure_kinds = {item.get("kind") for item in graph.get("structures", [])}
    if not {"scenario-proof-index", "scenario-closure-plan"}.issubset(structure_kinds):
        fail("RabbitMQ graph proof or Closure Plan structure is missing")


def rabbitmq_report_document(document: dict, contract_file: Path, contract_display: str) -> dict:
    return {
        "schema_version": 1,
        "id": "rabbitmq-source-checkpoint-audit-001",
        "observed_at": document["checkpoint_verification"]["observed_at"],
        "subject": document["subject"],
        "atlas_id": document["atlas_id"],
        "source": f"{document['repository']}@{document['commit']}",
        "contract": {"path": contract_display, "digest": digest_bytes(contract_file.read_bytes())},
        "status": "pass-bounded-checkpoint-gap-retained",
        "release_status": document["release_status"],
        "depth_parity": "1/18-incomplete",
        "definitive_routing": "20/92",
        "source_forward_eval": "fail-6/10",
        "independent_real_change_forward_eval": "not-run",
        "evidence_dependency": "stale-fail-closed",
        "missing_required_graph_inputs": document["evidence_dependency"]["missing_required_inputs"],
        "completion_effect": "none",
        "distribution_effect": "none",
    }


def report_document(document: dict, contract_file: Path, contract_display: str) -> dict:
    return {
        "schema_version": 1,
        "id": "argocd-source-checkpoint-audit-001",
        "observed_at": document["checkpoint_verification"]["observed_at"],
        "subject": document["subject"],
        "atlas_id": document["atlas_id"],
        "source": f"{document['repository']}@{document['commit']}",
        "contract": {"path": contract_display, "digest": digest_bytes(contract_file.read_bytes())},
        "status": "pass-bounded-checkpoint-gap-retained",
        "release_status": document["release_status"],
        "depth_parity": "1/18-incomplete",
        "definitive_routing": "111/1",
        "independent_real_change_forward_eval": "not-run",
        "evidence_dependency": "stale-fail-closed",
        "missing_required_graph_inputs": document["evidence_dependency"]["missing_required_inputs"],
        "completion_effect": "none",
        "distribution_effect": "none",
    }


def write_report(path: Path, report: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(report, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--contract", default="contracts/argocd-source-checkpoint.v1.json")
    parser.add_argument("--mode", choices=("tracked", "live"), default="tracked")
    parser.add_argument("--source-root", type=Path)
    parser.add_argument("--report", default="evidence/subject-checkpoints/argocd-source-checkpoint-audit.json")
    parser.add_argument("--out", type=Path)
    args = parser.parse_args()

    root = args.root.resolve()
    contract_path = root / args.contract
    document = load(contract_path)
    if document.get("subject") == EXPECTED_SUBJECT:
        validate_contract(document)
        if args.mode == "live":
            source = args.source_root.resolve() if args.source_root else root.parent / EXPECTED_ATLAS
            validate_live(document, source)
        expected_report = report_document(document, contract_path, args.contract)
        status_line = "argocd=fixed-checkpoint release=not-published depth=1/18 route=111/1 forward=stale/not-run evidence-dependency=stale-fail-closed"
    elif document.get("subject") == RABBITMQ_SUBJECT:
        validate_rabbitmq_contract(document)
        if args.mode == "live":
            source = args.source_root.resolve() if args.source_root else root.parent / RABBITMQ_ATLAS
            validate_rabbitmq_live(document, source)
        expected_report = rabbitmq_report_document(document, contract_path, args.contract)
        status_line = "rabbitmq=fixed-checkpoint release=not-published depth=1/18 route=20/92 source-forward=fail distribution-forward=not-run evidence-dependency=stale-fail-closed"
    else:
        fail("unsupported Subject source checkpoint")
    if args.out:
        write_report(args.out, expected_report)
    tracked_report = load(root / args.report)
    if tracked_report != expected_report:
        fail("tracked audit report drift")
    print(
        "Subject source checkpoint検証済み: "
        + status_line
    )


if __name__ == "__main__":
    main()
