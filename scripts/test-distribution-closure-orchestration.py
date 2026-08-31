#!/usr/bin/env python3
"""Negative fixtures for distribution closure orchestration."""

from __future__ import annotations

import json
import shutil
import subprocess
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
VERIFIER = ROOT / "scripts/verify-distribution-closure-orchestration.py"
BUNDLE = "evidence/distribution-boundary/closure-orchestration"


def write(path: Path, value: object) -> None:
    path.write_text(json.dumps(value, ensure_ascii=False, sort_keys=True, indent=2) + "\n", encoding="utf-8")


def mutate(root: Path, relative: str, change) -> None:
    path = root / relative
    value = json.loads(path.read_text(encoding="utf-8"))
    change(value)
    write(path, value)


def rejected(name: str, relative: str, change) -> None:
    temp = Path(tempfile.mkdtemp(prefix="atlas-closure-orchestration-"))
    try:
        for path in ["contracts", "schemas", "evals/distribution-closure-orchestration", "scripts", "keys", ".github", "repo.yaml", "evidence/admission", "evidence/subject-checkpoints", BUNDLE]:
            source = ROOT / path
            destination = temp / path
            if source.is_dir():
                shutil.copytree(source, destination, dirs_exist_ok=True)
            else:
                destination.parent.mkdir(parents=True, exist_ok=True)
                shutil.copy2(source, destination)
        mutate(temp, relative, change)
        result = subprocess.run(["python3", str(VERIFIER), "--root", str(temp), "--bundle", str(temp / BUNDLE)], capture_output=True, text=True)
        if result.returncode == 0:
            raise AssertionError(f"negative fixture accepted: {name}")
    finally:
        shutil.rmtree(temp)


def main() -> None:
    rejected("gap-zero", "contracts/distribution-closure-plan.v1.json", lambda value: value["claim_boundary"].update({"distribution_gap_zero": True}))
    rejected("adapter-discovery-gap-removed", "contracts/distribution-closure-plan.v1.json", lambda value: value["closure_rows"].pop(0))
    rejected("adapter-discovery-gap-promoted", "contracts/distribution-closure-plan.v1.json", lambda value: value["closure_rows"][0].update({"status": "complete"}))
    rejected("release-promoted", "contracts/distribution-closure-plan.v1.json", lambda value: value["closure_rows"][1].update({"status": "complete"}))
    rejected("real-subject-promoted", "contracts/distribution-closure-plan.v1.json", lambda value: value["closure_rows"][2].update({"status": "pass"}))
    rejected("real-subject-preflight-contract-removed", "contracts/distribution-closure-plan.v1.json", lambda value: value["closure_rows"][2].pop("preflight_contract"))
    rejected("vendor-promoted", "contracts/distribution-closure-plan.v1.json", lambda value: value["closure_rows"][3].update({"status": "pass"}))
    rejected("vendor-preflight-contract-removed", "contracts/distribution-closure-plan.v1.json", lambda value: value["closure_rows"][3].pop("preflight_contract"))
    rejected("row-removed", "contracts/distribution-closure-plan.v1.json", lambda value: value["closure_rows"].pop())
    rejected("closure-row-manifest-digest-weakened", f"{BUNDLE}/evidence/reports/summary.json", lambda value: value.update({"closure_row_manifest_digest": "sha256:" + "0" * 64}))
    rejected("live-input-removed", "contracts/distribution-closure-plan.v1.json", lambda value: value["required_live_inputs"].pop())
    rejected("release-binding-removed", "contracts/distribution-closure-plan.v1.json", lambda value: value["required_release_bindings"].pop())
    rejected("runtime-prerequisite-removed", "contracts/distribution-closure-plan.v1.json", lambda value: value["required_runtime_requirements"].pop())
    rejected("required-e2e-row-removed", "contracts/distribution-closure-plan.v1.json", lambda value: value["required_e2e_outputs"].pop())
    rejected("required-e2e-file-removed", "contracts/distribution-closure-plan.v1.json", lambda value: value["required_e2e_outputs"][1]["required_files"].pop())
    rejected("required-e2e-root-binding-weakened", "contracts/distribution-closure-plan.v1.json", lambda value: value["required_e2e_outputs"][2].update({"output_root_binding": "repository-root"}))
    rejected("supporting-tranche-manifest-digest-weakened", f"{BUNDLE}/evidence/reports/summary.json", lambda value: value.update({"supporting_tranche_manifest_digest": "sha256:" + "0" * 64}))
    rejected("core-root-manifest-digest-weakened", f"{BUNDLE}/evidence/reports/summary.json", lambda value: value.update({"core_root_input_manifest_digest": "sha256:" + "0" * 64}))
    rejected("required-e2e-manifest-digest-weakened", f"{BUNDLE}/evidence/reports/summary.json", lambda value: value.update({"required_e2e_output_manifest_digest": "sha256:" + "0" * 64}))
    rejected("synthetic-receipt-allowed", "contracts/distribution-closure-plan.v1.json", lambda value: value["forbidden_substitutions"].remove("synthetic-receipt"))
    rejected("effect-promoted", "contracts/distribution-closure-plan.v1.json", lambda value: value["claim_boundary"].update({"completion_effect": "complete"}))
    rejected("decision-fabricated", "contracts/public-release-fetch-decision-packet.v1.json", lambda value: value["decisions"][0].update({"status": "provided"}))
    rejected("eval-optional", "evals/distribution-closure-orchestration/cases.json", lambda value: value["cases"][0].update({"status": "optional"}))
    rejected("graph-policy-weakened", f"{BUNDLE}/evidence/dependency-graph.json", lambda value: value["policy"].update({"fixture_substitution_forbidden": False}))
    rejected("graph-output-digest-tampered", f"{BUNDLE}/evidence/dependency-graph.json", lambda value: value["outputs"][0].update({"digest": "sha256:" + "0" * 64}))
    rejected("core-root-commit-drift", "contracts/distribution-closure-plan.v1.json", lambda value: value["core_root_inputs"].update({"commit": "0" * 40}))
    rejected("core-root-lock-removed", "contracts/distribution-closure-plan.v1.json", lambda value: value["core_root_inputs"]["locks"].pop())
    rejected("core-root-completion-promoted", "contracts/distribution-closure-plan.v1.json", lambda value: value["core_root_inputs"].update({"completion_effect": "complete"}))
    rejected("real-subject-preflight-adapter-removed", "contracts/real-subject-package-lifecycle-preflight.v1.json", lambda value: value["adapters"].pop())
    rejected("real-subject-preflight-output-removed", "contracts/real-subject-package-lifecycle-preflight.v1.json", lambda value: value["required_output_files"].pop())
    rejected("real-subject-preflight-boundary-promoted", "contracts/real-subject-package-lifecycle-preflight.v1.json", lambda value: value["claim_boundary"].update({"completion_effect": "complete"}))
    rejected("vendor-preflight-adapter-removed", "contracts/vendor-agent-runtime-preflight.v1.json", lambda value: value["adapters"].pop())
    rejected("vendor-preflight-output-removed", "contracts/vendor-agent-runtime-preflight.v1.json", lambda value: value["required_output_files"].pop())
    rejected("vendor-preflight-boundary-promoted", "contracts/vendor-agent-runtime-preflight.v1.json", lambda value: value["claim_boundary"].update({"completion_effect": "complete"}))
    rejected("cleanup-isolation-support-removed", "contracts/distribution-closure-plan.v1.json", lambda value: value["supporting_tranches"].pop(3))
    rejected("cleanup-isolation-support-promoted", "contracts/distribution-closure-plan.v1.json", lambda value: value["supporting_tranches"][3].update({"completion_effect": "complete"}))
    rejected("generic-explicit-root-support-removed", "contracts/distribution-closure-plan.v1.json", lambda value: value["supporting_tranches"].pop(4))
    rejected("generic-explicit-root-support-promoted", "contracts/distribution-closure-plan.v1.json", lambda value: value["supporting_tranches"][4].update({"completion_effect": "complete"}))
    rejected("installer-root-safety-support-removed", "contracts/distribution-closure-plan.v1.json", lambda value: value["supporting_tranches"].pop(5))
    rejected("installer-root-safety-support-promoted", "contracts/distribution-closure-plan.v1.json", lambda value: value["supporting_tranches"][5].update({"completion_effect": "complete"}))
    rejected("offline-cache-miss-support-removed", "contracts/distribution-closure-plan.v1.json", lambda value: value["supporting_tranches"].pop(6))
    rejected("offline-cache-miss-support-promoted", "contracts/distribution-closure-plan.v1.json", lambda value: value["supporting_tranches"][6].update({"completion_effect": "complete"}))
    rejected("cursor-remediation-readiness-removed", "contracts/distribution-closure-plan.v1.json", lambda value: value["supporting_tranches"].pop(7))
    rejected("cursor-remediation-heavy-gap-hidden", "contracts/distribution-closure-plan.v1.json", lambda value: value["supporting_tranches"][7].update({"status": "complete"}))
    rejected("admission-mode-separation-removed", "contracts/distribution-closure-plan.v1.json", lambda value: value["supporting_tranches"].pop(8))
    rejected("public-attestation-replaces-local-live", "contracts/distribution-closure-plan.v1.json", lambda value: value["supporting_tranches"][8].update({"status": "public-attestation-authoritative"}))
    rejected("attestation-authorization-promoted", "evidence/admission/technology-atlas-skills-rollout/evidence/reports/public-ci-owner-attestation.json", lambda value: value.update({"authorization_effect": "allowed"}))
    rejected("index-sequence-anti-rollback-removed", "contracts/distribution-closure-plan.v1.json", lambda value: value["supporting_tranches"].pop(9))
    rejected("index-sequence-anti-rollback-promoted", "contracts/distribution-closure-plan.v1.json", lambda value: value["supporting_tranches"][9].update({"status": "production-trust-verified"}))
    print("Distribution closure orchestration negative合格: gap/decision/substitution/effect/graph緩和を拒否")


if __name__ == "__main__":
    main()
