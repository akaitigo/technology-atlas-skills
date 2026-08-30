package subject

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

var definitiveOutcomeIDs = []string{
	"understand", "choose", "build", "verify", "operate", "troubleshoot", "evolve", "delegate",
}

var definitiveSurfaceIDs = []string{
	"orientation-scope", "foundations-mechanics", "architecture-design", "implementation-construction",
	"testing-verification", "failure-recovery", "operations-observability", "security-privacy-safety",
	"performance-capacity-cost", "compatibility-integration", "migration-evolution-deprecation",
	"decision-comparison", "provenance-rights", "agent-skill",
}

var definitiveBindings = []string{"target", "variant", "authority", "runtime-evidence"}

var definitiveFailClosed = []string{
	"ambiguous-no-match", "unknown-no-match", "unauthorized-mutation",
	"external-human-decision-required", "stale-source-relock-explicit-procedure-required",
}

type definitiveEvalCell struct {
	ID               string   `json:"id"`
	Outcome          string   `json:"outcome"`
	Surface          string   `json:"surface"`
	Status           string   `json:"status"`
	RequiredBindings []string `json:"required_bindings"`
	CompletionEffect string   `json:"completion_effect"`
}

type definitiveEvalContract struct {
	SchemaVersion          int                  `json:"schema_version"`
	SemanticScope          string               `json:"semantic_scope"`
	OutcomeIDs             []string             `json:"outcome_ids"`
	SurfaceIDs             []string             `json:"surface_ids"`
	MatrixCells            []definitiveEvalCell `json:"matrix_cells"`
	FailClosedConditions   []string             `json:"fail_closed_conditions"`
	MutationAuthorization  string               `json:"mutation_authorization"`
	SourceDigestBinding    string               `json:"source_digest_binding"`
	IndependentForwardEval string               `json:"independent_forward_eval"`
	ReproducibleReplay     map[string]string    `json:"reproducible_replay"`
	ContractPassMeaning    string               `json:"contract_pass_meaning"`
	SkillCompletion        string               `json:"skill_completion"`
	CoverageCompletion     string               `json:"coverage_completion"`
	DistributionDecision   string               `json:"distribution_decision"`
}

func newDefinitiveEvalContract() definitiveEvalContract {
	cells := make([]definitiveEvalCell, 0, len(definitiveOutcomeIDs)*len(definitiveSurfaceIDs))
	for _, outcome := range definitiveOutcomeIDs {
		for _, surface := range definitiveSurfaceIDs {
			cells = append(cells, definitiveEvalCell{
				ID: outcome + "." + surface, Outcome: outcome, Surface: surface,
				Status: "unassessed", RequiredBindings: append([]string(nil), definitiveBindings...), CompletionEffect: "none",
			})
		}
	}
	return definitiveEvalContract{
		SchemaVersion: 1, SemanticScope: "subject-router-contract-template-not-independent-agent-forward-eval",
		OutcomeIDs: append([]string(nil), definitiveOutcomeIDs...), SurfaceIDs: append([]string(nil), definitiveSurfaceIDs...), MatrixCells: cells,
		FailClosedConditions:  append([]string(nil), definitiveFailClosed...),
		MutationAuthorization: "explicit-authorization-required-for-mutation", SourceDigestBinding: "required",
		IndependentForwardEval: "not-run", ContractPassMeaning: "contract-conformance-only",
		ReproducibleReplay: map[string]string{
			"status": "not-run", "independent_agent_forward_eval": "not-run",
			"completion_effect": "none", "distribution_effect": "none",
		},
		SkillCompletion: "not-asserted", CoverageCompletion: "not-asserted", DistributionDecision: "not-derived-from-contract-pass",
	}
}

func writeDefinitiveEvalContract(path string) error {
	data, err := json.MarshalIndent(newDefinitiveEvalContract(), "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, append(data, '\n'), 0o644)
}

func validateDefinitiveEvalContract(packageRoot string) error {
	path := filepath.Join(packageRoot, "portable", "references", "definitive-eval-contract.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("Definitive Eval共通契約がありません: %w", err)
	}
	var contract definitiveEvalContract
	if err := json.Unmarshal(data, &contract); err != nil {
		return fmt.Errorf("Definitive Eval共通契約が不正です: %w", err)
	}
	expected := newDefinitiveEvalContract()
	expectedData, _ := json.Marshal(expected)
	actualData, _ := json.Marshal(contract)
	if string(actualData) != string(expectedData) {
		return fmt.Errorf("Definitive Eval共通契約が8 Outcome x 14 Surface templateと一致しません")
	}
	return nil
}
