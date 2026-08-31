#!/usr/bin/env python3
"""Run the signed fixture package through the real CLI distribution lifecycle."""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import platform
import shutil
import subprocess
import tempfile
from pathlib import Path


ADAPTERS = ["codex", "claude-code", "cursor", "generic-agent-skills"]
SOURCE_FILES = [
    "index/packages.json",
    "index/packages.json.sig",
    "keys/trusted.json",
    "index/artifacts/fixture-routing-v0.9.0.tgz",
    "index/artifacts/fixture-routing-v1.0.0.tgz",
]
PROFILE_FILES = [
    "contracts/distribution-boundary.v1.json",
    "docs/INSTALL_TRANSACTION.md",
    "adapters/codex/adapter.json",
    "adapters/claude-code/adapter.json",
    "adapters/cursor/adapter.json",
    "adapters/generic-agent-skills/adapter.json",
]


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


def run(command: list[str], *, cwd: Path, expect: int = 0) -> subprocess.CompletedProcess[str]:
    completed = subprocess.run(command, cwd=cwd, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    if completed.returncode != expect:
        raise SystemExit(f"command exit mismatch ({completed.returncode} != {expect}): {' '.join(command)}\n{completed.stdout}")
    return completed


def state_record(state_root: Path) -> dict:
    document = json.loads((state_root / "state.json").read_text(encoding="utf-8"))
    installs = list(document["installs"].values())
    if len(installs) != 1:
        raise SystemExit(f"expected one install record, got {len(installs)}")
    return installs[0]


def command_args(binary: Path, adapter: str, source: Path, root: Path) -> list[str]:
    return [
        str(binary), "skills", "__COMMAND__", "--yes", "--target", adapter,
        "--index", str(source / "index/packages.json"),
        "--trust-store", str(source / "keys/trusted.json"),
        "--skill-root", str(root / "skills"),
        "--state-root", str(root / "state"),
        "--cache-dir", str(root / "cache"),
    ]


def invoke(binary: Path, adapter: str, source: Path, root: Path, command: str, args: list[str], *, offline: bool = False, expect: int = 0) -> subprocess.CompletedProcess[str]:
    common = command_args(binary, adapter, source, root)
    common[2] = command
    if command not in {"install", "update", "rollback", "uninstall"}:
        common.remove("--yes")
    if offline:
        common.append("--offline")
    common.extend(args)
    return run(common, cwd=source.parent, expect=expect)


def adapter_lifecycle(binary: Path, adapter: str, source: Path, transaction_root: Path) -> dict:
    root = transaction_root / adapter
    root.mkdir(parents=True)
    operations: list[dict] = []

    def execute(operation: str, command: str, args: list[str], *, offline: bool = False, expect: int = 0) -> subprocess.CompletedProcess[str]:
        result = invoke(binary, adapter, source, root, command, args, offline=offline, expect=expect)
        operations.append({"id": operation, "exit": result.returncode, "offline": offline, "expected_exit": expect})
        return result

    execute("install-v1.0.0", "install", ["fixture-routing"])
    installed_v1 = state_record(root / "state")
    if installed_v1["version"] != "v1.0.0":
        raise SystemExit(f"{adapter}: install did not select v1.0.0")
    execute("verify-v1.0.0", "verify", ["fixture-routing"])

    execute("rollback-v0.9.0", "rollback", ["fixture-routing", "v0.9.0"])
    installed_v09 = state_record(root / "state")
    if installed_v09["version"] != "v0.9.0" or installed_v09["tree_digest"] == installed_v1["tree_digest"]:
        raise SystemExit(f"{adapter}: rollback did not materialize distinct v0.9.0 tree")
    execute("verify-v0.9.0", "verify", ["fixture-routing"])

    execute("update-v1.0.0", "update", [])
    updated_v1 = state_record(root / "state")
    if updated_v1["version"] != "v1.0.0" or updated_v1["tree_digest"] != installed_v1["tree_digest"]:
        raise SystemExit(f"{adapter}: update did not restore verified v1.0.0 tree")
    execute("verify-updated-v1.0.0", "verify", ["fixture-routing"])

    execute("offline-rollback-v0.9.0", "rollback", ["fixture-routing", "v0.9.0"], offline=True)
    offline_v09 = state_record(root / "state")
    if offline_v09["version"] != "v0.9.0" or offline_v09["tree_digest"] != installed_v09["tree_digest"]:
        raise SystemExit(f"{adapter}: offline rollback did not reuse verified v0.9.0 tree")

    cache_v1 = next((root / "cache").glob("fixture-routing@v1.0.0@*.tgz"))
    cache_v1.write_bytes(b"tampered-offline-cache\n")
    rejected = execute("offline-tamper-rejected", "rollback", ["fixture-routing", "v1.0.0"], offline=True, expect=1)
    if "Offline CacheのArtifact検証に失敗しました" not in rejected.stdout:
        raise SystemExit(f"{adapter}: tampered offline cache rejection cause was not retained")
    retained = state_record(root / "state")
    if retained["version"] != "v0.9.0" or retained["tree_digest"] != installed_v09["tree_digest"]:
        raise SystemExit(f"{adapter}: rejected offline rollback changed installed state")
    execute("verify-after-rejected-tamper", "verify", ["fixture-routing"])

    execute("uninstall", "uninstall", ["fixture-routing"])
    state = json.loads((root / "state/state.json").read_text(encoding="utf-8"))
    if state["installs"]:
        raise SystemExit(f"{adapter}: uninstall retained managed install state")
    if (root / "skills/fixture-routing-router").exists():
        raise SystemExit(f"{adapter}: uninstall retained managed skill tree")
    cache_files = sorted(path.name for path in (root / "cache").glob("fixture-routing@*"))
    residue = []
    for base in (root / "skills", root / "state"):
        if base.exists():
            residue.extend(path.name for path in base.iterdir() if path.name != ".atlas-state.lock" and (path.name.startswith(".atlas-") or path.name.startswith(".package-work-")))
    if cache_files or residue:
        raise SystemExit(f"{adapter}: cleanup residue cache={cache_files} transaction={residue}")

    return {
        "schema_version": 1,
        "adapter": adapter,
        "verdict": "pass",
        "execution": "real-atlas-cli-process",
        "root_scope": "repository-external-isolated-temporary-directory",
        "versions": {"installed": "v1.0.0", "rollback": "v0.9.0", "updated": "v1.0.0", "offline_rollback": "v0.9.0"},
        "tree_digests": {"v1.0.0": installed_v1["tree_digest"], "v0.9.0": installed_v09["tree_digest"]},
        "tampered_cache": {"rejected": True, "installed_tree_retained": True, "network_fallback": "forbidden-by-offline-flag"},
        "cleanup": {
            "managed_tree_removed": True, "subject_cache_removed": True,
            "subject_transaction_residue_removed": True, "state_record_removed": True,
            "shared_state_lock_file": "retained-non-subject-resource",
        },
        "operations": operations,
    }


def aggregate(root: Path, members: list[str]) -> str:
    return canonical_digest([{"path": item, "digest": digest((root / item).read_bytes())} for item in sorted(members)])


def proof_structure_digest(root: Path, relative: str) -> str:
    document = json.loads((root / relative).read_text(encoding="utf-8"))
    files = []
    for item in document["files"]:
        proof = json.loads((root / item["path"]).read_text(encoding="utf-8"))
        bindings = [{"variant_id": entry["variant_id"], "path": entry["path"]} for entry in proof["source_bindings"]]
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
            tranches.append({key: item[key] for key in ("id", "risk_rank", "scenario", "row_ids", "pattern_rows", "variant_runs", "commit_policy")})
    ordered = [row for item in document["completed_tranches"] for row in item["row_ids"]]
    ordered.extend(item["id"] for item in document["rows"])
    return canonical_digest({"id": document["id"], "scope": document["scope"], "policy": document["policy"], "baseline": document["baseline"], "tranches": tranches, "ordered_row_ids": ordered})


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--atlas-bin", type=Path, required=True)
    parser.add_argument("--source-commit", required=True)
    parser.add_argument("--observed-at", required=True)
    parser.add_argument("--out", type=Path, required=True)
    parser.add_argument("--refresh-existing", action="store_true")
    args = parser.parse_args()

    root = args.root.resolve()
    binary = args.atlas_bin.resolve()
    requested_output = args.out.resolve()
    staging_context = None
    if requested_output.exists():
        if not args.refresh_existing:
            raise SystemExit(f"output already exists: {requested_output}")
        staging_context = tempfile.TemporaryDirectory(prefix="technology-atlas-skills-distribution-refresh-")
        output = Path(staging_context.name) / "bundle"
    else:
        output = requested_output
    if len(args.source_commit) != 40 or not args.observed_at.endswith("Z"):
        raise SystemExit("source commit or observed timestamp is invalid")

    contract = json.loads((root / "contracts/distribution-boundary.v1.json").read_text(encoding="utf-8"))
    if contract["source"]["commit"] != args.source_commit:
        raise SystemExit("contract source commit mismatch")
    run(["git", "verify-commit", args.source_commit], cwd=root)
    run(["git", "merge-base", "--is-ancestor", args.source_commit, contract["source"]["remote_ref"]], cwd=root)
    changed = run(["git", "diff", "--name-only", args.source_commit, "--", *SOURCE_FILES], cwd=root).stdout.strip()
    if changed:
        raise SystemExit(f"fixed distribution source differs from signed commit: {changed}")

    source_root = output / "inputs/source"
    for relative in SOURCE_FILES:
        copy_file(root / relative, source_root / relative)
    source_manifest = {relative: digest((root / relative).read_bytes()) for relative in SOURCE_FILES}
    write_json(source_root / "source-checkpoint.json", {
        "repository": contract["source"]["repository"], "commit": args.source_commit,
        "remote_ref": contract["source"]["remote_ref"], "remote_ancestor_verified": True,
        "commit_signature": "verified", "release_channel": contract["source"]["release_channel"],
        "files": source_manifest,
    })

    generator_relative = "scripts/generate-distribution-boundary-evidence.py"
    copy_file(root / generator_relative, output / "inputs/harness/generator.py")
    cli_files = sorted(str(path.relative_to(root)) for base in (root / "cmd/atlas", root / "internal/skills") for path in base.rglob("*.go"))
    cli_files.extend(["go.mod", "go.sum"])
    write_json(output / "inputs/harness/cli-source-manifest.json", {
        "schema_version": 1,
        "files": [{"path": item, "digest": digest((root / item).read_bytes())} for item in sorted(cli_files)],
        "atlas_binary_digest": digest(binary.read_bytes()),
    })
    for relative in PROFILE_FILES:
        copy_file(root / relative, output / "inputs/profile" / relative)
    write_json(output / "inputs/runtime/runtime.json", {
        "os": platform.system(), "architecture": platform.machine(), "python": platform.python_version(),
        "atlas_binary_digest": digest(binary.read_bytes()), "network_policy": "offline-flag-for-offline-steps",
        "workspace": "repository-external-isolated-temporary-directory", "observed_at": args.observed_at,
    })

    with tempfile.TemporaryDirectory(prefix="technology-atlas-skills-distribution-") as temporary:
        transaction_root = Path(temporary)
        reports = [adapter_lifecycle(binary, adapter, source_root, transaction_root) for adapter in ADAPTERS]

    for report in reports:
        write_json(output / f"evidence/reports/{report['adapter']}.json", report)
    summary = {
        "schema_version": 1, "id": contract["id"], "status": "pass",
        "scope": contract["scope"], "source_commit": args.source_commit, "observed_at": args.observed_at,
        "adapters": ADAPTERS, "adapter_passed": len(reports), "operations": contract["required_operations"],
        "actual_cli_processes": True, "offline_tamper_rejected": True, "cleanup_passed": True,
        "github_release_fetch": "not-run", "vendor_agent_runtime": "not-run",
        "real_subject_package_distribution": "not-run", "fixture_key_scope": "fixture-e2e-only-not-production-release",
        "subject_definitive": "not-asserted", "distribution_complete": False, "completion_effect": "none",
    }
    write_json(output / "evidence/reports/summary.json", summary)
    proof = {
        "id": "signed-offline-lifecycle-proof", "target_id": "fixture-routing-signed-archive",
        "target_set": "four-adapter-repository-external-roots", "behavior_scope": "distribution-transaction-lifecycle",
        "source_bindings": [{"variant_id": adapter, "path": f"evidence/reports/{adapter}.json"} for adapter in ADAPTERS],
        "result": "pass", "failure_retained": "offline-tamper-rejected",
    }
    write_json(output / "evidence/scenarios/signed-offline-lifecycle.proof.json", proof)
    proof_index = {
        "id": "distribution-boundary-proof-index", "atlas_id": "technology-atlas-skills-distribution-boundary",
        "denominator": {"required_rows": 1, "completed_rows": 1},
        "files": [{"id": "signed-offline-lifecycle", "pattern_id": "distribution-transaction", "scenario": "signed-offline-lifecycle", "path": "evidence/scenarios/signed-offline-lifecycle.proof.json"}],
    }
    write_json(output / "evidence/scenarios/index.json", proof_index)
    closure = {
        "id": "technology-atlas-skills-distribution-closure-plan", "scope": "distribution-boundary",
        "policy": {"completion_promotion": "forbidden", "failure_retention": "required", "maximum_rows_per_tranche": 1},
        "baseline": {"distribution_gap_zero": False, "subject_definitive": "not-asserted"},
        "completed_tranches": [{"id": "signed-offline-lifecycle-001", "risk_rank": 1, "scenario": "signed-fixture-real-cli-lifecycle", "row_ids": ["signed-offline-lifecycle"], "pattern_rows": 1, "variant_runs": 4, "commit_policy": "full-gate-signed-dco"}],
        "rows": [
            {"id": "public-release-fetch", "status": "not-run"},
            {"id": "real-subject-package-lifecycle", "status": "not-run"},
            {"id": "vendor-agent-runtime", "status": "not-run"}
        ],
        "tranches": [],
    }
    write_json(output / "evidence/scenarios/closure-plan.json", closure)

    input_members = {
        "source-inputs": [str(path.relative_to(output)) for path in sorted(source_root.rglob("*")) if path.is_file()],
        "harness-inputs": ["inputs/harness/generator.py", "inputs/harness/cli-source-manifest.json"],
        "runtime-inputs": ["inputs/runtime/runtime.json"],
        "profile-inputs": [str(path.relative_to(output)) for path in sorted((output / "inputs/profile").rglob("*")) if path.is_file()],
    }
    inputs = []
    for input_id, members in input_members.items():
        current = aggregate(output, members)
        inputs.append({"id": input_id, "kind": input_id.split("-")[0], "members": members, "baseline_digest": current, "current_digest": current, "observed_at": args.observed_at})

    output_specs = [(f"adapter-{adapter}", "runtime-evidence", f"evidence/reports/{adapter}.json") for adapter in ADAPTERS]
    output_specs.extend([
        ("distribution-summary", "skill-eval", "evidence/reports/summary.json"),
        ("scenario-proof-index", "scenario-proof", "evidence/scenarios/index.json"),
        ("scenario-proof", "scenario-proof", "evidence/scenarios/signed-offline-lifecycle.proof.json"),
        ("closure-plan", "closure-plan", "evidence/scenarios/closure-plan.json"),
    ])
    outputs = [{"id": item_id, "kind": kind, "path": path, "digest": digest((output / path).read_bytes()), "status": "current", "run_id": "signed-offline-lifecycle-run-001", "depends_on": list(input_members)} for item_id, kind, path in output_specs]
    graph = {
        "schema_version": 1, "atlas_id": "technology-atlas-skills-distribution-boundary", "status": "current", "generated_at": args.observed_at,
        "policy": {"transitive_staleness": True, "digest_only_closure_forbidden": True, "actual_rerun_required": True, "missing_rerun_targets_fail": True, "proof_structure_invariant": True, "closure_plan_structure_invariant": True},
        "inputs": inputs, "outputs": outputs, "required_outputs": [item["path"] for item in outputs],
        "runs": [{
            "id": "signed-offline-lifecycle-run-001", "execution_kind": "runtime", "attempts": 1,
            "command": "python3 scripts/generate-distribution-boundary-evidence.py --fixed-source --real-cli --isolated-roots",
            "started_at": args.observed_at, "completed_at": args.observed_at, "result": "passed",
            "runtime_identity": {"os": platform.system(), "architecture": platform.machine(), "python": platform.python_version(), "cli": "atlas-skills"},
            "input_bindings": [{"input_id": item["id"], "digest": item["current_digest"]} for item in inputs],
            "output_ids": [item["id"] for item in outputs],
        }],
        "structures": [
            {"id": "distribution-proof-structure", "kind": "scenario-proof-index", "path": "evidence/scenarios/index.json", "baseline_digest": proof_structure_digest(output, "evidence/scenarios/index.json")},
            {"id": "distribution-closure-structure", "kind": "scenario-closure-plan", "path": "evidence/scenarios/closure-plan.json", "baseline_digest": closure_structure_digest(output, "evidence/scenarios/closure-plan.json")},
        ],
    }
    write_json(output / "evidence/dependency-graph.json", graph)
    if staging_context is not None:
        existing_files = sorted(str(path.relative_to(requested_output)) for path in requested_output.rglob("*") if path.is_file())
        generated_files = sorted(str(path.relative_to(output)) for path in output.rglob("*") if path.is_file())
        if existing_files != generated_files:
            raise SystemExit("refresh refused because retained Evidence file set differs from regenerated file set")
        for relative in generated_files:
            target = requested_output / relative
            target.write_bytes((output / relative).read_bytes())
        staging_context.cleanup()


if __name__ == "__main__":
    main()
