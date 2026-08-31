#!/usr/bin/env python3
"""Materialize a network-free graph over the current distribution closure plan."""

from __future__ import annotations

import argparse
import hashlib
import json
import platform
import shutil
from pathlib import Path


def digest(data: bytes) -> str:
    return "sha256:" + hashlib.sha256(data).hexdigest()


def write_json(path: Path, value: object) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def aggregate(bundle: Path, members: list[str]) -> str:
    values = [{"path": path, "digest": digest((bundle / path).read_bytes())} for path in sorted(members)]
    return digest(json.dumps(values, sort_keys=True, separators=(",", ":")).encode())


def manifest_digest(value: object) -> str:
    return digest(json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":")).encode())


def prepare_output_root(root: Path, output: Path) -> None:
    evidence_root = root / "evidence"
    if output == root or output == evidence_root or evidence_root not in output.parents:
        raise SystemExit("distribution closure output must be a repository-owned subdirectory under evidence/")
    if output.exists():
        shutil.rmtree(output)
    output.mkdir(parents=True, exist_ok=True)


def prune_extraneous(output: Path, allowed: set[Path]) -> None:
    for path in sorted(output.rglob("*"), reverse=True):
        if path in allowed:
            continue
        if path.is_file() or path.is_symlink():
            path.unlink()
            continue
        if path.is_dir():
            try:
                path.rmdir()
            except OSError:
                pass


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--observed-at", required=True)
    args = parser.parse_args()
    root, output = args.root.resolve(), args.output.resolve()
    prepare_output_root(root, output)
    copies = {
        "inputs/source/offline-dependency-graph.json": root / "evidence/distribution-boundary/signed-offline-lifecycle/evidence/dependency-graph.json",
        "inputs/source/conflict-dependency-graph.json": root / "evidence/distribution-boundary/conflict-preservation/evidence/dependency-graph.json",
        "inputs/source/readiness-dependency-graph.json": root / "evidence/distribution-boundary/public-release-fetch-readiness/evidence/dependency-graph.json",
        "inputs/source/readiness-attestation.json": root / "evidence/distribution-boundary/public-release-fetch-readiness/evidence/reports/readiness-attestation.json",
        "inputs/source/readiness-attestation.json.sig": root / "evidence/distribution-boundary/public-release-fetch-readiness/evidence/reports/readiness-attestation.json.sig",
        "inputs/source/admission-dependency-graph.json": root / "evidence/admission/technology-atlas-skills-rollout/evidence/dependency-graph.json",
        "inputs/source/admission-owner-attestation.json": root / "evidence/admission/technology-atlas-skills-rollout/evidence/reports/public-ci-owner-attestation.json",
        "inputs/source/admission-owner-attestation.json.sig": root / "evidence/admission/technology-atlas-skills-rollout/evidence/reports/public-ci-owner-attestation.json.sig",
        "inputs/source/index-sequence-manager.go": root / "internal/skills/manager.go",
        "inputs/harness/generator.py": root / "scripts/generate-distribution-closure-orchestration.py",
        "inputs/harness/verifier.py": root / "scripts/verify-distribution-closure-orchestration.py",
        "inputs/harness/adapter-discovery-gap-probe.py": root / "scripts/run-adapter-discovery-conflict-gap.py",
        "inputs/harness/adapter-discovery-gap-verifier.py": root / "scripts/verify-adapter-discovery-conflict-gap.py",
        "inputs/harness/generic-explicit-root-probe.py": root / "scripts/run-generic-explicit-root-boundary.py",
        "inputs/harness/generic-explicit-root-verifier.py": root / "scripts/verify-generic-explicit-root-boundary.py",
        "inputs/harness/installer-root-safety-probe.py": root / "scripts/run-installer-root-safety-boundary.py",
        "inputs/harness/installer-root-safety-verifier.py": root / "scripts/verify-installer-root-safety-boundary.py",
        "inputs/harness/offline-cache-miss-probe.py": root / "scripts/run-offline-cache-miss-boundary.py",
        "inputs/harness/offline-cache-miss-verifier.py": root / "scripts/verify-offline-cache-miss-boundary.py",
        "inputs/harness/cursor-remediation-readiness-verifier.py": root / "scripts/verify-cursor-discovery-remediation-readiness.py",
        "inputs/harness/repo-admission-local-audit.sh": root / "scripts/repo-admission-audit.sh",
        "inputs/harness/repo-admission-public-ci-audit.sh": root / "scripts/repo-admission-public-ci-audit.sh",
        "inputs/harness/public-ci-attestation-verifier.py": root / "scripts/verify-public-ci-attestation.py",
        "inputs/harness/index-sequence-anti-rollback-audit.sh": root / "scripts/index-sequence-anti-rollback-audit.sh",
        "inputs/harness/index-sequence-anti-rollback-verifier.py": root / "scripts/verify-index-sequence-anti-rollback.py",
        "inputs/harness/index-sequence-fixture-builder.go": root / "cmd/index-sequence-fixture/main.go",
        "inputs/profile/closure-plan.json": root / "contracts/distribution-closure-plan.v1.json",
        "inputs/profile/closure-plan-schema.json": root / "schemas/distribution-closure-plan.v1.schema.json",
        "inputs/profile/decision-packet.json": root / "contracts/public-release-fetch-decision-packet.v1.json",
        "inputs/profile/readiness-contract.json": root / "contracts/public-release-fetch-readiness.v1.json",
        "inputs/profile/readiness-schema.json": root / "schemas/public-release-fetch-readiness.v1.schema.json",
        "inputs/profile/real-subject-preflight-contract.json": root / "contracts/real-subject-package-lifecycle-preflight.v1.json",
        "inputs/profile/real-subject-preflight-schema.json": root / "schemas/real-subject-package-lifecycle-preflight.v1.schema.json",
        "inputs/profile/vendor-runtime-preflight-contract.json": root / "contracts/vendor-agent-runtime-preflight.v1.json",
        "inputs/profile/vendor-runtime-preflight-schema.json": root / "schemas/vendor-agent-runtime-preflight.v1.schema.json",
        "inputs/profile/conflict-contract.json": root / "contracts/conflict-preservation-boundary.v1.json",
        "inputs/profile/adapter-contract.json": root / "contracts/adapter-lifecycle-parity.v1.json",
        "inputs/profile/cleanup-isolation-contract.json": root / "contracts/uninstall-cleanup-isolation.v1.json",
        "inputs/profile/cleanup-isolation-schema.json": root / "schemas/uninstall-cleanup-isolation.v1.schema.json",
        "inputs/profile/cleanup-isolation-eval-cases.json": root / "evals/uninstall-cleanup-isolation/cases.json",
        "inputs/profile/adapter-discovery-gap-contract.json": root / "contracts/adapter-discovery-conflict-gap.v1.json",
        "inputs/profile/adapter-discovery-gap-schema.json": root / "schemas/adapter-discovery-conflict-gap.v1.schema.json",
        "inputs/profile/adapter-discovery-gap-eval-cases.json": root / "evals/adapter-discovery-conflict-gap/cases.json",
        "inputs/profile/generic-explicit-root-contract.json": root / "contracts/generic-explicit-root-boundary.v1.json",
        "inputs/profile/generic-explicit-root-schema.json": root / "schemas/generic-explicit-root-boundary.v1.schema.json",
        "inputs/profile/generic-explicit-root-eval-cases.json": root / "evals/generic-explicit-root-boundary/cases.json",
        "inputs/profile/installer-root-safety-contract.json": root / "contracts/installer-root-safety-boundary.v1.json",
        "inputs/profile/installer-root-safety-schema.json": root / "schemas/installer-root-safety-boundary.v1.schema.json",
        "inputs/profile/installer-root-safety-eval-cases.json": root / "evals/installer-root-safety-boundary/cases.json",
        "inputs/profile/offline-cache-miss-contract.json": root / "contracts/offline-cache-miss-boundary.v1.json",
        "inputs/profile/offline-cache-miss-schema.json": root / "schemas/offline-cache-miss-boundary.v1.schema.json",
        "inputs/profile/offline-cache-miss-eval-cases.json": root / "evals/offline-cache-miss-boundary/cases.json",
        "inputs/profile/cursor-remediation-readiness-contract.json": root / "contracts/cursor-discovery-remediation-readiness.v1.json",
        "inputs/profile/cursor-remediation-readiness-schema.json": root / "schemas/cursor-discovery-remediation-readiness.v1.schema.json",
        "inputs/profile/cursor-remediation-readiness-eval-cases.json": root / "evals/cursor-discovery-remediation-readiness/cases.json",
        "inputs/profile/index-sequence-anti-rollback-contract.json": root / "contracts/index-sequence-anti-rollback.v1.json",
        "inputs/profile/index-sequence-anti-rollback-schema.json": root / "schemas/index-sequence-anti-rollback.v1.schema.json",
        "inputs/profile/index-sequence-anti-rollback-eval-cases.json": root / "evals/index-sequence-anti-rollback/cases.json",
        "inputs/profile/eval-cases.json": root / "evals/distribution-closure-orchestration/cases.json",
        "inputs/profile/core.lock.json": root / "contracts/core.lock.json",
        "inputs/profile/core-definitive-v2.lock.json": root / "contracts/core-definitive-v2.lock.json",
        "inputs/profile/evidence-dependency-references.json": root / "contracts/evidence-dependency-references.json",
    }
    for relative, source in copies.items():
        destination = output / relative
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(source, destination)
    write_json(output / "inputs/runtime/runtime.json", {"schema_version": 1, "os": platform.system(), "architecture": platform.machine(), "network_accessed": False, "external_write_performed": False, "execution_kind": "network-free-closure-orchestration"})

    plan = json.loads((root / "contracts/distribution-closure-plan.v1.json").read_text(encoding="utf-8"))
    summary = {
        "schema_version": 1, "id": "distribution-closure-orchestration-001",
        "status": "pass-orchestration-only-gaps-retained", "supporting_tranches": 10,
        "supporting_tranche_manifest_digest": manifest_digest(plan["supporting_tranches"]),
        "closure_row_manifest_digest": manifest_digest(plan["closure_rows"]),
        "core_root_input_manifest_digest": manifest_digest(plan["core_root_inputs"]),
        "required_e2e_output_sets": 3, "required_e2e_output_files": 26,
        "required_e2e_output_manifest_digest": manifest_digest(plan["required_e2e_outputs"]),
        "adapter_discovery_conflict_coverage": "known-gap-reproduced-incomplete",
        "public_release_fetch": "live-inputs-not-provided", "real_subject_package_lifecycle": "not-run",
        "vendor_agent_runtime": "not-run", "network_accessed": False, "external_write_performed": False,
        "core_root_inputs": "tracked-locks-bound-live-core-rerun-separate",
        "uninstall_cleanup_isolation": "targeted-filesystem-safety-current",
        "generic_explicit_root_boundary": "targeted-cli-safety-current",
        "installer_root_safety_boundary": "filesystem-root-rejected-overlap-gaps-reproduced-incomplete",
        "offline_cache_miss_boundary": "targeted-cli-safety-current",
        "cursor_discovery_remediation_readiness": "heavy-rerun-required-before-gap-closure",
        "repository_admission_mode_separation": "local-live-required-public-attestation-bounded",
        "index_sequence_anti_rollback": "targeted-real-cli-current",
        "authorization_effect": "none", "distribution_effect": "none", "completion_effect": "none",
        "distribution_gap_zero": False, "subject_definitive": "not-asserted",
    }
    write_json(output / "evidence/reports/summary.json", summary)
    write_json(output / "evidence/scenarios/closure-plan.json", plan)
    proof = {"id": "distribution-closure-orchestration-proof", "case_ids": [item["id"] for item in json.loads((root / "evals/distribution-closure-orchestration/cases.json").read_text())["cases"]], "result": "pass-orchestration-only-gaps-retained", "authorization_effect": "none", "distribution_effect": "none", "completion_effect": "none"}
    write_json(output / "evidence/scenarios/orchestration.proof.json", proof)
    write_json(output / "evidence/scenarios/index.json", {"id": "distribution-closure-orchestration-index", "files": [{"id": "closure-orchestration", "status": "current-gaps-retained", "path": "evidence/scenarios/orchestration.proof.json"}]})

    groups = {
        "source": [path for path in copies if path.startswith("inputs/source/")],
        "harness": [path for path in copies if path.startswith("inputs/harness/")],
        "runtime": ["inputs/runtime/runtime.json"],
        "profile": [path for path in copies if path.startswith("inputs/profile/")],
    }
    inputs = [{"id": f"{kind}-inputs", "kind": kind, "members": members, "baseline_digest": aggregate(output, members), "current_digest": aggregate(output, members), "observed_at": args.observed_at} for kind, members in groups.items()]
    specs = [
        ("summary", "derived-evidence", "evidence/reports/summary.json"),
        ("scenario-proof-index", "scenario-proof", "evidence/scenarios/index.json"),
        ("scenario-proof", "scenario-proof", "evidence/scenarios/orchestration.proof.json"),
        ("closure-plan", "closure-plan", "evidence/scenarios/closure-plan.json"),
    ]
    outputs = [{"id": identifier, "kind": kind, "path": path, "digest": digest((output / path).read_bytes()), "depends_on": [item["id"] for item in inputs], "run_id": "distribution-closure-orchestration-run-001", "status": "current"} for identifier, kind, path in specs]
    graph = {
        "schema_version": 1, "atlas_id": "technology-atlas-skills-distribution-closure-orchestration",
        "status": "current-orchestration-gaps-retained", "generated_at": args.observed_at,
        "inputs": inputs, "outputs": outputs, "required_outputs": [path for _, _, path in specs],
        "runs": [{"id": "distribution-closure-orchestration-run-001", "execution_kind": "network-free-closure-orchestration", "command": "python3 scripts/generate-distribution-closure-orchestration.py --root . --output evidence/distribution-boundary/closure-orchestration --observed-at <explicit-utc>", "started_at": args.observed_at, "completed_at": args.observed_at, "attempts": 1, "result": "pass-orchestration-only-gaps-retained", "input_bindings": [{"input_id": item["id"], "digest": item["current_digest"]} for item in inputs], "output_ids": [item["id"] for item in outputs]}],
        "structures": [{"id": "orchestration-proof-structure", "kind": "scenario-proof-index", "path": "evidence/scenarios/index.json", "baseline_digest": digest((output / "evidence/scenarios/index.json").read_bytes())}, {"id": "orchestration-closure-structure", "kind": "scenario-closure-plan", "path": "evidence/scenarios/closure-plan.json", "baseline_digest": digest((output / "evidence/scenarios/closure-plan.json").read_bytes())}],
        "policy": {"actual_live_rerun_required_for_closure": True, "digest_only_closure_forbidden": True, "required_set_shrink_forbidden": True, "fixture_substitution_forbidden": True, "transitive_staleness": True},
    }
    write_json(output / "evidence/dependency-graph.json", graph)
    allowed = {output / relative for relative in copies}
    allowed.update({
        output / "inputs/runtime/runtime.json",
        output / "evidence/reports/summary.json",
        output / "evidence/scenarios/closure-plan.json",
        output / "evidence/scenarios/orchestration.proof.json",
        output / "evidence/scenarios/index.json",
        output / "evidence/dependency-graph.json",
    })
    prune_extraneous(output, allowed)
    print(output)


if __name__ == "__main__":
    main()
