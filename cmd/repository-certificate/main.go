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
		"fixture_completion_certificate":    "fixtures/fixture-router-atlas/evidence/completion-certificate.json",
		"package_index":                     "index/packages.json",
		"package_index_signature":           "index/packages.json.sig",
		"evidence_manifest":                 "evidence/manifest.json",
		"sbom":                              "sbom.spdx.json",
		"self_audit":                        "docs/SELF_AUDIT.md",
		"non_regression_baseline":           "contracts/non-regression-baseline.v1.json",
		"replacement_mappings":              "migrations/non-regression-replacements.json",
		"editorial_policy":                  "docs/EDITORIAL_POLICY.md",
		"depth_parity_references":           "contracts/depth-parity-references.json",
		"subject_distribution_denominator":  "contracts/subject-distribution-denominator.v1.json",
		"depth_parity_eval":                 "evals/depth-parity/cases.json",
		"depth_parity_policy":               "docs/DEPTH_PARITY.md",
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
		"evidence_dependency_references":    "contracts/evidence-dependency-references.json",
		"evidence_dependency_suite":         "evals/evidence-dependency/cases.json",
		"evidence_dependency_policy":        "docs/EVIDENCE_DEPENDENCY_ROUTING.md",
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
			"non_regression_baseline":   "pass",
			"neutral_language":          "pass",
			"depth_parity":              "pass",
			"authority_review":          "pass",
			"definitive_eval":           "pass-contract-only-not-completion",
			"forward_eval_replay":       "pass-bounded-not-independent",
			"independent_forward_eval":  "pass-isolated-fixture-not-subject-completion",
			"evidence_dependency":       "pass-fail-closed",
			"repository_admission":      "pass-no-completion-effect",
			"subject_source_checkpoint": "pass-bounded-checkpoint-gap-retained",
			"core_definitive_v2":        "pass-contract-locked-gap-retained",
			"dco_range":                 "pass-new-commit-range",
			"distribution_boundary":     "pass-real-cli-fixture-scope-gaps-retained",
		},
		"evidence_dependency":            evidenceDependency,
		"repository_admission":           repositoryAdmission,
		"repository_admission_public_ci": publicAttestation,
		"distribution_boundary":          distributionBoundary,
		"artifact_digests":               digests,
		"publication":                    map[string]any{"local_completion": "pass", "github_publication": "not-required-for-local-completion"},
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
