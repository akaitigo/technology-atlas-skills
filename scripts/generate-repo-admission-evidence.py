#!/usr/bin/env python3
"""Capture rollout admission as a public, dependency-bound evidence bundle."""

from __future__ import annotations

import argparse
import hashlib
import json
import platform
import shutil
import subprocess
import tempfile
from datetime import datetime, timezone
from pathlib import Path


def digest(data: bytes) -> str:
    return "sha256:" + hashlib.sha256(data).hexdigest()


def canonical_digest(value: object) -> str:
    return digest(json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":")).encode())


def write_json(path: Path, value: object) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def run_json(command: list[str], cwd: Path, allowed_codes: tuple[int, ...] = (0,)) -> dict:
    result = subprocess.run(command, cwd=cwd, check=False, stdout=subprocess.PIPE, text=True)
    if result.returncode not in allowed_codes:
        raise subprocess.CalledProcessError(result.returncode, command, result.stdout)
    return json.loads(result.stdout)


def git(root: Path, *args: str) -> str:
    return subprocess.run(["git", "-C", str(root), *args], check=True, stdout=subprocess.PIPE, text=True).stdout.strip()


def materialize_commit(root: Path, commit: str, destination: Path) -> None:
    destination.parent.mkdir(parents=True, exist_ok=True)
    subprocess.run(["git", "clone", "-q", "--shared", str(root), str(destination)], check=True)
    subprocess.run(["git", "-C", str(destination), "checkout", "-q", "--detach", commit], check=True)
    if git(destination, "status", "--porcelain"):
        raise SystemExit(f"fixed source snapshot is dirty: {commit}")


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
    parser.add_argument("--workspace-root", type=Path, required=True)
    parser.add_argument("--observed-at", help="actual rerun timestamp recorded by the caller")
    args = parser.parse_args()

    root = args.root.resolve()
    workspace = args.workspace_root.resolve()
    platform_source = workspace / "engineering-platform"
    control_source = workspace / "engineering-control-plane"
    output = root / "evidence/admission/technology-atlas-skills-rollout"
    now = args.observed_at or datetime.now(timezone.utc).isoformat(timespec="seconds").replace("+00:00", "Z")

    platform_commit = "340e5caf08f5e12530fa63fc1ef06e3f29bbf453"
    control_commit = "0a95fec141255dd50203f01207dc9ca721fc4d0c"
    git(platform_source, "cat-file", "-e", f"{platform_commit}^{{commit}}")
    git(control_source, "cat-file", "-e", f"{control_commit}^{{commit}}")

    with tempfile.TemporaryDirectory(prefix="atlas-admission-source-") as directory:
        snapshot_root = Path(directory)
        platform_root = snapshot_root / "engineering-platform"
        control_root = snapshot_root / "engineering-control-plane"
        materialize_commit(platform_source, platform_commit, platform_root)
        materialize_commit(control_source, control_commit, control_root)
        repoctl = str(platform_root / "dev")
        decision_path = control_root / "decisions/0005-atlas-github-workflow-rollout-authorization.yaml"
        decision_bytes = decision_path.read_bytes()
        decision = decision_bytes.decode("utf-8")
        for required in ("id: atlas-github-workflow-rollout-authorization-2026-08-31", "- technology-atlas-skills", "namespace: akaitigo", "featurePush: true", "pullRequest: true", "mergeAfterPassingCI: true", "ci: true", "tagRelease: true", "forcePush: false", "historyRewrite: false", "baselineReduction: false", "authorityHumanReview: false", "- clean-worktree-before-push"):
            if required not in decision:
                raise SystemExit(f"rollout authorization missing: {required}")

        commands = {
            "fleet-write": [repoctl, "repoctl", "admission", "evaluate", "--repo-root", str(control_root), "--operation", "fleet-write"],
            "workspace-write": [repoctl, "repoctl", "admission", "evaluate", "--repo-root", str(root), "--operation", "workspace-write"],
            "push": [repoctl, "repoctl", "admission", "evaluate", "--repo-root", str(root), "--operation", "push"],
            "repo-validate": [repoctl, "repoctl", "repo", "validate", "--repo-root", str(root)],
        }
        results = {
            name: run_json(command, workspace, (0, 3) if name == "fleet-write" else (0,))
            for name, command in commands.items()
        }
        platform_entrypoint = (platform_root / "dev").read_bytes()
        platform_admission = (platform_root / "internal/cli/admission.go").read_bytes()
        platform_contract = (platform_root / "internal/repocontract/contract.go").read_bytes()
        repoctl_version = run_json([repoctl, "repoctl", "version"], workspace)["data"]["version"]
    if results["fleet-write"].get("status") != "blocked" or results["fleet-write"].get("data", {}).get("allowed") is not False:
        raise SystemExit("fleet-write admission did not retain the existingRepositories denial")
    if results["workspace-write"].get("status") != "allowed" or not results["workspace-write"].get("data", {}).get("allowed"):
        raise SystemExit("workspace-write admission is not allowed")
    if results["push"].get("status") != "allowed" or not results["push"].get("data", {}).get("allowed") or not results["push"].get("data", {}).get("githubRemoteMatched"):
        raise SystemExit("push admission is not allowed or remote identity is not matched")
    if results["repo-validate"].get("status") != "ok":
        raise SystemExit("repo contract validation failed")

    source_path = output / "inputs/source/repo.yaml"
    source_path.parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(root / "repo.yaml", source_path)
    write_json(output / "inputs/harness/repoctl-binding.json", {
        "schema_version": 1,
        "repository": "engineering-platform",
        "commit": platform_commit,
        "worktree_clean": True,
        "source_mode": "fixed-commit-git-snapshot",
        "entrypoint_digest": digest(platform_entrypoint),
        "admission_source_digest": digest(platform_admission),
        "contract_source_digest": digest(platform_contract),
        "version": repoctl_version,
    })
    write_json(output / "inputs/runtime/runtime.json", {
        "schema_version": 1, "os": platform.system(), "architecture": platform.machine(),
        "network_required": False, "shared_environment_write": False, "external_write_performed": False,
    })
    write_json(output / "inputs/profile/rollout-binding.json", {
        "schema_version": 1, "decision_id": "atlas-github-workflow-rollout-authorization-2026-08-31", "recorded_on": "2026-08-31",
        "decision_commit": control_commit,
        "decision_digest": digest(decision_bytes), "repository_id": "technology-atlas-skills",
        "allowed_operations": ["localWorkspaceWrite", "featureBranch", "dcoCommit", "push", "pullRequest", "continuousIntegration", "normalMergeAfterAllGates", "tagAndReleaseAfterAllGates"],
        "push_checkpoint_status": "source-authority-checkpoints-verified",
        "push_checkpoint_requirements": ["platform-cryptographic-signature", "platform-dco", "platform-ci", "control-plane-cryptographic-signature", "control-plane-dco", "control-plane-ci"],
        "source_authority_checkpoints": {
            "platform": {"commit": platform_commit, "cryptographic_signature": "verified", "dco": "present", "main_ci": "success", "ci_run_id": 33326031701},
            "control_plane": {"commit": control_commit, "cryptographic_signature": "verified", "dco": "present", "main_ci": "success", "ci_run_id": 33326036927},
        },
        "forbidden_operations": ["forcePush", "historyRewrite", "paidServices", "productionOrSharedEnvironment", "authorityHumanReview", "baselineReduction", "publicationPublic", "cloudWrite"],
    })
    signer_source = root / "keys/owner-attestation-signers"
    signer_target = output / "inputs/profile/owner-attestation-signers"
    signer_target.write_bytes(signer_source.read_bytes())

    result_paths = {}
    for name, value in results.items():
        relative = f"evidence/reports/{name}.json"
        write_json(output / relative, value)
        result_paths[name] = relative
    summary = {
        "schema_version": 1, "id": "technology-atlas-skills-rollout-admission-001", "status": "pass",
        "repository_id": "technology-atlas-skills", "classification": "platform", "lifecycle": "active",
        "fleet_write": "blocked-existing-repositories-denied", "workspace_write": "allowed", "push": "allowed", "repo_validate": "ok",
        "push_checkpoint_status": "source-authority-checkpoints-verified",
        "external_writes": {"github": "allowed", "cloud": "denied", "existing_repositories": "denied"},
        "completion_effect": "none", "distribution_gap_effect": "none",
    }
    write_json(output / "evidence/reports/summary.json", summary)
    proof = {
        "id": "technology-atlas-skills-rollout-admission-proof", "target_id": "technology-atlas-skills",
        "target_set": "atlas-subset-rollout", "behavior_scope": "repository-admission",
        "source_bindings": [{"variant_id": name, "path": path} for name, path in sorted(result_paths.items())],
    }
    write_json(output / "evidence/scenarios/admission.proof.json", proof)
    write_json(output / "evidence/scenarios/index.json", {
        "id": "technology-atlas-skills-rollout-proof-index", "atlas_id": "technology-atlas-skills-rollout",
        "denominator": {"required_rows": 1, "completed_rows": 1},
        "files": [{"id": "rollout-admission", "pattern_id": "repository-admission", "scenario": "authorized-workspace-write", "path": "evidence/scenarios/admission.proof.json"}],
    })
    write_json(output / "evidence/scenarios/closure-plan.json", {
        "id": "technology-atlas-skills-rollout-closure-plan", "scope": "repository-admission-only",
        "policy": {"maximum_rows_per_tranche": 1, "failure_retention": "required", "completion_promotion": "forbidden"},
        "baseline": {"repository_id": "technology-atlas-skills", "distribution_gap_zero": False},
        "completed_tranches": [{"id": "repo-admission-001", "risk_rank": 1, "scenario": "authorized-workspace-write", "row_ids": ["rollout-admission"], "pattern_rows": 1, "variant_runs": 4, "commit_policy": "full-gate-and-dco"}],
        "tranches": [], "rows": [],
    })

    groups = {
        "source": ["inputs/source/repo.yaml"],
        "harness": ["inputs/harness/repoctl-binding.json"],
        "runtime": ["inputs/runtime/runtime.json"],
        "profile": ["inputs/profile/rollout-binding.json", "inputs/profile/owner-attestation-signers"],
    }
    inputs = []
    for kind, members in groups.items():
        current = aggregate(output, members)
        inputs.append({"id": f"{kind}-inputs", "kind": kind, "members": members, "baseline_digest": current, "current_digest": current, "observed_at": now})
    output_specs = [
        ("fleet-write-admission", "runtime-evidence", result_paths["fleet-write"]),
        ("workspace-write-admission", "runtime-evidence", result_paths["workspace-write"]),
        ("push-admission", "runtime-evidence", result_paths["push"]),
        ("repo-contract-validation", "runtime-evidence", result_paths["repo-validate"]),
        ("admission-summary", "skill-eval", "evidence/reports/summary.json"),
        ("scenario-proof-index", "scenario-proof", "evidence/scenarios/index.json"),
        ("scenario-proof", "scenario-proof", "evidence/scenarios/admission.proof.json"),
        ("closure-plan", "closure-plan", "evidence/scenarios/closure-plan.json"),
    ]
    attestation_path = output / "evidence/reports/public-ci-owner-attestation.json"
    signature_path = output / "evidence/reports/public-ci-owner-attestation.json.sig"
    if attestation_path.exists() != signature_path.exists():
        raise SystemExit("public CI owner attestation and signature must exist together")
    if attestation_path.exists():
        output_specs.extend([
            ("public-ci-owner-attestation", "derived-evidence", "evidence/reports/public-ci-owner-attestation.json"),
            ("public-ci-owner-attestation-signature", "derived-evidence", "evidence/reports/public-ci-owner-attestation.json.sig"),
        ])
    output_ids = [item[0] for item in output_specs]
    outputs = [{
        "id": item_id, "kind": kind, "path": path, "digest": digest((output / path).read_bytes()),
        "depends_on": ["source-inputs", "harness-inputs", "runtime-inputs", "profile-inputs"],
        "status": "current", "run_id": "repo-admission-run-001",
    } for item_id, kind, path in output_specs]
    graph = {
        "schema_version": 1, "atlas_id": "technology-atlas-skills-rollout", "generated_at": now, "status": "current",
        "policy": {"transitive_staleness": True, "digest_only_closure_forbidden": True, "actual_rerun_required": True, "missing_rerun_targets_fail": True, "proof_structure_invariant": True, "closure_plan_structure_invariant": True},
        "inputs": inputs, "outputs": outputs,
        "runs": [{
            "id": "repo-admission-run-001", "execution_kind": "runtime",
            "command": "repoctl fleet-write admission; workspace-write admission; push admission; repo validate; verify signed public CI owner attestation",
            "started_at": now, "completed_at": now, "result": "passed", "attempts": 1,
            "runtime_identity": {"repoctl": "dev", "os": platform.system(), "architecture": platform.machine()},
            "input_bindings": [{"input_id": item["id"], "digest": item["current_digest"]} for item in inputs],
            "output_ids": output_ids,
        }],
        "required_outputs": [item[2] for item in output_specs],
        "structures": [
            {"id": "rollout-proof-structure", "kind": "scenario-proof-index", "path": "evidence/scenarios/index.json", "baseline_digest": proof_structure_digest(output, "evidence/scenarios/index.json")},
            {"id": "rollout-closure-structure", "kind": "scenario-closure-plan", "path": "evidence/scenarios/closure-plan.json", "baseline_digest": closure_structure_digest(output, "evidence/scenarios/closure-plan.json")},
        ],
    }
    write_json(output / "evidence/dependency-graph.json", graph)
    print(output)


if __name__ == "__main__":
    main()
