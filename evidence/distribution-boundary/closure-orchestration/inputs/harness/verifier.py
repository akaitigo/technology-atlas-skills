#!/usr/bin/env python3
"""Verify the current distribution closure orchestration without promoting gaps."""

from __future__ import annotations

import argparse
import hashlib
import json
import subprocess
import sys
from pathlib import Path


CASES = ["historical-offline-bundle-remains-bounded", "conflict-evidence-remains-safety-only", "adapter-parity-remains-static-contract-only", "decision-packet-binds-all-six-pending-live-inputs", "release-bindings-and-runtime-prerequisites-remain-required", "public-release-row-remains-live-inputs-not-provided", "real-subject-package-lifecycle-remains-not-run", "vendor-agent-runtime-remains-not-run", "fixture-and-cache-substitution-remain-forbidden", "dependency-graph-binds-plan-source-harness-runtime-profile", "orchestration-has-no-authorization-distribution-or-completion-effect", "core-root-inputs-bind-main-final-commit-and-three-locks", "core-root-lock-binding-does-not-replace-live-core-rerun-or-completion", "uninstall-cleanup-isolation-preserves-other-subject-user-and-shared-resources", "cleanup-isolation-real-cli-probe-does-not-close-live-real-or-vendor-gaps", "adapter-discovery-conflict-gap-is-reproduced-and-visible", "adapter-discovery-known-gap-does-not-promote-compatibility-distribution-or-completion", "generic-agent-skills-all-cli-paths-require-explicit-root-before-mutation", "generic-explicit-root-safety-does-not-promote-vendor-runtime-distribution-or-completion", "installer-filesystem-root-is-rejected-for-skill-state-and-cache", "installer-root-overlap-and-symlink-gaps-remain-reproduced-incomplete", "offline-cache-miss-rejected-for-all-four-adapters-without-source-fallback", "offline-cache-miss-safety-does-not-promote-live-runtime-distribution-or-completion", "cursor-discovery-remediation-binds-source-and-fixed-offline-graph", "cursor-remediation-readiness-retains-heavy-rerun-and-completion-gap", "local-live-admission-and-public-attestation-remain-separate", "public-attestation-cannot-authorize-distribute-or-complete", "signed-lower-index-sequence-is-rejected-before-mutation", "anti-rollback-real-cli-fixture-scope-cannot-promote-production-trust-or-distribution"]
LIVE_INPUTS = ["immutable-release-tag", "exact-target-commit", "published-release-id", "production-trust-store", "real-subject", "evidence-output"]
RELEASE_BINDINGS = ["signed-package-index", "detached-index-signature", "real-subject-package-artifacts"]
RUNTIME_REQUIREMENTS = ["repository-external-isolated-install-roots"]
REQUIRED_E2E_OUTPUTS = [
    {
        "id": "public-release-fetch",
        "status": "live-inputs-not-provided",
        "output_root_binding": "evidence-output",
        "required_files": [
            "public-release-fetch/evidence/reports/live-summary.json",
            "public-release-fetch/evidence/reports/release-metadata.json",
            "public-release-fetch/evidence/reports/release-assets.json",
            "public-release-fetch/evidence/reports/index-signature-verification.json",
            "public-release-fetch/evidence/reports/subject-artifact-verification.json",
            "public-release-fetch/evidence/reports/managed-cleanup-probe.json",
            "public-release-fetch/evidence/dependency-graph.json",
            "public-release-fetch/evidence/scenarios/public-release-fetch-live.proof.json",
        ],
    },
    {
        "id": "real-subject-package-lifecycle",
        "status": "not-run",
        "output_root_binding": "evidence-output",
        "required_files": [
            "real-subject-package-lifecycle/evidence/reports/live-summary.json",
            "real-subject-package-lifecycle/evidence/reports/adapter-codex-lifecycle.json",
            "real-subject-package-lifecycle/evidence/reports/adapter-claude-code-lifecycle.json",
            "real-subject-package-lifecycle/evidence/reports/adapter-cursor-lifecycle.json",
            "real-subject-package-lifecycle/evidence/reports/adapter-generic-agent-skills-lifecycle.json",
            "real-subject-package-lifecycle/evidence/reports/offline-cache-tamper-rejection.json",
            "real-subject-package-lifecycle/evidence/reports/rollback-retains-last-verified-tree.json",
            "real-subject-package-lifecycle/evidence/reports/uninstall-cleanup-isolation.json",
            "real-subject-package-lifecycle/evidence/dependency-graph.json",
            "real-subject-package-lifecycle/evidence/scenarios/real-subject-package-lifecycle.proof.json",
        ],
    },
    {
        "id": "vendor-agent-runtime",
        "status": "not-run",
        "output_root_binding": "evidence-output",
        "required_files": [
            "vendor-agent-runtime/evidence/reports/live-summary.json",
            "vendor-agent-runtime/evidence/reports/codex-runtime-observation.json",
            "vendor-agent-runtime/evidence/reports/claude-code-runtime-observation.json",
            "vendor-agent-runtime/evidence/reports/cursor-runtime-observation.json",
            "vendor-agent-runtime/evidence/reports/generic-agent-skills-runtime-observation.json",
            "vendor-agent-runtime/evidence/reports/authority-boundary.json",
            "vendor-agent-runtime/evidence/dependency-graph.json",
            "vendor-agent-runtime/evidence/scenarios/vendor-agent-runtime.proof.json",
        ],
    },
]


def digest(data: bytes) -> str:
    return "sha256:" + hashlib.sha256(data).hexdigest()


def load(path: Path) -> dict:
    return json.loads(path.read_text(encoding="utf-8"))


def fail(message: str) -> None:
    raise ValueError(message)


def aggregate(bundle: Path, members: list[str]) -> str:
    values = [{"path": path, "digest": digest((bundle / path).read_bytes())} for path in sorted(members)]
    return digest(json.dumps(values, sort_keys=True, separators=(",", ":")).encode())


def manifest_digest(value: object) -> str:
    return digest(json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":")).encode())


def verify(root: Path, bundle: Path) -> None:
    plan = load(root / "contracts/distribution-closure-plan.v1.json")
    schema = load(root / "schemas/distribution-closure-plan.v1.schema.json")
    suite = load(root / "evals/distribution-closure-orchestration/cases.json")
    decision = load(root / "contracts/public-release-fetch-decision-packet.v1.json")
    real_subject_preflight = load(root / "contracts/real-subject-package-lifecycle-preflight.v1.json")
    real_subject_preflight_schema = load(root / "schemas/real-subject-package-lifecycle-preflight.v1.schema.json")
    vendor_runtime_preflight = load(root / "contracts/vendor-agent-runtime-preflight.v1.json")
    vendor_runtime_preflight_schema = load(root / "schemas/vendor-agent-runtime-preflight.v1.schema.json")
    if schema.get("additionalProperties") is not False or schema.get("required") != ["schema_version", "id", "scope", "status", "core_root_inputs", "supporting_tranches", "closure_rows", "required_live_inputs", "required_release_bindings", "required_runtime_requirements", "required_e2e_outputs", "forbidden_substitutions", "claim_boundary"]:
        fail("closure plan schema denominator weakened")
    if [item.get("id") for item in suite.get("cases", [])] != CASES or any(item.get("status") != "required" for item in suite["cases"]):
        fail("closure orchestration eval denominator changed")
    if plan.get("status") != "incomplete-live-and-real-distribution-gaps" or [item.get("id") for item in plan.get("closure_rows", [])] != ["adapter-discovery-conflict-coverage", "public-release-fetch", "real-subject-package-lifecycle", "vendor-agent-runtime"]:
        fail("closure row denominator changed")
    if plan.get("closure_rows") != [
        {"id": "adapter-discovery-conflict-coverage", "status": "known-gap-reproduced-incomplete", "contract": "contracts/adapter-discovery-conflict-gap.v1.json"},
        {"id": "public-release-fetch", "status": "live-inputs-not-provided", "readiness": "pass-boundary-only-live-not-run", "decision_packet": "contracts/public-release-fetch-decision-packet.v1.json"},
        {"id": "real-subject-package-lifecycle", "status": "not-run", "preflight_contract": "contracts/real-subject-package-lifecycle-preflight.v1.json"},
        {"id": "vendor-agent-runtime", "status": "not-run", "preflight_contract": "contracts/vendor-agent-runtime-preflight.v1.json"},
    ]:
        fail("closure gap promoted")
    if plan.get("required_live_inputs") != LIVE_INPUTS or decision.get("status") != "pending-owner-inputs" or [item.get("id") for item in decision.get("decisions", [])] != LIVE_INPUTS or any(item.get("status") != "pending" for item in decision["decisions"]):
        fail("owner decision denominator changed")
    if plan.get("required_release_bindings") != RELEASE_BINDINGS or plan.get("required_runtime_requirements") != RUNTIME_REQUIREMENTS:
        fail("release binding or runtime prerequisite denominator changed")
    if plan.get("required_e2e_outputs") != REQUIRED_E2E_OUTPUTS:
        fail("required live E2E output layout changed")
    if real_subject_preflight_schema.get("additionalProperties") is not False or real_subject_preflight_schema.get("required") != ["schema_version", "id", "scope", "closure_row", "status", "required_preconditions", "adapters", "required_operation_sequence", "required_output_files", "required_evidence_assertions", "forbidden_substitutions", "claim_boundary"]:
        fail("real subject preflight schema denominator weakened")
    if real_subject_preflight != {
        "schema_version": 1,
        "id": "four-adapter-real-subject-package-lifecycle-preflight-001",
        "scope": "real-subject-package-distribution-preflight-only",
        "closure_row": "real-subject-package-lifecycle",
        "status": "not-run",
        "required_preconditions": [
            "public-release-fetch-live-evidence-current",
            "real-subject-id-from-owner-approved-release-input",
            "real-subject-source-checkpoint-current",
            "real-subject-evidence-dependency-current-gate-passed",
            "repository-external-isolated-install-roots",
            "repository-external-evidence-output",
        ],
        "adapters": [
            {"id": "codex", "root_kind": "repository-external-isolated-install-root", "explicit_root": False},
            {"id": "claude-code", "root_kind": "repository-external-isolated-install-root", "explicit_root": False},
            {"id": "cursor", "root_kind": "repository-external-isolated-install-root", "explicit_root": False},
            {"id": "generic-agent-skills", "root_kind": "repository-external-isolated-install-root", "explicit_root": True},
        ],
        "required_operation_sequence": ["install", "verify", "update", "offline-cache-tamper-rejection", "rollback", "uninstall-cleanup"],
        "required_output_files": [
            "real-subject-package-lifecycle/evidence/reports/live-summary.json",
            "real-subject-package-lifecycle/evidence/reports/adapter-codex-lifecycle.json",
            "real-subject-package-lifecycle/evidence/reports/adapter-claude-code-lifecycle.json",
            "real-subject-package-lifecycle/evidence/reports/adapter-cursor-lifecycle.json",
            "real-subject-package-lifecycle/evidence/reports/adapter-generic-agent-skills-lifecycle.json",
            "real-subject-package-lifecycle/evidence/reports/offline-cache-tamper-rejection.json",
            "real-subject-package-lifecycle/evidence/reports/rollback-retains-last-verified-tree.json",
            "real-subject-package-lifecycle/evidence/reports/uninstall-cleanup-isolation.json",
            "real-subject-package-lifecycle/evidence/dependency-graph.json",
            "real-subject-package-lifecycle/evidence/scenarios/real-subject-package-lifecycle.proof.json",
        ],
        "required_evidence_assertions": [
            "signed-index-and-subject-artifact-digests-match-before-mutation",
            "four-adapter-install-roots-remain-repository-external",
            "offline-cache-tamper-rejected-before-managed-tree-change",
            "rollback-retains-last-verified-tree-on-failure",
            "uninstall-cleanup-removes-managed-subject-only",
        ],
        "forbidden_substitutions": [
            "fixture-subject-package",
            "fixture-signing-key-as-production-trust",
            "tracked-archive-as-real-subject-package",
            "local-cache-as-real-download",
            "synthetic-receipt",
            "bounded-fixture-cli-lifecycle-as-real-subject-distribution",
        ],
        "claim_boundary": {
            "public_release_fetch": "upstream-precondition-required-not-replaced",
            "real_subject_package_distribution": "not-run",
            "vendor_agent_runtime": "not-run",
            "subject_definitive": "not-asserted",
            "authorization_effect": "none",
            "distribution_effect": "none",
            "completion_effect": "none",
            "distribution_complete": False,
        },
    }:
        fail("real subject preflight contract drifted")
    if vendor_runtime_preflight_schema.get("additionalProperties") is not False or vendor_runtime_preflight_schema.get("required") != ["schema_version", "id", "scope", "closure_row", "status", "required_preconditions", "adapters", "required_output_files", "required_evidence_assertions", "forbidden_substitutions", "claim_boundary"]:
        fail("vendor runtime preflight schema denominator weakened")
    if vendor_runtime_preflight != {
        "schema_version": 1,
        "id": "four-adapter-vendor-agent-runtime-preflight-001",
        "scope": "vendor-agent-runtime-preflight-only",
        "closure_row": "vendor-agent-runtime",
        "status": "not-run",
        "required_preconditions": [
            "public-release-fetch-live-evidence-current",
            "real-subject-package-lifecycle-live-evidence-current",
            "repository-external-isolated-install-roots",
            "repository-external-evidence-output",
            "owner-managed-vendor-runtimes-available",
            "authority-boundary-contract-current",
        ],
        "adapters": [
            {"id": "codex", "root_kind": "repository-external-isolated-install-root", "explicit_root": False},
            {"id": "claude-code", "root_kind": "repository-external-isolated-install-root", "explicit_root": False},
            {"id": "cursor", "root_kind": "repository-external-isolated-install-root", "explicit_root": False},
            {"id": "generic-agent-skills", "root_kind": "repository-external-isolated-install-root", "explicit_root": True},
        ],
        "required_output_files": [
            "vendor-agent-runtime/evidence/reports/live-summary.json",
            "vendor-agent-runtime/evidence/reports/codex-runtime-observation.json",
            "vendor-agent-runtime/evidence/reports/claude-code-runtime-observation.json",
            "vendor-agent-runtime/evidence/reports/cursor-runtime-observation.json",
            "vendor-agent-runtime/evidence/reports/generic-agent-skills-runtime-observation.json",
            "vendor-agent-runtime/evidence/reports/authority-boundary.json",
            "vendor-agent-runtime/evidence/dependency-graph.json",
            "vendor-agent-runtime/evidence/scenarios/vendor-agent-runtime.proof.json",
        ],
        "required_evidence_assertions": [
            "four-adapter-runtime-observations-use-real-vendor-processes",
            "repository-external-install-roots-remain-isolated",
            "authority-boundary-report-retains-machine-proposal-only",
            "human-decision-count-remains-zero",
            "runtime-evidence-output-remains-repository-external",
        ],
        "forbidden_substitutions": [
            "fixture-vendor-runtime",
            "local-stub-runtime-as-vendor-runtime",
            "tracked-runtime-transcript-as-live-observation",
            "cached-runtime-observation-as-live-evidence",
            "synthetic-authority-boundary-receipt",
            "bounded-fixture-runtime-probe-as-vendor-runtime",
        ],
        "claim_boundary": {
            "public_release_fetch": "upstream-precondition-required-not-replaced",
            "real_subject_package_distribution": "upstream-precondition-required-not-replaced",
            "vendor_agent_runtime": "not-run",
            "subject_definitive": "not-asserted",
            "authorization_effect": "none",
            "distribution_effect": "none",
            "completion_effect": "none",
            "distribution_complete": False,
        },
    }:
        fail("vendor runtime preflight contract drifted")
    claim = plan.get("claim_boundary", {})
    if claim != {"distribution_gap_zero": False, "subject_definitive": "not-asserted", "authorization_effect": "none", "distribution_effect": "none", "completion_effect": "none"}:
        fail("closure claim boundary promoted")
    if plan.get("forbidden_substitutions") != ["fixture-signing-key", "tracked-archive", "local-cache", "synthetic-receipt"]:
        fail("forbidden substitution removed")
    core = plan.get("core_root_inputs", {})
    core_commit = "072d7ca77981f51754e824d70c6d4ecd55ea67e5"
    core_locks = ["contracts/core.lock.json", "contracts/core-definitive-v2.lock.json", "contracts/evidence-dependency-references.json"]
    if core != {"repository": "akaitigo/reference-atlas-core", "branch": "main", "commit": core_commit, "contract_state": "main-final", "binding_status": "tracked-locks-bound-live-core-rerun-separate", "locks": core_locks, "completion_effect": "none"}:
        fail("Core root input binding changed")
    if load(root / core_locks[0]).get("commit") != core_commit or load(root / core_locks[1]).get("commit") != core_commit or load(root / core_locks[2]).get("core_commit") != core_commit:
        fail("Core root tracked locks disagree")
    supporting = plan.get("supporting_tranches", [])
    if [item.get("id") for item in supporting] != ["signed-offline-lifecycle", "conflict-preservation", "adapter-lifecycle-parity", "uninstall-cleanup-isolation", "generic-explicit-root-boundary", "installer-root-safety-boundary", "offline-cache-miss-boundary", "cursor-discovery-remediation-readiness", "repository-admission-mode-separation", "index-sequence-anti-rollback"] or [item.get("status") for item in supporting] != ["bounded-fixture-evidence-current", "transaction-safety-evidence-current", "static-contract-current", "targeted-filesystem-safety-current", "targeted-cli-safety-current", "filesystem-root-rejected-overlap-gaps-reproduced-incomplete", "targeted-cli-safety-current", "heavy-rerun-required-before-gap-closure", "local-live-required-public-attestation-bounded", "targeted-real-cli-current"] or any(item.get("completion_effect") != "none" for item in supporting):
        fail("supporting evidence promoted")
    admission_support = supporting[8]
    if admission_support.get("graph") != "evidence/admission/technology-atlas-skills-rollout/evidence/dependency-graph.json" or admission_support.get("attestation") != "evidence/admission/technology-atlas-skills-rollout/evidence/reports/public-ci-owner-attestation.json":
        fail("repository admission mode separation binding changed")
    graph = load(bundle / "evidence/dependency-graph.json")
    if graph.get("status") != "current-orchestration-gaps-retained" or [item.get("kind") for item in graph.get("inputs", [])] != ["source", "harness", "runtime", "profile"] or not all(graph.get("policy", {}).values()):
        fail("closure dependency graph weakened")
    for item in graph["inputs"]:
        if item["baseline_digest"] != item["current_digest"] or item["current_digest"] != aggregate(bundle, item["members"]):
            fail(f"closure graph input stale: {item['id']}")
    for item in graph["outputs"]:
        if item.get("status") != "current" or item["digest"] != digest((bundle / item["path"]).read_bytes()):
            fail(f"closure graph output stale: {item['id']}")
    root_bindings = {
        "inputs/profile/closure-plan.json": "contracts/distribution-closure-plan.v1.json",
        "inputs/profile/closure-plan-schema.json": "schemas/distribution-closure-plan.v1.schema.json",
        "inputs/profile/decision-packet.json": "contracts/public-release-fetch-decision-packet.v1.json",
        "inputs/profile/readiness-schema.json": "schemas/public-release-fetch-readiness.v1.schema.json",
        "inputs/profile/real-subject-preflight-contract.json": "contracts/real-subject-package-lifecycle-preflight.v1.json",
        "inputs/profile/real-subject-preflight-schema.json": "schemas/real-subject-package-lifecycle-preflight.v1.schema.json",
        "inputs/profile/vendor-runtime-preflight-contract.json": "contracts/vendor-agent-runtime-preflight.v1.json",
        "inputs/profile/vendor-runtime-preflight-schema.json": "schemas/vendor-agent-runtime-preflight.v1.schema.json",
        "inputs/profile/adapter-contract.json": "contracts/adapter-lifecycle-parity.v1.json",
        "inputs/profile/cleanup-isolation-contract.json": "contracts/uninstall-cleanup-isolation.v1.json",
        "inputs/profile/cleanup-isolation-schema.json": "schemas/uninstall-cleanup-isolation.v1.schema.json",
        "inputs/profile/cleanup-isolation-eval-cases.json": "evals/uninstall-cleanup-isolation/cases.json",
        "inputs/profile/adapter-discovery-gap-contract.json": "contracts/adapter-discovery-conflict-gap.v1.json",
        "inputs/profile/adapter-discovery-gap-schema.json": "schemas/adapter-discovery-conflict-gap.v1.schema.json",
        "inputs/profile/adapter-discovery-gap-eval-cases.json": "evals/adapter-discovery-conflict-gap/cases.json",
        "inputs/profile/generic-explicit-root-contract.json": "contracts/generic-explicit-root-boundary.v1.json",
        "inputs/profile/generic-explicit-root-schema.json": "schemas/generic-explicit-root-boundary.v1.schema.json",
        "inputs/profile/generic-explicit-root-eval-cases.json": "evals/generic-explicit-root-boundary/cases.json",
        "inputs/profile/installer-root-safety-contract.json": "contracts/installer-root-safety-boundary.v1.json",
        "inputs/profile/installer-root-safety-schema.json": "schemas/installer-root-safety-boundary.v1.schema.json",
        "inputs/profile/installer-root-safety-eval-cases.json": "evals/installer-root-safety-boundary/cases.json",
        "inputs/profile/offline-cache-miss-contract.json": "contracts/offline-cache-miss-boundary.v1.json",
        "inputs/profile/offline-cache-miss-schema.json": "schemas/offline-cache-miss-boundary.v1.schema.json",
        "inputs/profile/offline-cache-miss-eval-cases.json": "evals/offline-cache-miss-boundary/cases.json",
        "inputs/profile/cursor-remediation-readiness-contract.json": "contracts/cursor-discovery-remediation-readiness.v1.json",
        "inputs/profile/cursor-remediation-readiness-schema.json": "schemas/cursor-discovery-remediation-readiness.v1.schema.json",
        "inputs/profile/cursor-remediation-readiness-eval-cases.json": "evals/cursor-discovery-remediation-readiness/cases.json",
        "inputs/harness/generator.py": "scripts/generate-distribution-closure-orchestration.py",
        "inputs/harness/verifier.py": "scripts/verify-distribution-closure-orchestration.py",
        "inputs/harness/adapter-discovery-gap-probe.py": "scripts/run-adapter-discovery-conflict-gap.py",
        "inputs/harness/adapter-discovery-gap-verifier.py": "scripts/verify-adapter-discovery-conflict-gap.py",
        "inputs/harness/generic-explicit-root-probe.py": "scripts/run-generic-explicit-root-boundary.py",
        "inputs/harness/generic-explicit-root-verifier.py": "scripts/verify-generic-explicit-root-boundary.py",
        "inputs/harness/installer-root-safety-probe.py": "scripts/run-installer-root-safety-boundary.py",
        "inputs/harness/installer-root-safety-verifier.py": "scripts/verify-installer-root-safety-boundary.py",
        "inputs/harness/offline-cache-miss-probe.py": "scripts/run-offline-cache-miss-boundary.py",
        "inputs/harness/offline-cache-miss-verifier.py": "scripts/verify-offline-cache-miss-boundary.py",
        "inputs/harness/cursor-remediation-readiness-verifier.py": "scripts/verify-cursor-discovery-remediation-readiness.py",
        "inputs/source/admission-dependency-graph.json": "evidence/admission/technology-atlas-skills-rollout/evidence/dependency-graph.json",
        "inputs/source/admission-owner-attestation.json": "evidence/admission/technology-atlas-skills-rollout/evidence/reports/public-ci-owner-attestation.json",
        "inputs/source/admission-owner-attestation.json.sig": "evidence/admission/technology-atlas-skills-rollout/evidence/reports/public-ci-owner-attestation.json.sig",
        "inputs/source/index-sequence-manager.go": "internal/skills/manager.go",
        "inputs/harness/repo-admission-local-audit.sh": "scripts/repo-admission-audit.sh",
        "inputs/harness/repo-admission-public-ci-audit.sh": "scripts/repo-admission-public-ci-audit.sh",
        "inputs/harness/public-ci-attestation-verifier.py": "scripts/verify-public-ci-attestation.py",
        "inputs/harness/index-sequence-anti-rollback-audit.sh": "scripts/index-sequence-anti-rollback-audit.sh",
        "inputs/harness/index-sequence-anti-rollback-verifier.py": "scripts/verify-index-sequence-anti-rollback.py",
        "inputs/harness/index-sequence-fixture-builder.go": "cmd/index-sequence-fixture/main.go",
        "inputs/profile/index-sequence-anti-rollback-contract.json": "contracts/index-sequence-anti-rollback.v1.json",
        "inputs/profile/index-sequence-anti-rollback-schema.json": "schemas/index-sequence-anti-rollback.v1.schema.json",
        "inputs/profile/index-sequence-anti-rollback-eval-cases.json": "evals/index-sequence-anti-rollback/cases.json",
        "inputs/profile/core.lock.json": "contracts/core.lock.json",
        "inputs/profile/core-definitive-v2.lock.json": "contracts/core-definitive-v2.lock.json",
        "inputs/profile/evidence-dependency-references.json": "contracts/evidence-dependency-references.json",
    }
    for retained, current in root_bindings.items():
        if (bundle / retained).read_bytes() != (root / current).read_bytes():
            fail(f"retained orchestration input drift: {retained}")
    public_verification = subprocess.run(
        ["python3", str(root / "scripts/verify-public-ci-attestation.py"), "--root", str(root)],
        stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
    )
    if public_verification.returncode != 0:
        fail("signed public attestation boundary is not current")
    attestation = load(root / admission_support["attestation"])
    public_boundary = attestation.get("public_ci_boundary", {})
    if (attestation.get("local_live_gate", {}).get("status") != "passed-on-owner-managed-host"
            or public_boundary.get("live_owner_decision_recheck") != "local-gate-required-not-replaced"
            or public_boundary.get("live_repo_validate") != "local-gate-required-not-replaced"
            or public_boundary.get("private_checkout") != "not-requested"
            or public_boundary.get("public_platform_checkout") != "not-requested"
            or public_boundary.get("verification_mode") != "signed-attestation-and-recorded-digests-only"
            or any(attestation.get(field) != "none" for field in ["authorization_effect", "distribution_gap_effect", "completion_effect"])):
        fail("local-live/public-attestation separation was weakened")
    summary = load(bundle / "evidence/reports/summary.json")
    if summary.get("status") != "pass-orchestration-only-gaps-retained" or summary.get("supporting_tranches") != 10 or summary.get("supporting_tranche_manifest_digest") != manifest_digest(plan["supporting_tranches"]) or summary.get("closure_row_manifest_digest") != manifest_digest(plan["closure_rows"]) or summary.get("core_root_input_manifest_digest") != manifest_digest(plan["core_root_inputs"]) or summary.get("required_e2e_output_sets") != 3 or summary.get("required_e2e_output_files") != 26 or summary.get("required_e2e_output_manifest_digest") != manifest_digest(plan["required_e2e_outputs"]) or summary.get("adapter_discovery_conflict_coverage") != "known-gap-reproduced-incomplete" or summary.get("generic_explicit_root_boundary") != "targeted-cli-safety-current" or summary.get("installer_root_safety_boundary") != "filesystem-root-rejected-overlap-gaps-reproduced-incomplete" or summary.get("offline_cache_miss_boundary") != "targeted-cli-safety-current" or summary.get("cursor_discovery_remediation_readiness") != "heavy-rerun-required-before-gap-closure" or summary.get("repository_admission_mode_separation") != "local-live-required-public-attestation-bounded" or summary.get("index_sequence_anti_rollback") != "targeted-real-cli-current" or summary.get("core_root_inputs") != "tracked-locks-bound-live-core-rerun-separate" or summary.get("uninstall_cleanup_isolation") != "targeted-filesystem-safety-current" or summary.get("public_release_fetch") != "live-inputs-not-provided" or summary.get("real_subject_package_lifecycle") != "not-run" or summary.get("vendor_agent_runtime") != "not-run" or summary.get("distribution_gap_zero") is not False or any(summary.get(key) != "none" for key in ["authorization_effect", "distribution_effect", "completion_effect"]):
        fail("closure orchestration summary promoted")


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--bundle", type=Path, required=True)
    args = parser.parse_args()
    try:
        verify(args.root.resolve(), args.bundle.resolve())
    except (OSError, KeyError, TypeError, ValueError, json.JSONDecodeError) as error:
        print(f"Distribution closure orchestration拒否: {error}", file=sys.stderr)
        return 1
    print("Distribution closure orchestration合格: supporting evidence current、live/real/vendor gap保持、効果none")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
