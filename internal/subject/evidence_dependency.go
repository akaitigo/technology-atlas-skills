package subject

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type evidenceDependencyContract struct {
	SchemaVersion         int               `json:"schema_version"`
	ContractState         string            `json:"contract_state"`
	CoreRepository        string            `json:"core_repository"`
	CoreCommit            string            `json:"core_commit"`
	CanonicalDocument     string            `json:"canonical_document"`
	CanonicalSchema       string            `json:"canonical_schema"`
	GateCommand           string            `json:"gate_command"`
	TriggerInputKinds     []string          `json:"trigger_input_kinds"`
	Policy                map[string]bool   `json:"policy"`
	RequiredStructures    []string          `json:"required_structures"`
	ForbiddenActions      []string          `json:"forbidden_actions"`
	FailClosedOutputs     []string          `json:"fail_closed_outputs"`
	RerunRouteRequirement map[string]string `json:"rerun_route_requirement"`
}

func newEvidenceDependencyContract() evidenceDependencyContract {
	return evidenceDependencyContract{
		SchemaVersion: 1, ContractState: "main-final", CoreRepository: "akaitigo/reference-atlas-core",
		CoreCommit:        "072d7ca77981f51754e824d70c6d4ecd55ea67e5",
		CanonicalDocument: "docs/EVIDENCE_DEPENDENCY_GRAPH.md", CanonicalSchema: "schemas/evidence-dependency-graph.schema.json",
		GateCommand:       "atlas audit <subject-atlas-directory> --gate evidence-dependency",
		TriggerInputKinds: []string{"source", "harness", "runtime", "profile"},
		Policy: map[string]bool{
			"transitive_staleness": true, "digest_only_closure_forbidden": true, "actual_rerun_required": true,
			"missing_rerun_targets_fail": true, "proof_structure_invariant": true, "closure_plan_structure_invariant": true,
		},
		RequiredStructures:    []string{"scenario-proof-index", "scenario-closure-plan"},
		ForbiddenActions:      []string{"rewrite-digest-without-actual-rerun", "move-evidence-outside-required-set", "shrink-scenario-proof-structure", "shrink-scenario-closure-plan"},
		FailClosedOutputs:     []string{"completion-answer", "recommendation-answer"},
		RerunRouteRequirement: map[string]string{"scope": "subject-specific", "execution": "actual", "resource": "references/evidence-dependency-rerun.json", "final_gate": "evidence-dependency"},
	}
}

func writeEvidenceDependencyContract(path string) error {
	data, err := json.MarshalIndent(newEvidenceDependencyContract(), "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, append(data, '\n'), 0o644)
}

func validateEvidenceDependencyContract(packageRoot string) error {
	path := filepath.Join(packageRoot, "portable", "references", "evidence-dependency-contract.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("Evidence Dependency共通契約がありません: %w", err)
	}
	var contract evidenceDependencyContract
	if err := json.Unmarshal(data, &contract); err != nil {
		return fmt.Errorf("Evidence Dependency共通契約が不正です: %w", err)
	}
	expected, _ := json.Marshal(newEvidenceDependencyContract())
	actual, _ := json.Marshal(contract)
	if string(actual) != string(expected) {
		return fmt.Errorf("Evidence Dependency共通契約がCore main契約と一致しません")
	}
	return nil
}
