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
	if certificate["status"] != "local-complete" {
		return fmt.Errorf("Repository Completion Certificateがlocal-completeではありません")
	}
	semantics, semanticsOK := certificate["completion_semantics"].(map[string]any)
	gates, gatesOK := certificate["gates"].(map[string]any)
	admission, admissionOK := certificate["repository_admission"].(map[string]any)
	if !semanticsOK || semantics["subject_release"] != "bounded-complete" || semantics["subject_definitive"] != "not-asserted" || semantics["core_v2_definitive_gate"] != "main-final" || !gatesOK || gates["core_definitive_v2"] != "pass-contract-locked-gap-retained" || gates["dco_range"] != "pass-new-commit-range" || gates["repository_admission"] != "pass-no-completion-effect" || gates["subject_source_checkpoint"] != "pass-bounded-checkpoint-gap-retained" || gates["distribution_boundary"] != "pass-real-cli-fixture-scope-gaps-retained" || !admissionOK || admission["status"] != "pass" || admission["fleet_write"] != "blocked-existing-repositories-denied" || admission["workspace_write"] != "allowed" || admission["push"] != "allowed" || admission["push_checkpoint_status"] != "source-authority-checkpoints-verified" || admission["repo_validate"] != "ok" || admission["completion_effect"] != "none" || admission["distribution_gap_effect"] != "none" {
		return fmt.Errorf("Repository Certificateのadmission境界が不正です")
	}
	distribution, distributionOK := certificate["distribution_boundary"].(map[string]any)
	distributionAdapters, distributionAdaptersOK := distribution["adapters"].([]any)
	if !distributionOK || !distributionAdaptersOK || distribution["status"] != "pass" || distribution["scope"] != "signed-fixture-artifact-real-cli-distribution-boundary" || distribution["source_commit"] != "937f6031cd147ee11024d44351ceaaf16e0066ef" || !sameAnyStringSet(distributionAdapters, []string{"codex", "claude-code", "cursor", "generic-agent-skills"}) || distribution["adapter_passed"] != float64(4) || distribution["actual_cli_processes"] != true || distribution["offline_tamper_rejected"] != true || distribution["cleanup_passed"] != true || distribution["github_release_fetch"] != "not-run" || distribution["vendor_agent_runtime"] != "not-run" || distribution["real_subject_package_distribution"] != "not-run" || distribution["fixture_key_scope"] != "fixture-e2e-only-not-production-release" || distribution["subject_definitive"] != "not-asserted" || distribution["distribution_complete"] != false || distribution["completion_effect"] != "none" {
		return fmt.Errorf("Repository CertificateのDistribution boundaryが不正です")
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
		"package_index":                  "index/packages.json", "package_index_signature": "index/packages.json.sig",
		"evidence_manifest": "evidence/manifest.json", "sbom": "sbom.spdx.json", "self_audit": "docs/SELF_AUDIT.md",
		"non_regression_baseline": "contracts/non-regression-baseline.v1.json", "replacement_mappings": "migrations/non-regression-replacements.json",
		"editorial_policy": "docs/EDITORIAL_POLICY.md", "depth_parity_references": "contracts/depth-parity-references.json", "subject_distribution_denominator": "contracts/subject-distribution-denominator.v1.json",
		"depth_parity_eval": "evals/depth-parity/cases.json", "depth_parity_policy": "docs/DEPTH_PARITY.md",
		"repository_release_lock":           "contracts/repository-release.lock.json",
		"authority_review_references":       "contracts/authority-review-references.json",
		"authority_review_eval":             "evals/authority-review/cases.json",
		"authority_review_policy":           "docs/AUTHORITY_REVIEW_ROUTING.md",
		"definitive_eval_references":        "contracts/definitive-eval-references.json",
		"definitive_eval_suite":             "evals/definitive-routing/cases.json",
		"definitive_eval_policy":            "docs/DEFINITIVE_EVAL_ROUTING.md",
		"forward_eval_replay":               "evidence/forward-eval/frontend-behavior-router-contract-replay.json",
		"independent_forward_eval":          "evidence/forward-eval/fixture-routing-independent-agent/evidence/reports/summary.json",
		"independent_forward_graph":         "evidence/forward-eval/fixture-routing-independent-agent/evidence/dependency-graph.json",
		"independent_forward_suite":         "evals/independent-forward/cases.json",
		"repository_contract":               "repo.yaml",
		"repository_admission_summary":      "evidence/admission/technology-atlas-skills-rollout/evidence/reports/summary.json",
		"repository_admission_graph":        "evidence/admission/technology-atlas-skills-rollout/evidence/dependency-graph.json",
		"repository_rollout_binding":        "evidence/admission/technology-atlas-skills-rollout/inputs/profile/rollout-binding.json",
		"repository_public_attestation":     "evidence/admission/technology-atlas-skills-rollout/evidence/reports/public-ci-owner-attestation.json",
		"repository_public_signature":       "evidence/admission/technology-atlas-skills-rollout/evidence/reports/public-ci-owner-attestation.json.sig",
		"repository_public_signers":         "keys/owner-attestation-signers",
		"fixture_subject_graph":             "fixtures/fixture-router-atlas/evidence/dependency-graph.json",
		"core_definitive_lock":              "contracts/core-definitive-v2.lock.json",
		"core_definitive_eval":              "evals/definitive-gate-v2-preparation/cases.json",
		"core_definitive_verifier":          "scripts/verify-core-definitive-v2.py",
		"dco_range_audit":                   "scripts/dco-range-audit.sh",
		"dco_range_negative_audit":          "scripts/test-dco-range-audit.sh",
		"public_attestation_verifier":       "scripts/verify-public-ci-attestation.py",
		"public_workflow":                   ".github/workflows/verify.yml",
		"argocd_source_checkpoint":          "contracts/argocd-source-checkpoint.v1.json",
		"argocd_checkpoint_report":          "evidence/subject-checkpoints/argocd-source-checkpoint-audit.json",
		"rabbitmq_source_checkpoint":        "contracts/rabbitmq-source-checkpoint.v1.json",
		"rabbitmq_checkpoint_report":        "evidence/subject-checkpoints/rabbitmq-source-checkpoint-audit.json",
		"distribution_boundary_contract":    "contracts/distribution-boundary.v1.json",
		"distribution_boundary_eval":        "evals/distribution-boundary/cases.json",
		"distribution_boundary_generator":   "scripts/generate-distribution-boundary-evidence.py",
		"distribution_boundary_verifier":    "scripts/verify-distribution-boundary-evidence.py",
		"distribution_boundary_negative":    "scripts/test-distribution-boundary-evidence.py",
		"distribution_boundary_summary":     "evidence/distribution-boundary/signed-offline-lifecycle/evidence/reports/summary.json",
		"distribution_boundary_graph":       "evidence/distribution-boundary/signed-offline-lifecycle/evidence/dependency-graph.json",
		"distribution_boundary_closure":     "evidence/distribution-boundary/signed-offline-lifecycle/evidence/scenarios/closure-plan.json",
		"subject_checkpoint_verifier":       "scripts/verify-subject-source-checkpoint.py",
		"subject_checkpoint_negative_audit": "scripts/test-subject-source-checkpoint-boundary.py",
		"repository_admission_generator":    "scripts/generate-repo-admission-evidence.py",
		"publication_audit":                 "scripts/publication-audit.sh",
		"evidence_dependency_references":    "contracts/evidence-dependency-references.json",
		"evidence_dependency_suite":         "evals/evidence-dependency/cases.json",
		"evidence_dependency_policy":        "docs/EVIDENCE_DEPENDENCY_ROUTING.md",
	}
	for id, relative := range artifacts {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(relative)))
		if err != nil || digests[id] != digest(data) {
			return fmt.Errorf("Repository CertificateのArtifact Digestが一致しません: %s", id)
		}
	}
	return verifyCertificate(path)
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
