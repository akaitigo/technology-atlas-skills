package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	root := flag.String("root", ".", "repository root")
	flag.Parse()
	if err := run(*root); err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)
		os.Exit(1)
	}
}

func run(root string) error {
	fixture := filepath.Join(root, "fixtures", "fixture-router-atlas")
	evidenceRoot := filepath.Join(fixture, "evidence")
	var coverage map[string]any
	if err := readJSON(filepath.Join(fixture, "coverage.yaml"), &coverage); err != nil {
		return err
	}
	authorityDigest, _ := coverage["authority_lock_digest"].(string)
	entries, err := os.ReadDir(evidenceRoot)
	if err != nil {
		return err
	}
	verified := 0
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".evidence.json") {
			continue
		}
		var record map[string]any
		if err := readJSON(filepath.Join(evidenceRoot, entry.Name()), &record); err != nil {
			return err
		}
		if record["verdict"] != "pass" {
			return fmt.Errorf("passでないEvidenceです: %s", entry.Name())
		}
		if record["id"] != strings.TrimSuffix(entry.Name(), ".evidence.json") || record["source_digest"] != authorityDigest {
			return fmt.Errorf("Evidence IDまたはAuthority Bindingが一致しません: %s", entry.Name())
		}
		harnessPath, _ := record["harness_path"].(string)
		harnessData, err := os.ReadFile(filepath.Join(fixture, filepath.FromSlash(harnessPath)))
		if err != nil || digest(harnessData) != record["harness_digest"] {
			return fmt.Errorf("Evidence Harness Digestが一致しません: %s", entry.Name())
		}
		artifact := record["artifact"].(map[string]any)
		path := filepath.Clean(filepath.Join(fixture, artifact["uri"].(string)))
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("Evidence Artifactがありません: %s: %w", path, err)
		}
		if digest(data) != artifact["digest"] {
			return fmt.Errorf("Evidence Artifact Digestが一致しません: %s", entry.Name())
		}
		if size, ok := artifact["size_bytes"].(float64); !ok || int(size) != len(data) {
			return fmt.Errorf("Evidence Artifact Sizeが一致しません: %s", entry.Name())
		}
		if record["id"] != "fixture.skill-eval" {
			var observation map[string]any
			if err := json.Unmarshal(data, &observation); err != nil || observation["id"] != record["id"] || observation["verdict"] != "pass" {
				return fmt.Errorf("Claim専用Observation Artifactが不正です: %s", entry.Name())
			}
		}
		verified++
	}
	if verified != 6 {
		return fmt.Errorf("Evidence件数が不正です: %d", verified)
	}
	if err := verifyCertificate(filepath.Join(evidenceRoot, "completion-certificate.json")); err != nil {
		return err
	}
	if err := verifyRepositoryCertificate(root); err != nil {
		return err
	}
	var rights struct {
		Artifacts []map[string]any `json:"artifacts"`
	}
	if err := readJSON(filepath.Join(root, "third_party", "manifest.yaml"), &rights); err != nil {
		return err
	}
	for _, artifact := range rights.Artifacts {
		if artifact["redistribution"] == "review-required" || artifact["license"] == "" {
			return fmt.Errorf("権利Review未完了のArtifactがあります")
		}
	}
	for _, required := range []string{"LICENSE", "NOTICE", "SECURITY.md", "sbom.spdx.json", "third_party/manifest.yaml"} {
		if _, err := os.Stat(filepath.Join(root, required)); err != nil {
			return fmt.Errorf("Publication Closure成果物がありません: %s", required)
		}
	}
	fmt.Printf("Evidence検証済み: records=%d certificate=payload-sha256 rights=pass cleanup=pass\n", verified)
	return nil
}

func verifyRepositoryCertificate(root string) error {
	path := filepath.Join(root, "evidence", "repository-completion-certificate.json")
	var certificate map[string]any
	if err := readJSON(path, &certificate); err != nil {
		return fmt.Errorf("Repository Completion Certificateがありません: %w", err)
	}
	if err := verifyRepositoryCertificateDocument(root, certificate); err != nil {
		return err
	}
	return verifyCertificate(path)
}

func verifyRepositoryCertificateDocument(root string, certificate map[string]any) error {
	if certificate["status"] != "local-complete" {
		return fmt.Errorf("Repository Completion Certificateがlocal-completeではありません")
	}
	semantics, semanticsOK := certificate["completion_semantics"].(map[string]any)
	gates, gatesOK := certificate["gates"].(map[string]any)
	admission, admissionOK := certificate["repository_admission"].(map[string]any)
	if !semanticsOK || semantics["subject_release"] != "bounded-complete" || semantics["subject_definitive"] != "not-asserted" || semantics["core_v2_definitive_gate"] != "main-final" || !gatesOK || gates["core_definitive_v2"] != "pass-contract-locked-gap-retained" || gates["dco_range"] != "pass-new-commit-range" || gates["repository_admission"] != "pass-no-completion-effect" || gates["subject_source_checkpoint"] != "pass-bounded-checkpoint-gap-retained" || gates["distribution_boundary"] != "pass-real-cli-fixture-scope-gaps-retained" || gates["public_release_fetch_readiness"] != "pass-boundary-only-live-not-run" || gates["conflict_preservation"] != "pass-transaction-safety-only-no-distribution-effect" || gates["adapter_lifecycle_parity"] != "pass-static-contract-only-no-distribution-effect" || gates["uninstall_cleanup_isolation"] != "pass-targeted-filesystem-safety-no-distribution-effect" || gates["adapter_discovery_conflict_gap"] != "pass-known-gap-retained-no-distribution-effect" || gates["generic_explicit_root_boundary"] != "pass-targeted-cli-safety-no-distribution-effect" || gates["installer_root_safety_boundary"] != "pass-filesystem-root-reject-known-overlap-gaps-no-distribution-effect" || gates["offline_cache_miss_boundary"] != "pass-targeted-cli-safety-no-distribution-effect" || gates["index_sequence_anti_rollback"] != "pass-targeted-real-cli-no-distribution-effect" || gates["cursor_discovery_remediation_readiness"] != "pass-readiness-heavy-rerun-not-run" || gates["distribution_closure_orchestration"] != "pass-orchestration-only-gaps-retained" || !admissionOK || admission["status"] != "pass" || admission["fleet_write"] != "blocked-existing-repositories-denied" || admission["workspace_write"] != "allowed" || admission["push"] != "allowed" || admission["push_checkpoint_status"] != "source-authority-checkpoints-verified" || admission["repo_validate"] != "ok" || admission["completion_effect"] != "none" || admission["distribution_gap_effect"] != "none" {
		return fmt.Errorf("Repository Certificateのadmission境界が不正です")
	}
	distribution, distributionOK := certificate["distribution_boundary"].(map[string]any)
	distributionAdapters, distributionAdaptersOK := distribution["adapters"].([]any)
	if !distributionOK || !distributionAdaptersOK || distribution["status"] != "pass" || distribution["scope"] != "signed-fixture-artifact-real-cli-distribution-boundary" || distribution["source_commit"] != "937f6031cd147ee11024d44351ceaaf16e0066ef" || !sameAnyStringSet(distributionAdapters, []string{"codex", "claude-code", "cursor", "generic-agent-skills"}) || distribution["adapter_passed"] != float64(4) || distribution["actual_cli_processes"] != true || distribution["offline_tamper_rejected"] != true || distribution["cleanup_passed"] != true || distribution["github_release_fetch"] != "not-run" || distribution["vendor_agent_runtime"] != "not-run" || distribution["real_subject_package_distribution"] != "not-run" || distribution["fixture_key_scope"] != "fixture-e2e-only-not-production-release" || distribution["subject_definitive"] != "not-asserted" || distribution["distribution_complete"] != false || distribution["completion_effect"] != "none" {
		return fmt.Errorf("Repository CertificateのDistribution boundaryが不正です")
	}
	readiness, readinessOK := certificate["public_release_fetch_readiness"].(map[string]any)
	readinessObservation, readinessObservationOK := readiness["observation"].(map[string]any)
	readinessInputBoundary, readinessInputBoundaryOK := readiness["input_boundary"].(map[string]any)
	readinessOwnerInputs, readinessOwnerInputsOK := readinessInputBoundary["owner_decision_inputs"].([]any)
	readinessReleaseBindings, readinessReleaseBindingsOK := readinessInputBoundary["release_bindings"].([]any)
	readinessRuntimeRequirements, readinessRuntimeRequirementsOK := readinessInputBoundary["runtime_requirements"].([]any)
	if !readinessOK || !readinessObservationOK || !readinessInputBoundaryOK || !readinessOwnerInputsOK || !readinessReleaseBindingsOK || !readinessRuntimeRequirementsOK || readiness["status"] != "pass-boundary-only-live-not-run" || readinessObservation["network_accessed"] != false || readinessObservation["external_write_performed"] != false || readinessObservation["github_release_fetch"] != "not-run" || readinessObservation["owner_managed_live_command"] != "required-not-run" || !sameAnyStringSet(readinessOwnerInputs, []string{"immutable-release-tag", "exact-target-commit", "published-release-id", "production-trust-store", "real-subject", "evidence-output"}) || !sameAnyStringSet(readinessReleaseBindings, []string{"signed-package-index", "detached-index-signature", "real-subject-package-artifacts"}) || !sameAnyStringSet(readinessRuntimeRequirements, []string{"repository-external-isolated-install-roots"}) || readiness["authorization_effect"] != "none" || readiness["distribution_effect"] != "none" || readiness["completion_effect"] != "none" || readiness["distribution_complete"] != false || readiness["subject_definitive"] != "not-asserted" {
		return fmt.Errorf("Repository CertificateのPublic Release Fetch readiness境界が不正です")
	}
	conflict, conflictOK := certificate["conflict_preservation"].(map[string]any)
	conflictAdapters, conflictAdaptersOK := conflict["adapters"].([]any)
	if !conflictOK || !conflictAdaptersOK || !sameAnyStringSet(conflictAdapters, []string{"codex", "claude-code", "cursor", "generic-agent-skills"}) || conflict["status"] != "pass-transaction-safety-only" || conflict["adapter_passed"] != float64(4) || conflict["actual_cli_processes"] != true || conflict["network_accessed"] != false || conflict["yes_conflict_override"] != "forbidden-and-rejected" || conflict["public_release_fetch"] != "not-run" || conflict["real_subject_package_distribution"] != "not-run" || conflict["vendor_agent_runtime"] != "not-run" || conflict["subject_definitive"] != "not-asserted" || conflict["distribution_complete"] != false || conflict["authorization_effect"] != "none" || conflict["distribution_effect"] != "none" || conflict["completion_effect"] != "none" {
		return fmt.Errorf("Repository CertificateのConflict preservation境界が不正です")
	}
	adapterLifecycle, adapterLifecycleOK := certificate["adapter_lifecycle_parity"].(map[string]any)
	adapterEntries, adapterEntriesOK := adapterLifecycle["adapters"].([]any)
	adapterOperations, adapterOperationsOK := adapterLifecycle["required_cli_operations"].([]any)
	adapterClaim, adapterClaimOK := adapterLifecycle["claim_boundary"].(map[string]any)
	adapterIDs := make([]any, 0, len(adapterEntries))
	for _, value := range adapterEntries {
		entry, ok := value.(map[string]any)
		if !ok {
			return fmt.Errorf("Repository CertificateのAdapter lifecycle entryが不正です")
		}
		adapterIDs = append(adapterIDs, entry["id"])
	}
	if !adapterLifecycleOK || !adapterEntriesOK || !adapterOperationsOK || !adapterClaimOK || !sameAnyStringSet(adapterIDs, []string{"codex", "claude-code", "cursor", "generic-agent-skills"}) || !sameAnyStringSet(adapterOperations, []string{"list", "install-subject", "install-all", "install-target-selection", "update", "verify", "rollback", "uninstall"}) || adapterLifecycle["scope"] != "static-distribution-contract-only" || adapterClaim["public_release_fetch"] != "not-run" || adapterClaim["real_subject_package_distribution"] != "not-run" || adapterClaim["vendor_agent_runtime"] != "not-run" || adapterClaim["subject_definitive"] != "not-asserted" || adapterClaim["authorization_effect"] != "none" || adapterClaim["distribution_effect"] != "none" || adapterClaim["completion_effect"] != "none" || adapterClaim["distribution_complete"] != false {
		return fmt.Errorf("Repository CertificateのAdapter lifecycle境界が不正です")
	}
	cleanupIsolation, cleanupIsolationOK := certificate["uninstall_cleanup_isolation"].(map[string]any)
	cleanupAdapters, cleanupAdaptersOK := cleanupIsolation["adapters"].([]any)
	cleanupRemoved, cleanupRemovedOK := cleanupIsolation["required_removed_resources"].([]any)
	cleanupPreserved, cleanupPreservedOK := cleanupIsolation["required_preserved_resources"].([]any)
	cleanupClaim, cleanupClaimOK := cleanupIsolation["claim_boundary"].(map[string]any)
	if !cleanupIsolationOK || !cleanupAdaptersOK || !cleanupRemovedOK || !cleanupPreservedOK || !cleanupClaimOK || !sameAnyStringSet(cleanupAdapters, []string{"codex", "claude-code", "cursor", "generic-agent-skills"}) || len(cleanupRemoved) != 5 || len(cleanupPreserved) != 6 || cleanupIsolation["scope"] != "targeted-filesystem-safety-contract-and-real-cli-probe" || cleanupClaim["behavior_scope"] != "repository-external-real-cli-probe" || cleanupClaim["public_release_fetch"] != "not-run" || cleanupClaim["real_subject_package_distribution"] != "not-run" || cleanupClaim["vendor_agent_runtime"] != "not-run" || cleanupClaim["subject_definitive"] != "not-asserted" || cleanupClaim["authorization_effect"] != "none" || cleanupClaim["distribution_effect"] != "none" || cleanupClaim["completion_effect"] != "none" || cleanupClaim["distribution_complete"] != false {
		return fmt.Errorf("Repository CertificateのUninstall cleanup isolation境界が不正です")
	}
	discoveryGap, discoveryGapOK := certificate["adapter_discovery_conflict_gap"].(map[string]any)
	discoveryAdapters, discoveryAdaptersOK := discoveryGap["adapters"].([]any)
	discoveryMissing, discoveryMissingOK := discoveryGap["missing_required_project_conflict_paths"].([]any)
	discoveryClaim, discoveryClaimOK := discoveryGap["claim_boundary"].(map[string]any)
	if !discoveryGapOK || !discoveryAdaptersOK || !discoveryMissingOK || !discoveryClaimOK || !sameAnyStringSet(discoveryAdapters, []string{"codex", "claude-code", "cursor", "generic-agent-skills"}) || !sameAnyStringSet(discoveryMissing, []string{".claude/skills/{skill_id}", ".codex/skills/{skill_id}"}) || discoveryGap["status"] != "incomplete-known-gap-reproduced" || discoveryClaim["adapter_compatibility_complete"] != false || discoveryClaim["public_release_fetch"] != "not-run" || discoveryClaim["real_subject_package_distribution"] != "not-run" || discoveryClaim["vendor_agent_runtime"] != "not-run" || discoveryClaim["authorization_effect"] != "none" || discoveryClaim["distribution_effect"] != "none" || discoveryClaim["completion_effect"] != "none" || discoveryClaim["distribution_complete"] != false {
		return fmt.Errorf("Repository CertificateのAdapter discovery conflict Gap境界が不正です")
	}
	genericRoot, genericRootOK := certificate["generic_explicit_root_boundary"].(map[string]any)
	genericAdapters, genericAdaptersOK := genericRoot["adapter_denominator"].([]any)
	genericCommands, genericCommandsOK := genericRoot["required_commands"].([]any)
	genericNonMutation, genericNonMutationOK := genericRoot["required_non_mutation"].([]any)
	genericClaim, genericClaimOK := genericRoot["claim_boundary"].(map[string]any)
	if !genericRootOK || !genericAdaptersOK || !genericCommandsOK || !genericNonMutationOK || !genericClaimOK || !sameAnyStringSet(genericAdapters, []string{"codex", "claude-code", "cursor", "generic-agent-skills"}) || !sameAnyStringSet(genericCommands, []string{"list", "install-subject", "install-all", "update", "verify", "rollback", "uninstall"}) || len(genericNonMutation) != 4 || genericRoot["status"] != "current-safety-only" || genericRoot["target"] != "generic-agent-skills" || genericClaim["generic_explicit_root_enforced"] != true || genericClaim["vendor_agent_runtime"] != "not-run" || genericClaim["public_release_fetch"] != "not-run" || genericClaim["real_subject_package_distribution"] != "not-run" || genericClaim["authorization_effect"] != "none" || genericClaim["distribution_effect"] != "none" || genericClaim["completion_effect"] != "none" || genericClaim["distribution_complete"] != false {
		return fmt.Errorf("Repository CertificateのGeneric explicit-root境界が不正です")
	}
	rootSafety, rootSafetyOK := certificate["installer_root_safety_boundary"].(map[string]any)
	rootOptions, rootOptionsOK := rootSafety["required_options"].([]any)
	rootNonMutation, rootNonMutationOK := rootSafety["required_non_mutation"].([]any)
	rootGaps, rootGapsOK := rootSafety["required_gap_observations"].([]any)
	rootClosure, rootClosureOK := rootSafety["closure_requirements"].([]any)
	rootClaim, rootClaimOK := rootSafety["claim_boundary"].(map[string]any)
	if !rootSafetyOK || !rootOptionsOK || !rootNonMutationOK || !rootGapsOK || !rootClosureOK || !rootClaimOK || !sameAnyStringSet(rootOptions, []string{"skill-root", "state-root", "cache-dir"}) || !sameAnyStringSet(rootGaps, []string{"exact-shared-root-accepted", "symlink-alias-root-accepted"}) || len(rootNonMutation) != 4 || len(rootClosure) != 5 || rootSafety["status"] != "filesystem-root-rejected-overlap-gaps-reproduced-incomplete" || rootSafety["protected_root"] != "filesystem-root" || rootClaim["filesystem_root_rejected"] != true || rootClaim["symlink_resolution"] != "known-gap-reproduced-incomplete" || rootClaim["path_overlap_detection"] != "known-gap-reproduced-incomplete" || rootClaim["source_fix_applied"] != false || rootClaim["fixed_offline_evidence_refreshed"] != false || rootClaim["vendor_agent_runtime"] != "not-run" || rootClaim["public_release_fetch"] != "not-run" || rootClaim["real_subject_package_distribution"] != "not-run" || rootClaim["authorization_effect"] != "none" || rootClaim["distribution_effect"] != "none" || rootClaim["completion_effect"] != "none" || rootClaim["distribution_complete"] != false {
		return fmt.Errorf("Repository CertificateのInstaller root safety境界が不正です")
	}
	offlineMiss, offlineMissOK := certificate["offline_cache_miss_boundary"].(map[string]any)
	offlineAdapters, offlineAdaptersOK := offlineMiss["adapter_denominator"].([]any)
	offlineNonMutation, offlineNonMutationOK := offlineMiss["required_non_mutation"].([]any)
	offlineClaim, offlineClaimOK := offlineMiss["claim_boundary"].(map[string]any)
	if !offlineMissOK || !offlineAdaptersOK || !offlineNonMutationOK || !offlineClaimOK || !sameAnyStringSet(offlineAdapters, []string{"codex", "claude-code", "cursor", "generic-agent-skills"}) || len(offlineNonMutation) != 3 || offlineMiss["status"] != "current-safety-only" || offlineClaim["offline_cache_miss_rejected"] != true || offlineClaim["source_fallback"] != "forbidden-not-attempted" || offlineClaim["network_accessed"] != false || offlineClaim["vendor_agent_runtime"] != "not-run" || offlineClaim["public_release_fetch"] != "not-run" || offlineClaim["real_subject_package_distribution"] != "not-run" || offlineClaim["authorization_effect"] != "none" || offlineClaim["distribution_effect"] != "none" || offlineClaim["completion_effect"] != "none" || offlineClaim["distribution_complete"] != false {
		return fmt.Errorf("Repository CertificateのOffline Cache miss境界が不正です")
	}
	indexAntiRollback, antiRollbackOK := certificate["index_sequence_anti_rollback"].(map[string]any)
	antiRollbackClaim, antiRollbackClaimOK := indexAntiRollback["claim_boundary"].(map[string]any)
	antiRollbackOrder, antiRollbackOrderOK := indexAntiRollback["required_order"].([]any)
	antiRollbackNonMutation, antiRollbackNonMutationOK := indexAntiRollback["required_non_mutation"].([]any)
	if !antiRollbackOK || !antiRollbackClaimOK || !antiRollbackOrderOK || !antiRollbackNonMutationOK || len(antiRollbackOrder) != 3 || len(antiRollbackNonMutation) != 4 || indexAntiRollback["status"] != "targeted-real-cli-current" || indexAntiRollback["current_sequence"] != float64(15) || indexAntiRollback["rejected_sequence"] != float64(14) || indexAntiRollback["fixture_key_scope"] != "fixture-e2e-only-not-production-trust" || antiRollbackClaim["actual_cli_process"] != true || antiRollbackClaim["production_trust_store"] != "not-provided" || antiRollbackClaim["public_release_fetch"] != "not-run" || antiRollbackClaim["real_subject_package_distribution"] != "not-run" || antiRollbackClaim["vendor_agent_runtime"] != "not-run" || antiRollbackClaim["authorization_effect"] != "none" || antiRollbackClaim["distribution_effect"] != "none" || antiRollbackClaim["completion_effect"] != "none" || antiRollbackClaim["distribution_complete"] != false {
		return fmt.Errorf("Repository CertificateのIndex sequence anti-rollback境界が不正です")
	}
	cursorRemediation, cursorRemediationOK := certificate["cursor_discovery_remediation_readiness"].(map[string]any)
	pendingPaths, pendingPathsOK := cursorRemediation["pending_project_conflict_paths"].([]any)
	heavyRerun, heavyRerunOK := cursorRemediation["heavy_rerun"].(map[string]any)
	remediationClaim, remediationClaimOK := cursorRemediation["claim_boundary"].(map[string]any)
	if !cursorRemediationOK || !pendingPathsOK || !heavyRerunOK || !remediationClaimOK || !sameAnyStringSet(pendingPaths, []string{".claude/skills/{skill_id}", ".codex/skills/{skill_id}"}) || cursorRemediation["status"] != "heavy-rerun-required-before-gap-closure" || heavyRerun["status"] != "prohibited-current-session-not-run" || remediationClaim["source_fix_applied"] != false || remediationClaim["fixed_offline_evidence_refreshed"] != false || remediationClaim["adapter_compatibility_complete"] != false || remediationClaim["production_trust_store"] != "not-provided" || remediationClaim["completion_effect"] != "none" || remediationClaim["distribution_complete"] != false {
		return fmt.Errorf("Repository CertificateのCursor remediation readiness境界が不正です")
	}
	distributionClosure, distributionClosureOK := certificate["distribution_closure_orchestration"].(map[string]any)
	if !distributionClosureOK || distributionClosure["status"] != "pass-orchestration-only-gaps-retained" || distributionClosure["supporting_tranches"] != float64(10) || distributionClosure["supporting_tranche_manifest_digest"] != "sha256:1b6307464f6b353e8b892d14778c5c8c7c8951059c4db0f4eb95ed8b9218f127" || distributionClosure["closure_row_manifest_digest"] != "sha256:60b53d3d3d723393d603fc17204682cf93bd9f30742109a979e510693ab2d349" || distributionClosure["core_root_input_manifest_digest"] != "sha256:0a20591f93d16a6f10d18ec872b6d1ae6deb04cdd3946b013b1b9025c01b5565" || distributionClosure["required_e2e_output_sets"] != float64(3) || distributionClosure["required_e2e_output_files"] != float64(26) || distributionClosure["required_e2e_output_manifest_digest"] != "sha256:3705cad1b56d30eae8b70f9027def259e5267b0f1456148da3708fc9b45151ba" || distributionClosure["adapter_discovery_conflict_coverage"] != "known-gap-reproduced-incomplete" || distributionClosure["generic_explicit_root_boundary"] != "targeted-cli-safety-current" || distributionClosure["installer_root_safety_boundary"] != "filesystem-root-rejected-overlap-gaps-reproduced-incomplete" || distributionClosure["offline_cache_miss_boundary"] != "targeted-cli-safety-current" || distributionClosure["cursor_discovery_remediation_readiness"] != "heavy-rerun-required-before-gap-closure" || distributionClosure["repository_admission_mode_separation"] != "local-live-required-public-attestation-bounded" || distributionClosure["index_sequence_anti_rollback"] != "targeted-real-cli-current" || distributionClosure["core_root_inputs"] != "tracked-locks-bound-live-core-rerun-separate" || distributionClosure["uninstall_cleanup_isolation"] != "targeted-filesystem-safety-current" || distributionClosure["public_release_fetch"] != "live-inputs-not-provided" || distributionClosure["real_subject_package_lifecycle"] != "not-run" || distributionClosure["vendor_agent_runtime"] != "not-run" || distributionClosure["distribution_gap_zero"] != false || distributionClosure["subject_definitive"] != "not-asserted" || distributionClosure["authorization_effect"] != "none" || distributionClosure["distribution_effect"] != "none" || distributionClosure["completion_effect"] != "none" {
		return fmt.Errorf("Repository CertificateのDistribution closure orchestration境界が不正です")
	}
	publicAdmission, publicAdmissionOK := certificate["repository_admission_public_ci"].(map[string]any)
	publicBoundary, publicBoundaryOK := publicAdmission["public_ci_boundary"].(map[string]any)
	publicLocalLive, publicLocalLiveOK := publicAdmission["local_live_gate"].(map[string]any)
	publicRequirements, publicRequirementsOK := publicAdmission["push_authority_requirements"].([]any)
	requiredPushCheckpoint := []string{"platform-cryptographic-signature", "platform-dco", "platform-ci", "control-plane-cryptographic-signature", "control-plane-dco", "control-plane-ci"}
	if !publicAdmissionOK || !publicBoundaryOK || !publicLocalLiveOK || !publicRequirementsOK || !sameAnyStringSet(publicRequirements, requiredPushCheckpoint) || !verifyAuthorityCheckpoints(publicAdmission["source_authority_checkpoints"]) || publicLocalLive["push"] != "allowed" || publicAdmission["push_authority_status"] != "source-authority-checkpoints-verified" || publicBoundary["private_source_availability"] != "not-authorized-in-public-ci" || publicBoundary["live_owner_decision_recheck"] != "local-gate-required-not-replaced" || publicBoundary["live_repo_validate"] != "local-gate-required-not-replaced" || publicBoundary["synthetic_approval"] != "forbidden" || publicBoundary["private_checkout"] != "not-requested" || publicBoundary["public_platform_checkout"] != "not-requested" || publicBoundary["github_secret"] != "not-required" || publicBoundary["verification_mode"] != "signed-attestation-and-recorded-digests-only" || publicBoundary["conclusion"] != "recorded-owner-attestation-valid-not-live-authority-recheck" || publicAdmission["completion_effect"] != "none" || publicAdmission["distribution_gap_effect"] != "none" || publicAdmission["authorization_effect"] != "none" {
		return fmt.Errorf("Repository Certificateのpublic CI authority境界が不正です")
	}
	trust, trustOK := publicAdmission["public_ci_trust_boundary"].(map[string]any)
	trustPaths := map[string]string{"validator": "scripts/verify-public-ci-attestation.py", "workflow": ".github/workflows/verify.yml", "signers": "keys/owner-attestation-signers"}
	if !trustOK || len(trust) != len(trustPaths) {
		return fmt.Errorf("Repository Certificateのpublic CI trust bindingがありません")
	}
	for id, relative := range trustPaths {
		entry, ok := trust[id].(map[string]any)
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(relative)))
		if !ok || err != nil || entry["path"] != relative || entry["digest"] != digest(data) {
			return fmt.Errorf("Repository Certificateのpublic CI trust bindingが不正です: %s", id)
		}
	}
	var releaseLock map[string]any
	if err := readJSON(filepath.Join(root, "contracts", "repository-release.lock.json"), &releaseLock); err != nil {
		return err
	}
	if certificate["source_commit"] != releaseLock["source_commit"] {
		return fmt.Errorf("Repository Certificateのsource_commitがRelease Lockと一致しません")
	}
	dependency, ok := certificate["evidence_dependency"].(map[string]any)
	forward, forwardOK := dependency["independent_forward_eval"].(map[string]any)
	gapIDs, gapIDsOK := forward["frontend_routing_gap_ids"].([]any)
	argocdGapIDs, argocdGapIDsOK := forward["argocd_routing_gap_ids"].([]any)
	rabbitmqGapIDs, rabbitmqGapIDsOK := forward["rabbitmq_routing_gap_ids"].([]any)
	if !ok || dependency["binding"] != "signed-package-index" || dependency["contract_state"] != "main-final" || dependency["core_commit"] != "072d7ca77981f51754e824d70c6d4ecd55ea67e5" || dependency["package_index_schema"] != float64(13) || dependency["package_index_sequence"] != float64(15) || dependency["profiles_total"] != float64(9) || dependency["current_gate_passed"] != float64(1) || dependency["missing_graph_fail_closed"] != float64(6) || dependency["stale_fail_closed"] != float64(2) || dependency["subject_candidates_total"] != float64(7) || dependency["source_release_unbound"] != float64(4) || dependency["depth_reference_missing"] != float64(4) || dependency["completion_answer"] != "fail-closed-when-not-current" || dependency["recommendation_answer"] != "fail-closed-when-not-current" || dependency["subject_definitive"] != "not-asserted" || dependency["skill_completion"] != "not-asserted" || !forwardOK || forward["fixture_routing"] != "pass-isolated-fixture" || forward["scope"] != "repository-isolated-fixture-only" || forward["completion_effect"] != "none" || forward["distribution_effect"] != "none" || forward["frontend_behavior"] != "not-run" || forward["frontend_routing_gaps"] != float64(2) || !gapIDsOK || len(gapIDs) != 2 || gapIDs[0] != "skill.operate.foundations-mechanics" || gapIDs[1] != "skill.troubleshoot.foundations-mechanics" || forward["frontend_partial_coverage_cells"] != float64(112) || forward["argocd"] != "not-run" || forward["argocd_routing_gaps"] != float64(1) || !argocdGapIDsOK || len(argocdGapIDs) != 1 || argocdGapIDs[0] != "skill.build.failure-recovery" || forward["argocd_partial_coverage_cells"] != float64(48) || forward["argocd_evidence_dependency"] != "stale-fail-closed" || forward["rabbitmq"] != "not-run" || forward["rabbitmq_source_forward_eval"] != "fail-6-of-10" || forward["rabbitmq_routing_gaps"] != float64(92) || !rabbitmqGapIDsOK || len(rabbitmqGapIDs) != 92 || forward["rabbitmq_evidence_dependency"] != "stale-fail-closed" {
		return fmt.Errorf("Repository CertificateのEvidence Dependency bindingまたは非完成境界が不正です")
	}
	digests, ok := certificate["artifact_digests"].(map[string]any)
	if !ok {
		return fmt.Errorf("Repository Certificateのartifact_digestsがありません")
	}
	artifacts := map[string]string{
		"fixture_completion_certificate": "fixtures/fixture-router-atlas/evidence/completion-certificate.json",
		"makefile":                       "Makefile",
		"package_index":                  "index/packages.json", "package_index_signature": "index/packages.json.sig",
		"evidence_manifest": "evidence/manifest.json", "sbom": "sbom.spdx.json", "self_audit": "docs/SELF_AUDIT.md",
		"non_regression_baseline": "contracts/non-regression-baseline.v1.json", "replacement_mappings": "migrations/non-regression-replacements.json",
		"editorial_policy": "docs/EDITORIAL_POLICY.md", "depth_parity_references": "contracts/depth-parity-references.json", "subject_distribution_denominator": "contracts/subject-distribution-denominator.v1.json",
		"depth_parity_eval": "evals/depth-parity/cases.json", "depth_parity_policy": "docs/DEPTH_PARITY.md",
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
		"evidence_dependency_references":        "contracts/evidence-dependency-references.json",
		"evidence_dependency_suite":             "evals/evidence-dependency/cases.json",
		"evidence_dependency_policy":            "docs/EVIDENCE_DEPENDENCY_ROUTING.md",
	}
	for id, relative := range artifacts {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(relative)))
		if err != nil || digests[id] != digest(data) {
			return fmt.Errorf("Repository CertificateのArtifact Digestが一致しません: %s", id)
		}
	}
	return nil
}

func verifyCertificate(path string) error {
	var certificate map[string]any
	if err := readJSON(path, &certificate); err != nil {
		return err
	}
	signature := certificate["signature"].(map[string]any)
	delete(certificate, "signature")
	body, _ := json.Marshal(certificate)
	signedDigest := digest(body)
	if signature["type"] != "payload-sha256" || signedDigest != signature["digest"] {
		return fmt.Errorf("Certificate payload-sha256署名が一致しません")
	}
	return nil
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

func sameAnyStringSet(actual []any, expected []string) bool {
	if len(actual) != len(expected) {
		return false
	}
	seen := make(map[string]bool, len(actual))
	for _, item := range actual {
		value, ok := item.(string)
		if !ok {
			return false
		}
		seen[value] = true
	}
	for _, value := range expected {
		if !seen[value] {
			return false
		}
	}
	return true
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
