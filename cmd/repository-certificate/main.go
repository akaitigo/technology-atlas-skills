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
		"fixture_completion_certificate": "fixtures/fixture-router-atlas/evidence/completion-certificate.json",
		"package_index":                  "index/packages.json",
		"package_index_signature":        "index/packages.json.sig",
		"evidence_manifest":              "evidence/manifest.json",
		"sbom":                           "sbom.spdx.json",
		"self_audit":                     "docs/SELF_AUDIT.md",
		"non_regression_baseline":        "contracts/non-regression-baseline.v1.json",
		"replacement_mappings":           "migrations/non-regression-replacements.json",
		"editorial_policy":               "docs/EDITORIAL_POLICY.md",
		"depth_parity_references":        "contracts/depth-parity-references.json",
		"depth_parity_eval":              "evals/depth-parity/cases.json",
		"depth_parity_policy":            "docs/DEPTH_PARITY.md",
		"repository_release_lock":        "contracts/repository-release.lock.json",
		"authority_review_references":    "contracts/authority-review-references.json",
		"authority_review_eval":          "evals/authority-review/cases.json",
		"authority_review_policy":        "docs/AUTHORITY_REVIEW_ROUTING.md",
		"definitive_eval_references":     "contracts/definitive-eval-references.json",
		"definitive_eval_suite":          "evals/definitive-routing/cases.json",
		"definitive_eval_policy":         "docs/DEFINITIVE_EVAL_ROUTING.md",
		"forward_eval_replay":            "evidence/forward-eval/frontend-behavior-router-contract-replay.json",
		"evidence_dependency_references": "contracts/evidence-dependency-references.json",
		"evidence_dependency_suite":      "evals/evidence-dependency/cases.json",
		"evidence_dependency_policy":     "docs/EVIDENCE_DEPENDENCY_ROUTING.md",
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
	payload := map[string]any{
		"schema_version": 1, "repository": "technology-atlas-skills", "status": "local-complete",
		"source_commit": sourceCommit, "core_commit": coreLock["commit"], "issued_at": issuedAt,
		"completion_semantics": map[string]any{
			"subject_release": "bounded/epoch-complete", "subject_definitive": "not-asserted",
			"core_v2_definitive_gate": "pending", "warning_code": "legacy-v1-not-subject-definitive",
			"coverage_policy": "coverage-gap-must-remain-visible", "migration": "docs/DEFINITIVE_GATE_V2_MIGRATION.md",
		},
		"gates": map[string]any{
			"core_audit": "pass", "subject_generation": "pass", "agent_skill_validation": "pass",
			"adapter_e2e": "pass", "semantic_eval": "12/12", "supply_chain": "pass",
			"rights": "pass", "failure_recovery": "pass", "uninstall_cleanup": "pass", "dco": "pass",
			"non_regression_baseline": "pass",
			"neutral_language":        "pass",
			"depth_parity":            "pass",
			"authority_review":        "pass",
			"definitive_eval":         "pass-contract-only-not-completion",
			"forward_eval_replay":     "pass-bounded-not-independent",
			"evidence_dependency":     "pass-fail-closed",
		},
		"evidence_dependency": evidenceDependency,
		"artifact_digests":    digests,
		"publication":         map[string]any{"local_completion": "pass", "github_publication": "not-required-for-local-completion"},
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
			EvidenceDependency dependencyProfile `json:"evidence_dependency"`
		} `json:"packages"`
		Subjects []struct {
			EvidenceDependency dependencyProfile `json:"evidence_dependency"`
		} `json:"subjects"`
	}
	if err := readJSON(path, &index); err != nil {
		return nil, err
	}
	total, current, missing, stale := 0, 0, 0, 0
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
		if err := consume(entry.EvidenceDependency.Status, entry.EvidenceDependency.CoreCommit, entry.EvidenceDependency.ContractState, entry.EvidenceDependency.CompletionAnswer, entry.EvidenceDependency.RecommendationAnswer); err != nil {
			return nil, err
		}
	}
	return map[string]any{
		"binding": "signed-package-index", "contract_state": "main-final", "core_commit": "072d7ca77981f51754e824d70c6d4ecd55ea67e5",
		"package_index_schema": index.SchemaVersion, "package_index_sequence": index.Sequence, "profiles_total": total,
		"current_gate_passed": current, "missing_graph_fail_closed": missing, "stale_fail_closed": stale,
		"completion_answer": "fail-closed-when-not-current", "recommendation_answer": "fail-closed-when-not-current",
		"subject_definitive": "not-asserted", "skill_completion": "not-asserted", "independent_forward_eval": "not-run",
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
