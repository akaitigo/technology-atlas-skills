package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestEvidenceDependencyBindingSeparatesContractFromSubjectState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "packages.json")
	profile := map[string]any{"status": "missing-graph-fail-closed", "core_commit": "072d7ca77981f51754e824d70c6d4ecd55ea67e5", "contract_state": "main-final", "completion_answer": "fail-closed", "recommendation_answer": "fail-closed"}
	document := map[string]any{"schema_version": 6, "sequence": 7, "packages": []any{map[string]any{"evidence_dependency": profile}, map[string]any{"evidence_dependency": profile}}, "subjects": []any{map[string]any{"evidence_dependency": profile}}}
	data, _ := json.Marshal(document)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	binding, err := evidenceDependencyBinding(path)
	if err != nil {
		t.Fatal(err)
	}
	if binding["binding"] != "signed-package-index" || binding["profiles_total"] != 3 || binding["current_gate_passed"] != 0 || binding["missing_graph_fail_closed"] != 3 || binding["subject_definitive"] != "not-asserted" || binding["independent_forward_eval"] != "not-run" {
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
