package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	root := flag.String("root", ".", "repository root")
	sourceCommit := flag.String("source-commit", "", "DCO付きsource commit")
	issuedAt := flag.String("issued-at", "2026-08-28T06:04:19Z", "fixed RFC3339 time")
	flag.Parse()
	if *sourceCommit == "" {
		fmt.Fprintln(os.Stderr, "エラー: --source-commitが必要です")
		os.Exit(1)
	}
	if err := run(*root, *sourceCommit, *issuedAt); err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)
		os.Exit(1)
	}
}

func run(root, sourceCommit, issuedAt string) error {
	var coreLock map[string]any
	if err := readJSON(filepath.Join(root, "contracts", "core.lock.json"), &coreLock); err != nil {
		return err
	}
	artifacts := map[string]string{
		"fixture_completion_certificate":        "fixtures/fixture-router-atlas/evidence/completion-certificate.json",
		"makefile":                              "Makefile",
		"package_index":                         "index/packages.json",
		"package_index_signature":               "index/packages.json.sig",
		"evidence_manifest":                     "evidence/manifest.json",
		"sbom":                                  "sbom.spdx.json",
		"self_audit":                            "docs/SELF_AUDIT.md",
		"non_regression_baseline":               "contracts/non-regression-baseline.v1.json",
		"replacement_mappings":                  "migrations/non-regression-replacements.json",
		"editorial_policy":                      "docs/EDITORIAL_POLICY.md",
		"depth_parity_references":               "contracts/depth-parity-references.json",
		"subject_distribution_denominator":      "contracts/subject-distribution-denominator.v1.json",
		"depth_parity_eval":                     "evals/depth-parity/cases.json",
		"depth_parity_policy":                   "docs/DEPTH_PARITY.md",
		"repository_release_lock":               "contracts/repository-release.lock.json",
		"authority_review_references":           "contracts/authority-review-references.json",
		"authority_review_eval":                 "evals/authority-review/cases.json",
		"authority_review_policy":               "docs/AUTHORITY_REVIEW_ROUTING.md",
		"definitive_eval_references":            "contracts/definitive-eval-references.json",
		"definitive_eval_suite":                 "evals/definitive-routing/cases.json",
		"definitive_eval_policy":                "docs/DEFINITIVE_EVAL_ROUTING.md",
		"forward_eval_replay":                   "evidence/forward-eval/frontend-behavior-router-contract-replay.json",
		"independent_forward_eval":              "evidence/forward-eval/fixture-routing-independent-agent/evidence/reports/summary.json",
		"independent_forward_graph":             "evidence/forward-eval/fixture-routing-independent-agent/evidence/dependency-graph.json",
		"independent_forward_suite":             "evals/independent-forward/cases.json",
		"evidence_dependency_references":        "contracts/evidence-dependency-references.json",
		"evidence_dependency_suite":             "evals/evidence-dependency/cases.json",
		"evidence_dependency_policy":            "docs/EVIDENCE_DEPENDENCY_ROUTING.md",
		"repository_contract":                   "repo.yaml",
		"repository_admission_summary":          "evidence/admission/technology-atlas-skills-rollout/evidence/reports/summary.json",
		"repository_admission_graph":            "evidence/admission/technology-atlas-skills-rollout/evidence/dependency-graph.json",
		"repository_rollout_binding":            "evidence/admission/technology-atlas-skills-rollout/inputs/profile/rollout-binding.json",
		"repository_public_attestation":         "evidence/admission/technology-atlas-skills-rollout/evidence/reports/public-ci-owner-attestation.json",
		"repository_public_signature":           "evidence/admission/technology-atlas-skills-rollout/evidence/reports/public-ci-owner-attestation.json.sig",
		"repository_public_signers":             "keys/owner-attestation-signers",
		"fixture_subject_graph":                 "fixtures/fixture-router-atlas/evidence/dependency-graph.json",
		"core_lock":                             "contracts/core.lock.json",
		"core_definitive_lock":                  "contracts/core-definitive-v2.lock.json",
		"core_definitive_eval":                  "evals/definitive-gate-v2-preparation/cases.json",
		"core_definitive_verifier":              "scripts/verify-core-definitive-v2.py",
		"dco_range_audit":                       "scripts/dco-range-audit.sh",
		"dco_range_negative_audit":              "scripts/test-dco-range-audit.sh",
		"public_attestation_verifier":           "scripts/verify-public-ci-attestation.py",
		"public_workflow":                       ".github/workflows/verify.yml",
		"argocd_source_checkpoint":              "contracts/argocd-source-checkpoint.v1.json",
		"argocd_checkpoint_report":              "evidence/subject-checkpoints/argocd-source-checkpoint-audit.json",
		"rabbitmq_source_checkpoint":            "contracts/rabbitmq-source-checkpoint.v1.json",
		"rabbitmq_checkpoint_report":            "evidence/subject-checkpoints/rabbitmq-source-checkpoint-audit.json",
		"distribution_boundary_contract":        "contracts/distribution-boundary.v1.json",
		"distribution_boundary_eval":            "evals/distribution-boundary/cases.json",
		"distribution_boundary_generator":       "scripts/generate-distribution-boundary-evidence.py",
		"distribution_boundary_verifier":        "scripts/verify-distribution-boundary-evidence.py",
		"distribution_boundary_negative":        "scripts/test-distribution-boundary-evidence.py",
		"distribution_boundary_summary":         "evidence/distribution-boundary/signed-offline-lifecycle/evidence/reports/summary.json",
		"distribution_boundary_graph":           "evidence/distribution-boundary/signed-offline-lifecycle/evidence/dependency-graph.json",
		"distribution_boundary_closure":         "evidence/distribution-boundary/signed-offline-lifecycle/evidence/scenarios/closure-plan.json",
		"public_release_readiness_schema":       "schemas/public-release-fetch-readiness.v1.schema.json",
		"public_release_readiness_contract":     "contracts/public-release-fetch-readiness.v1.json",
		"public_release_readiness_decision":     "contracts/public-release-fetch-decision-packet.v1.json",
		"public_release_readiness_eval":         "evals/public-release-fetch-readiness/cases.json",
		"public_release_readiness_generator":    "scripts/generate-public-release-fetch-readiness.py",
		"public_release_readiness_verifier":     "scripts/verify-public-release-fetch-readiness.py",
		"public_release_readiness_negative":     "scripts/test-public-release-fetch-readiness.py",
		"public_release_readiness_live_runner":  "scripts/run-public-release-fetch-evidence.sh",
		"public_release_readiness_attestation":  "evidence/distribution-boundary/public-release-fetch-readiness/evidence/reports/readiness-attestation.json",
		"public_release_readiness_signature":    "evidence/distribution-boundary/public-release-fetch-readiness/evidence/reports/readiness-attestation.json.sig",
		"public_release_readiness_graph":        "evidence/distribution-boundary/public-release-fetch-readiness/evidence/dependency-graph.json",
		"public_release_readiness_closure":      "evidence/distribution-boundary/public-release-fetch-readiness/evidence/scenarios/closure-plan.json",
		"real_subject_preflight_schema":         "schemas/real-subject-package-lifecycle-preflight.v1.schema.json",
		"real_subject_preflight_contract":       "contracts/real-subject-package-lifecycle-preflight.v1.json",
		"vendor_runtime_preflight_schema":       "schemas/vendor-agent-runtime-preflight.v1.schema.json",
		"vendor_runtime_preflight_contract":     "contracts/vendor-agent-runtime-preflight.v1.json",
		"publication_candidate_schema":          "schemas/publication-candidate-tree.v1.schema.json",
		"publication_candidate_contract":        "contracts/publication-candidate-tree.v1.json",
		"publication_candidate_materializer":    "scripts/materialize-publication-candidate-tree.py",
		"publication_candidate_verifier":        "scripts/verify-publication-candidate-tree.py",
		"publication_content_audit":             "scripts/publication-content-audit.sh",
		"publication_candidate_audit":           "scripts/publication-candidate-tree-audit.sh",
		"publication_candidate_negative":        "scripts/test-publication-candidate-tree.py",
		"publication_replay_schema":             "schemas/publication-post-commit-replay.v1.schema.json",
		"publication_replay_contract":           "contracts/publication-post-commit-replay.v1.json",
		"publication_replay_verifier":           "scripts/verify-publication-post-commit-replay.py",
		"publication_replay_audit":              "scripts/publication-post-commit-replay-audit.sh",
		"publication_replay_negative":           "scripts/test-publication-post-commit-replay.py",
		"conflict_preservation_contract":        "contracts/conflict-preservation-boundary.v1.json",
		"conflict_preservation_eval":            "evals/conflict-preservation/cases.json",
		"conflict_preservation_generator":       "scripts/generate-conflict-preservation-evidence.py",
		"conflict_preservation_verifier":        "scripts/verify-conflict-preservation-evidence.py",
		"conflict_preservation_negative":        "scripts/test-conflict-preservation-evidence.py",
		"conflict_preservation_summary":         "evidence/distribution-boundary/conflict-preservation/evidence/reports/summary.json",
		"conflict_preservation_graph":           "evidence/distribution-boundary/conflict-preservation/evidence/dependency-graph.json",
		"conflict_preservation_closure":         "evidence/distribution-boundary/conflict-preservation/evidence/scenarios/closure-plan.json",
		"adapter_manifest_schema":               "schemas/adapter-manifest.v1.schema.json",
		"adapter_lifecycle_contract":            "contracts/adapter-lifecycle-parity.v1.json",
		"adapter_lifecycle_eval":                "evals/adapter-lifecycle-parity/cases.json",
		"adapter_lifecycle_verifier":            "scripts/verify-adapter-lifecycle-parity.py",
		"adapter_lifecycle_negative":            "scripts/test-adapter-lifecycle-parity.py",
		"uninstall_cleanup_schema":              "schemas/uninstall-cleanup-isolation.v1.schema.json",
		"uninstall_cleanup_contract":            "contracts/uninstall-cleanup-isolation.v1.json",
		"uninstall_cleanup_eval":                "evals/uninstall-cleanup-isolation/cases.json",
		"uninstall_cleanup_verifier":            "scripts/verify-uninstall-cleanup-isolation.py",
		"uninstall_cleanup_negative":            "scripts/test-uninstall-cleanup-isolation.py",
		"uninstall_cleanup_audit":               "scripts/uninstall-cleanup-isolation-audit.sh",
		"uninstall_cleanup_probe":               "scripts/run-uninstall-cleanup-isolation.py",
		"adapter_discovery_gap_schema":          "schemas/adapter-discovery-conflict-gap.v1.schema.json",
		"adapter_discovery_gap_contract":        "contracts/adapter-discovery-conflict-gap.v1.json",
		"adapter_discovery_gap_eval":            "evals/adapter-discovery-conflict-gap/cases.json",
		"adapter_discovery_gap_verifier":        "scripts/verify-adapter-discovery-conflict-gap.py",
		"adapter_discovery_gap_negative":        "scripts/test-adapter-discovery-conflict-gap.py",
		"adapter_discovery_gap_audit":           "scripts/adapter-discovery-conflict-gap-audit.sh",
		"adapter_discovery_gap_probe":           "scripts/run-adapter-discovery-conflict-gap.py",
		"generic_explicit_root_schema":          "schemas/generic-explicit-root-boundary.v1.schema.json",
		"generic_explicit_root_contract":        "contracts/generic-explicit-root-boundary.v1.json",
		"generic_explicit_root_eval":            "evals/generic-explicit-root-boundary/cases.json",
		"generic_explicit_root_verifier":        "scripts/verify-generic-explicit-root-boundary.py",
		"generic_explicit_root_negative":        "scripts/test-generic-explicit-root-boundary.py",
		"generic_explicit_root_audit":           "scripts/generic-explicit-root-boundary-audit.sh",
		"generic_explicit_root_probe":           "scripts/run-generic-explicit-root-boundary.py",
		"installer_root_safety_schema":          "schemas/installer-root-safety-boundary.v1.schema.json",
		"installer_root_safety_contract":        "contracts/installer-root-safety-boundary.v1.json",
		"installer_root_safety_eval":            "evals/installer-root-safety-boundary/cases.json",
		"installer_root_safety_verifier":        "scripts/verify-installer-root-safety-boundary.py",
		"installer_root_safety_negative":        "scripts/test-installer-root-safety-boundary.py",
		"installer_root_safety_audit":           "scripts/installer-root-safety-boundary-audit.sh",
		"installer_root_safety_probe":           "scripts/run-installer-root-safety-boundary.py",
		"offline_cache_miss_schema":             "schemas/offline-cache-miss-boundary.v1.schema.json",
		"offline_cache_miss_contract":           "contracts/offline-cache-miss-boundary.v1.json",
		"offline_cache_miss_eval":               "evals/offline-cache-miss-boundary/cases.json",
		"offline_cache_miss_verifier":           "scripts/verify-offline-cache-miss-boundary.py",
		"offline_cache_miss_negative":           "scripts/test-offline-cache-miss-boundary.py",
		"offline_cache_miss_audit":              "scripts/offline-cache-miss-boundary-audit.sh",
		"offline_cache_miss_probe":              "scripts/run-offline-cache-miss-boundary.py",
		"index_sequence_anti_rollback_schema":   "schemas/index-sequence-anti-rollback.v1.schema.json",
		"index_sequence_anti_rollback_contract": "contracts/index-sequence-anti-rollback.v1.json",
		"index_sequence_anti_rollback_eval":     "evals/index-sequence-anti-rollback/cases.json",
		"index_sequence_anti_rollback_verifier": "scripts/verify-index-sequence-anti-rollback.py",
		"index_sequence_anti_rollback_negative": "scripts/test-index-sequence-anti-rollback.py",
		"index_sequence_anti_rollback_audit":    "scripts/index-sequence-anti-rollback-audit.sh",
		"index_sequence_anti_rollback_fixture":  "cmd/index-sequence-fixture/main.go",
		"cursor_remediation_schema":             "schemas/cursor-discovery-remediation-readiness.v1.schema.json",
		"cursor_remediation_contract":           "contracts/cursor-discovery-remediation-readiness.v1.json",
		"cursor_remediation_eval":               "evals/cursor-discovery-remediation-readiness/cases.json",
		"cursor_remediation_verifier":           "scripts/verify-cursor-discovery-remediation-readiness.py",
		"cursor_remediation_negative":           "scripts/test-cursor-discovery-remediation-readiness.py",
		"cursor_remediation_audit":              "scripts/cursor-discovery-remediation-readiness-audit.sh",
		"distribution_closure_schema":           "schemas/distribution-closure-plan.v1.schema.json",
		"distribution_closure_plan":             "contracts/distribution-closure-plan.v1.json",
		"distribution_closure_eval":             "evals/distribution-closure-orchestration/cases.json",
		"distribution_closure_generator":        "scripts/generate-distribution-closure-orchestration.py",
		"distribution_closure_verifier":         "scripts/verify-distribution-closure-orchestration.py",
		"distribution_closure_negative":         "scripts/test-distribution-closure-orchestration.py",
		"distribution_closure_summary":          "evidence/distribution-boundary/closure-orchestration/evidence/reports/summary.json",
		"distribution_closure_graph":            "evidence/distribution-boundary/closure-orchestration/evidence/dependency-graph.json",
		"subject_checkpoint_verifier":           "scripts/verify-subject-source-checkpoint.py",
		"subject_checkpoint_negative_audit":     "scripts/test-subject-source-checkpoint-boundary.py",
		"repository_admission_generator":        "scripts/generate-repo-admission-evidence.py",
		"publication_audit":                     "scripts/publication-audit.sh",
	}
	digests := map[string]string{}
	for id, relative := range artifacts {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(relative)))
		if err != nil {
			return fmt.Errorf("Certificate対象がありません: %s: %w", relative, err)
		}
		digests[id] = digest(data)
	}
	evidenceDependency, err := evidenceDependencyBinding(filepath.Join(root, "index", "packages.json"))
	if err != nil {
		return err
	}
	var repositoryAdmission map[string]any
	if err := readJSON(filepath.Join(root, "evidence/admission/technology-atlas-skills-rollout/evidence/reports/summary.json"), &repositoryAdmission); err != nil {
		return err
	}
	if repositoryAdmission["status"] != "pass" || repositoryAdmission["fleet_write"] != "blocked-existing-repositories-denied" || repositoryAdmission["workspace_write"] != "allowed" || repositoryAdmission["push"] != "allowed" || repositoryAdmission["push_checkpoint_status"] != "source-authority-checkpoints-verified" || repositoryAdmission["repo_validate"] != "ok" || repositoryAdmission["completion_effect"] != "none" || repositoryAdmission["distribution_gap_effect"] != "none" {
		return fmt.Errorf("Repository admission Evidenceが不正です")
	}
	var publicAttestation map[string]any
	if err := readJSON(filepath.Join(root, "evidence/admission/technology-atlas-skills-rollout/evidence/reports/public-ci-owner-attestation.json"), &publicAttestation); err != nil {
		return err
	}
	boundary, boundaryOK := publicAttestation["public_ci_boundary"].(map[string]any)
	localLive, localLiveOK := publicAttestation["local_live_gate"].(map[string]any)
	requirements, requirementsOK := publicAttestation["push_authority_requirements"].([]any)
	requiredPushCheckpoint := []string{"platform-cryptographic-signature", "platform-dco", "platform-ci", "control-plane-cryptographic-signature", "control-plane-dco", "control-plane-ci"}
	if !boundaryOK || !localLiveOK || !requirementsOK || !sameAnyStringSet(requirements, requiredPushCheckpoint) || !verifyAuthorityCheckpoints(publicAttestation["source_authority_checkpoints"]) || localLive["push"] != "allowed" || publicAttestation["push_authority_status"] != "source-authority-checkpoints-verified" || boundary["private_source_availability"] != "not-authorized-in-public-ci" || boundary["live_owner_decision_recheck"] != "local-gate-required-not-replaced" || boundary["live_repo_validate"] != "local-gate-required-not-replaced" || boundary["synthetic_approval"] != "forbidden" || boundary["private_checkout"] != "not-requested" || boundary["public_platform_checkout"] != "not-requested" || boundary["github_secret"] != "not-required" || boundary["verification_mode"] != "signed-attestation-and-recorded-digests-only" || boundary["conclusion"] != "recorded-owner-attestation-valid-not-live-authority-recheck" || publicAttestation["completion_effect"] != "none" || publicAttestation["distribution_gap_effect"] != "none" || publicAttestation["authorization_effect"] != "none" {
		return fmt.Errorf("Repository admission public CI権限境界が不正です")
	}
	trust, trustOK := publicAttestation["public_ci_trust_boundary"].(map[string]any)
	trustPaths := map[string]string{
		"validator": "scripts/verify-public-ci-attestation.py",
		"workflow":  ".github/workflows/verify.yml",
		"signers":   "keys/owner-attestation-signers",
	}
	if !trustOK || len(trust) != len(trustPaths) {
		return fmt.Errorf("Repository admission public CI trust bindingがありません")
	}
	for id, relative := range trustPaths {
		entry, ok := trust[id].(map[string]any)
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(relative)))
		if !ok || err != nil || entry["path"] != relative || entry["digest"] != digest(data) {
			return fmt.Errorf("Repository admission public CI trust bindingが不正です: %s", id)
		}
	}
	var distributionBoundary map[string]any
	if err := readJSON(filepath.Join(root, "evidence/distribution-boundary/signed-offline-lifecycle/evidence/reports/summary.json"), &distributionBoundary); err != nil {
		return err
	}
	adapters, adaptersOK := distributionBoundary["adapters"].([]any)
	if distributionBoundary["status"] != "pass" || distributionBoundary["scope"] != "signed-fixture-artifact-real-cli-distribution-boundary" || distributionBoundary["source_commit"] != "937f6031cd147ee11024d44351ceaaf16e0066ef" || !adaptersOK || !sameAnyStringSet(adapters, []string{"codex", "claude-code", "cursor", "generic-agent-skills"}) || distributionBoundary["adapter_passed"] != float64(4) || distributionBoundary["actual_cli_processes"] != true || distributionBoundary["offline_tamper_rejected"] != true || distributionBoundary["cleanup_passed"] != true || distributionBoundary["github_release_fetch"] != "not-run" || distributionBoundary["vendor_agent_runtime"] != "not-run" || distributionBoundary["real_subject_package_distribution"] != "not-run" || distributionBoundary["fixture_key_scope"] != "fixture-e2e-only-not-production-release" || distributionBoundary["subject_definitive"] != "not-asserted" || distributionBoundary["distribution_complete"] != false || distributionBoundary["completion_effect"] != "none" {
		return fmt.Errorf("Distribution boundary Evidenceが不正です")
	}
	var releaseReadiness map[string]any
	if err := readJSON(filepath.Join(root, "evidence/distribution-boundary/public-release-fetch-readiness/evidence/reports/readiness-attestation.json"), &releaseReadiness); err != nil {
		return err
	}
	observation, observationOK := releaseReadiness["observation"].(map[string]any)
	inputBoundary, inputBoundaryOK := releaseReadiness["input_boundary"].(map[string]any)
	ownerInputs, ownerInputsOK := inputBoundary["owner_decision_inputs"].([]any)
	releaseBindings, releaseBindingsOK := inputBoundary["release_bindings"].([]any)
	runtimeRequirements, runtimeRequirementsOK := inputBoundary["runtime_requirements"].([]any)
	if !observationOK || !inputBoundaryOK || !ownerInputsOK || !releaseBindingsOK || !runtimeRequirementsOK || releaseReadiness["status"] != "pass-boundary-only-live-not-run" || observation["network_accessed"] != false || observation["external_write_performed"] != false || observation["github_release_fetch"] != "not-run" || observation["owner_managed_live_command"] != "required-not-run" || !sameAnyStringSet(ownerInputs, []string{"immutable-release-tag", "exact-target-commit", "published-release-id", "production-trust-store", "real-subject", "evidence-output"}) || !sameAnyStringSet(releaseBindings, []string{"signed-package-index", "detached-index-signature", "real-subject-package-artifacts"}) || !sameAnyStringSet(runtimeRequirements, []string{"repository-external-isolated-install-roots"}) || releaseReadiness["authorization_effect"] != "none" || releaseReadiness["distribution_effect"] != "none" || releaseReadiness["completion_effect"] != "none" || releaseReadiness["distribution_complete"] != false || releaseReadiness["subject_definitive"] != "not-asserted" {
		return fmt.Errorf("Public Release Fetch readiness境界が不正です")
	}
	var conflictPreservation map[string]any
	if err := readJSON(filepath.Join(root, "evidence/distribution-boundary/conflict-preservation/evidence/reports/summary.json"), &conflictPreservation); err != nil {
		return err
	}
	conflictAdapters, conflictAdaptersOK := conflictPreservation["adapters"].([]any)
	if !conflictAdaptersOK || !sameAnyStringSet(conflictAdapters, []string{"codex", "claude-code", "cursor", "generic-agent-skills"}) || conflictPreservation["status"] != "pass-transaction-safety-only" || conflictPreservation["adapter_passed"] != float64(4) || conflictPreservation["actual_cli_processes"] != true || conflictPreservation["network_accessed"] != false || conflictPreservation["yes_conflict_override"] != "forbidden-and-rejected" || conflictPreservation["public_release_fetch"] != "not-run" || conflictPreservation["real_subject_package_distribution"] != "not-run" || conflictPreservation["vendor_agent_runtime"] != "not-run" || conflictPreservation["subject_definitive"] != "not-asserted" || conflictPreservation["distribution_complete"] != false || conflictPreservation["authorization_effect"] != "none" || conflictPreservation["distribution_effect"] != "none" || conflictPreservation["completion_effect"] != "none" {
		return fmt.Errorf("Conflict preservation境界が不正です")
	}
	var adapterLifecycle map[string]any
	if err := readJSON(filepath.Join(root, "contracts/adapter-lifecycle-parity.v1.json"), &adapterLifecycle); err != nil {
		return err
	}
	adapterEntries, adapterEntriesOK := adapterLifecycle["adapters"].([]any)
	adapterOperations, adapterOperationsOK := adapterLifecycle["required_cli_operations"].([]any)
	adapterClaim, adapterClaimOK := adapterLifecycle["claim_boundary"].(map[string]any)
	adapterIDs := make([]any, 0, len(adapterEntries))
	for _, value := range adapterEntries {
		entry, ok := value.(map[string]any)
		if !ok {
			return fmt.Errorf("Adapter lifecycle entryが不正です")
		}
		adapterIDs = append(adapterIDs, entry["id"])
	}
	if !adapterEntriesOK || !adapterOperationsOK || !adapterClaimOK || !sameAnyStringSet(adapterIDs, []string{"codex", "claude-code", "cursor", "generic-agent-skills"}) || !sameAnyStringSet(adapterOperations, []string{"list", "install-subject", "install-all", "install-target-selection", "update", "verify", "rollback", "uninstall"}) || adapterLifecycle["scope"] != "static-distribution-contract-only" || adapterClaim["public_release_fetch"] != "not-run" || adapterClaim["real_subject_package_distribution"] != "not-run" || adapterClaim["vendor_agent_runtime"] != "not-run" || adapterClaim["subject_definitive"] != "not-asserted" || adapterClaim["authorization_effect"] != "none" || adapterClaim["distribution_effect"] != "none" || adapterClaim["completion_effect"] != "none" || adapterClaim["distribution_complete"] != false {
		return fmt.Errorf("Adapter lifecycle contract境界が不正です")
	}
	var cleanupIsolation map[string]any
	if err := readJSON(filepath.Join(root, "contracts/uninstall-cleanup-isolation.v1.json"), &cleanupIsolation); err != nil {
		return err
	}
	cleanupAdapters, cleanupAdaptersOK := cleanupIsolation["adapters"].([]any)
	cleanupRemoved, cleanupRemovedOK := cleanupIsolation["required_removed_resources"].([]any)
	cleanupPreserved, cleanupPreservedOK := cleanupIsolation["required_preserved_resources"].([]any)
	cleanupClaim, cleanupClaimOK := cleanupIsolation["claim_boundary"].(map[string]any)
	if !cleanupAdaptersOK || !cleanupRemovedOK || !cleanupPreservedOK || !cleanupClaimOK || !sameAnyStringSet(cleanupAdapters, []string{"codex", "claude-code", "cursor", "generic-agent-skills"}) || len(cleanupRemoved) != 5 || len(cleanupPreserved) != 6 || cleanupIsolation["scope"] != "targeted-filesystem-safety-contract-and-real-cli-probe" || cleanupClaim["behavior_scope"] != "repository-external-real-cli-probe" || cleanupClaim["public_release_fetch"] != "not-run" || cleanupClaim["real_subject_package_distribution"] != "not-run" || cleanupClaim["vendor_agent_runtime"] != "not-run" || cleanupClaim["subject_definitive"] != "not-asserted" || cleanupClaim["authorization_effect"] != "none" || cleanupClaim["distribution_effect"] != "none" || cleanupClaim["completion_effect"] != "none" || cleanupClaim["distribution_complete"] != false {
		return fmt.Errorf("Uninstall cleanup isolation境界が不正です")
	}
	var discoveryGap map[string]any
	if err := readJSON(filepath.Join(root, "contracts/adapter-discovery-conflict-gap.v1.json"), &discoveryGap); err != nil {
		return err
	}
	discoveryAdapters, discoveryAdaptersOK := discoveryGap["adapters"].([]any)
	discoveryMissing, discoveryMissingOK := discoveryGap["missing_required_project_conflict_paths"].([]any)
	discoveryClaim, discoveryClaimOK := discoveryGap["claim_boundary"].(map[string]any)
	if !discoveryAdaptersOK || !discoveryMissingOK || !discoveryClaimOK || !sameAnyStringSet(discoveryAdapters, []string{"codex", "claude-code", "cursor", "generic-agent-skills"}) || !sameAnyStringSet(discoveryMissing, []string{".claude/skills/{skill_id}", ".codex/skills/{skill_id}"}) || discoveryGap["status"] != "incomplete-known-gap-reproduced" || discoveryClaim["adapter_compatibility_complete"] != false || discoveryClaim["public_release_fetch"] != "not-run" || discoveryClaim["real_subject_package_distribution"] != "not-run" || discoveryClaim["vendor_agent_runtime"] != "not-run" || discoveryClaim["authorization_effect"] != "none" || discoveryClaim["distribution_effect"] != "none" || discoveryClaim["completion_effect"] != "none" || discoveryClaim["distribution_complete"] != false {
		return fmt.Errorf("Adapter discovery conflict Gap境界が不正です")
	}
	var genericRoot map[string]any
	if err := readJSON(filepath.Join(root, "contracts/generic-explicit-root-boundary.v1.json"), &genericRoot); err != nil {
		return err
	}
	genericAdapters, genericAdaptersOK := genericRoot["adapter_denominator"].([]any)
	genericCommands, genericCommandsOK := genericRoot["required_commands"].([]any)
	genericNonMutation, genericNonMutationOK := genericRoot["required_non_mutation"].([]any)
	genericClaim, genericClaimOK := genericRoot["claim_boundary"].(map[string]any)
	if !genericAdaptersOK || !genericCommandsOK || !genericNonMutationOK || !genericClaimOK || !sameAnyStringSet(genericAdapters, []string{"codex", "claude-code", "cursor", "generic-agent-skills"}) || !sameAnyStringSet(genericCommands, []string{"list", "install-subject", "install-all", "update", "verify", "rollback", "uninstall"}) || len(genericNonMutation) != 4 || genericRoot["status"] != "current-safety-only" || genericRoot["target"] != "generic-agent-skills" || genericClaim["generic_explicit_root_enforced"] != true || genericClaim["vendor_agent_runtime"] != "not-run" || genericClaim["public_release_fetch"] != "not-run" || genericClaim["real_subject_package_distribution"] != "not-run" || genericClaim["authorization_effect"] != "none" || genericClaim["distribution_effect"] != "none" || genericClaim["completion_effect"] != "none" || genericClaim["distribution_complete"] != false {
		return fmt.Errorf("Generic explicit-root境界が不正です")
	}
	var rootSafety map[string]any
	if err := readJSON(filepath.Join(root, "contracts/installer-root-safety-boundary.v1.json"), &rootSafety); err != nil {
		return err
	}
	rootOptions, rootOptionsOK := rootSafety["required_options"].([]any)
	rootNonMutation, rootNonMutationOK := rootSafety["required_non_mutation"].([]any)
	rootGaps, rootGapsOK := rootSafety["required_gap_observations"].([]any)
	rootClosure, rootClosureOK := rootSafety["closure_requirements"].([]any)
	rootClaim, rootClaimOK := rootSafety["claim_boundary"].(map[string]any)
	if !rootOptionsOK || !rootNonMutationOK || !rootGapsOK || !rootClosureOK || !rootClaimOK || !sameAnyStringSet(rootOptions, []string{"skill-root", "state-root", "cache-dir"}) || !sameAnyStringSet(rootGaps, []string{"exact-shared-root-accepted", "symlink-alias-root-accepted"}) || len(rootNonMutation) != 4 || len(rootClosure) != 5 || rootSafety["status"] != "filesystem-root-rejected-overlap-gaps-reproduced-incomplete" || rootSafety["protected_root"] != "filesystem-root" || rootClaim["filesystem_root_rejected"] != true || rootClaim["symlink_resolution"] != "known-gap-reproduced-incomplete" || rootClaim["path_overlap_detection"] != "known-gap-reproduced-incomplete" || rootClaim["source_fix_applied"] != false || rootClaim["fixed_offline_evidence_refreshed"] != false || rootClaim["vendor_agent_runtime"] != "not-run" || rootClaim["public_release_fetch"] != "not-run" || rootClaim["real_subject_package_distribution"] != "not-run" || rootClaim["authorization_effect"] != "none" || rootClaim["distribution_effect"] != "none" || rootClaim["completion_effect"] != "none" || rootClaim["distribution_complete"] != false {
		return fmt.Errorf("Installer root safety境界が不正です")
	}
	var offlineMiss map[string]any
	if err := readJSON(filepath.Join(root, "contracts/offline-cache-miss-boundary.v1.json"), &offlineMiss); err != nil {
		return err
	}
	offlineAdapters, offlineAdaptersOK := offlineMiss["adapter_denominator"].([]any)
	offlineNonMutation, offlineNonMutationOK := offlineMiss["required_non_mutation"].([]any)
	offlineClaim, offlineClaimOK := offlineMiss["claim_boundary"].(map[string]any)
	if !offlineAdaptersOK || !offlineNonMutationOK || !offlineClaimOK || !sameAnyStringSet(offlineAdapters, []string{"codex", "claude-code", "cursor", "generic-agent-skills"}) || len(offlineNonMutation) != 3 || offlineMiss["status"] != "current-safety-only" || offlineClaim["offline_cache_miss_rejected"] != true || offlineClaim["source_fallback"] != "forbidden-not-attempted" || offlineClaim["network_accessed"] != false || offlineClaim["vendor_agent_runtime"] != "not-run" || offlineClaim["public_release_fetch"] != "not-run" || offlineClaim["real_subject_package_distribution"] != "not-run" || offlineClaim["authorization_effect"] != "none" || offlineClaim["distribution_effect"] != "none" || offlineClaim["completion_effect"] != "none" || offlineClaim["distribution_complete"] != false {
		return fmt.Errorf("Offline Cache miss境界が不正です")
	}
	var indexAntiRollback map[string]any
	if err := readJSON(filepath.Join(root, "contracts/index-sequence-anti-rollback.v1.json"), &indexAntiRollback); err != nil {
		return err
	}
	antiRollbackOrder, orderOK := indexAntiRollback["required_order"].([]any)
	antiRollbackNonMutation, nonMutationOK := indexAntiRollback["required_non_mutation"].([]any)
	antiRollbackClaim, claimOK := indexAntiRollback["claim_boundary"].(map[string]any)
	if !orderOK || !nonMutationOK || !claimOK || len(antiRollbackOrder) != 3 || len(antiRollbackNonMutation) != 4 || indexAntiRollback["status"] != "targeted-real-cli-current" || indexAntiRollback["current_sequence"] != float64(15) || indexAntiRollback["rejected_sequence"] != float64(14) || indexAntiRollback["fixture_key_scope"] != "fixture-e2e-only-not-production-trust" || antiRollbackClaim["actual_cli_process"] != true || antiRollbackClaim["public_release_fetch"] != "not-run" || antiRollbackClaim["production_trust_store"] != "not-provided" || antiRollbackClaim["real_subject_package_distribution"] != "not-run" || antiRollbackClaim["vendor_agent_runtime"] != "not-run" || antiRollbackClaim["authorization_effect"] != "none" || antiRollbackClaim["distribution_effect"] != "none" || antiRollbackClaim["completion_effect"] != "none" || antiRollbackClaim["distribution_complete"] != false {
		return fmt.Errorf("Index sequence anti-rollback境界が不正です")
	}
	var cursorRemediation map[string]any
	if err := readJSON(filepath.Join(root, "contracts/cursor-discovery-remediation-readiness.v1.json"), &cursorRemediation); err != nil {
		return err
	}
	pendingPaths, pendingPathsOK := cursorRemediation["pending_project_conflict_paths"].([]any)
	heavyRerun, heavyRerunOK := cursorRemediation["heavy_rerun"].(map[string]any)
	remediationClaim, remediationClaimOK := cursorRemediation["claim_boundary"].(map[string]any)
	if !pendingPathsOK || !heavyRerunOK || !remediationClaimOK || !sameAnyStringSet(pendingPaths, []string{".claude/skills/{skill_id}", ".codex/skills/{skill_id}"}) || cursorRemediation["status"] != "heavy-rerun-required-before-gap-closure" || heavyRerun["status"] != "prohibited-current-session-not-run" || remediationClaim["source_fix_applied"] != false || remediationClaim["fixed_offline_evidence_refreshed"] != false || remediationClaim["adapter_compatibility_complete"] != false || remediationClaim["production_trust_store"] != "not-provided" || remediationClaim["completion_effect"] != "none" || remediationClaim["distribution_complete"] != false {
		return fmt.Errorf("Cursor remediation readiness境界が不正です")
	}
	var distributionClosure map[string]any
	if err := readJSON(filepath.Join(root, "evidence/distribution-boundary/closure-orchestration/evidence/reports/summary.json"), &distributionClosure); err != nil {
		return err
	}
	if distributionClosure["status"] != "pass-orchestration-only-gaps-retained" || distributionClosure["supporting_tranches"] != float64(10) || distributionClosure["supporting_tranche_manifest_digest"] != "sha256:1b6307464f6b353e8b892d14778c5c8c7c8951059c4db0f4eb95ed8b9218f127" || distributionClosure["closure_row_manifest_digest"] != "sha256:60b53d3d3d723393d603fc17204682cf93bd9f30742109a979e510693ab2d349" || distributionClosure["core_root_input_manifest_digest"] != "sha256:0a20591f93d16a6f10d18ec872b6d1ae6deb04cdd3946b013b1b9025c01b5565" || distributionClosure["required_e2e_output_sets"] != float64(3) || distributionClosure["required_e2e_output_files"] != float64(26) || distributionClosure["required_e2e_output_manifest_digest"] != "sha256:3705cad1b56d30eae8b70f9027def259e5267b0f1456148da3708fc9b45151ba" || distributionClosure["adapter_discovery_conflict_coverage"] != "known-gap-reproduced-incomplete" || distributionClosure["generic_explicit_root_boundary"] != "targeted-cli-safety-current" || distributionClosure["installer_root_safety_boundary"] != "filesystem-root-rejected-overlap-gaps-reproduced-incomplete" || distributionClosure["offline_cache_miss_boundary"] != "targeted-cli-safety-current" || distributionClosure["cursor_discovery_remediation_readiness"] != "heavy-rerun-required-before-gap-closure" || distributionClosure["repository_admission_mode_separation"] != "local-live-required-public-attestation-bounded" || distributionClosure["index_sequence_anti_rollback"] != "targeted-real-cli-current" || distributionClosure["core_root_inputs"] != "tracked-locks-bound-live-core-rerun-separate" || distributionClosure["uninstall_cleanup_isolation"] != "targeted-filesystem-safety-current" || distributionClosure["public_release_fetch"] != "live-inputs-not-provided" || distributionClosure["real_subject_package_lifecycle"] != "not-run" || distributionClosure["vendor_agent_runtime"] != "not-run" || distributionClosure["distribution_gap_zero"] != false || distributionClosure["subject_definitive"] != "not-asserted" || distributionClosure["authorization_effect"] != "none" || distributionClosure["distribution_effect"] != "none" || distributionClosure["completion_effect"] != "none" {
		return fmt.Errorf("Distribution closure orchestration境界が不正です")
	}
	payload := map[string]any{
		"schema_version": 1, "repository": "technology-atlas-skills", "status": "local-complete",
		"source_commit": sourceCommit, "core_commit": coreLock["commit"], "issued_at": issuedAt,
		"completion_semantics": map[string]any{
			"subject_release": "bounded-complete", "subject_definitive": "not-asserted",
			"core_v2_definitive_gate": "main-final", "warning_code": "legacy-v1-not-subject-definitive",
			"coverage_policy": "coverage-gap-must-remain-visible", "migration": "docs/DEFINITIVE_GATE_V2_MIGRATION.md",
		},
		"gates": map[string]any{
			"core_audit": "pass", "subject_generation": "pass", "agent_skill_validation": "pass",
			"adapter_e2e": "pass", "semantic_eval": "12/12", "supply_chain": "pass",
			"rights": "pass", "failure_recovery": "pass", "uninstall_cleanup": "pass", "dco": "pass",
			"non_regression_baseline":                "pass",
			"neutral_language":                       "pass",
			"depth_parity":                           "pass",
			"authority_review":                       "pass",
			"definitive_eval":                        "pass-contract-only-not-completion",
			"forward_eval_replay":                    "pass-bounded-not-independent",
			"independent_forward_eval":               "pass-isolated-fixture-not-subject-completion",
			"evidence_dependency":                    "pass-fail-closed",
			"repository_admission":                   "pass-no-completion-effect",
			"subject_source_checkpoint":              "pass-bounded-checkpoint-gap-retained",
			"core_definitive_v2":                     "pass-contract-locked-gap-retained",
			"dco_range":                              "pass-new-commit-range",
			"distribution_boundary":                  "pass-real-cli-fixture-scope-gaps-retained",
			"public_release_fetch_readiness":         "pass-boundary-only-live-not-run",
			"conflict_preservation":                  "pass-transaction-safety-only-no-distribution-effect",
			"adapter_lifecycle_parity":               "pass-static-contract-only-no-distribution-effect",
			"uninstall_cleanup_isolation":            "pass-targeted-filesystem-safety-no-distribution-effect",
			"adapter_discovery_conflict_gap":         "pass-known-gap-retained-no-distribution-effect",
			"generic_explicit_root_boundary":         "pass-targeted-cli-safety-no-distribution-effect",
			"installer_root_safety_boundary":         "pass-filesystem-root-reject-known-overlap-gaps-no-distribution-effect",
			"offline_cache_miss_boundary":            "pass-targeted-cli-safety-no-distribution-effect",
			"index_sequence_anti_rollback":           "pass-targeted-real-cli-no-distribution-effect",
			"cursor_discovery_remediation_readiness": "pass-readiness-heavy-rerun-not-run",
			"distribution_closure_orchestration":     "pass-orchestration-only-gaps-retained",
		},
		"evidence_dependency":                    evidenceDependency,
		"repository_admission":                   repositoryAdmission,
		"repository_admission_public_ci":         publicAttestation,
		"distribution_boundary":                  distributionBoundary,
		"public_release_fetch_readiness":         releaseReadiness,
		"conflict_preservation":                  conflictPreservation,
		"adapter_lifecycle_parity":               adapterLifecycle,
		"uninstall_cleanup_isolation":            cleanupIsolation,
		"adapter_discovery_conflict_gap":         discoveryGap,
		"generic_explicit_root_boundary":         genericRoot,
		"installer_root_safety_boundary":         rootSafety,
		"offline_cache_miss_boundary":            offlineMiss,
		"index_sequence_anti_rollback":           indexAntiRollback,
		"cursor_discovery_remediation_readiness": cursorRemediation,
		"distribution_closure_orchestration":     distributionClosure,
		"artifact_digests":                       digests,
		"publication":                            map[string]any{"local_completion": "pass", "github_publication": "not-required-for-local-completion"},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	payload["signature"] = map[string]any{"type": "payload-sha256", "digest": digest(body)}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	path := filepath.Join(root, "evidence", "repository-completion-certificate.json")
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func evidenceDependencyBinding(path string) (map[string]any, error) {
	type dependencyProfile struct {
		Status               string `json:"status"`
		CoreCommit           string `json:"core_commit"`
		ContractState        string `json:"contract_state"`
		CompletionAnswer     string `json:"completion_answer"`
		RecommendationAnswer string `json:"recommendation_answer"`
	}
	var index struct {
		SchemaVersion int `json:"schema_version"`
		Sequence      int `json:"sequence"`
		Packages      []struct {
			Version        string `json:"version"`
			DefinitiveEval struct {
				IndependentForwardEval  string `json:"independent_forward_eval"`
				IndependentForwardProof *struct {
					Scope              string `json:"scope"`
					CompletionEffect   string `json:"completion_effect"`
					DistributionEffect string `json:"distribution_effect"`
				} `json:"independent_forward_proof"`
			} `json:"definitive_eval"`
			EvidenceDependency dependencyProfile `json:"evidence_dependency"`
		} `json:"packages"`
		Subjects []struct {
			Subject      string `json:"subject"`
			SourceStatus string `json:"source_status"`
			DepthParity  struct {
				ReferenceStatus string `json:"reference_status"`
			} `json:"depth_parity"`
			DefinitiveEval struct {
				IndependentForwardEval string   `json:"independent_forward_eval"`
				RoutingGaps            int      `json:"routing_gaps"`
				RoutingGapIDs          []string `json:"routing_gap_ids"`
				PartialCoverageCells   int      `json:"partial_coverage_cells"`
			} `json:"definitive_eval"`
			EvidenceDependency dependencyProfile `json:"evidence_dependency"`
		} `json:"subjects"`
	}
	if err := readJSON(path, &index); err != nil {
		return nil, err
	}
	total, current, missing, stale, sourceUnbound, depthReferenceMissing := 0, 0, 0, 0, 0, 0
	consume := func(status, commit, state, completion, recommendation string) error {
		total++
		if commit != "072d7ca77981f51754e824d70c6d4ecd55ea67e5" || state != "main-final" {
			return fmt.Errorf("Evidence Dependency ProfileがCore正式mainへ固定されていません")
		}
		switch status {
		case "current-gate-passed":
			current++
		case "missing-graph-fail-closed":
			missing++
		case "stale-fail-closed":
			stale++
		default:
			return fmt.Errorf("Evidence Dependency statusが不正です: %s", status)
		}
		if status != "current-gate-passed" && (completion != "fail-closed" || recommendation != "fail-closed") {
			return fmt.Errorf("未評価Evidence Dependencyの回答がfail closedではありません")
		}
		return nil
	}
	for _, entry := range index.Packages {
		if err := consume(entry.EvidenceDependency.Status, entry.EvidenceDependency.CoreCommit, entry.EvidenceDependency.ContractState, entry.EvidenceDependency.CompletionAnswer, entry.EvidenceDependency.RecommendationAnswer); err != nil {
			return nil, err
		}
	}
	for _, entry := range index.Subjects {
		if entry.SourceStatus == "release-unbound-fail-closed" {
			sourceUnbound++
		}
		if entry.DepthParity.ReferenceStatus == "missing-fail-closed" {
			depthReferenceMissing++
		}
		if err := consume(entry.EvidenceDependency.Status, entry.EvidenceDependency.CoreCommit, entry.EvidenceDependency.ContractState, entry.EvidenceDependency.CompletionAnswer, entry.EvidenceDependency.RecommendationAnswer); err != nil {
			return nil, err
		}
	}
	fixtureV1, fixtureLegacy, frontend, argocd, rabbitmq := false, false, false, false, false
	var rabbitmqRoutingGapIDs []string
	for _, entry := range index.Packages {
		if entry.Version == "v1.0.0" {
			proof := entry.DefinitiveEval.IndependentForwardProof
			fixtureV1 = entry.DefinitiveEval.IndependentForwardEval == "pass-isolated-fixture" && proof != nil && proof.Scope == "repository-isolated-fixture-only" && proof.CompletionEffect == "none" && proof.DistributionEffect == "none"
		}
		if entry.Version == "v0.9.0" {
			fixtureLegacy = entry.DefinitiveEval.IndependentForwardEval == "not-run"
		}
	}
	for _, entry := range index.Subjects {
		if entry.Subject == "argocd" {
			argocd = entry.SourceStatus == "fixed-digest-bound" && entry.DepthParity.ReferenceStatus == "bound" && entry.DefinitiveEval.IndependentForwardEval == "not-run" && entry.DefinitiveEval.RoutingGaps == 1 && sameStringSet(entry.DefinitiveEval.RoutingGapIDs, []string{"skill.build.failure-recovery"}) && entry.DefinitiveEval.PartialCoverageCells == 48 && entry.EvidenceDependency.Status == "stale-fail-closed"
		}
		if entry.Subject == "frontend-behavior" {
			frontend = entry.DefinitiveEval.IndependentForwardEval == "not-run" && entry.DefinitiveEval.RoutingGaps == 2 && sameStringSet(entry.DefinitiveEval.RoutingGapIDs, []string{"skill.operate.foundations-mechanics", "skill.troubleshoot.foundations-mechanics"}) && entry.DefinitiveEval.PartialCoverageCells == 112
		}
		if entry.Subject == "rabbitmq" {
			rabbitmq = entry.SourceStatus == "fixed-digest-bound" && entry.DepthParity.ReferenceStatus == "bound" && entry.DefinitiveEval.IndependentForwardEval == "not-run" && entry.DefinitiveEval.RoutingGaps == 92 && len(entry.DefinitiveEval.RoutingGapIDs) == 92 && entry.DefinitiveEval.PartialCoverageCells == 0 && entry.EvidenceDependency.Status == "stale-fail-closed"
			rabbitmqRoutingGapIDs = append([]string(nil), entry.DefinitiveEval.RoutingGapIDs...)
		}
	}
	if !fixtureV1 || !fixtureLegacy || !frontend || !argocd || !rabbitmq {
		return nil, fmt.Errorf("独立Forward EvalのFixture限定結果、FE Gap、ArgocdまたはRabbitMQ stale境界が不正です")
	}
	return map[string]any{
		"binding": "signed-package-index", "contract_state": "main-final", "core_commit": "072d7ca77981f51754e824d70c6d4ecd55ea67e5",
		"package_index_schema": index.SchemaVersion, "package_index_sequence": index.Sequence, "profiles_total": total,
		"current_gate_passed": current, "missing_graph_fail_closed": missing, "stale_fail_closed": stale,
		"subject_candidates_total": len(index.Subjects), "source_release_unbound": sourceUnbound, "depth_reference_missing": depthReferenceMissing,
		"completion_answer": "fail-closed-when-not-current", "recommendation_answer": "fail-closed-when-not-current",
		"subject_definitive": "not-asserted", "skill_completion": "not-asserted",
		"independent_forward_eval": map[string]any{
			"fixture_routing": "pass-isolated-fixture", "scope": "repository-isolated-fixture-only",
			"completion_effect": "none", "distribution_effect": "none",
			"frontend_behavior": "not-run", "frontend_routing_gaps": 2,
			"frontend_routing_gap_ids":        []string{"skill.operate.foundations-mechanics", "skill.troubleshoot.foundations-mechanics"},
			"frontend_partial_coverage_cells": 112,
			"argocd":                          "not-run",
			"argocd_routing_gaps":             1,
			"argocd_routing_gap_ids":          []string{"skill.build.failure-recovery"},
			"argocd_partial_coverage_cells":   48,
			"argocd_evidence_dependency":      "stale-fail-closed",
			"rabbitmq":                        "not-run",
			"rabbitmq_source_forward_eval":    "fail-6-of-10",
			"rabbitmq_routing_gaps":           92,
			"rabbitmq_routing_gap_ids":        rabbitmqRoutingGapIDs,
			"rabbitmq_evidence_dependency":    "stale-fail-closed",
		},
	}, nil
}

func readJSON(path string, value any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, value)
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func sameStringSet(actual, expected []string) bool {
	if len(actual) != len(expected) {
		return false
	}
	seen := make(map[string]bool, len(actual))
	for _, value := range actual {
		seen[value] = true
	}
	for _, value := range expected {
		if !seen[value] {
			return false
		}
	}
	return true
}

func sameAnyStringSet(actual []any, expected []string) bool {
	values := make([]string, 0, len(actual))
	for _, item := range actual {
		value, ok := item.(string)
		if !ok {
			return false
		}
		values = append(values, value)
	}
	return sameStringSet(values, expected)
}

func verifyAuthorityCheckpoints(value any) bool {
	checkpoints, ok := value.(map[string]any)
	if !ok || len(checkpoints) != 2 {
		return false
	}
	expected := map[string]struct {
		commit string
		runID  float64
	}{
		"platform":      {"340e5caf08f5e12530fa63fc1ef06e3f29bbf453", 33326031701},
		"control_plane": {"0a95fec141255dd50203f01207dc9ca721fc4d0c", 33326036927},
	}
	for id, want := range expected {
		entry, ok := checkpoints[id].(map[string]any)
		if !ok || entry["commit"] != want.commit || entry["cryptographic_signature"] != "verified" || entry["dco"] != "present" || entry["main_ci"] != "success" || entry["ci_run_id"] != want.runID {
			return false
		}
	}
	return true
}
