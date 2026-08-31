#!/usr/bin/env python3
"""Generate lightweight real-CLI conflict preservation Evidence for all adapters."""

from __future__ import annotations

import argparse
import hashlib
import json
import platform
import shutil
import subprocess
import tempfile
from pathlib import Path


ADAPTERS = ["codex", "claude-code", "cursor", "generic-agent-skills"]
CASES = [
    "unmanaged-install-conflict-preserves-user-tree",
    "yes-does-not-override-unmanaged-conflict",
    "modified-managed-tree-fails-verify",
    "yes-does-not-override-update-conflict",
    "yes-does-not-override-rollback-conflict",
    "yes-does-not-override-uninstall-conflict",
    "rejected-operations-retain-tree-and-state",
    "rejected-operations-leave-no-transaction-residue",
    "all-four-adapters-have-independent-reports",
    "fixture-proof-has-no-completion-or-distribution-effect",
]
SOURCE_FILES = [
    "index/packages.json",
    "index/packages.json.sig",
    "index/artifacts/fixture-routing-v0.9.0.tgz",
    "index/artifacts/fixture-routing-v1.0.0.tgz",
    "keys/trusted.json",
]


def digest(data: bytes) -> str:
    return "sha256:" + hashlib.sha256(data).hexdigest()


def write_json(path: Path, value: object) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def load(path: Path) -> dict:
    return json.loads(path.read_text(encoding="utf-8"))


def tree_digest(root: Path) -> str:
    values = []
    for path in sorted(item for item in root.rglob("*") if item.is_file()):
        values.append({"path": path.relative_to(root).as_posix(), "digest": digest(path.read_bytes())})
    return digest(json.dumps(values, sort_keys=True, separators=(",", ":")).encode())


def aggregate(bundle: Path, members: list[str]) -> str:
    values = [{"path": path, "digest": digest((bundle / path).read_bytes())} for path in sorted(members)]
    return digest(json.dumps(values, sort_keys=True, separators=(",", ":")).encode())


def transaction_residue(root: Path, subject: str) -> list[str]:
    prefixes = (f".atlas-staging-{subject}-", f".package-work-{subject}-")
    exact = {f".atlas-transaction-{subject}", f".atlas-uninstall-{subject}"}
    found = []
    for path in root.rglob("*"):
        if path.name in exact or any(path.name.startswith(prefix) for prefix in prefixes):
            found.append(path.relative_to(root).as_posix())
    return sorted(found)


def execute(binary: Path, arguments: list[str], isolated: Path) -> dict:
    completed = subprocess.run([str(binary), *arguments], cwd=isolated, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    sanitized = completed.stdout.replace(str(isolated), "<isolated-root>")
    return {
        "exit_code": completed.returncode,
        "output_digest": digest(sanitized.encode()),
        "conflict_unmanaged": "Conflict: unmanaged-existing-skill" in sanitized,
        "conflict_managed_modified": "Conflict: managed-skill-modified" in sanitized,
        "refusal_visible": "変更しません" in sanitized or "削除しません" in sanitized,
    }


def run_adapter(binary: Path, adapter: str, source: Path) -> dict:
    with tempfile.TemporaryDirectory(prefix=f"atlas-conflict-{adapter}-") as temporary:
        isolated = Path(temporary)
        unmanaged_skill = isolated / "unmanaged/skills"
        unmanaged_state = isolated / "unmanaged/state"
        unmanaged_cache = isolated / "unmanaged/cache"
        target = unmanaged_skill / "fixture-routing-router"
        target.mkdir(parents=True)
        (target / "SKILL.md").write_text("# user-owned\n", encoding="utf-8")
        (target / "user.txt").write_text("preserve-user-owned-skill\n", encoding="utf-8")
        unmanaged_before = tree_digest(target)
        common = ["--target", adapter, "--index", str(source / "index/packages.json"), "--trust-store", str(source / "keys/trusted.json"), "--skill-root", str(unmanaged_skill), "--state-root", str(unmanaged_state), "--cache-dir", str(unmanaged_cache)]
        unmanaged = execute(binary, ["skills", "install", "--yes", *common, "fixture-routing"], isolated)
        unmanaged_after = tree_digest(target)
        if unmanaged["exit_code"] == 0 or not unmanaged["conflict_unmanaged"] or not unmanaged["refusal_visible"] or unmanaged_before != unmanaged_after:
            raise SystemExit(f"{adapter}: unmanaged existing Skill was not preserved")
        if transaction_residue(isolated / "unmanaged", "fixture-routing"):
            raise SystemExit(f"{adapter}: unmanaged conflict left transaction residue")

        managed_skill = isolated / "managed/skills"
        managed_state = isolated / "managed/state"
        managed_cache = isolated / "managed/cache"
        managed_common = ["--target", adapter, "--index", str(source / "index/packages.json"), "--trust-store", str(source / "keys/trusted.json"), "--skill-root", str(managed_skill), "--state-root", str(managed_state), "--cache-dir", str(managed_cache)]
        installed = execute(binary, ["skills", "rollback", "--yes", *managed_common, "fixture-routing", "v0.9.0"], isolated)
        if installed["exit_code"] != 0:
            raise SystemExit(f"{adapter}: managed baseline install failed")
        managed_target = managed_skill / "fixture-routing-router"
        (managed_target / "user-modification.txt").write_text("preserve-managed-user-change\n", encoding="utf-8")
        managed_before = tree_digest(managed_target)
        attempts = {
            "verify": execute(binary, ["skills", "verify", *managed_common, "fixture-routing"], isolated),
            "update": execute(binary, ["skills", "update", "--yes", *managed_common], isolated),
            "rollback": execute(binary, ["skills", "rollback", "--yes", *managed_common, "fixture-routing", "v0.9.0"], isolated),
            "uninstall": execute(binary, ["skills", "uninstall", "--yes", *managed_common, "fixture-routing"], isolated),
        }
        for operation, result in attempts.items():
            if result["exit_code"] == 0 or tree_digest(managed_target) != managed_before:
                raise SystemExit(f"{adapter}: {operation} did not retain modified managed tree")
            if operation != "verify" and (not result["conflict_managed_modified"] or not result["refusal_visible"]):
                raise SystemExit(f"{adapter}: {operation} did not disclose managed conflict")
        state_files = [path for path in managed_state.rglob("*") if path.is_file() and not path.name.endswith(".lock")]
        if not state_files or transaction_residue(isolated / "managed", "fixture-routing"):
            raise SystemExit(f"{adapter}: rejected operation lost state or left residue")
        report = {
            "schema_version": 1,
            "adapter": adapter,
            "verdict": "pass-transaction-safety-only",
            "execution": "real-atlas-cli-process",
            "root_scope": "repository-external-isolated-temporary-directory",
            "network_accessed": False,
            "unmanaged_install": {**unmanaged, "tree_digest_before": unmanaged_before, "tree_digest_after": unmanaged_after, "tree_preserved": True, "transaction_residue": []},
            "managed_modified": {
                "tree_digest_before": managed_before,
                "tree_digest_after": tree_digest(managed_target),
                "tree_preserved": True,
                "state_retained": True,
                "transaction_residue": [],
                "attempts": attempts,
            },
            "fixture_key_scope": "fixture-e2e-only-not-production-release",
            "authorization_effect": "none",
            "distribution_effect": "none",
            "completion_effect": "none",
        }
    report["temporary_roots_removed_after_capture"] = not isolated.exists()
    return report


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--observed-at", required=True)
    args = parser.parse_args()
    root = args.root.resolve()
    output = args.output.resolve()
    binary = root / "bin/atlas"
    if not binary.is_file():
        raise SystemExit("bin/atlas is required; run make build before this lightweight evidence generator")
    contract_path = root / "contracts/conflict-preservation-boundary.v1.json"
    suite_path = root / "evals/conflict-preservation/cases.json"
    contract = load(contract_path)
    suite = load(suite_path)
    if contract.get("adapters") != ADAPTERS or [item.get("id") for item in suite.get("cases", [])] != CASES or not all(item.get("status") == "required" for item in suite["cases"]):
        raise SystemExit("conflict preservation denominator drift")

    for relative in SOURCE_FILES:
        destination = output / "inputs/source" / relative
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(root / relative, destination)
    copies = {
        "inputs/harness/generator.py": root / "scripts/generate-conflict-preservation-evidence.py",
        "inputs/harness/verifier.py": root / "scripts/verify-conflict-preservation-evidence.py",
        "inputs/profile/contracts/conflict-preservation-boundary.v1.json": contract_path,
        "inputs/profile/evals/conflict-preservation/cases.json": suite_path,
        "inputs/profile/docs/CONFLICT_PRESERVATION.md": root / "docs/CONFLICT_PRESERVATION.md",
    }
    for adapter in ADAPTERS:
        copies[f"inputs/profile/adapters/{adapter}/adapter.json"] = root / f"adapters/{adapter}/adapter.json"
    for relative, source_path in copies.items():
        destination = output / relative
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(source_path, destination)
    write_json(output / "inputs/runtime/runtime.json", {
        "schema_version": 1,
        "os": platform.system(),
        "architecture": platform.machine(),
        "binary_digest": digest(binary.read_bytes()),
        "network_accessed": False,
        "execution_kind": "real-cli-local-conflict-safety",
    })

    reports = [run_adapter(binary, adapter, output / "inputs/source") for adapter in ADAPTERS]
    for report in reports:
        write_json(output / f"evidence/reports/{report['adapter']}.json", report)
    summary = {
        "schema_version": 1,
        "id": "four-adapter-conflict-preservation-001",
        "status": "pass-transaction-safety-only",
        "observed_at": args.observed_at,
        "adapters": ADAPTERS,
        "adapter_passed": 4,
        "actual_cli_processes": True,
        "network_accessed": False,
        "unmanaged_install_preserved": True,
        "managed_modified_verify_update_rollback_uninstall_rejected": True,
        "yes_conflict_override": "forbidden-and-rejected",
        "temporary_roots_removed": True,
        "fixture_key_scope": "fixture-e2e-only-not-production-release",
        "public_release_fetch": "not-run",
        "real_subject_package_distribution": "not-run",
        "vendor_agent_runtime": "not-run",
        "subject_definitive": "not-asserted",
        "authorization_effect": "none",
        "distribution_effect": "none",
        "completion_effect": "none",
        "distribution_complete": False,
    }
    write_json(output / "evidence/reports/summary.json", summary)
    proof = {
        "id": "four-adapter-conflict-preservation-proof",
        "scope": "fixture-operation-safety-only",
        "source_bindings": [{"adapter": adapter, "path": f"evidence/reports/{adapter}.json"} for adapter in ADAPTERS],
        "case_ids": CASES,
        "result": "pass-transaction-safety-only",
        "distribution_gap_effect": "none",
        "completion_effect": "none",
    }
    write_json(output / "evidence/scenarios/conflict-preservation.proof.json", proof)
    write_json(output / "evidence/scenarios/index.json", {
        "id": "conflict-preservation-proof-index",
        "atlas_id": "technology-atlas-skills-conflict-preservation",
        "denominator": {"required_adapters": 4, "observed_adapters": 4, "distribution_rows_closed": 0},
        "files": [{"id": "conflict-preservation", "status": "pass-transaction-safety-only", "path": "evidence/scenarios/conflict-preservation.proof.json"}],
    })
    closure = {
        "id": "conflict-preservation-closure-plan",
        "scope": "transaction-safety-only",
        "policy": {"failure_retention": "required", "completion_promotion": "forbidden", "fixture_substitution_for_distribution": "forbidden"},
        "baseline": {"distribution_gap_zero": False, "subject_definitive": "not-asserted"},
        "completed_tranches": [{"id": "four-adapter-conflict-preservation-001", "scope": "fixture-operation-safety-only", "distribution_gap_effect": "none"}],
        "rows": [
            {"id": "unmanaged-install-conflict", "status": "verified-operation-safety-only"},
            {"id": "managed-modified-lifecycle-conflict", "status": "verified-operation-safety-only"},
        ],
        "remaining_distribution_rows": ["public-release-fetch", "real-subject-package-lifecycle", "vendor-agent-runtime"],
    }
    write_json(output / "evidence/scenarios/closure-plan.json", closure)

    groups = {
        "source": [f"inputs/source/{path}" for path in SOURCE_FILES],
        "harness": ["inputs/harness/generator.py", "inputs/harness/verifier.py"],
        "runtime": ["inputs/runtime/runtime.json"],
        "profile": sorted([path for path in copies if path.startswith("inputs/profile/")]),
    }
    inputs = []
    for kind, members in groups.items():
        value = aggregate(output, members)
        inputs.append({"id": f"{kind}-inputs", "kind": kind, "members": members, "baseline_digest": value, "current_digest": value, "observed_at": args.observed_at})
    specs = [(f"adapter-{adapter}", "runtime-evidence", f"evidence/reports/{adapter}.json") for adapter in ADAPTERS] + [
        ("summary", "skill-eval", "evidence/reports/summary.json"),
        ("scenario-proof-index", "scenario-proof", "evidence/scenarios/index.json"),
        ("scenario-proof", "scenario-proof", "evidence/scenarios/conflict-preservation.proof.json"),
        ("closure-plan", "closure-plan", "evidence/scenarios/closure-plan.json"),
    ]
    outputs = [{"id": identifier, "kind": kind, "path": path, "digest": digest((output / path).read_bytes()), "depends_on": ["source-inputs", "harness-inputs", "runtime-inputs", "profile-inputs"], "run_id": "conflict-preservation-run-001", "status": "current"} for identifier, kind, path in specs]
    graph = {
        "schema_version": 1,
        "atlas_id": "technology-atlas-skills-conflict-preservation",
        "status": "current-operation-safety-only",
        "generated_at": args.observed_at,
        "inputs": inputs,
        "outputs": outputs,
        "required_outputs": [path for _, _, path in specs],
        "runs": [{
            "id": "conflict-preservation-run-001",
            "execution_kind": "real-cli-local-conflict-safety",
            "command": "python3 scripts/generate-conflict-preservation-evidence.py --root . --output evidence/distribution-boundary/conflict-preservation --observed-at <explicit-utc>",
            "started_at": args.observed_at,
            "completed_at": args.observed_at,
            "attempts": 1,
            "result": "pass-transaction-safety-only",
            "input_bindings": [{"input_id": item["id"], "digest": item["current_digest"]} for item in inputs],
            "output_ids": [item["id"] for item in outputs],
        }],
        "structures": [
            {"id": "conflict-proof-structure", "kind": "scenario-proof-index", "path": "evidence/scenarios/index.json", "baseline_digest": digest((output / "evidence/scenarios/index.json").read_bytes())},
            {"id": "conflict-closure-structure", "kind": "scenario-closure-plan", "path": "evidence/scenarios/closure-plan.json", "baseline_digest": digest((output / "evidence/scenarios/closure-plan.json").read_bytes())},
        ],
        "policy": {"actual_rerun_required": True, "digest_only_closure_forbidden": True, "required_set_cannot_shrink": True, "fixture_distribution_promotion_forbidden": True, "transitive_staleness": True},
    }
    write_json(output / "evidence/dependency-graph.json", graph)
    print(output)


if __name__ == "__main__":
    main()
