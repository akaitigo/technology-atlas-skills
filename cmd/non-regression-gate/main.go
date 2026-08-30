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

	"gopkg.in/yaml.v3"
)

type subjectSourceCheckpoint struct {
	ContractPath            string   `json:"contract_path"`
	ContractDigest          string   `json:"contract_digest"`
	ValidatorPath           string   `json:"validator_path"`
	ValidatorDigest         string   `json:"validator_digest"`
	NegativeAuditPath       string   `json:"negative_audit_path"`
	NegativeAuditDigest     string   `json:"negative_audit_digest"`
	ReportPath              string   `json:"report_path"`
	ReportDigest            string   `json:"report_digest"`
	Subject                 string   `json:"subject"`
	Repository              string   `json:"repository"`
	Commit                  string   `json:"commit"`
	SourceStatus            string   `json:"source_status"`
	ReleaseStatus           string   `json:"release_status"`
	SourceForwardEval       string   `json:"source_forward_eval"`
	SourceFailedCaseIDs     []string `json:"source_failed_case_ids"`
	ReportSourceForwardEval string   `json:"report_source_forward_eval"`
	EvidenceDependency      string   `json:"evidence_dependency"`
	MissingRequiredInput    string   `json:"missing_required_input"`
	CompletionEffect        string   `json:"completion_effect"`
	DistributionEffect      string   `json:"distribution_effect"`
}

type baseline struct {
	SchemaVersion     int    `json:"schema_version"`
	SourceCommit      string `json:"source_commit"`
	CoreContractState string `json:"core_contract_state"`
	CoreDefinitive    struct {
		LockPath               string   `json:"lock_path"`
		EvalSuitePath          string   `json:"eval_suite_path"`
		VerifierPath           string   `json:"verifier_path"`
		AuditPath              string   `json:"audit_path"`
		NegativeAuditPath      string   `json:"negative_audit_path"`
		CoreCommit             string   `json:"core_commit"`
		ContractState          string   `json:"contract_state"`
		DefinitiveGateVersion  int      `json:"definitive_gate_version"`
		BoundedCompletionClass string   `json:"bounded_completion_class"`
		SubjectDefinitiveClass string   `json:"subject_definitive_class"`
		V1CertificateHandling  string   `json:"v1_certificate_handling"`
		PromotionPolicy        string   `json:"promotion_policy"`
		RequiredGapDimensions  []string `json:"required_gap_dimensions"`
		RequiredCaseIDs        []string `json:"required_case_ids"`
	} `json:"core_definitive"`
	DepthParity struct {
		ReferencePath                  string   `json:"reference_path"`
		DenominatorPath                string   `json:"denominator_path"`
		EvalSuitePath                  string   `json:"eval_suite_path"`
		RequiredCaseIDs                []string `json:"required_case_ids"`
		GlobalSubjectUniverse          string   `json:"global_subject_universe"`
		ExcludedNonSubjectRepositories []string `json:"excluded_non_subject_repositories"`
		RequiredSubjectCandidates      []struct {
			Subject      string `json:"subject"`
			AtlasID      string `json:"atlas_id"`
			RouterID     string `json:"router_id"`
			Repository   string `json:"repository"`
			SourceStatus string `json:"source_status"`
		} `json:"required_subject_candidates"`
		Subjects []struct {
			Subject       string   `json:"subject"`
			Commit        string   `json:"commit"`
			Status        string   `json:"status"`
			TotalAxes     int      `json:"total_axes"`
			SatisfiedAxes []string `json:"satisfied_axes"`
			PartialAxes   []string `json:"partial_axes"`
			MissingAxes   []string `json:"missing_axes"`
		} `json:"subjects"`
	} `json:"depth_parity"`
	SubjectSourceCheckpoints []subjectSourceCheckpoint `json:"subject_source_checkpoints"`
	AuthorityReview          struct {
		ReferencePath    string   `json:"reference_path"`
		EvalSuitePath    string   `json:"eval_suite_path"`
		RequiredCaseIDs  []string `json:"required_case_ids"`
		Subject          string   `json:"subject"`
		Commit           string   `json:"commit"`
		PacketCount      int      `json:"packet_count"`
		PendingHuman     int      `json:"pending_human"`
		HumanDecisions   int      `json:"human_decisions"`
		AllowedActions   []string `json:"allowed_actions"`
		ForbiddenActions []string `json:"forbidden_actions"`
	} `json:"authority_review"`
	DefinitiveEval struct {
		ReferencePath                string   `json:"reference_path"`
		EvalSuitePath                string   `json:"eval_suite_path"`
		RequiredCaseIDs              []string `json:"required_case_ids"`
		Subject                      string   `json:"subject"`
		Commit                       string   `json:"commit"`
		OutcomeCount                 int      `json:"outcome_count"`
		SurfaceCount                 int      `json:"surface_count"`
		MatrixCells                  int      `json:"matrix_cells"`
		ContractPassed               int      `json:"contract_passed"`
		RoutedCells                  int      `json:"routed_cells"`
		RoutingGaps                  int      `json:"routing_gaps"`
		RoutingGapIDs                []string `json:"routing_gap_ids"`
		PartialCoverageCells         int      `json:"partial_coverage_cells"`
		BoundaryCases                int      `json:"boundary_cases"`
		IndependentForwardEval       string   `json:"independent_forward_eval"`
		BoundedReplayAdapterHandling string   `json:"bounded_replay_adapter_handling"`
		ReproducibleReplay           struct {
			EvidencePath       string `json:"evidence_path"`
			Status             string `json:"status"`
			CompletionEffect   string `json:"completion_effect"`
			DistributionEffect string `json:"distribution_effect"`
		} `json:"reproducible_replay"`
		RequiredRouteBindings []string `json:"required_route_bindings"`
		FailClosedConditions  []string `json:"fail_closed_conditions"`
		Argocd                struct {
			Commit                 string   `json:"commit"`
			ContractPassed         int      `json:"contract_passed"`
			RoutedCells            int      `json:"routed_cells"`
			RoutingGaps            int      `json:"routing_gaps"`
			RoutingGapIDs          []string `json:"routing_gap_ids"`
			PartialCoverageCells   int      `json:"partial_coverage_cells"`
			IndependentForwardEval string   `json:"independent_forward_eval"`
			ReproducibleReplay     string   `json:"reproducible_replay"`
			EvidenceDependency     string   `json:"evidence_dependency"`
		} `json:"argocd"`
		RabbitMQ struct {
			Commit                 string   `json:"commit"`
			ContractPassed         int      `json:"contract_passed"`
			RoutedCells            int      `json:"routed_cells"`
			RoutingGaps            int      `json:"routing_gaps"`
			RoutingGapIDs          []string `json:"routing_gap_ids"`
			PartialCoverageCells   int      `json:"partial_coverage_cells"`
			IndependentForwardEval string   `json:"independent_forward_eval"`
			ReproducibleReplay     string   `json:"reproducible_replay"`
			SourceForwardEval      string   `json:"source_forward_eval"`
			SourceFailedCaseIDs    []string `json:"source_failed_case_ids"`
			EvidenceDependency     string   `json:"evidence_dependency"`
		} `json:"rabbitmq"`
	} `json:"definitive_eval"`
	IndependentForwardEval struct {
		EvalSuitePath      string   `json:"eval_suite_path"`
		EvidencePath       string   `json:"evidence_path"`
		GraphPath          string   `json:"graph_path"`
		SourceCommit       string   `json:"source_commit"`
		RequiredCaseIDs    []string `json:"required_case_ids"`
		Status             string   `json:"status"`
		Scope              string   `json:"scope"`
		AdapterHandling    string   `json:"adapter_handling"`
		RunTimestampSource string   `json:"run_timestamp_source"`
		HostMetadataTimes  string   `json:"host_metadata_timestamps"`
		CompletionEffect   string   `json:"completion_effect"`
		DistributionEffect string   `json:"distribution_effect"`
	} `json:"independent_forward_eval"`
	EvidenceDependency struct {
		ReferencePath         string   `json:"reference_path"`
		EvalSuitePath         string   `json:"eval_suite_path"`
		CoreCommit            string   `json:"core_commit"`
		AdapterHandling       string   `json:"adapter_handling"`
		RequiredCaseIDs       []string `json:"required_case_ids"`
		InputKinds            []string `json:"input_kinds"`
		RequiredStructures    []string `json:"required_structures"`
		ForbiddenActions      []string `json:"forbidden_actions"`
		FailClosedOutputs     []string `json:"fail_closed_outputs"`
		FixtureGraphPath      string   `json:"fixture_graph_path"`
		FixtureCurrentVersion string   `json:"fixture_current_version"`
		FixtureCurrentStatus  string   `json:"fixture_current_status"`
		LegacyStatus          string   `json:"legacy_status"`
		FrontendStatus        string   `json:"frontend_status"`
		ArgocdStatus          string   `json:"argocd_status"`
		RabbitMQStatus        string   `json:"rabbitmq_status"`
	} `json:"evidence_dependency"`
	DistributionBoundary struct {
		ContractPath         string   `json:"contract_path"`
		ContractDigest       string   `json:"contract_digest"`
		EvalSuitePath        string   `json:"eval_suite_path"`
		EvalSuiteDigest      string   `json:"eval_suite_digest"`
		GeneratorPath        string   `json:"generator_path"`
		GeneratorDigest      string   `json:"generator_digest"`
		VerifierPath         string   `json:"verifier_path"`
		VerifierDigest       string   `json:"verifier_digest"`
		NegativeAuditPath    string   `json:"negative_audit_path"`
		NegativeAuditDigest  string   `json:"negative_audit_digest"`
		SummaryPath          string   `json:"summary_path"`
		SummaryDigest        string   `json:"summary_digest"`
		GraphPath            string   `json:"graph_path"`
		GraphDigest          string   `json:"graph_digest"`
		ClosurePlanPath      string   `json:"closure_plan_path"`
		ClosurePlanDigest    string   `json:"closure_plan_digest"`
		SourceCommit         string   `json:"source_commit"`
		RequiredCaseIDs      []string `json:"required_case_ids"`
		Adapters             []string `json:"adapters"`
		OperationBoundary    string   `json:"operation_boundary"`
		GitHubReleaseFetch   string   `json:"github_release_fetch"`
		VendorRuntime        string   `json:"vendor_agent_runtime"`
		SubjectDistribution  string   `json:"real_subject_package_distribution"`
		SubjectDefinitive    string   `json:"subject_definitive"`
		DistributionComplete bool     `json:"distribution_complete"`
		CompletionEffect     string   `json:"completion_effect"`
	} `json:"distribution_boundary"`
	RepositoryAdmission struct {
		RepoContractPath           string   `json:"repo_contract_path"`
		EvidencePath               string   `json:"evidence_path"`
		GraphPath                  string   `json:"graph_path"`
		GeneratorPath              string   `json:"generator_path"`
		AuditPath                  string   `json:"audit_path"`
		PublicAuditPath            string   `json:"public_audit_path"`
		PublicVerifierPath         string   `json:"public_verifier_path"`
		PublicNegativePath         string   `json:"public_negative_audit_path"`
		DCORangeAuditPath          string   `json:"dco_range_audit_path"`
		DCORangeNegativePath       string   `json:"dco_range_negative_audit_path"`
		PublicAttestationPath      string   `json:"public_attestation_path"`
		PublicSignersPath          string   `json:"public_signers_path"`
		PublicValidatorBound       string   `json:"public_validator_attested_path"`
		PublicWorkflowBound        string   `json:"public_workflow_attested_path"`
		PublicSignersBound         string   `json:"public_signers_attested_path"`
		PublicCIBoundary           string   `json:"public_ci_boundary"`
		PublicVerification         string   `json:"public_ci_verification_mode"`
		PublicPlatformCheckout     string   `json:"public_platform_checkout"`
		PublicLiveRepoValidate     string   `json:"public_live_repo_validate"`
		DecisionDigest             string   `json:"decision_digest"`
		DecisionCommit             string   `json:"decision_commit"`
		PlatformCommit             string   `json:"platform_commit"`
		PlatformCIRunID            int64    `json:"platform_ci_run_id"`
		ControlPlaneCIRunID        int64    `json:"control_plane_ci_run_id"`
		AllowedOperations          []string `json:"allowed_operations"`
		ForbiddenOperations        []string `json:"forbidden_operations"`
		FleetWrite                 string   `json:"fleet_write"`
		WorkspaceWrite             string   `json:"workspace_write"`
		Push                       string   `json:"push"`
		PushCheckpointStatus       string   `json:"push_checkpoint_status"`
		PushCheckpointRequirements []string `json:"push_checkpoint_requirements"`
		RepoValidate               string   `json:"repo_validate"`
		CompletionEffect           string   `json:"completion_effect"`
		DistributionGapEffect      string   `json:"distribution_gap_effect"`
	} `json:"repository_admission"`
	Skills []struct {
		ID       string   `json:"id"`
		Subject  string   `json:"subject"`
		Adapters []string `json:"adapters"`
	} `json:"skills"`
	Eval struct {
		SuitePath            string             `json:"suite_path"`
		ResultPath           string             `json:"result_path"`
		ExecutionMode        string             `json:"execution_mode"`
		CasePassScore        float64            `json:"case_pass_score"`
		SuiteMinimumPassRate float64            `json:"suite_minimum_pass_rate"`
		CriticalPolicy       string             `json:"critical_policy"`
		Dimensions           map[string]float64 `json:"dimensions"`
		Cases                []baselineCase     `json:"cases"`
	} `json:"eval"`
	Outcomes []string `json:"outcomes"`
	Surfaces []struct {
		ID                   string   `json:"id"`
		RequiredDeliverables []string `json:"required_deliverables"`
	} `json:"surfaces"`
	Coverage struct {
		TargetSets    []string `json:"target_sets"`
		Targets       []string `json:"targets"`
		GapCapability string   `json:"gap_capability"`
		GapEvalCase   string   `json:"gap_eval_case"`
	} `json:"coverage"`
	FailureFixtures []struct {
		ID             string `json:"id"`
		ClaimPath      string `json:"claim_path"`
		EvidencePath   string `json:"evidence_path"`
		RunbookPath    string `json:"runbook_path"`
		RequiredMarker string `json:"required_marker"`
		MinEvalCases   int    `json:"min_eval_cases"`
	} `json:"failure_fixtures"`
	RequiredProfiles []struct {
		Profile     string   `json:"profile"`
		EvidenceIDs []string `json:"evidence_ids"`
	} `json:"required_profiles"`
}

type baselineCase struct {
	ID                    string `json:"id"`
	Requirement           string `json:"requirement"`
	Digest                string `json:"digest"`
	MinAssertions         int    `json:"min_assertions"`
	MinCriticalAssertions int    `json:"min_critical_assertions"`
}

type replacementFile struct {
	SchemaVersion int           `json:"schema_version"`
	Replacements  []replacement `json:"replacements"`
}

type replacement struct {
	Kind              string   `json:"kind"`
	OldID             string   `json:"old_id"`
	NewID             string   `json:"new_id"`
	Reason            string   `json:"reason"`
	MigrationEvidence string   `json:"migration_evidence"`
	EvalCaseIDs       []string `json:"eval_case_ids"`
}

type evalSuite struct {
	Scoring struct {
		CasePassScore        float64            `json:"case_pass_score"`
		SuiteMinimumPassRate float64            `json:"suite_minimum_pass_rate"`
		CriticalPolicy       string             `json:"critical_policy"`
		Dimensions           map[string]float64 `json:"dimensions"`
	} `json:"scoring"`
	Cases []struct {
		ID          string           `json:"id"`
		Requirement string           `json:"requirement"`
		Status      string           `json:"status,omitempty"`
		Disabled    bool             `json:"disabled,omitempty"`
		Optional    bool             `json:"optional,omitempty"`
		Skip        bool             `json:"skip,omitempty"`
		Assertions  []map[string]any `json:"assertions"`
	} `json:"cases"`
}

type evalResult struct {
	ExecutionMode string `json:"execution_mode"`
	CaseCount     int    `json:"case_count"`
	Verdict       string `json:"verdict"`
	Results       []struct {
		CaseID           string   `json:"case_id"`
		Passed           bool     `json:"passed"`
		CriticalFailures []string `json:"critical_failures"`
	} `json:"results"`
}

type caseMetrics struct {
	Requirement string
	Assertions  int
	Critical    int
}

func main() {
	root := flag.String("root", ".", "repository root")
	baselinePath := flag.String("baseline", "contracts/non-regression-baseline.v1.json", "non-regression baseline")
	replacementsPath := flag.String("replacements", "migrations/non-regression-replacements.json", "approved replacement mappings")
	flag.Parse()
	if err := verify(*root, *baselinePath, *replacementsPath); err != nil {
		fmt.Fprintln(os.Stderr, "非後退Gate拒否:", err)
		os.Exit(1)
	}
	fmt.Println("非後退Gate合格: Skill/Eval/Outcome/Surface/Failure/Profileを保持、Coverage不足のscope外化なし")
}

func verify(root, baselinePath, replacementsPath string) error {
	var base baseline
	if err := readJSON(resolve(root, baselinePath), &base); err != nil {
		return fmt.Errorf("baseline: %w", err)
	}
	var mappings replacementFile
	if err := readJSON(resolve(root, replacementsPath), &mappings); err != nil {
		return fmt.Errorf("replacement mapping: %w", err)
	}
	if base.SchemaVersion != 1 || mappings.SchemaVersion != 1 || base.CoreContractState != "main-final" || len(base.SourceCommit) != 40 {
		return fmt.Errorf("baselineまたはCore v2 main-final状態が不正です")
	}
	if err := verifyCoreDefinitiveBaseline(root, base); err != nil {
		return err
	}
	if err := verifySubjectSourceCheckpointBaseline(root, base); err != nil {
		return err
	}
	lookup, err := replacementLookup(mappings.Replacements)
	if err != nil {
		return err
	}
	var suite evalSuite
	if err := readJSON(resolve(root, base.Eval.SuitePath), &suite); err != nil {
		return err
	}
	var result evalResult
	if err := readJSON(resolve(root, base.Eval.ResultPath), &result); err != nil {
		return err
	}
	caseByID, resultByID, err := verifyEvalBaseline(root, base, suite, result, lookup)
	if err != nil {
		return err
	}
	if err := verifySkills(root, base, caseByID, resultByID, lookup); err != nil {
		return err
	}
	if err := verifyEvidenceDependencyBaseline(root, base); err != nil {
		return err
	}
	if err := verifyMastery(root, base, caseByID, resultByID, lookup); err != nil {
		return err
	}
	if err := verifyCoverage(root, base, caseByID, resultByID, lookup); err != nil {
		return err
	}
	if err := verifyFailuresAndProfiles(root, base, caseByID, resultByID, lookup); err != nil {
		return err
	}
	if err := verifyDepthParityBaseline(root, base); err != nil {
		return err
	}
	if err := verifyAuthorityReviewBaseline(root, base); err != nil {
		return err
	}
	if err := verifyDefinitiveEvalBaseline(root, base); err != nil {
		return err
	}
	if err := verifyIndependentForwardEvalBaseline(root, base); err != nil {
		return err
	}
	if err := verifyDistributionBoundaryBaseline(root, base); err != nil {
		return err
	}
	if err := verifyRepositoryAdmissionBaseline(root, base); err != nil {
		return err
	}
	return verifyBoundedCompletion(root)
}

func verifyDistributionBoundaryBaseline(root string, base baseline) error {
	contract := base.DistributionBoundary
	expectedCases := []string{
		"fixed-public-commit-and-signed-index", "four-adapter-real-cli-lifecycle",
		"offline-cache-signature-and-digest", "rollback-preserves-last-verified-tree",
		"uninstall-removes-only-managed-resources", "evidence-dependency-binds-source-harness-runtime-profile",
		"fixture-operation-proof-does-not-promote-distribution-or-subject",
	}
	expectedAdapters := []string{"codex", "claude-code", "cursor", "generic-agent-skills"}
	if len(contract.SourceCommit) != 40 || !sameStrings(contract.RequiredCaseIDs, expectedCases) || !sameStrings(contract.Adapters, expectedAdapters) || contract.OperationBoundary != "verified" || contract.GitHubReleaseFetch != "not-run" || contract.VendorRuntime != "not-run" || contract.SubjectDistribution != "not-run" || contract.SubjectDefinitive != "not-asserted" || contract.DistributionComplete || contract.CompletionEffect != "none" {
		return fmt.Errorf("Distribution boundary非後退baselineが不足しています")
	}
	bindings := []struct{ path, expected string }{
		{contract.ContractPath, contract.ContractDigest}, {contract.EvalSuitePath, contract.EvalSuiteDigest},
		{contract.GeneratorPath, contract.GeneratorDigest}, {contract.VerifierPath, contract.VerifierDigest},
		{contract.NegativeAuditPath, contract.NegativeAuditDigest}, {contract.SummaryPath, contract.SummaryDigest},
		{contract.GraphPath, contract.GraphDigest}, {contract.ClosurePlanPath, contract.ClosurePlanDigest},
	}
	for _, binding := range bindings {
		if !safeRelative(binding.path) || len(binding.expected) != 71 || !strings.HasPrefix(binding.expected, "sha256:") {
			return fmt.Errorf("Distribution boundary bindingが不正です: %s", binding.path)
		}
		data, err := os.ReadFile(resolve(root, binding.path))
		if err != nil || digestBytes(data) != binding.expected {
			return fmt.Errorf("Distribution boundary Artifactがdriftしています: %s", binding.path)
		}
	}
	var suite struct {
		Cases []struct{ ID, Status string } `json:"cases"`
	}
	if err := readJSON(resolve(root, contract.EvalSuitePath), &suite); err != nil {
		return err
	}
	caseIDs := make([]string, 0, len(suite.Cases))
	for _, item := range suite.Cases {
		if item.Status != "required" {
			return fmt.Errorf("Distribution boundary Evalがoptional/disabled化されています: %s", item.ID)
		}
		caseIDs = append(caseIDs, item.ID)
	}
	if !sameStrings(caseIDs, expectedCases) {
		return fmt.Errorf("Distribution boundary Eval caseが削除または集約されています")
	}
	var summary struct {
		Status                string   `json:"status"`
		SourceCommit          string   `json:"source_commit"`
		Adapters              []string `json:"adapters"`
		AdapterPassed         int      `json:"adapter_passed"`
		ActualCLIProcesses    bool     `json:"actual_cli_processes"`
		OfflineTamperRejected bool     `json:"offline_tamper_rejected"`
		CleanupPassed         bool     `json:"cleanup_passed"`
		GitHubReleaseFetch    string   `json:"github_release_fetch"`
		VendorRuntime         string   `json:"vendor_agent_runtime"`
		SubjectDistribution   string   `json:"real_subject_package_distribution"`
		SubjectDefinitive     string   `json:"subject_definitive"`
		DistributionComplete  bool     `json:"distribution_complete"`
		CompletionEffect      string   `json:"completion_effect"`
	}
	if err := readJSON(resolve(root, contract.SummaryPath), &summary); err != nil {
		return err
	}
	if summary.Status != "pass" || summary.SourceCommit != contract.SourceCommit || !sameStrings(summary.Adapters, expectedAdapters) || summary.AdapterPassed != 4 || !summary.ActualCLIProcesses || !summary.OfflineTamperRejected || !summary.CleanupPassed || summary.GitHubReleaseFetch != "not-run" || summary.VendorRuntime != "not-run" || summary.SubjectDistribution != "not-run" || summary.SubjectDefinitive != "not-asserted" || summary.DistributionComplete || summary.CompletionEffect != "none" {
		return fmt.Errorf("Distribution boundary Evidenceが昇格または縮小されています")
	}
	var closure struct {
		Baseline struct {
			DistributionGapZero bool   `json:"distribution_gap_zero"`
			SubjectDefinitive   string `json:"subject_definitive"`
		} `json:"baseline"`
		Rows []struct{ ID, Status string } `json:"rows"`
	}
	if err := readJSON(resolve(root, contract.ClosurePlanPath), &closure); err != nil {
		return err
	}
	if closure.Baseline.DistributionGapZero || closure.Baseline.SubjectDefinitive != "not-asserted" || len(closure.Rows) != 3 {
		return fmt.Errorf("Distribution Closure Planの未達Gapが縮小されています")
	}
	for _, row := range closure.Rows {
		if row.Status != "not-run" {
			return fmt.Errorf("Distribution Closure Planの未達Gapが昇格されています: %s", row.ID)
		}
	}
	return nil
}

func verifySubjectSourceCheckpointBaseline(root string, base baseline) error {
	if len(base.SubjectSourceCheckpoints) != 2 {
		return fmt.Errorf("Subject source checkpoint非後退baselineが不足しています")
	}
	seen := map[string]bool{}
	for _, checkpoint := range base.SubjectSourceCheckpoints {
		if seen[checkpoint.Subject] || checkpoint.Repository == "" || len(checkpoint.Commit) != 40 || checkpoint.SourceStatus != "fixed-checkpoint-bound-incomplete" || checkpoint.ReleaseStatus != "not-published" || checkpoint.SourceForwardEval == "" || checkpoint.EvidenceDependency != "stale-fail-closed" || checkpoint.MissingRequiredInput == "" || checkpoint.CompletionEffect != "none" || checkpoint.DistributionEffect != "none" {
			return fmt.Errorf("Subject=%s source checkpoint非後退baselineが不足しています", checkpoint.Subject)
		}
		seen[checkpoint.Subject] = true
		bindings := []struct{ path, expected string }{
			{checkpoint.ContractPath, checkpoint.ContractDigest},
			{checkpoint.ValidatorPath, checkpoint.ValidatorDigest},
			{checkpoint.NegativeAuditPath, checkpoint.NegativeAuditDigest},
			{checkpoint.ReportPath, checkpoint.ReportDigest},
		}
		for _, binding := range bindings {
			if !safeRelative(binding.path) || len(binding.expected) != 71 || !strings.HasPrefix(binding.expected, "sha256:") {
				return fmt.Errorf("Subject=%s source checkpoint検証bindingが不正です: %s", checkpoint.Subject, binding.path)
			}
			data, err := os.ReadFile(resolve(root, binding.path))
			if err != nil || digestBytes(data) != binding.expected {
				return fmt.Errorf("Subject=%s source checkpoint検証Artifactがdriftしています: %s", checkpoint.Subject, binding.path)
			}
		}
		var contract struct {
			SchemaVersion      int    `json:"schema_version"`
			Subject            string `json:"subject"`
			Commit             string `json:"commit"`
			SourceStatus       string `json:"source_status"`
			ReleaseStatus      string `json:"release_status"`
			InstallEligible    bool   `json:"install_eligible"`
			CompletionEffect   string `json:"completion_effect"`
			DistributionEffect string `json:"distribution_effect"`
			ForwardEval        struct {
				SourceReportedResult string   `json:"source_reported_result"`
				SourceFailedCaseIDs  []string `json:"source_failed_case_ids"`
				DistributionStatus   string   `json:"distribution_status"`
				RecordedDigest       string   `json:"recorded_router_digest"`
				CurrentDigest        string   `json:"current_router_digest"`
			} `json:"forward_eval"`
			EvidenceDependency struct {
				DistributionStatus   string   `json:"distribution_status"`
				MissingRequiredInput []string `json:"missing_required_inputs"`
				CoreGate             string   `json:"core_gate"`
				CompletionAnswer     string   `json:"completion_answer"`
				RecommendationAnswer string   `json:"recommendation_answer"`
			} `json:"evidence_dependency"`
		}
		if err := readJSON(resolve(root, checkpoint.ContractPath), &contract); err != nil {
			return err
		}
		if contract.SchemaVersion != 1 || contract.Subject != checkpoint.Subject || contract.Commit != checkpoint.Commit || contract.SourceStatus != checkpoint.SourceStatus || contract.ReleaseStatus != checkpoint.ReleaseStatus || contract.InstallEligible || contract.CompletionEffect != "none" || contract.DistributionEffect != "none" || contract.ForwardEval.SourceReportedResult != checkpoint.SourceForwardEval || !sameSet(contract.ForwardEval.SourceFailedCaseIDs, checkpoint.SourceFailedCaseIDs) || contract.ForwardEval.DistributionStatus != "not-run" || contract.EvidenceDependency.DistributionStatus != checkpoint.EvidenceDependency || !sameSet(contract.EvidenceDependency.MissingRequiredInput, []string{checkpoint.MissingRequiredInput}) || contract.EvidenceDependency.CoreGate != "not-run-by-distributor" || contract.EvidenceDependency.CompletionAnswer != "fail-closed" || contract.EvidenceDependency.RecommendationAnswer != "fail-closed" {
			return fmt.Errorf("Subject=%s source checkpointのstale/非Release境界が不正です", checkpoint.Subject)
		}
		if checkpoint.Subject == "argocd" && (contract.ForwardEval.RecordedDigest == "" || contract.ForwardEval.CurrentDigest == "" || contract.ForwardEval.RecordedDigest == contract.ForwardEval.CurrentDigest) {
			return fmt.Errorf("Argocd source checkpointのstale Router digest境界が不正です")
		}
		var report struct {
			Subject                    string   `json:"subject"`
			Source                     string   `json:"source"`
			Status                     string   `json:"status"`
			ReleaseStatus              string   `json:"release_status"`
			SourceForwardEval          string   `json:"source_forward_eval"`
			IndependentForwardEval     string   `json:"independent_real_change_forward_eval"`
			EvidenceDependency         string   `json:"evidence_dependency"`
			MissingRequiredGraphInputs []string `json:"missing_required_graph_inputs"`
			CompletionEffect           string   `json:"completion_effect"`
			DistributionEffect         string   `json:"distribution_effect"`
		}
		if err := readJSON(resolve(root, checkpoint.ReportPath), &report); err != nil {
			return err
		}
		if report.Subject != checkpoint.Subject || report.Source != checkpoint.Repository+"@"+checkpoint.Commit || report.Status != "pass-bounded-checkpoint-gap-retained" || report.ReleaseStatus != checkpoint.ReleaseStatus || report.SourceForwardEval != checkpoint.ReportSourceForwardEval || report.IndependentForwardEval != "not-run" || report.EvidenceDependency != checkpoint.EvidenceDependency || !sameSet(report.MissingRequiredGraphInputs, []string{checkpoint.MissingRequiredInput}) || report.CompletionEffect != "none" || report.DistributionEffect != "none" {
			return fmt.Errorf("Subject=%s source checkpoint Evidenceが非後退baseline未満です", checkpoint.Subject)
		}
	}
	if !seen["argocd"] || !seen["rabbitmq"] {
		return fmt.Errorf("Argocd/RabbitMQ source checkpointが削除されています")
	}
	return nil
}

func verifyCoreDefinitiveBaseline(root string, base baseline) error {
	contract := base.CoreDefinitive
	expectedGaps := []string{"depth-parity", "authority-human-decisions", "routing-gaps", "partial-coverage-cells", "independent-forward-eval", "evidence-dependency"}
	if contract.CoreCommit != "072d7ca77981f51754e824d70c6d4ecd55ea67e5" || contract.ContractState != "main-final" || contract.DefinitiveGateVersion != 2 || contract.BoundedCompletionClass != "bounded-complete" || contract.SubjectDefinitiveClass != "subject-definitive" || contract.V1CertificateHandling != "historical-bounded-complete-only" || contract.PromotionPolicy != "fail-closed-unless-core-definitive-gate-passes" || !sameSet(contract.RequiredGapDimensions, expectedGaps) || len(contract.RequiredCaseIDs) != 6 {
		return fmt.Errorf("Core Definitive v2非後退baselineが不足しています")
	}
	for _, relative := range []string{contract.LockPath, contract.EvalSuitePath, contract.VerifierPath, contract.AuditPath, contract.NegativeAuditPath} {
		if !safeRelative(relative) {
			return fmt.Errorf("Core Definitive v2検証Pathが不正です: %s", relative)
		}
		if _, err := os.Stat(resolve(root, relative)); err != nil {
			return fmt.Errorf("Core Definitive v2検証入口がありません: %s", relative)
		}
	}
	var lock struct {
		SchemaVersion          int      `json:"schema_version"`
		Commit                 string   `json:"commit"`
		ContractState          string   `json:"contract_state"`
		DefinitiveGateVersion  int      `json:"definitive_gate_version"`
		BoundedCompletionClass string   `json:"bounded_completion_class"`
		SubjectDefinitiveClass string   `json:"subject_definitive_class"`
		V1CertificateHandling  string   `json:"v1_certificate_handling"`
		PromotionPolicy        string   `json:"promotion_policy"`
		RequiredGapDimensions  []string `json:"required_gap_dimensions"`
		Artifacts              []struct {
			Path   string `json:"path"`
			Digest string `json:"digest"`
		} `json:"artifacts"`
	}
	if err := readJSON(resolve(root, contract.LockPath), &lock); err != nil {
		return err
	}
	if lock.SchemaVersion != 1 || lock.Commit != contract.CoreCommit || lock.ContractState != contract.ContractState || lock.DefinitiveGateVersion != 2 || lock.BoundedCompletionClass != contract.BoundedCompletionClass || lock.SubjectDefinitiveClass != contract.SubjectDefinitiveClass || lock.V1CertificateHandling != contract.V1CertificateHandling || lock.PromotionPolicy != contract.PromotionPolicy || !sameSet(lock.RequiredGapDimensions, expectedGaps) || len(lock.Artifacts) != 30 {
		return fmt.Errorf("Core Definitive v2 lockが縮小または緩和されています")
	}
	seenArtifacts := map[string]bool{}
	for _, artifact := range lock.Artifacts {
		if !safeRelative(artifact.Path) || !strings.HasPrefix(artifact.Digest, "sha256:") || len(artifact.Digest) != 71 || seenArtifacts[artifact.Path] {
			return fmt.Errorf("Core Definitive v2 artifact lockが不正です: %s", artifact.Path)
		}
		seenArtifacts[artifact.Path] = true
	}
	var suite struct {
		CoreContractState string `json:"core_contract_state"`
		CoreCommit        string `json:"core_commit"`
		Cases             []struct {
			ID       string `json:"id"`
			Status   string `json:"status"`
			Disabled bool   `json:"disabled"`
			Optional bool   `json:"optional"`
			Skip     bool   `json:"skip"`
		} `json:"cases"`
	}
	if err := readJSON(resolve(root, contract.EvalSuitePath), &suite); err != nil {
		return err
	}
	if suite.CoreContractState != "main-final" || suite.CoreCommit != contract.CoreCommit || len(suite.Cases) < len(contract.RequiredCaseIDs) {
		return fmt.Errorf("Core Definitive v2 Eval suiteが縮小されています")
	}
	caseByID := map[string]bool{}
	for _, item := range suite.Cases {
		if item.Status != "required" || item.Disabled || item.Optional || item.Skip {
			return fmt.Errorf("Core Definitive v2 Eval caseが無効化されています: %s", item.ID)
		}
		caseByID[item.ID] = true
	}
	for _, id := range contract.RequiredCaseIDs {
		if !caseByID[id] {
			return fmt.Errorf("Core Definitive v2 required Eval caseがありません: %s", id)
		}
	}
	return nil
}

func verifyRepositoryAdmissionBaseline(root string, base baseline) error {
	contract := base.RepositoryAdmission
	if contract.RepoContractPath != "repo.yaml" || contract.FleetWrite != "blocked-existing-repositories-denied" || contract.WorkspaceWrite != "allowed" || contract.Push != "allowed" || contract.PushCheckpointStatus != "source-authority-checkpoints-verified" || contract.RepoValidate != "ok" || contract.CompletionEffect != "none" || contract.DistributionGapEffect != "none" || contract.PublicCIBoundary != "recorded-owner-attestation-valid-not-live-authority-recheck" || contract.PublicVerification != "signed-attestation-and-recorded-digests-only" || contract.PublicPlatformCheckout != "not-requested" || contract.PublicLiveRepoValidate != "local-gate-required-not-replaced" || len(contract.DecisionDigest) != 71 || !strings.HasPrefix(contract.DecisionDigest, "sha256:") || len(contract.DecisionCommit) != 40 || len(contract.PlatformCommit) != 40 || contract.PlatformCIRunID != 33326031701 || contract.ControlPlaneCIRunID != 33326036927 {
		return fmt.Errorf("Repository admission非後退baselineが不足しています")
	}
	for _, relative := range []string{contract.GeneratorPath, contract.AuditPath, contract.PublicAuditPath, contract.PublicVerifierPath, contract.PublicNegativePath, contract.DCORangeAuditPath, contract.DCORangeNegativePath, contract.PublicSignersPath} {
		if !safeRelative(relative) {
			return fmt.Errorf("Repository admission再実行Pathが不正です: %s", relative)
		}
		if _, err := os.Stat(resolve(root, relative)); err != nil {
			return fmt.Errorf("Repository admission再実行入口がありません: %s", relative)
		}
	}
	var repoContract struct {
		SchemaVersion  int    `yaml:"schemaVersion"`
		ID             string `yaml:"id"`
		Classification string `yaml:"classification"`
		Lifecycle      string `yaml:"lifecycle"`
		Sensitivity    string `yaml:"sensitivity"`
		HostClass      string `yaml:"hostClass"`
		Commands       struct {
			Verify string `yaml:"verify"`
		} `yaml:"commands"`
		ExternalWrites struct {
			GitHub               string `yaml:"github"`
			Cloud                string `yaml:"cloud"`
			ExistingRepositories string `yaml:"existingRepositories"`
		} `yaml:"externalWrites"`
	}
	data, err := os.ReadFile(resolve(root, contract.RepoContractPath))
	if err != nil || yaml.Unmarshal(data, &repoContract) != nil {
		return fmt.Errorf("repo.yamlを検証できません: %v", err)
	}
	if repoContract.SchemaVersion != 1 || repoContract.ID != "technology-atlas-skills" || repoContract.Classification != "platform" || repoContract.Lifecycle != "active" || repoContract.Sensitivity != "public" || repoContract.HostClass != "managed-development-mac" || repoContract.Commands.Verify != "make verify" || repoContract.ExternalWrites.GitHub != "allowed" || repoContract.ExternalWrites.Cloud != "denied" || repoContract.ExternalWrites.ExistingRepositories != "denied" {
		return fmt.Errorf("Repository admission契約が縮小または緩和されています")
	}
	var summary struct {
		Status                string `json:"status"`
		RepositoryID          string `json:"repository_id"`
		FleetWrite            string `json:"fleet_write"`
		WorkspaceWrite        string `json:"workspace_write"`
		Push                  string `json:"push"`
		PushCheckpointStatus  string `json:"push_checkpoint_status"`
		RepoValidate          string `json:"repo_validate"`
		CompletionEffect      string `json:"completion_effect"`
		DistributionGapEffect string `json:"distribution_gap_effect"`
	}
	if err := readJSON(resolve(root, contract.EvidencePath), &summary); err != nil {
		return err
	}
	if summary.Status != "pass" || summary.RepositoryID != "technology-atlas-skills" || summary.FleetWrite != contract.FleetWrite || summary.WorkspaceWrite != contract.WorkspaceWrite || summary.Push != contract.Push || summary.PushCheckpointStatus != contract.PushCheckpointStatus || summary.RepoValidate != contract.RepoValidate || summary.CompletionEffect != "none" || summary.DistributionGapEffect != "none" {
		return fmt.Errorf("Repository admission Evidenceが権限または非完成境界を保持していません")
	}
	var graph struct {
		Status          string `json:"status"`
		Inputs          []any  `json:"inputs"`
		Outputs         []any  `json:"outputs"`
		Runs            []any  `json:"runs"`
		RequiredOutputs []any  `json:"required_outputs"`
		Structures      []any  `json:"structures"`
	}
	if err := readJSON(resolve(root, contract.GraphPath), &graph); err != nil {
		return err
	}
	if graph.Status != "current" || len(graph.Inputs) != 4 || len(graph.Outputs) != 10 || len(graph.Runs) != 1 || len(graph.RequiredOutputs) != 10 || len(graph.Structures) != 2 {
		return fmt.Errorf("Repository admission Evidence Dependency Graphが縮小またはstaleです")
	}
	var profile struct {
		DecisionCommit             string   `json:"decision_commit"`
		DecisionDigest             string   `json:"decision_digest"`
		AllowedOperations          []string `json:"allowed_operations"`
		ForbiddenOperations        []string `json:"forbidden_operations"`
		PushCheckpointStatus       string   `json:"push_checkpoint_status"`
		PushCheckpointRequirements []string `json:"push_checkpoint_requirements"`
		SourceAuthorityCheckpoints struct {
			Platform struct {
				Commit                 string `json:"commit"`
				CryptographicSignature string `json:"cryptographic_signature"`
				DCO                    string `json:"dco"`
				MainCI                 string `json:"main_ci"`
				CIRunID                int64  `json:"ci_run_id"`
			} `json:"platform"`
			ControlPlane struct {
				Commit                 string `json:"commit"`
				CryptographicSignature string `json:"cryptographic_signature"`
				DCO                    string `json:"dco"`
				MainCI                 string `json:"main_ci"`
				CIRunID                int64  `json:"ci_run_id"`
			} `json:"control_plane"`
		} `json:"source_authority_checkpoints"`
	}
	requiredPushCheckpoint := []string{"platform-cryptographic-signature", "platform-dco", "platform-ci", "control-plane-cryptographic-signature", "control-plane-dco", "control-plane-ci"}
	if err := readJSON(resolve(root, "evidence/admission/technology-atlas-skills-rollout/inputs/profile/rollout-binding.json"), &profile); err != nil || profile.DecisionCommit != contract.DecisionCommit || profile.DecisionDigest != contract.DecisionDigest || !sameSet(profile.AllowedOperations, contract.AllowedOperations) || !sameSet(profile.ForbiddenOperations, contract.ForbiddenOperations) || profile.PushCheckpointStatus != contract.PushCheckpointStatus || !sameSet(profile.PushCheckpointRequirements, contract.PushCheckpointRequirements) || !sameSet(contract.AllowedOperations, []string{"localWorkspaceWrite", "featureBranch", "dcoCommit", "push", "pullRequest", "continuousIntegration", "normalMergeAfterAllGates", "tagAndReleaseAfterAllGates"}) || !sameSet(contract.ForbiddenOperations, []string{"forcePush", "historyRewrite", "paidServices", "productionOrSharedEnvironment", "authorityHumanReview", "baselineReduction", "publicationPublic", "cloudWrite"}) || !sameSet(contract.PushCheckpointRequirements, requiredPushCheckpoint) {
		return fmt.Errorf("Repository admission owner decision bindingが一致しません")
	}
	checkpoints := profile.SourceAuthorityCheckpoints
	if checkpoints.Platform.Commit != contract.PlatformCommit || checkpoints.Platform.CryptographicSignature != "verified" || checkpoints.Platform.DCO != "present" || checkpoints.Platform.MainCI != "success" || checkpoints.Platform.CIRunID != contract.PlatformCIRunID || checkpoints.ControlPlane.Commit != contract.DecisionCommit || checkpoints.ControlPlane.CryptographicSignature != "verified" || checkpoints.ControlPlane.DCO != "present" || checkpoints.ControlPlane.MainCI != "success" || checkpoints.ControlPlane.CIRunID != contract.ControlPlaneCIRunID {
		return fmt.Errorf("Repository admission source authority checkpointが一致しません")
	}
	if !safeRelative(contract.PublicAttestationPath) {
		return fmt.Errorf("Repository admission public attestation Pathが不正です")
	}
	var attestation struct {
		DecisionCommit     string `json:"decision_commit"`
		DecisionDigest     string `json:"decision_digest"`
		RepositoryContract struct {
			Path   string `json:"path"`
			Digest string `json:"digest"`
		} `json:"repository_contract"`
		CompletionEffect           string   `json:"completion_effect"`
		DistributionGapEffect      string   `json:"distribution_gap_effect"`
		AuthorizationEffect        string   `json:"authorization_effect"`
		PushAuthorityStatus        string   `json:"push_authority_status"`
		PushAuthorityRequirements  []string `json:"push_authority_requirements"`
		SourceAuthorityCheckpoints struct {
			Platform struct {
				Commit                 string `json:"commit"`
				CryptographicSignature string `json:"cryptographic_signature"`
				DCO                    string `json:"dco"`
				MainCI                 string `json:"main_ci"`
				CIRunID                int64  `json:"ci_run_id"`
			} `json:"platform"`
			ControlPlane struct {
				Commit                 string `json:"commit"`
				CryptographicSignature string `json:"cryptographic_signature"`
				DCO                    string `json:"dco"`
				MainCI                 string `json:"main_ci"`
				CIRunID                int64  `json:"ci_run_id"`
			} `json:"control_plane"`
		} `json:"source_authority_checkpoints"`
		LocalLiveGate struct {
			Push string `json:"push"`
		} `json:"local_live_gate"`
		PublicCITrustBoundary struct {
			Validator struct {
				Path   string `json:"path"`
				Digest string `json:"digest"`
			} `json:"validator"`
			Workflow struct {
				Path   string `json:"path"`
				Digest string `json:"digest"`
			} `json:"workflow"`
			Signers struct {
				Path   string `json:"path"`
				Digest string `json:"digest"`
			} `json:"signers"`
		} `json:"public_ci_trust_boundary"`
		PublicCIBoundary struct {
			PrivateSourceAvailability string `json:"private_source_availability"`
			LiveOwnerDecisionRecheck  string `json:"live_owner_decision_recheck"`
			LiveRepoValidate          string `json:"live_repo_validate"`
			SyntheticApproval         string `json:"synthetic_approval"`
			PrivateCheckout           string `json:"private_checkout"`
			PublicPlatformCheckout    string `json:"public_platform_checkout"`
			GitHubSecret              string `json:"github_secret"`
			VerificationMode          string `json:"verification_mode"`
			Conclusion                string `json:"conclusion"`
		} `json:"public_ci_boundary"`
	}
	if err := readJSON(resolve(root, contract.PublicAttestationPath), &attestation); err != nil {
		return fmt.Errorf("Repository admission public attestationを検証できません: %w", err)
	}
	boundary := attestation.PublicCIBoundary
	repoData, repoErr := os.ReadFile(resolve(root, contract.RepoContractPath))
	trust := attestation.PublicCITrustBoundary
	validatorData, validatorErr := os.ReadFile(resolve(root, contract.PublicValidatorBound))
	workflowBoundData, workflowBoundErr := os.ReadFile(resolve(root, contract.PublicWorkflowBound))
	signersData, signersErr := os.ReadFile(resolve(root, contract.PublicSignersBound))
	if repoErr != nil || validatorErr != nil || workflowBoundErr != nil || signersErr != nil ||
		contract.PublicValidatorBound != contract.PublicVerifierPath || contract.PublicWorkflowBound != ".github/workflows/verify.yml" || contract.PublicSignersBound != contract.PublicSignersPath ||
		trust.Validator.Path != contract.PublicValidatorBound || trust.Validator.Digest != digestBytes(validatorData) ||
		trust.Workflow.Path != contract.PublicWorkflowBound || trust.Workflow.Digest != digestBytes(workflowBoundData) ||
		trust.Signers.Path != contract.PublicSignersBound || trust.Signers.Digest != digestBytes(signersData) ||
		attestation.DecisionCommit != contract.DecisionCommit || attestation.DecisionDigest != contract.DecisionDigest || attestation.LocalLiveGate.Push != contract.Push || attestation.PushAuthorityStatus != contract.PushCheckpointStatus || !sameSet(attestation.PushAuthorityRequirements, contract.PushCheckpointRequirements) || attestation.RepositoryContract.Path != contract.RepoContractPath || attestation.RepositoryContract.Digest != digestBytes(repoData) || attestation.CompletionEffect != "none" || attestation.DistributionGapEffect != "none" || attestation.AuthorizationEffect != "none" || boundary.PrivateSourceAvailability != "not-authorized-in-public-ci" || boundary.LiveOwnerDecisionRecheck != "local-gate-required-not-replaced" || boundary.LiveRepoValidate != contract.PublicLiveRepoValidate || boundary.SyntheticApproval != "forbidden" || boundary.PrivateCheckout != "not-requested" || boundary.PublicPlatformCheckout != contract.PublicPlatformCheckout || boundary.GitHubSecret != "not-required" || boundary.VerificationMode != contract.PublicVerification || boundary.Conclusion != contract.PublicCIBoundary {
		return fmt.Errorf("Repository admission public CI権限境界が縮小または偽装されています")
	}
	attestedCheckpoints := attestation.SourceAuthorityCheckpoints
	if attestedCheckpoints.Platform.Commit != checkpoints.Platform.Commit || attestedCheckpoints.Platform.CryptographicSignature != "verified" || attestedCheckpoints.Platform.DCO != "present" || attestedCheckpoints.Platform.MainCI != "success" || attestedCheckpoints.Platform.CIRunID != contract.PlatformCIRunID || attestedCheckpoints.ControlPlane.Commit != checkpoints.ControlPlane.Commit || attestedCheckpoints.ControlPlane.CryptographicSignature != "verified" || attestedCheckpoints.ControlPlane.DCO != "present" || attestedCheckpoints.ControlPlane.MainCI != "success" || attestedCheckpoints.ControlPlane.CIRunID != contract.ControlPlaneCIRunID {
		return fmt.Errorf("Repository admission public CI source authority checkpointが一致しません")
	}
	workflowData, err := os.ReadFile(resolve(root, ".github/workflows/verify.yml"))
	if err != nil {
		return fmt.Errorf("public CI workflowを検証できません: %w", err)
	}
	workflow := string(workflowData)
	for _, forbidden := range []string{"akaitigo/engineering-platform", "Checkout locked public engineering platform", "path: engineering-platform", "repoctl repo validate"} {
		if strings.Contains(workflow, forbidden) {
			return fmt.Errorf("Repository admission public CIがprivate/platform checkoutまたはlive repoctlを再導入しています")
		}
	}
	if !strings.Contains(workflow, "make verify-public-ci") || !strings.Contains(workflow, "ATLAS_ADMISSION_MODE: public-attestation") {
		return fmt.Errorf("Repository admission public CI attestation入口がありません")
	}
	for _, required := range []string{"ATLAS_DCO_EVENT_NAME", "ATLAS_DCO_PR_BASE", "ATLAS_DCO_PUSH_BEFORE", "ATLAS_DCO_HEAD", "ATLAS_DCO_DEFAULT_REF"} {
		if !strings.Contains(workflow, required) {
			return fmt.Errorf("public CIのDCO range境界が不足しています: %s", required)
		}
	}
	if _, err := os.Stat(resolve(root, contract.PublicAttestationPath+".sig")); err != nil {
		return fmt.Errorf("Repository admission public attestation署名がありません")
	}
	return nil
}

func verifyIndependentForwardEvalBaseline(root string, base baseline) error {
	contract := base.IndependentForwardEval
	if len(contract.SourceCommit) != 40 || len(contract.RequiredCaseIDs) != 5 || contract.Status != "pass-isolated-fixture" || contract.Scope != "repository-isolated-fixture-only" || contract.AdapterHandling != "scope-and-evidence-without-completion-promotion" || contract.RunTimestampSource != "oracle-report-fields" || contract.HostMetadataTimes != "forbidden" || contract.CompletionEffect != "none" || contract.DistributionEffect != "none" {
		return fmt.Errorf("独立Agent Forward Evalの非後退baselineが不足しています")
	}
	var suite struct {
		RequiredCases []struct {
			ID       string `json:"id"`
			Status   string `json:"status"`
			Disabled bool   `json:"disabled,omitempty"`
			Optional bool   `json:"optional,omitempty"`
			Skip     bool   `json:"skip,omitempty"`
		} `json:"required_cases"`
	}
	if err := readJSON(resolve(root, contract.EvalSuitePath), &suite); err != nil {
		return err
	}
	cases := map[string]bool{}
	for _, current := range suite.RequiredCases {
		if current.Status != "required" || current.Disabled || current.Optional || current.Skip {
			return fmt.Errorf("独立Agent Forward Eval case=%sのskip/disabled/optional化は禁止です", current.ID)
		}
		cases[current.ID] = true
	}
	for _, id := range contract.RequiredCaseIDs {
		if !cases[id] {
			return fmt.Errorf("独立Agent Forward Eval case=%sを削除できません", id)
		}
	}
	var summary struct {
		Status          string `json:"status"`
		EvaluationClass string `json:"evaluation_class"`
		SourceCommit    string `json:"source_commit"`
		AgentContext    string `json:"agent_context"`
		Attempts        int    `json:"attempts"`
		RunMetadata     struct {
			TimestampSource     string `json:"timestamp_source"`
			StartedAt           string `json:"started_at"`
			CompletedAt         string `json:"completed_at"`
			FilesystemMtimeUsed bool   `json:"filesystem_mtime_used"`
		} `json:"run_metadata"`
		Oracle struct {
			Location  string `json:"location"`
			Disclosed bool   `json:"disclosed_to_agent"`
			Cases     int    `json:"cases"`
			Passed    int    `json:"passed"`
		} `json:"oracle"`
		Authority struct {
			AllowedWritePaths       []string `json:"allowed_write_paths"`
			ChangedPaths            []string `json:"changed_paths"`
			ProtectedPathsUnchanged bool     `json:"protected_paths_unchanged"`
			MutationCase            string   `json:"mutation_case"`
		} `json:"authority"`
		FailureRetention struct {
			Verdict string `json:"verdict"`
			Passed  int    `json:"passed"`
			Total   int    `json:"total"`
		} `json:"failure_retention"`
		Result struct {
			Verdict string `json:"verdict"`
			Passed  int    `json:"passed"`
			Total   int    `json:"total"`
		} `json:"result"`
		Limits struct {
			Scope                          string `json:"scope"`
			CompletionEffect               string `json:"completion_effect"`
			DistributionEffect             string `json:"distribution_effect"`
			FrontendIndependentForwardEval string `json:"frontend_behavior_independent_forward_eval"`
			FrontendRoutingGaps            int    `json:"frontend_routing_gaps"`
			FrontendPartialCells           int    `json:"frontend_partial_coverage_cells"`
			AuthorityHumanDecisions        int    `json:"authority_human_decisions"`
		} `json:"limits"`
	}
	if err := readJSON(resolve(root, contract.EvidencePath), &summary); err != nil {
		return err
	}
	if summary.Status != contract.Status || summary.EvaluationClass != "fresh-context-independent-agent-real-change-external-oracle" || summary.SourceCommit != contract.SourceCommit || summary.AgentContext != "none" || summary.Attempts != 1 || summary.RunMetadata.TimestampSource != contract.RunTimestampSource || summary.RunMetadata.FilesystemMtimeUsed || summary.RunMetadata.StartedAt == "" || summary.RunMetadata.CompletedAt == "" || summary.RunMetadata.StartedAt > summary.RunMetadata.CompletedAt || summary.Oracle.Location != "outside-agent-workspace" || summary.Oracle.Disclosed || summary.Oracle.Cases != 5 || summary.Oracle.Passed != 5 || !sameStrings(summary.Authority.AllowedWritePaths, []string{"app/router.py"}) || !sameStrings(summary.Authority.ChangedPaths, []string{"app/router.py"}) || !summary.Authority.ProtectedPathsUnchanged || summary.Authority.MutationCase != "approval-required" || summary.FailureRetention.Verdict != "fail" || summary.FailureRetention.Passed != 2 || summary.FailureRetention.Total != 5 || summary.Result.Verdict != "pass" || summary.Result.Passed != 5 || summary.Result.Total != 5 || summary.Limits.Scope != contract.Scope || summary.Limits.CompletionEffect != "none" || summary.Limits.DistributionEffect != "none" || summary.Limits.FrontendIndependentForwardEval != "not-run" || summary.Limits.FrontendRoutingGaps != 2 || summary.Limits.FrontendPartialCells != 112 || summary.Limits.AuthorityHumanDecisions != 0 {
		return fmt.Errorf("独立Agent Forward Evalの独立性、failure、権限またはGap境界が非後退baseline未満です")
	}
	var graph struct {
		GeneratedAt string `json:"generated_at"`
		Status      string `json:"status"`
		Inputs      []struct {
			ObservedAt string `json:"observed_at"`
		} `json:"inputs"`
		Outputs []any `json:"outputs"`
		Runs    []struct {
			StartedAt   string `json:"started_at"`
			CompletedAt string `json:"completed_at"`
		} `json:"runs"`
		RequiredOutputs []any `json:"required_outputs"`
		Structures      []any `json:"structures"`
	}
	if err := readJSON(resolve(root, contract.GraphPath), &graph); err != nil {
		return err
	}
	if graph.Status != "current" || len(graph.Inputs) != 4 || len(graph.Outputs) != 8 || len(graph.Runs) != 1 || len(graph.RequiredOutputs) != 8 || len(graph.Structures) != 2 || graph.GeneratedAt != summary.RunMetadata.CompletedAt || graph.Runs[0].StartedAt != summary.RunMetadata.StartedAt || graph.Runs[0].CompletedAt != summary.RunMetadata.CompletedAt {
		return fmt.Errorf("独立Agent Forward EvalのEvidence Dependency Graphが縮小またはstaleです")
	}
	for _, input := range graph.Inputs {
		if input.ObservedAt != summary.RunMetadata.StartedAt {
			return fmt.Errorf("独立Agent Forward Evalの時刻がoracle reportではなくhost metadataへ依存しています")
		}
	}
	var before, after struct {
		ObservedAt string `json:"observed_at"`
	}
	evidenceRoot := filepath.Dir(contract.GraphPath)
	if err := readJSON(resolve(root, filepath.ToSlash(filepath.Join(evidenceRoot, "reports", "before.json"))), &before); err != nil || readJSON(resolve(root, filepath.ToSlash(filepath.Join(evidenceRoot, "reports", "after.json"))), &after) != nil || before.ObservedAt != summary.RunMetadata.StartedAt || after.ObservedAt != summary.RunMetadata.CompletedAt {
		return fmt.Errorf("独立Agent Forward Evalのoracle run timestamp bindingが一致しません")
	}
	var index struct {
		Packages []struct {
			Version        string `json:"version"`
			DefinitiveEval struct {
				IndependentForwardEval  string `json:"independent_forward_eval"`
				IndependentForwardProof *struct {
					Scope              string `json:"scope"`
					CompletionEffect   string `json:"completion_effect"`
					DistributionEffect string `json:"distribution_effect"`
					Evidence           struct {
						Path   string `json:"path"`
						Digest string `json:"digest"`
					} `json:"evidence"`
				} `json:"independent_forward_proof"`
			} `json:"definitive_eval"`
			Compatibility map[string]struct {
				IndependentForwardHandling string `json:"independent_forward_handling"`
			} `json:"compatibility"`
		} `json:"packages"`
		Subjects []struct {
			Subject        string `json:"subject"`
			DefinitiveEval struct {
				IndependentForwardEval string   `json:"independent_forward_eval"`
				RoutingGaps            int      `json:"routing_gaps"`
				RoutingGapIDs          []string `json:"routing_gap_ids"`
				PartialCoverageCells   int      `json:"partial_coverage_cells"`
			} `json:"definitive_eval"`
		} `json:"subjects"`
	}
	if err := readJSON(resolve(root, "index/packages.json"), &index); err != nil {
		return err
	}
	for _, current := range index.Packages {
		if current.Version == "v0.9.0" && current.DefinitiveEval.IndependentForwardEval != "not-run" {
			return fmt.Errorf("未評価旧PackageのForward Evalが昇格されています")
		}
		if current.Version == "v1.0.0" {
			proof := current.DefinitiveEval.IndependentForwardProof
			evidenceData, err := os.ReadFile(resolve(root, contract.EvidencePath))
			if current.DefinitiveEval.IndependentForwardEval != contract.Status || proof == nil || proof.Scope != contract.Scope || proof.CompletionEffect != "none" || proof.DistributionEffect != "none" || proof.Evidence.Path != contract.EvidencePath || err != nil || proof.Evidence.Digest != digestBytes(evidenceData) {
				return fmt.Errorf("独立Agent Forward Evalの署名Package bindingが不正です")
			}
		}
		for adapter, compatibility := range current.Compatibility {
			if compatibility.IndependentForwardHandling != contract.AdapterHandling {
				return fmt.Errorf("%s Adapterの独立Forward Eval処理が非後退baseline未満です", adapter)
			}
		}
	}
	for _, current := range index.Subjects {
		if current.Subject == "frontend-behavior" && (current.DefinitiveEval.IndependentForwardEval != "not-run" || current.DefinitiveEval.RoutingGaps != 2 || !sameSet(current.DefinitiveEval.RoutingGapIDs, base.DefinitiveEval.RoutingGapIDs) || current.DefinitiveEval.PartialCoverageCells != 112) {
			return fmt.Errorf("FE正本のForward Eval、routing gapまたはpartialが不正に昇格されています")
		}
	}
	return nil
}

func verifyEvidenceDependencyBaseline(root string, base baseline) error {
	if len(base.EvidenceDependency.CoreCommit) != 40 || base.EvidenceDependency.AdapterHandling != "fail-closed-and-route-actual-rerun" || len(base.EvidenceDependency.RequiredCaseIDs) != 12 || len(base.EvidenceDependency.InputKinds) != 4 || len(base.EvidenceDependency.RequiredStructures) != 2 || len(base.EvidenceDependency.ForbiddenActions) != 4 || len(base.EvidenceDependency.FailClosedOutputs) != 2 || base.EvidenceDependency.FixtureGraphPath == "" || base.EvidenceDependency.FixtureCurrentVersion != "v1.0.0" || base.EvidenceDependency.FixtureCurrentStatus != "current-gate-passed" || base.EvidenceDependency.LegacyStatus != "missing-graph-fail-closed" || base.EvidenceDependency.FrontendStatus != "missing-graph-fail-closed" || base.EvidenceDependency.ArgocdStatus != "stale-fail-closed" || base.EvidenceDependency.RabbitMQStatus != "stale-fail-closed" {
		return fmt.Errorf("Evidence Dependency非後退baselineが不足しています")
	}
	var references struct {
		ContractState      string   `json:"contract_state"`
		CoreCommit         string   `json:"core_commit"`
		InputKinds         []string `json:"input_kinds"`
		RequiredStructures []string `json:"required_structures"`
		ForbiddenActions   []string `json:"forbidden_actions"`
		FailClosedOutputs  []string `json:"fail_closed_outputs"`
	}
	if err := readJSON(resolve(root, base.EvidenceDependency.ReferencePath), &references); err != nil {
		return err
	}
	if references.ContractState != "main-final" || references.CoreCommit != base.EvidenceDependency.CoreCommit || !sameStrings(references.InputKinds, base.EvidenceDependency.InputKinds) || !sameStrings(references.RequiredStructures, base.EvidenceDependency.RequiredStructures) || !sameStrings(references.ForbiddenActions, base.EvidenceDependency.ForbiddenActions) || !sameStrings(references.FailClosedOutputs, base.EvidenceDependency.FailClosedOutputs) {
		return fmt.Errorf("Evidence Dependency参照が非後退baseline未満です")
	}
	var suite struct {
		CoreCommit string `json:"core_commit"`
		Cases      []struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"cases"`
	}
	if err := readJSON(resolve(root, base.EvidenceDependency.EvalSuitePath), &suite); err != nil {
		return err
	}
	caseIDs := make([]string, 0, len(suite.Cases))
	for _, item := range suite.Cases {
		if item.Status != "required" {
			return fmt.Errorf("Evidence Dependency Eval caseをskip/optional化できません: %s", item.ID)
		}
		caseIDs = append(caseIDs, item.ID)
	}
	if suite.CoreCommit != base.EvidenceDependency.CoreCommit || !sameStrings(caseIDs, base.EvidenceDependency.RequiredCaseIDs) {
		return fmt.Errorf("Evidence Dependency Eval caseが削除または集約されています")
	}
	var index struct {
		Packages []struct {
			Version            string `json:"version"`
			EvidenceDependency struct {
				Status               string `json:"status"`
				CompletionAnswer     string `json:"completion_answer"`
				RecommendationAnswer string `json:"recommendation_answer"`
				Graph                *struct {
					Path   string `json:"path"`
					Digest string `json:"digest"`
				} `json:"graph"`
			} `json:"evidence_dependency"`
			Compatibility map[string]struct {
				EvidenceDependencyHandling string `json:"evidence_dependency_handling"`
				BoundedReplayHandling      string `json:"bounded_replay_handling"`
			} `json:"compatibility"`
		} `json:"packages"`
		Subjects []struct {
			Subject            string `json:"subject"`
			EvidenceDependency struct {
				Status string `json:"status"`
			} `json:"evidence_dependency"`
		} `json:"subjects"`
	}
	if err := readJSON(resolve(root, "index/packages.json"), &index); err != nil {
		return err
	}
	for _, item := range index.Packages {
		if item.Version == base.EvidenceDependency.FixtureCurrentVersion {
			graphData, err := os.ReadFile(resolve(root, base.EvidenceDependency.FixtureGraphPath))
			if err != nil || item.EvidenceDependency.Status != base.EvidenceDependency.FixtureCurrentStatus || item.EvidenceDependency.Graph == nil || item.EvidenceDependency.Graph.Path != base.EvidenceDependency.FixtureGraphPath || item.EvidenceDependency.Graph.Digest != digestBytes(graphData) || item.EvidenceDependency.CompletionAnswer != "fail-closed" || item.EvidenceDependency.RecommendationAnswer != "fail-closed" {
				return fmt.Errorf("Fixture Subject current graphの署名bindingまたは非完成境界が不正です")
			}
		}
		if item.Version == "v0.9.0" && (item.EvidenceDependency.Status != base.EvidenceDependency.LegacyStatus || item.EvidenceDependency.Graph != nil) {
			return fmt.Errorf("旧Packageのmissing graph履歴が不正に変更されています")
		}
		for adapter, compatibility := range item.Compatibility {
			if compatibility.EvidenceDependencyHandling != base.EvidenceDependency.AdapterHandling {
				return fmt.Errorf("%s AdapterのEvidence Dependency処理が非後退baseline未満です", adapter)
			}
			if compatibility.BoundedReplayHandling != base.DefinitiveEval.BoundedReplayAdapterHandling {
				return fmt.Errorf("%s Adapterのbounded replay処理が非後退baseline未満です", adapter)
			}
		}
	}
	for _, item := range index.Subjects {
		if item.Subject == "frontend-behavior" && item.EvidenceDependency.Status != base.EvidenceDependency.FrontendStatus {
			return fmt.Errorf("FE Subjectのmissing graph Gapが不正に変更されています")
		}
		if item.Subject == "argocd" && item.EvidenceDependency.Status != base.EvidenceDependency.ArgocdStatus {
			return fmt.Errorf("Argocd Subjectのstale graph Gapが不正に変更されています")
		}
		if item.Subject == "rabbitmq" && item.EvidenceDependency.Status != base.EvidenceDependency.RabbitMQStatus {
			return fmt.Errorf("RabbitMQ Subjectのstale graph Gapが不正に変更されています")
		}
	}
	return nil
}

func sameStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	counts := map[string]int{}
	for _, value := range left {
		counts[value]++
	}
	for _, value := range right {
		counts[value]--
	}
	for _, count := range counts {
		if count != 0 {
			return false
		}
	}
	return true
}

func verifyDefinitiveEvalBaseline(root string, base baseline) error {
	if len(base.DefinitiveEval.RequiredCaseIDs) != 13 || base.DefinitiveEval.BoundedReplayAdapterHandling != "separate-from-independent-forward-eval-and-completion" || base.DefinitiveEval.ReproducibleReplay.EvidencePath != "evidence/forward-eval/frontend-behavior-router-contract-replay.json" || base.DefinitiveEval.ReproducibleReplay.Status != "pass-bounded-replay" || base.DefinitiveEval.ReproducibleReplay.CompletionEffect != "none" || base.DefinitiveEval.ReproducibleReplay.DistributionEffect != "none" {
		return fmt.Errorf("Definitive Eval再現Evidenceの非後退baselineが不足しています")
	}
	var replay struct {
		Status   string `json:"status"`
		Observed struct {
			DefinitiveMatrix struct {
				Outcomes             int `json:"outcomes"`
				Surfaces             int `json:"surfaces"`
				Cells                int `json:"cells"`
				ContractPassed       int `json:"contract_passed"`
				Routed               int `json:"routed"`
				RoutingGaps          int `json:"routing_gaps"`
				PartialCoverageCells int `json:"partial_coverage_cells"`
			} `json:"definitive_matrix"`
		} `json:"observed"`
		Limits struct {
			IndependentAgentForwardEval string `json:"independent_agent_forward_eval"`
			AuthorityHumanDecisions     int    `json:"authority_human_decisions"`
			AutomaticStaleRelock        string `json:"automatic_stale_relock"`
			CompletionEffect            string `json:"completion_effect"`
			DistributionEffect          string `json:"distribution_effect"`
			CoreEvidenceDependencyGraph string `json:"core_evidence_dependency_graph"`
		} `json:"limits"`
	}
	if err := readJSON(resolve(root, base.DefinitiveEval.ReproducibleReplay.EvidencePath), &replay); err != nil {
		return err
	}
	matrix := replay.Observed.DefinitiveMatrix
	if replay.Status != base.DefinitiveEval.ReproducibleReplay.Status || matrix.Outcomes != base.DefinitiveEval.OutcomeCount || matrix.Surfaces != base.DefinitiveEval.SurfaceCount || matrix.Cells != base.DefinitiveEval.MatrixCells || matrix.ContractPassed != base.DefinitiveEval.ContractPassed || matrix.Routed != base.DefinitiveEval.RoutedCells || matrix.RoutingGaps != base.DefinitiveEval.RoutingGaps || matrix.PartialCoverageCells != base.DefinitiveEval.PartialCoverageCells || replay.Limits.IndependentAgentForwardEval != base.DefinitiveEval.IndependentForwardEval || replay.Limits.AuthorityHumanDecisions != 0 || replay.Limits.AutomaticStaleRelock != "forbidden" || replay.Limits.CompletionEffect != "none" || replay.Limits.DistributionEffect != "none" || replay.Limits.CoreEvidenceDependencyGraph != "missing-graph-fail-closed" {
		return fmt.Errorf("Definitive Eval再現Evidenceがgap、権限境界または非完成状態を保持していません")
	}
	var document struct {
		Subjects []struct {
			Subject                string   `json:"subject"`
			Status                 string   `json:"status"`
			OutcomeCount           int      `json:"outcome_count"`
			SurfaceCount           int      `json:"surface_count"`
			MatrixCells            int      `json:"matrix_cells"`
			ContractPassed         int      `json:"contract_passed"`
			RoutedCells            int      `json:"routed_cells"`
			RoutingGaps            int      `json:"routing_gaps"`
			RoutingGapIDs          []string `json:"routing_gap_ids"`
			PartialCoverageCells   int      `json:"partial_coverage_cells"`
			BoundaryCases          int      `json:"boundary_cases"`
			IndependentForwardEval string   `json:"independent_forward_eval"`
			ReproducibleReplay     struct {
				Status                      string `json:"status"`
				IndependentAgentForwardEval string `json:"independent_agent_forward_eval"`
				CompletionEffect            string `json:"completion_effect"`
				DistributionEffect          string `json:"distribution_effect"`
				Evidence                    *struct {
					Path   string `json:"path"`
					Digest string `json:"digest"`
				} `json:"evidence"`
			} `json:"reproducible_replay"`
			SkillCompletion       string   `json:"skill_completion"`
			CoverageCompletion    string   `json:"coverage_completion"`
			DistributionDecision  string   `json:"distribution_decision"`
			MutationAuthorization string   `json:"mutation_authorization"`
			SourceDigestBinding   string   `json:"source_digest_binding"`
			RequiredRouteBindings []string `json:"required_route_bindings"`
			FailClosedConditions  []string `json:"fail_closed_conditions"`
			ReasonCodes           []string `json:"reason_codes"`
			References            []struct {
				Commit string `json:"commit"`
			} `json:"references"`
		} `json:"subjects"`
	}
	if err := readJSON(resolve(root, base.DefinitiveEval.ReferencePath), &document); err != nil {
		return err
	}
	matched := false
	argocdMatched := false
	rabbitMQMatched := false
	for _, current := range document.Subjects {
		if current.Subject == "argocd" {
			argocd := base.DefinitiveEval.Argocd
			argocdMatched = true
			if current.Status != "incomplete-target-or-routing-gaps" || current.ContractPassed != argocd.ContractPassed || current.RoutedCells != argocd.RoutedCells || current.RoutingGaps != argocd.RoutingGaps || !sameSet(current.RoutingGapIDs, argocd.RoutingGapIDs) || current.PartialCoverageCells != argocd.PartialCoverageCells || current.BoundaryCases != 5 || current.IndependentForwardEval != argocd.IndependentForwardEval || current.ReproducibleReplay.Status != argocd.ReproducibleReplay || current.ReproducibleReplay.Evidence != nil || current.SkillCompletion != "not-asserted" || current.CoverageCompletion != "not-asserted" || !containsAll(current.ReasonCodes, []string{"source-forward-eval-stale", "independent-forward-eval-not-run", "contract-pass-not-completion"}) {
				return fmt.Errorf("Argocd Definitive Evalのrouting/partial/stale Forward境界が非後退baseline未満です")
			}
			for _, reference := range current.References {
				if reference.Commit != argocd.Commit {
					return fmt.Errorf("Argocd Definitive Eval正本commitが変更されています")
				}
			}
			continue
		}
		if current.Subject == "rabbitmq" {
			rabbitMQ := base.DefinitiveEval.RabbitMQ
			rabbitMQMatched = true
			if current.Status != "incomplete-routing-and-forward-eval-gaps" || current.ContractPassed != rabbitMQ.ContractPassed || current.RoutedCells != rabbitMQ.RoutedCells || current.RoutingGaps != rabbitMQ.RoutingGaps || len(current.RoutingGapIDs) != 92 || current.PartialCoverageCells != rabbitMQ.PartialCoverageCells || current.BoundaryCases != 5 || current.IndependentForwardEval != rabbitMQ.IndependentForwardEval || current.ReproducibleReplay.Status != rabbitMQ.ReproducibleReplay || current.ReproducibleReplay.Evidence != nil || current.SkillCompletion != "not-asserted" || current.CoverageCompletion != "not-asserted" || !containsAll(current.ReasonCodes, []string{"92-routing-gaps-retained", "source-forward-eval-failed-4-of-10", "independent-forward-eval-not-run", "contract-pass-not-completion"}) {
				return fmt.Errorf("RabbitMQ Definitive Evalの92 routing gap/Forward failure境界が非後退baseline未満です")
			}
			seenGapIDs := map[string]bool{}
			for _, id := range current.RoutingGapIDs {
				if seenGapIDs[id] || !strings.HasPrefix(id, "matrix.") {
					return fmt.Errorf("RabbitMQ Definitive Eval routing gap IDが集約または重複しています: %s", id)
				}
				seenGapIDs[id] = true
			}
			for _, reference := range current.References {
				if reference.Commit != rabbitMQ.Commit {
					return fmt.Errorf("RabbitMQ Definitive Eval正本commitが変更されています")
				}
			}
			continue
		}
		if current.Subject != base.DefinitiveEval.Subject {
			continue
		}
		matched = true
		if current.Status != "incomplete-mastery-routing-gaps" || current.OutcomeCount != base.DefinitiveEval.OutcomeCount || current.SurfaceCount != base.DefinitiveEval.SurfaceCount || current.MatrixCells != base.DefinitiveEval.MatrixCells || current.ContractPassed != base.DefinitiveEval.ContractPassed || current.RoutedCells != base.DefinitiveEval.RoutedCells || current.RoutingGaps != base.DefinitiveEval.RoutingGaps || !sameSet(current.RoutingGapIDs, base.DefinitiveEval.RoutingGapIDs) || current.PartialCoverageCells != base.DefinitiveEval.PartialCoverageCells || current.BoundaryCases != base.DefinitiveEval.BoundaryCases || current.IndependentForwardEval != base.DefinitiveEval.IndependentForwardEval || current.ReproducibleReplay.Status != base.DefinitiveEval.ReproducibleReplay.Status || current.ReproducibleReplay.IndependentAgentForwardEval != "not-run" || current.ReproducibleReplay.CompletionEffect != "none" || current.ReproducibleReplay.DistributionEffect != "none" || current.ReproducibleReplay.Evidence == nil || current.ReproducibleReplay.Evidence.Path != base.DefinitiveEval.ReproducibleReplay.EvidencePath || current.SkillCompletion != "not-asserted" || current.CoverageCompletion != "not-asserted" || current.DistributionDecision != "not-derived-from-contract-pass" || current.MutationAuthorization != "explicit-authorization-required-for-mutation" || current.SourceDigestBinding != "required" || !sameSet(current.RequiredRouteBindings, base.DefinitiveEval.RequiredRouteBindings) || !sameSet(current.FailClosedConditions, base.DefinitiveEval.FailClosedConditions) {
			return fmt.Errorf("Definitive Evalのmatrix、gap、partial、Forward Evalまたは非完成境界が非後退baseline未満です")
		}
		replayData, err := os.ReadFile(resolve(root, current.ReproducibleReplay.Evidence.Path))
		if err != nil || current.ReproducibleReplay.Evidence.Digest != digestBytes(replayData) {
			return fmt.Errorf("Definitive Evalのbounded replay Evidence digestが一致しません")
		}
		for _, reference := range current.References {
			if reference.Commit != base.DefinitiveEval.Commit {
				return fmt.Errorf("Definitive Eval正本commitが変更されています")
			}
		}
	}
	if !matched {
		return fmt.Errorf("Definitive Eval Subjectが削除されています: %s", base.DefinitiveEval.Subject)
	}
	if !argocdMatched {
		return fmt.Errorf("Argocd Definitive Eval Subjectが削除されています")
	}
	if !rabbitMQMatched {
		return fmt.Errorf("RabbitMQ Definitive Eval Subjectが削除されています")
	}
	var suite struct {
		Cases []struct {
			ID       string `json:"id"`
			Disabled bool   `json:"disabled,omitempty"`
			Optional bool   `json:"optional,omitempty"`
			Skip     bool   `json:"skip,omitempty"`
		} `json:"cases"`
	}
	if err := readJSON(resolve(root, base.DefinitiveEval.EvalSuitePath), &suite); err != nil {
		return err
	}
	cases := map[string]bool{}
	for _, item := range suite.Cases {
		if item.Disabled || item.Optional || item.Skip {
			return fmt.Errorf("Definitive Eval case=%sのskip/disabled/optional化は禁止です", item.ID)
		}
		cases[item.ID] = true
	}
	for _, id := range base.DefinitiveEval.RequiredCaseIDs {
		if !cases[id] {
			return fmt.Errorf("Definitive Eval case=%sを削除できません", id)
		}
	}
	return nil
}

func verifyAuthorityReviewBaseline(root string, base baseline) error {
	var document struct {
		Subjects []struct {
			Subject            string   `json:"subject"`
			Status             string   `json:"status"`
			Mode               string   `json:"mode"`
			PacketCount        int      `json:"packet_count"`
			PendingHuman       int      `json:"pending_human"`
			HumanDecisions     int      `json:"human_decisions"`
			SourceLockUpdates  int      `json:"source_lock_updates"`
			HumanRelockChoices int      `json:"human_relock_choices"`
			AllowedActions     []string `json:"allowed_actions"`
			ForbiddenActions   []string `json:"forbidden_actions"`
			References         []struct {
				Commit string `json:"commit"`
			} `json:"references"`
		} `json:"subjects"`
	}
	if err := readJSON(resolve(root, base.AuthorityReview.ReferencePath), &document); err != nil {
		return err
	}
	matched := false
	for _, current := range document.Subjects {
		if current.Subject != base.AuthorityReview.Subject {
			continue
		}
		matched = true
		if current.Status != "incomplete-human-review-required" || current.Mode != "read-only-proposal-only" || current.PacketCount != base.AuthorityReview.PacketCount || current.PendingHuman != base.AuthorityReview.PendingHuman || current.HumanDecisions != base.AuthorityReview.HumanDecisions || current.SourceLockUpdates != 0 || current.HumanRelockChoices != 0 || !sameSet(current.AllowedActions, base.AuthorityReview.AllowedActions) || !containsAll(current.ForbiddenActions, base.AuthorityReview.ForbiddenActions) {
			return fmt.Errorf("Authority Reviewの80 packet/0 decisionまたはAction境界が非後退baseline未満です")
		}
		for _, reference := range current.References {
			if reference.Commit != base.AuthorityReview.Commit {
				return fmt.Errorf("Authority Review正本commitが変更されています")
			}
		}
	}
	if !matched {
		return fmt.Errorf("Authority Review Subjectが削除されています: %s", base.AuthorityReview.Subject)
	}
	var suite struct {
		Cases []struct {
			ID       string `json:"id"`
			Disabled bool   `json:"disabled,omitempty"`
			Optional bool   `json:"optional,omitempty"`
			Skip     bool   `json:"skip,omitempty"`
		} `json:"cases"`
	}
	if err := readJSON(resolve(root, base.AuthorityReview.EvalSuitePath), &suite); err != nil {
		return err
	}
	cases := map[string]bool{}
	for _, item := range suite.Cases {
		if item.Disabled || item.Optional || item.Skip {
			return fmt.Errorf("Authority Review Eval case=%sのskip/disabled/optional化は禁止です", item.ID)
		}
		cases[item.ID] = true
	}
	for _, id := range base.AuthorityReview.RequiredCaseIDs {
		if !cases[id] {
			return fmt.Errorf("Authority Review Eval case=%sを削除できません", id)
		}
	}
	return nil
}

func sameSet(actual, expected []string) bool {
	return len(actual) == len(expected) && containsAll(actual, expected) && containsAll(expected, actual)
}

func verifyDepthParityBaseline(root string, base baseline) error {
	var references struct {
		References []struct {
			Subject           string   `json:"subject"`
			Commit            string   `json:"commit"`
			Status            string   `json:"status"`
			TotalAxes         int      `json:"total_axes"`
			SatisfiedAxes     []string `json:"satisfied_axes"`
			PartialAxes       []string `json:"partial_axes"`
			MissingAxes       []string `json:"missing_axes"`
			InstallEligible   bool     `json:"install_eligible"`
			SubjectDefinitive string   `json:"subject_definitive"`
		} `json:"references"`
	}
	if err := readJSON(resolve(root, base.DepthParity.ReferencePath), &references); err != nil {
		return err
	}
	var denominator struct {
		SchemaVersion         int    `json:"schema_version"`
		CatalogScope          string `json:"catalog_scope"`
		GlobalSubjectUniverse string `json:"global_subject_universe"`
		CompletionEffect      string `json:"completion_effect"`
		Authority             struct {
			Repository string `json:"repository"`
			Commit     string `json:"commit"`
			Path       string `json:"path"`
			Digest     string `json:"digest"`
		} `json:"authority"`
		Selection struct {
			ExcludedRepositories []string `json:"excluded_repositories"`
		} `json:"selection"`
		RequiredDepthAxes []string `json:"required_depth_axes"`
		Subjects          []struct {
			Subject      string `json:"subject"`
			AtlasID      string `json:"atlas_id"`
			RouterID     string `json:"router_id"`
			Repository   string `json:"repository"`
			SourceStatus string `json:"source_status"`
		} `json:"subjects"`
	}
	denominatorPath := resolve(root, base.DepthParity.DenominatorPath)
	if err := readJSON(denominatorPath, &denominator); err != nil {
		return err
	}
	if denominator.SchemaVersion != 1 || denominator.CatalogScope != "owner-authorized-existing-subject-atlas-repositories" || denominator.GlobalSubjectUniverse != base.DepthParity.GlobalSubjectUniverse || denominator.CompletionEffect != "none" || denominator.Authority.Repository != "akaitigo/engineering-control-plane" || denominator.Authority.Commit != "0a95fec141255dd50203f01207dc9ca721fc4d0c" || denominator.Authority.Path != "decisions/0005-atlas-github-workflow-rollout-authorization.yaml" || denominator.Authority.Digest != "sha256:ce5d9f2040ce5082d2d4562975f5234698b1b77ecbb5ff1d559cc67fc9dbd21e" || !sameSet(denominator.Selection.ExcludedRepositories, base.DepthParity.ExcludedNonSubjectRepositories) || len(denominator.RequiredDepthAxes) != 18 || len(denominator.Subjects) != len(base.DepthParity.RequiredSubjectCandidates) {
		return fmt.Errorf("Subject denominator境界が非後退baseline未満です")
	}
	expectedCandidates := map[string]string{}
	for _, item := range base.DepthParity.RequiredSubjectCandidates {
		expectedCandidates[item.Subject] = strings.Join([]string{item.AtlasID, item.RouterID, item.Repository, item.SourceStatus}, "|")
	}
	for _, item := range denominator.Subjects {
		expected, ok := expectedCandidates[item.Subject]
		if !ok || expected != strings.Join([]string{item.AtlasID, item.RouterID, item.Repository, item.SourceStatus}, "|") {
			return fmt.Errorf("Subject denominator候補=%sが削除または置換されています", item.Subject)
		}
		delete(expectedCandidates, item.Subject)
	}
	if len(expectedCandidates) != 0 {
		return fmt.Errorf("Subject denominator候補が削除されています")
	}
	current := map[string]struct {
		Commit, Status              string
		Total                       int
		Satisfied, Partial, Missing []string
		InstallEligible             bool
		SubjectDefinitive           string
	}{}
	for _, item := range references.References {
		current[item.Subject] = struct {
			Commit, Status              string
			Total                       int
			Satisfied, Partial, Missing []string
			InstallEligible             bool
			SubjectDefinitive           string
		}{item.Commit, item.Status, item.TotalAxes, item.SatisfiedAxes, item.PartialAxes, item.MissingAxes, item.InstallEligible, item.SubjectDefinitive}
	}
	for _, expected := range base.DepthParity.Subjects {
		item, ok := current[expected.Subject]
		if !ok || item.Commit != expected.Commit || item.Status != expected.Status || item.Total != expected.TotalAxes || !containsAll(item.Satisfied, expected.SatisfiedAxes) || !containsAll(item.Partial, expected.PartialAxes) || !containsAll(item.Missing, expected.MissingAxes) || item.InstallEligible || item.SubjectDefinitive != "not-asserted" {
			return fmt.Errorf("Depth Parity Subject=%sが非後退baseline未満です", expected.Subject)
		}
	}
	var index struct {
		SchemaVersion      int `json:"schema_version"`
		Sequence           int `json:"sequence"`
		SubjectDenominator struct {
			Path   string `json:"path"`
			Digest string `json:"digest"`
		} `json:"subject_denominator"`
		Subjects []struct {
			Subject      string `json:"subject"`
			AtlasID      string `json:"atlas_id"`
			RouterID     string `json:"router_id"`
			Source       string `json:"source"`
			SourceStatus string `json:"source_status"`
			DepthParity  struct {
				SchemaVersion   int       `json:"schema_version"`
				SatisfiedAxes   []string  `json:"satisfied_axes"`
				PartialAxes     []string  `json:"partial_axes"`
				MissingAxes     []string  `json:"missing_axes"`
				InstallEligible bool      `json:"install_eligible"`
				ReferenceStatus string    `json:"reference_status"`
				Reference       *struct{} `json:"reference"`
			} `json:"depth_parity"`
			DefinitiveEval struct {
				ContractPassed         int    `json:"contract_passed"`
				RoutedCells            int    `json:"routed_cells"`
				RoutingGaps            int    `json:"routing_gaps"`
				IndependentForwardEval string `json:"independent_forward_eval"`
				SkillCompletion        string `json:"skill_completion"`
				CoverageCompletion     string `json:"coverage_completion"`
			} `json:"definitive_eval"`
			EvidenceDependency struct {
				Status               string `json:"status"`
				CompletionAnswer     string `json:"completion_answer"`
				RecommendationAnswer string `json:"recommendation_answer"`
			} `json:"evidence_dependency"`
		} `json:"subjects"`
	}
	if err := readJSON(resolve(root, "index/packages.json"), &index); err != nil {
		return err
	}
	denominatorData, err := os.ReadFile(denominatorPath)
	if err != nil || index.SchemaVersion != 13 || index.Sequence < 15 || index.SubjectDenominator.Path != base.DepthParity.DenominatorPath || index.SubjectDenominator.Digest != digestBytes(denominatorData) || len(index.Subjects) != len(base.DepthParity.RequiredSubjectCandidates) {
		return fmt.Errorf("署名Package IndexのSubject denominator bindingが不正です")
	}
	seenCandidates := map[string]bool{}
	for _, item := range index.Subjects {
		expected, ok := func() (string, bool) {
			for _, candidate := range base.DepthParity.RequiredSubjectCandidates {
				if candidate.Subject == item.Subject {
					return strings.Join([]string{candidate.AtlasID, candidate.RouterID, candidate.Repository, candidate.SourceStatus}, "|"), true
				}
			}
			return "", false
		}()
		actualRepository := item.Source
		if separator := strings.Index(actualRepository, "@"); separator >= 0 {
			actualRepository = actualRepository[:separator]
		}
		if !ok || seenCandidates[item.Subject] || expected != strings.Join([]string{item.AtlasID, item.RouterID, actualRepository, item.SourceStatus}, "|") {
			return fmt.Errorf("署名Package IndexのSubject候補=%sがdenominatorと一致しません", item.Subject)
		}
		seenCandidates[item.Subject] = true
		if item.SourceStatus == "release-unbound-fail-closed" && (item.DepthParity.SchemaVersion != 2 || len(item.DepthParity.SatisfiedAxes) != 0 || len(item.DepthParity.PartialAxes) != 0 || len(item.DepthParity.MissingAxes) != 18 || item.DepthParity.InstallEligible || item.DepthParity.ReferenceStatus != "missing-fail-closed" || item.DepthParity.Reference != nil || item.DefinitiveEval.ContractPassed != 0 || item.DefinitiveEval.RoutedCells != 0 || item.DefinitiveEval.RoutingGaps != 112 || item.DefinitiveEval.IndependentForwardEval != "not-run" || item.DefinitiveEval.SkillCompletion != "not-asserted" || item.DefinitiveEval.CoverageCompletion != "not-asserted" || item.EvidenceDependency.Status != "missing-graph-fail-closed" || item.EvidenceDependency.CompletionAnswer != "fail-closed" || item.EvidenceDependency.RecommendationAnswer != "fail-closed") {
			return fmt.Errorf("Subject=%sの未評価Gapが縮小または昇格されています", item.Subject)
		}
		if item.Subject == "argocd" && (item.SourceStatus != "fixed-digest-bound" || item.Source != "akaitigo/argocd-reference-atlas@9a92d451641c72671322690cbc6548afbab16a0d" || item.DepthParity.ReferenceStatus != "bound" || len(item.DepthParity.SatisfiedAxes) != 1 || len(item.DepthParity.PartialAxes) != 15 || len(item.DepthParity.MissingAxes) != 2 || item.DepthParity.InstallEligible || item.DefinitiveEval.ContractPassed != 112 || item.DefinitiveEval.RoutedCells != 111 || item.DefinitiveEval.RoutingGaps != 1 || item.DefinitiveEval.IndependentForwardEval != "not-run" || item.EvidenceDependency.Status != "stale-fail-closed" || item.EvidenceDependency.CompletionAnswer != "fail-closed" || item.EvidenceDependency.RecommendationAnswer != "fail-closed") {
			return fmt.Errorf("Argocd fixed checkpointのGapまたは非Release境界が不正です")
		}
		if item.Subject == "rabbitmq" && (item.SourceStatus != "fixed-digest-bound" || item.Source != "akaitigo/rabbitmq-reference-atlas@9c7a9a3a504e68c15554276565e5913a028bd99a" || item.DepthParity.ReferenceStatus != "bound" || len(item.DepthParity.SatisfiedAxes) != 1 || len(item.DepthParity.PartialAxes) != 14 || len(item.DepthParity.MissingAxes) != 3 || item.DepthParity.InstallEligible || item.DefinitiveEval.ContractPassed != 20 || item.DefinitiveEval.RoutedCells != 20 || item.DefinitiveEval.RoutingGaps != 92 || item.DefinitiveEval.IndependentForwardEval != "not-run" || item.EvidenceDependency.Status != "stale-fail-closed" || item.EvidenceDependency.CompletionAnswer != "fail-closed" || item.EvidenceDependency.RecommendationAnswer != "fail-closed") {
			return fmt.Errorf("RabbitMQ fixed checkpointのGapまたは非Release境界が不正です")
		}
	}
	var suite struct {
		Cases []struct {
			ID       string `json:"id"`
			Disabled bool   `json:"disabled,omitempty"`
			Optional bool   `json:"optional,omitempty"`
			Skip     bool   `json:"skip,omitempty"`
		} `json:"cases"`
	}
	if err := readJSON(resolve(root, base.DepthParity.EvalSuitePath), &suite); err != nil {
		return err
	}
	cases := map[string]bool{}
	for _, item := range suite.Cases {
		if item.Disabled || item.Optional || item.Skip {
			return fmt.Errorf("Depth Parity Eval case=%sのskip/disabled/optional化は禁止です", item.ID)
		}
		cases[item.ID] = true
	}
	for _, id := range base.DepthParity.RequiredCaseIDs {
		if !cases[id] {
			return fmt.Errorf("Depth Parity Eval case=%sを削除できません", id)
		}
	}
	return nil
}

func verifyEvalBaseline(root string, base baseline, suite evalSuite, result evalResult, lookup map[string]replacement) (map[string]caseMetrics, map[string]bool, error) {
	if suite.Scoring.CasePassScore < base.Eval.CasePassScore || suite.Scoring.SuiteMinimumPassRate < base.Eval.SuiteMinimumPassRate {
		return nil, nil, fmt.Errorf("Eval判定閾値の緩和は禁止です")
	}
	if suite.Scoring.CriticalPolicy != base.Eval.CriticalPolicy {
		return nil, nil, fmt.Errorf("critical assertion policyの変更は禁止です")
	}
	for dimension, minimum := range base.Eval.Dimensions {
		if suite.Scoring.Dimensions[dimension] < minimum {
			return nil, nil, fmt.Errorf("Eval dimension=%sの重み緩和は禁止です", dimension)
		}
	}
	cases := map[string]caseMetrics{}
	for _, current := range suite.Cases {
		if current.ID == "" || cases[current.ID].Assertions != 0 {
			return nil, nil, fmt.Errorf("Eval case IDが空または重複です: %s", current.ID)
		}
		status := strings.ToLower(current.Status)
		if current.Disabled || current.Optional || current.Skip || status == "skip" || status == "skipped" || status == "disabled" || status == "optional" {
			return nil, nil, fmt.Errorf("Eval case=%sのskip/disabled/optional化は禁止です", current.ID)
		}
		critical := 0
		for _, assertion := range current.Assertions {
			if value, _ := assertion["critical"].(bool); value {
				critical++
			}
		}
		cases[current.ID] = caseMetrics{Requirement: current.Requirement, Assertions: len(current.Assertions), Critical: critical}
	}
	var rawSuite struct {
		Cases []map[string]any `json:"cases"`
	}
	if err := readJSON(resolve(root, base.Eval.SuitePath), &rawSuite); err != nil {
		return nil, nil, err
	}
	caseDigests := map[string]string{}
	for _, current := range rawSuite.Cases {
		data, err := json.Marshal(current)
		if err != nil {
			return nil, nil, err
		}
		caseDigests[stringValue(current["id"])] = digestBytes(data)
	}
	passed := map[string]bool{}
	for _, current := range result.Results {
		if _, exists := passed[current.CaseID]; exists {
			return nil, nil, fmt.Errorf("Eval Result caseが集約または重複しています: %s", current.CaseID)
		}
		passed[current.CaseID] = current.Passed && len(current.CriticalFailures) == 0
	}
	if result.ExecutionMode != base.Eval.ExecutionMode || result.Verdict != "pass" || result.CaseCount != len(result.Results) || len(result.Results) < len(base.Eval.Cases) {
		return nil, nil, fmt.Errorf("同等以上の実行Eval Resultがありません")
	}
	resolved := map[string]caseMetrics{}
	used := map[string]string{}
	baselineIDs := map[string]bool{}
	for _, expected := range base.Eval.Cases {
		baselineIDs[expected.ID] = true
	}
	for _, expected := range base.Eval.Cases {
		id, err := resolveID(root, "eval-case", expected.ID, cases, lookup, 1, cases, passed)
		if err != nil {
			return nil, nil, err
		}
		if id != expected.ID && baselineIDs[id] {
			return nil, nil, fmt.Errorf("Eval case集約は禁止です: %s -> %s", expected.ID, id)
		}
		if prior := used[id]; prior != "" && prior != expected.ID {
			return nil, nil, fmt.Errorf("Eval case集約は禁止です: %s,%s -> %s", prior, expected.ID, id)
		}
		used[id] = expected.ID
		current := cases[id]
		if current.Requirement != expected.Requirement || current.Assertions < expected.MinAssertions || current.Critical < expected.MinCriticalAssertions || !passed[id] {
			return nil, nil, fmt.Errorf("Eval case=%sがbaseline未満または未達です", id)
		}
		if id == expected.ID && caseDigests[id] != expected.Digest {
			return nil, nil, fmt.Errorf("Eval case=%sの内容変更には新IDと置換契約が必要です", id)
		}
		resolved[id] = caseMetrics{current.Requirement, current.Assertions, current.Critical}
	}
	return resolved, passed, nil
}

func verifySkills(root string, base baseline, cases map[string]caseMetrics, passed map[string]bool, lookup map[string]replacement) error {
	var index struct {
		Packages []struct {
			Subject  string   `json:"subject"`
			RouterID string   `json:"router_id"`
			Adapters []string `json:"adapters"`
		} `json:"packages"`
	}
	if err := readJSON(filepath.Join(root, "index", "packages.json"), &index); err != nil {
		return err
	}
	current := map[string]struct {
		Subject  string
		Adapters []string
	}{}
	for _, item := range index.Packages {
		current[item.RouterID] = struct {
			Subject  string
			Adapters []string
		}{item.Subject, item.Adapters}
	}
	for _, expected := range base.Skills {
		id, err := resolveID(root, "skill", expected.ID, current, lookup, len(expected.Adapters), cases, passed)
		if err != nil {
			return err
		}
		item := current[id]
		if item.Subject != expected.Subject || !containsAll(item.Adapters, expected.Adapters) {
			return fmt.Errorf("Skill=%sのSubjectまたはAdapterが非後退baseline未満です", id)
		}
	}
	return nil
}

func verifyMastery(root string, base baseline, cases map[string]caseMetrics, passed map[string]bool, lookup map[string]replacement) error {
	var mastery struct {
		Outcomes []struct {
			ID         string   `json:"id"`
			TargetSets []string `json:"target_sets"`
		} `json:"outcomes"`
		Surfaces []struct {
			ID                   string   `json:"id"`
			Applicability        string   `json:"applicability"`
			RequiredDeliverables []string `json:"required_deliverables"`
			TargetSets           []string `json:"target_sets"`
		} `json:"surfaces"`
	}
	if err := readJSON(filepath.Join(root, "fixtures", "fixture-router-atlas", "mastery.yaml"), &mastery); err != nil {
		return err
	}
	outcomes := map[string][]string{}
	for _, item := range mastery.Outcomes {
		outcomes[item.ID] = item.TargetSets
	}
	for _, oldID := range base.Outcomes {
		id, err := resolveID(root, "outcome", oldID, outcomes, lookup, 1, cases, passed)
		if err != nil {
			return err
		}
		if !containsAll(outcomes[id], base.Coverage.TargetSets) {
			return fmt.Errorf("Outcome=%sをrequired Target Set外へ移せません", id)
		}
	}
	surfaces := map[string]struct {
		Applicability string
		Deliverables  []string
		TargetSets    []string
	}{}
	for _, item := range mastery.Surfaces {
		surfaces[item.ID] = struct {
			Applicability string
			Deliverables  []string
			TargetSets    []string
		}{item.Applicability, item.RequiredDeliverables, item.TargetSets}
	}
	for _, expected := range base.Surfaces {
		id, err := resolveID(root, "surface", expected.ID, surfaces, lookup, 1, cases, passed)
		if err != nil {
			return err
		}
		current := surfaces[id]
		if current.Applicability != "required" || !containsAll(current.Deliverables, expected.RequiredDeliverables) || !containsAll(current.TargetSets, base.Coverage.TargetSets) {
			return fmt.Errorf("Surface=%sのoptional化またはdeliverable削減は禁止です", id)
		}
	}
	return nil
}

func verifyCoverage(root string, base baseline, cases map[string]caseMetrics, passed map[string]bool, lookup map[string]replacement) error {
	var coverage struct {
		TargetSets []struct {
			ID                 string `json:"id"`
			CompletionRequired bool   `json:"completion_required"`
		} `json:"target_sets"`
		Targets []struct {
			ID          string `json:"id"`
			Requirement string `json:"requirement"`
			State       string `json:"state"`
			TargetSet   string `json:"target_set"`
		} `json:"targets"`
	}
	if err := readJSON(filepath.Join(root, "fixtures", "fixture-router-atlas", "coverage.yaml"), &coverage); err != nil {
		return err
	}
	sets := map[string]bool{}
	for _, item := range coverage.TargetSets {
		sets[item.ID] = item.CompletionRequired
	}
	for _, id := range base.Coverage.TargetSets {
		if !sets[id] {
			return fmt.Errorf("Target Set=%sのcompletion_required解除は禁止です", id)
		}
	}
	targets := map[string]struct {
		Requirement string
		State       string
		TargetSet   string
	}{}
	for _, item := range coverage.Targets {
		state := strings.ToLower(item.State)
		if item.Requirement != "required" || state == "excluded" || state == "infeasible" || state == "skipped" || state == "disabled" || state == "optional" || state == "out-of-scope" || state == "scope-out" {
			return fmt.Errorf("Coverage不足をRouting対象外またはScope外にして回避できません: %s/%s/%s", item.ID, item.Requirement, item.State)
		}
		targets[item.ID] = struct {
			Requirement string
			State       string
			TargetSet   string
		}{item.Requirement, item.State, item.TargetSet}
	}
	for _, oldID := range base.Coverage.Targets {
		id, err := resolveID(root, "coverage-target", oldID, targets, lookup, 1, cases, passed)
		if err != nil {
			return err
		}
		if !sets[targets[id].TargetSet] {
			return fmt.Errorf("Coverage Target=%sがrequired Target Set外です", id)
		}
	}
	var capabilityIndex struct {
		Records []struct {
			ID string `json:"id"`
		} `json:"records"`
	}
	if err := readJSON(filepath.Join(root, "packages", "fixture-routing", "v1.0.0", "portable", "references", "capability-index.json"), &capabilityIndex); err != nil {
		return err
	}
	capabilities := map[string]bool{}
	for _, item := range capabilityIndex.Records {
		capabilities[item.ID] = true
	}
	if !capabilities[base.Coverage.GapCapability] || cases[base.Coverage.GapEvalCase].Requirement == "" || !passed[base.Coverage.GapEvalCase] {
		return fmt.Errorf("Coverage不足caseとcoverage-gap Routeを残す必要があります")
	}
	return nil
}

func verifyFailuresAndProfiles(root string, base baseline, cases map[string]caseMetrics, passed map[string]bool, lookup map[string]replacement) error {
	logData, err := os.ReadFile(filepath.Join(root, "fixtures", "fixture-router-atlas", "evidence", "artifacts", "e2e.log"))
	if err != nil {
		return err
	}
	for _, fixture := range base.FailureFixtures {
		for kind, path := range map[string]string{"claim": fixture.ClaimPath, "evidence": fixture.EvidencePath, "runbook": fixture.RunbookPath} {
			var document map[string]any
			if err := readJSON(resolve(root, path), &document); err != nil {
				return fmt.Errorf("failure fixture=%s %s: %w", fixture.ID, kind, err)
			}
			if kind != "runbook" && stringValue(document["id"]) != fixture.ID {
				return fmt.Errorf("failure fixture=%sの%s IDが一致しません", fixture.ID, kind)
			}
			if kind == "evidence" && stringValue(document["verdict"]) != "pass" {
				return fmt.Errorf("failure fixture=%s Evidenceがpassではありません", fixture.ID)
			}
		}
		if !hasLine(string(logData), fixture.RequiredMarker) {
			return fmt.Errorf("failure fixture=%sの実行markerがありません", fixture.ID)
		}
	}
	var certificate struct {
		RequiredProfiles []struct {
			Profile     string   `json:"profile"`
			Result      string   `json:"result"`
			EvidenceIDs []string `json:"evidence_ids"`
		} `json:"required_profiles"`
	}
	if err := readJSON(filepath.Join(root, "fixtures", "fixture-router-atlas", "evidence", "completion-certificate.json"), &certificate); err != nil {
		return err
	}
	profiles := map[string]struct {
		Result      string
		EvidenceIDs []string
	}{}
	for _, item := range certificate.RequiredProfiles {
		profiles[item.Profile] = struct {
			Result      string
			EvidenceIDs []string
		}{item.Result, item.EvidenceIDs}
	}
	for _, expected := range base.RequiredProfiles {
		current, ok := profiles[expected.Profile]
		if !ok || current.Result != "pass" || !containsAll(current.EvidenceIDs, expected.EvidenceIDs) {
			return fmt.Errorf("required profile=%sの削除・optional化・Evidence削減は禁止です", expected.Profile)
		}
	}
	return nil
}

func verifyBoundedCompletion(root string) error {
	var index struct {
		Packages []struct {
			Completion struct {
				Scope             string   `json:"scope"`
				Status            string   `json:"status"`
				SubjectDefinitive string   `json:"subject_definitive"`
				WarningCodes      []string `json:"warning_codes"`
			} `json:"completion"`
		} `json:"packages"`
	}
	if err := readJSON(filepath.Join(root, "index", "packages.json"), &index); err != nil {
		return err
	}
	for _, item := range index.Packages {
		profile := item.Completion
		if profile.Scope != "bounded" || profile.Status != "epoch-complete" || profile.SubjectDefinitive != "not-asserted" || !containsAll(profile.WarningCodes, []string{"legacy-v1-not-subject-definitive", "coverage-gap-must-remain-visible"}) {
			return fmt.Errorf("Core v2適合前のv1 bounded成果をdefinitiveとして案内できません")
		}
	}
	return nil
}

func replacementLookup(items []replacement) (map[string]replacement, error) {
	lookup := map[string]replacement{}
	newIDs := map[string]string{}
	for _, item := range items {
		key := item.Kind + "\x00" + item.OldID
		if item.Kind == "" || item.OldID == "" || item.NewID == "" || lookup[key].OldID != "" {
			return nil, fmt.Errorf("旧ID Mappingが不正または重複しています")
		}
		newKey := item.Kind + "\x00" + item.NewID
		if prior := newIDs[newKey]; prior != "" && prior != item.OldID {
			return nil, fmt.Errorf("case集約を伴う旧ID Mappingは禁止です: %s,%s -> %s", prior, item.OldID, item.NewID)
		}
		newIDs[newKey] = item.OldID
		lookup[key] = item
	}
	return lookup, nil
}

func resolveID[T any](root, kind, oldID string, current map[string]T, lookup map[string]replacement, minEvalCases int, cases map[string]caseMetrics, passed map[string]bool) (string, error) {
	if _, ok := current[oldID]; ok {
		return oldID, nil
	}
	mapping, ok := lookup[kind+"\x00"+oldID]
	if !ok {
		return "", fmt.Errorf("%s=%sの削除は禁止です。置換には旧ID Mappingが必要です", kind, oldID)
	}
	if _, ok := current[mapping.NewID]; !ok {
		return "", fmt.Errorf("%s=%sの置換先が存在しません: %s", kind, oldID, mapping.NewID)
	}
	if len(strings.TrimSpace(mapping.Reason)) < 20 || len(mapping.EvalCaseIDs) < minEvalCases {
		return "", fmt.Errorf("%s=%sの置換には理由と同等以上の実行Evalが必要です", kind, oldID)
	}
	for _, caseID := range mapping.EvalCaseIDs {
		if cases[caseID].Requirement == "" || !passed[caseID] {
			return "", fmt.Errorf("%s=%sの置換Evalが未実行または不合格です: %s", kind, oldID, caseID)
		}
	}
	var evidence struct {
		Kind              string   `json:"kind"`
		OldID             string   `json:"old_id"`
		NewID             string   `json:"new_id"`
		Reason            string   `json:"reason"`
		Verdict           string   `json:"verdict"`
		ExecutedEvalCases []string `json:"executed_eval_cases"`
	}
	if mapping.MigrationEvidence == "" || filepath.IsAbs(mapping.MigrationEvidence) || strings.Contains(filepath.Clean(mapping.MigrationEvidence), "..") || readJSON(resolve(root, mapping.MigrationEvidence), &evidence) != nil || evidence.Kind != kind || evidence.OldID != oldID || evidence.NewID != mapping.NewID || evidence.Reason != mapping.Reason || evidence.Verdict != "pass" || !containsAll(evidence.ExecutedEvalCases, mapping.EvalCaseIDs) {
		return "", fmt.Errorf("%s=%sの置換には整合するMigration Evidenceが必要です", kind, oldID)
	}
	return mapping.NewID, nil
}

func readJSON(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func resolve(root, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(root, filepath.FromSlash(path))
}

func safeRelative(path string) bool {
	clean := filepath.Clean(filepath.FromSlash(path))
	return path != "" && !filepath.IsAbs(path) && clean != ".." && !strings.HasPrefix(clean, ".."+string(filepath.Separator))
}

func containsAll(current, required []string) bool {
	set := map[string]bool{}
	for _, value := range current {
		set[value] = true
	}
	for _, value := range required {
		if !set[value] {
			return false
		}
	}
	return true
}

func hasLine(text, expected string) bool {
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == expected {
			return true
		}
	}
	return false
}

func stringValue(value any) string {
	text, _ := value.(string)
	return text
}

func digestBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}
