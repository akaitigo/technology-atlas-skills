package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestEvidenceDependencyBindingSeparatesContractFromSubjectState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "packages.json")
	missingProfile := map[string]any{"status": "missing-graph-fail-closed", "core_commit": "072d7ca77981f51754e824d70c6d4ecd55ea67e5", "contract_state": "main-final", "completion_answer": "fail-closed", "recommendation_answer": "fail-closed"}
	currentProfile := map[string]any{"status": "current-gate-passed", "core_commit": "072d7ca77981f51754e824d70c6d4ecd55ea67e5", "contract_state": "main-final", "completion_answer": "fail-closed", "recommendation_answer": "fail-closed"}
	staleProfile := map[string]any{"status": "stale-fail-closed", "core_commit": "072d7ca77981f51754e824d70c6d4ecd55ea67e5", "contract_state": "main-final", "completion_answer": "fail-closed", "recommendation_answer": "fail-closed"}
	rabbitmqGaps := make([]any, 92)
	for i := range rabbitmqGaps {
		rabbitmqGaps[i] = fmt.Sprintf("matrix.gap.%03d", i)
	}
	document := map[string]any{"schema_version": 13, "sequence": 15, "packages": []any{
		map[string]any{"version": "v0.9.0", "definitive_eval": map[string]any{"independent_forward_eval": "not-run"}, "evidence_dependency": missingProfile},
		map[string]any{"version": "v1.0.0", "definitive_eval": map[string]any{"independent_forward_eval": "pass-isolated-fixture", "independent_forward_proof": map[string]any{"scope": "repository-isolated-fixture-only", "completion_effect": "none", "distribution_effect": "none"}}, "evidence_dependency": currentProfile},
	}, "subjects": []any{
		map[string]any{"subject": "argocd", "source_status": "fixed-digest-bound", "depth_parity": map[string]any{"reference_status": "bound"}, "definitive_eval": map[string]any{"independent_forward_eval": "not-run", "routing_gaps": 1, "routing_gap_ids": []any{"skill.build.failure-recovery"}, "partial_coverage_cells": 48}, "evidence_dependency": staleProfile},
		map[string]any{"subject": "frontend-behavior", "definitive_eval": map[string]any{"independent_forward_eval": "not-run", "routing_gaps": 2, "routing_gap_ids": []any{"skill.operate.foundations-mechanics", "skill.troubleshoot.foundations-mechanics"}, "partial_coverage_cells": 112}, "evidence_dependency": missingProfile},
		map[string]any{"subject": "rabbitmq", "source_status": "fixed-digest-bound", "depth_parity": map[string]any{"reference_status": "bound"}, "definitive_eval": map[string]any{"independent_forward_eval": "not-run", "routing_gaps": 92, "routing_gap_ids": rabbitmqGaps, "partial_coverage_cells": 0}, "evidence_dependency": staleProfile},
	}}
	data, _ := json.Marshal(document)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	binding, err := evidenceDependencyBinding(path)
	if err != nil {
		t.Fatal(err)
	}
	forward, ok := binding["independent_forward_eval"].(map[string]any)
	if binding["binding"] != "signed-package-index" || binding["profiles_total"] != 5 || binding["current_gate_passed"] != 1 || binding["missing_graph_fail_closed"] != 2 || binding["stale_fail_closed"] != 2 || binding["subject_definitive"] != "not-asserted" || !ok || forward["fixture_routing"] != "pass-isolated-fixture" || forward["frontend_behavior"] != "not-run" || forward["argocd"] != "not-run" || forward["argocd_evidence_dependency"] != "stale-fail-closed" || forward["rabbitmq"] != "not-run" || forward["rabbitmq_source_forward_eval"] != "fail-6-of-10" {
		t.Fatalf("Certificate bindingが契約と未評価Subjectを分離しません: %+v", binding)
	}
}

func TestEvidenceDependencyBindingRejectsOpenAnswerForMissingGraph(t *testing.T) {
	path := filepath.Join(t.TempDir(), "packages.json")
	document := map[string]any{"schema_version": 6, "sequence": 7, "packages": []any{map[string]any{"evidence_dependency": map[string]any{"status": "missing-graph-fail-closed", "core_commit": "072d7ca77981f51754e824d70c6d4ecd55ea67e5", "contract_state": "main-final", "completion_answer": "allowed", "recommendation_answer": "fail-closed"}}}, "subjects": []any{}}
	data, _ := json.Marshal(document)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := evidenceDependencyBinding(path); err == nil {
		t.Fatal("missing graphのCompletion回答許可がCertificateへbindingされました")
	}
}
