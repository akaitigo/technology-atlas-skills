package main

import (
	"bytes"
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
		ClosureGraphPath      string   `json:"closure_orchestration_graph_path"`
		ClosureGraphDigest    string   `json:"closure_orchestration_graph_digest"`
		ClosureGraphStatus    string   `json:"closure_orchestration_graph_status"`
	} `json:"evidence_dependency"`
	DistributionBoundary struct {
		ContractPath                      string   `json:"contract_path"`
		ContractDigest                    string   `json:"contract_digest"`
		EvalSuitePath                     string   `json:"eval_suite_path"`
		EvalSuiteDigest                   string   `json:"eval_suite_digest"`
		GeneratorPath                     string   `json:"generator_path"`
		GeneratorDigest                   string   `json:"generator_digest"`
		VerifierPath                      string   `json:"verifier_path"`
		VerifierDigest                    string   `json:"verifier_digest"`
		NegativeAuditPath                 string   `json:"negative_audit_path"`
		NegativeAuditDigest               string   `json:"negative_audit_digest"`
		SummaryPath                       string   `json:"summary_path"`
		SummaryDigest                     string   `json:"summary_digest"`
		GraphPath                         string   `json:"graph_path"`
		GraphDigest                       string   `json:"graph_digest"`
		ClosurePlanPath                   string   `json:"closure_plan_path"`
		ClosurePlanDigest                 string   `json:"closure_plan_digest"`
		SourceCommit                      string   `json:"source_commit"`
		RequiredCaseIDs                   []string `json:"required_case_ids"`
		Adapters                          []string `json:"adapters"`
		OperationBoundary                 string   `json:"operation_boundary"`
		GitHubReleaseFetch                string   `json:"github_release_fetch"`
		VendorRuntime                     string   `json:"vendor_agent_runtime"`
		SubjectDistribution               string   `json:"real_subject_package_distribution"`
		SubjectDefinitive                 string   `json:"subject_definitive"`
		DistributionComplete              bool     `json:"distribution_complete"`
		CompletionEffect                  string   `json:"completion_effect"`
		ReadinessSchemaPath               string   `json:"readiness_schema_path"`
		ReadinessSchemaDigest             string   `json:"readiness_schema_digest"`
		ReadinessContractPath             string   `json:"readiness_contract_path"`
		ReadinessContractDigest           string   `json:"readiness_contract_digest"`
		ReadinessDecisionPath             string   `json:"readiness_decision_path"`
		ReadinessDecisionDigest           string   `json:"readiness_decision_digest"`
		ReadinessEvalPath                 string   `json:"readiness_eval_path"`
		ReadinessEvalDigest               string   `json:"readiness_eval_digest"`
		ReadinessGeneratorPath            string   `json:"readiness_generator_path"`
		ReadinessGeneratorDigest          string   `json:"readiness_generator_digest"`
		ReadinessVerifierPath             string   `json:"readiness_verifier_path"`
		ReadinessVerifierDigest           string   `json:"readiness_verifier_digest"`
		ReadinessNegativePath             string   `json:"readiness_negative_path"`
		ReadinessNegativeDigest           string   `json:"readiness_negative_digest"`
		ReadinessLiveRunnerPath           string   `json:"readiness_live_runner_path"`
		ReadinessLiveRunnerDigest         string   `json:"readiness_live_runner_digest"`
		ReadinessAttestationPath          string   `json:"readiness_attestation_path"`
		ReadinessAttestationDigest        string   `json:"readiness_attestation_digest"`
		ReadinessSignaturePath            string   `json:"readiness_signature_path"`
		ReadinessSignatureDigest          string   `json:"readiness_signature_digest"`
		ReadinessGraphPath                string   `json:"readiness_graph_path"`
		ReadinessGraphDigest              string   `json:"readiness_graph_digest"`
		ReadinessClosurePath              string   `json:"readiness_closure_path"`
		ReadinessClosureDigest            string   `json:"readiness_closure_digest"`
		ReadinessRequiredCaseIDs          []string `json:"readiness_required_case_ids"`
		ReadinessOwnerInputs              []string `json:"readiness_owner_inputs"`
		ReadinessReleaseBindings          []string `json:"readiness_release_bindings"`
		ReadinessRuntimeRequirements      []string `json:"readiness_runtime_requirements"`
		ReadinessStatus                   string   `json:"readiness_status"`
		ReadinessAuthorizationEffect      string   `json:"readiness_authorization_effect"`
		ReadinessDistributionEffect       string   `json:"readiness_distribution_effect"`
		ReadinessCompletionEffect         string   `json:"readiness_completion_effect"`
		ConflictContractPath              string   `json:"conflict_contract_path"`
		ConflictContractDigest            string   `json:"conflict_contract_digest"`
		ConflictEvalPath                  string   `json:"conflict_eval_path"`
		ConflictEvalDigest                string   `json:"conflict_eval_digest"`
		ConflictGeneratorPath             string   `json:"conflict_generator_path"`
		ConflictGeneratorDigest           string   `json:"conflict_generator_digest"`
		ConflictVerifierPath              string   `json:"conflict_verifier_path"`
		ConflictVerifierDigest            string   `json:"conflict_verifier_digest"`
		ConflictNegativePath              string   `json:"conflict_negative_path"`
		ConflictNegativeDigest            string   `json:"conflict_negative_digest"`
		ConflictSummaryPath               string   `json:"conflict_summary_path"`
		ConflictSummaryDigest             string   `json:"conflict_summary_digest"`
		ConflictGraphPath                 string   `json:"conflict_graph_path"`
		ConflictGraphDigest               string   `json:"conflict_graph_digest"`
		ConflictClosurePath               string   `json:"conflict_closure_path"`
		ConflictClosureDigest             string   `json:"conflict_closure_digest"`
		ConflictRequiredCaseIDs           []string `json:"conflict_required_case_ids"`
		ConflictStatus                    string   `json:"conflict_status"`
		ConflictAuthorizationEffect       string   `json:"conflict_authorization_effect"`
		ConflictDistributionEffect        string   `json:"conflict_distribution_effect"`
		ConflictCompletionEffect          string   `json:"conflict_completion_effect"`
		AdapterSchemaPath                 string   `json:"adapter_schema_path"`
		AdapterSchemaDigest               string   `json:"adapter_schema_digest"`
		AdapterContractPath               string   `json:"adapter_contract_path"`
		AdapterContractDigest             string   `json:"adapter_contract_digest"`
		AdapterEvalPath                   string   `json:"adapter_eval_path"`
		AdapterEvalDigest                 string   `json:"adapter_eval_digest"`
		AdapterVerifierPath               string   `json:"adapter_verifier_path"`
		AdapterVerifierDigest             string   `json:"adapter_verifier_digest"`
		AdapterNegativePath               string   `json:"adapter_negative_path"`
		AdapterNegativeDigest             string   `json:"adapter_negative_digest"`
		AdapterRequiredCaseIDs            []string `json:"adapter_required_case_ids"`
		AdapterRequiredOperations         []string `json:"adapter_required_operations"`
		AdapterContractScope              string   `json:"adapter_contract_scope"`
		AdapterVendorRuntime              string   `json:"adapter_vendor_runtime"`
		AdapterAuthorizationEffect        string   `json:"adapter_authorization_effect"`
		AdapterDistributionEffect         string   `json:"adapter_distribution_effect"`
		AdapterCompletionEffect           string   `json:"adapter_completion_effect"`
		CleanupSchemaPath                 string   `json:"cleanup_schema_path"`
		CleanupSchemaDigest               string   `json:"cleanup_schema_digest"`
		CleanupContractPath               string   `json:"cleanup_contract_path"`
		CleanupContractDigest             string   `json:"cleanup_contract_digest"`
		CleanupEvalPath                   string   `json:"cleanup_eval_path"`
		CleanupEvalDigest                 string   `json:"cleanup_eval_digest"`
		CleanupVerifierPath               string   `json:"cleanup_verifier_path"`
		CleanupVerifierDigest             string   `json:"cleanup_verifier_digest"`
		CleanupNegativePath               string   `json:"cleanup_negative_path"`
		CleanupNegativeDigest             string   `json:"cleanup_negative_digest"`
		CleanupAuditPath                  string   `json:"cleanup_audit_path"`
		CleanupAuditDigest                string   `json:"cleanup_audit_digest"`
		CleanupProbePath                  string   `json:"cleanup_probe_path"`
		CleanupProbeDigest                string   `json:"cleanup_probe_digest"`
		CleanupRequiredCaseIDs            []string `json:"cleanup_required_case_ids"`
		CleanupScope                      string   `json:"cleanup_scope"`
		CleanupPublicReleaseFetch         string   `json:"cleanup_public_release_fetch"`
		CleanupSubjectDistribution        string   `json:"cleanup_subject_distribution"`
		CleanupVendorRuntime              string   `json:"cleanup_vendor_runtime"`
		CleanupAuthorizationEffect        string   `json:"cleanup_authorization_effect"`
		CleanupDistributionEffect         string   `json:"cleanup_distribution_effect"`
		CleanupCompletionEffect           string   `json:"cleanup_completion_effect"`
		DiscoveryGapSchemaPath            string   `json:"discovery_gap_schema_path"`
		DiscoveryGapSchemaDigest          string   `json:"discovery_gap_schema_digest"`
		DiscoveryGapContractPath          string   `json:"discovery_gap_contract_path"`
		DiscoveryGapContractDigest        string   `json:"discovery_gap_contract_digest"`
		DiscoveryGapEvalPath              string   `json:"discovery_gap_eval_path"`
		DiscoveryGapEvalDigest            string   `json:"discovery_gap_eval_digest"`
		DiscoveryGapVerifierPath          string   `json:"discovery_gap_verifier_path"`
		DiscoveryGapVerifierDigest        string   `json:"discovery_gap_verifier_digest"`
		DiscoveryGapNegativePath          string   `json:"discovery_gap_negative_path"`
		DiscoveryGapNegativeDigest        string   `json:"discovery_gap_negative_digest"`
		DiscoveryGapAuditPath             string   `json:"discovery_gap_audit_path"`
		DiscoveryGapAuditDigest           string   `json:"discovery_gap_audit_digest"`
		DiscoveryGapProbePath             string   `json:"discovery_gap_probe_path"`
		DiscoveryGapProbeDigest           string   `json:"discovery_gap_probe_digest"`
		DiscoveryGapRequiredCaseIDs       []string `json:"discovery_gap_required_case_ids"`
		DiscoveryGapStatus                string   `json:"discovery_gap_status"`
		DiscoveryGapMissingPaths          []string `json:"discovery_gap_missing_paths"`
		DiscoveryCompatibilityComplete    bool     `json:"discovery_adapter_compatibility_complete"`
		DiscoveryPublicReleaseFetch       string   `json:"discovery_public_release_fetch"`
		DiscoverySubjectDistribution      string   `json:"discovery_subject_distribution"`
		DiscoveryVendorRuntime            string   `json:"discovery_vendor_runtime"`
		DiscoveryAuthorizationEffect      string   `json:"discovery_authorization_effect"`
		DiscoveryDistributionEffect       string   `json:"discovery_distribution_effect"`
		DiscoveryCompletionEffect         string   `json:"discovery_completion_effect"`
		GenericRootSchemaPath             string   `json:"generic_root_schema_path"`
		GenericRootSchemaDigest           string   `json:"generic_root_schema_digest"`
		GenericRootContractPath           string   `json:"generic_root_contract_path"`
		GenericRootContractDigest         string   `json:"generic_root_contract_digest"`
		GenericRootEvalPath               string   `json:"generic_root_eval_path"`
		GenericRootEvalDigest             string   `json:"generic_root_eval_digest"`
		GenericRootVerifierPath           string   `json:"generic_root_verifier_path"`
		GenericRootVerifierDigest         string   `json:"generic_root_verifier_digest"`
		GenericRootNegativePath           string   `json:"generic_root_negative_path"`
		GenericRootNegativeDigest         string   `json:"generic_root_negative_digest"`
		GenericRootAuditPath              string   `json:"generic_root_audit_path"`
		GenericRootAuditDigest            string   `json:"generic_root_audit_digest"`
		GenericRootProbePath              string   `json:"generic_root_probe_path"`
		GenericRootProbeDigest            string   `json:"generic_root_probe_digest"`
		GenericRootRequiredCaseIDs        []string `json:"generic_root_required_case_ids"`
		GenericRootRequiredCommands       []string `json:"generic_root_required_commands"`
		GenericRootRequiredNonMutation    []string `json:"generic_root_required_non_mutation"`
		GenericRootStatus                 string   `json:"generic_root_status"`
		GenericRootVendorRuntime          string   `json:"generic_root_vendor_runtime"`
		GenericRootAuthorizationEffect    string   `json:"generic_root_authorization_effect"`
		GenericRootDistributionEffect     string   `json:"generic_root_distribution_effect"`
		GenericRootCompletionEffect       string   `json:"generic_root_completion_effect"`
		RootSafetySchemaPath              string   `json:"root_safety_schema_path"`
		RootSafetySchemaDigest            string   `json:"root_safety_schema_digest"`
		RootSafetyContractPath            string   `json:"root_safety_contract_path"`
		RootSafetyContractDigest          string   `json:"root_safety_contract_digest"`
		RootSafetyEvalPath                string   `json:"root_safety_eval_path"`
		RootSafetyEvalDigest              string   `json:"root_safety_eval_digest"`
		RootSafetyVerifierPath            string   `json:"root_safety_verifier_path"`
		RootSafetyVerifierDigest          string   `json:"root_safety_verifier_digest"`
		RootSafetyNegativePath            string   `json:"root_safety_negative_path"`
		RootSafetyNegativeDigest          string   `json:"root_safety_negative_digest"`
		RootSafetyAuditPath               string   `json:"root_safety_audit_path"`
		RootSafetyAuditDigest             string   `json:"root_safety_audit_digest"`
		RootSafetyProbePath               string   `json:"root_safety_probe_path"`
		RootSafetyProbeDigest             string   `json:"root_safety_probe_digest"`
		RootSafetyRequiredCaseIDs         []string `json:"root_safety_required_case_ids"`
		RootSafetyRequiredOptions         []string `json:"root_safety_required_options"`
		RootSafetyRequiredNonMutation     []string `json:"root_safety_required_non_mutation"`
		RootSafetyRequiredGapObservations []string `json:"root_safety_required_gap_observations"`
		RootSafetyClosureRequirements     []string `json:"root_safety_closure_requirements"`
		RootSafetyStatus                  string   `json:"root_safety_status"`
		RootSafetySymlinkResolution       string   `json:"root_safety_symlink_resolution"`
		RootSafetyOverlapDetection        string   `json:"root_safety_overlap_detection"`
		RootSafetySourceFixApplied        bool     `json:"root_safety_source_fix_applied"`
		RootSafetyFixedEvidenceRefreshed  bool     `json:"root_safety_fixed_evidence_refreshed"`
		RootSafetyVendorRuntime           string   `json:"root_safety_vendor_runtime"`
		RootSafetyAuthorizationEffect     string   `json:"root_safety_authorization_effect"`
		RootSafetyDistributionEffect      string   `json:"root_safety_distribution_effect"`
		RootSafetyCompletionEffect        string   `json:"root_safety_completion_effect"`
		OfflineMissSchemaPath             string   `json:"offline_miss_schema_path"`
		OfflineMissSchemaDigest           string   `json:"offline_miss_schema_digest"`
		OfflineMissContractPath           string   `json:"offline_miss_contract_path"`
		OfflineMissContractDigest         string   `json:"offline_miss_contract_digest"`
		OfflineMissEvalPath               string   `json:"offline_miss_eval_path"`
		OfflineMissEvalDigest             string   `json:"offline_miss_eval_digest"`
		OfflineMissVerifierPath           string   `json:"offline_miss_verifier_path"`
		OfflineMissVerifierDigest         string   `json:"offline_miss_verifier_digest"`
		OfflineMissNegativePath           string   `json:"offline_miss_negative_path"`
		OfflineMissNegativeDigest         string   `json:"offline_miss_negative_digest"`
		OfflineMissAuditPath              string   `json:"offline_miss_audit_path"`
		OfflineMissAuditDigest            string   `json:"offline_miss_audit_digest"`
		OfflineMissProbePath              string   `json:"offline_miss_probe_path"`
		OfflineMissProbeDigest            string   `json:"offline_miss_probe_digest"`
		OfflineMissRequiredCaseIDs        []string `json:"offline_miss_required_case_ids"`
		OfflineMissRequiredNonMutation    []string `json:"offline_miss_required_non_mutation"`
		OfflineMissStatus                 string   `json:"offline_miss_status"`
		OfflineMissSourceFallback         string   `json:"offline_miss_source_fallback"`
		OfflineMissNetworkAccessed        bool     `json:"offline_miss_network_accessed"`
		OfflineMissVendorRuntime          string   `json:"offline_miss_vendor_runtime"`
		OfflineMissAuthorizationEffect    string   `json:"offline_miss_authorization_effect"`
		OfflineMissDistributionEffect     string   `json:"offline_miss_distribution_effect"`
		OfflineMissCompletionEffect       string   `json:"offline_miss_completion_effect"`
		CursorRemediationSchemaPath       string   `json:"cursor_remediation_schema_path"`
		CursorRemediationSchemaDigest     string   `json:"cursor_remediation_schema_digest"`
		CursorRemediationContractPath     string   `json:"cursor_remediation_contract_path"`
		CursorRemediationContractDigest   string   `json:"cursor_remediation_contract_digest"`
		CursorRemediationEvalPath         string   `json:"cursor_remediation_eval_path"`
		CursorRemediationEvalDigest       string   `json:"cursor_remediation_eval_digest"`
		CursorRemediationVerifierPath     string   `json:"cursor_remediation_verifier_path"`
		CursorRemediationVerifierDigest   string   `json:"cursor_remediation_verifier_digest"`
		CursorRemediationNegativePath     string   `json:"cursor_remediation_negative_path"`
		CursorRemediationNegativeDigest   string   `json:"cursor_remediation_negative_digest"`
		CursorRemediationAuditPath        string   `json:"cursor_remediation_audit_path"`
		CursorRemediationAuditDigest      string   `json:"cursor_remediation_audit_digest"`
		CursorRemediationRequiredCaseIDs  []string `json:"cursor_remediation_required_case_ids"`
		CursorRemediationPendingPaths     []string `json:"cursor_remediation_pending_paths"`
		CursorRemediationStatus           string   `json:"cursor_remediation_status"`
		CursorRemediationHeavyStatus      string   `json:"cursor_remediation_heavy_status"`
		CursorRemediationCompletionEffect string   `json:"cursor_remediation_completion_effect"`
		CoreRootLockPath                  string   `json:"core_root_lock_path"`
		CoreRootLockDigest                string   `json:"core_root_lock_digest"`
		CoreRootDefinitiveLockPath        string   `json:"core_root_definitive_lock_path"`
		CoreRootDefinitiveLockDigest      string   `json:"core_root_definitive_lock_digest"`
		CoreRootEvidenceRefsPath          string   `json:"core_root_evidence_reference_path"`
		CoreRootEvidenceRefsDigest        string   `json:"core_root_evidence_reference_digest"`
	} `json:"distribution_boundary"`
	RepositoryAdmission struct {
		RepoContractPath                                  string   `json:"repo_contract_path"`
		EvidencePath                                      string   `json:"evidence_path"`
		GraphPath                                         string   `json:"graph_path"`
		GeneratorPath                                     string   `json:"generator_path"`
		AuditPath                                         string   `json:"audit_path"`
		PublicAuditPath                                   string   `json:"public_audit_path"`
		PublicVerifierPath                                string   `json:"public_verifier_path"`
		PublicNegativePath                                string   `json:"public_negative_audit_path"`
		DCORangeAuditPath                                 string   `json:"dco_range_audit_path"`
		DCORangeNegativePath                              string   `json:"dco_range_negative_audit_path"`
		PublicAttestationPath                             string   `json:"public_attestation_path"`
		PublicSignersPath                                 string   `json:"public_signers_path"`
		PublicValidatorBound                              string   `json:"public_validator_attested_path"`
		PublicWorkflowBound                               string   `json:"public_workflow_attested_path"`
		PublicSignersBound                                string   `json:"public_signers_attested_path"`
		PublicCIBoundary                                  string   `json:"public_ci_boundary"`
		PublicVerification                                string   `json:"public_ci_verification_mode"`
		PublicPlatformCheckout                            string   `json:"public_platform_checkout"`
		PublicLiveRepoValidate                            string   `json:"public_live_repo_validate"`
		DecisionDigest                                    string   `json:"decision_digest"`
		DecisionCommit                                    string   `json:"decision_commit"`
		PlatformCommit                                    string   `json:"platform_commit"`
		PlatformCIRunID                                   int64    `json:"platform_ci_run_id"`
		ControlPlaneCIRunID                               int64    `json:"control_plane_ci_run_id"`
		AllowedOperations                                 []string `json:"allowed_operations"`
		ForbiddenOperations                               []string `json:"forbidden_operations"`
		FleetWrite                                        string   `json:"fleet_write"`
		WorkspaceWrite                                    string   `json:"workspace_write"`
		Push                                              string   `json:"push"`
		PushCheckpointStatus                              string   `json:"push_checkpoint_status"`
		PushCheckpointRequirements                        []string `json:"push_checkpoint_requirements"`
		VerifyTargetRequirements                          []string `json:"verify_target_requirements"`
		VerifyPublicCIRequirements                        []string `json:"verify_public_ci_target_requirements"`
		PublicationAuditBindings                          []string `json:"publication_audit_bound_artifacts"`
		PublicationAuditDistributionClosureFields         []string `json:"publication_audit_distribution_closure_fields"`
		PublicationAuditSupportingTrancheManifestDigest   string   `json:"publication_audit_supporting_tranche_manifest_digest"`
		PublicationAuditClosureRowManifestDigest          string   `json:"publication_audit_closure_row_manifest_digest"`
		PublicationAuditCoreRootInputManifestDigest       string   `json:"publication_audit_core_root_input_manifest_digest"`
		PublicationAuditDistributionClosureManifestDigest string   `json:"publication_audit_distribution_closure_manifest_digest"`
		RepoValidate                                      string   `json:"repo_validate"`
		CompletionEffect                                  string   `json:"completion_effect"`
		DistributionGapEffect                             string   `json:"distribution_gap_effect"`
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
	expectedReadinessCases := []string{
		"owner-managed-live-command-is-not-auto-executed", "owner-decision-packet-retains-six-pending-owner-inputs",
		"production-trust-is-outside-release-assets", "fixture-key-cannot-satisfy-production-trust",
		"tracked-archive-cannot-satisfy-public-fetch", "release-tag-is-bound-to-exact-target-commit",
		"signed-index-and-isolated-runtime-roots-remain-required", "release-and-assets-require-live-receipts",
		"real-subject-fetch-probe-cannot-promote-four-adapter-lifecycle",
		"preflight-has-no-authorization-distribution-or-completion-effect",
		"closure-row-remains-not-run-until-live-evidence-is-current",
	}
	expectedReadinessOwnerInputs := []string{"immutable-release-tag", "exact-target-commit", "published-release-id", "production-trust-store", "real-subject", "evidence-output"}
	expectedReadinessReleaseBindings := []string{"signed-package-index", "detached-index-signature", "real-subject-package-artifacts"}
	expectedReadinessRuntimeRequirements := []string{"repository-external-isolated-install-roots"}
	expectedConflictCases := []string{
		"unmanaged-install-conflict-preserves-user-tree", "yes-does-not-override-unmanaged-conflict",
		"modified-managed-tree-fails-verify", "yes-does-not-override-update-conflict",
		"yes-does-not-override-rollback-conflict", "yes-does-not-override-uninstall-conflict",
		"rejected-operations-retain-tree-and-state", "rejected-operations-leave-no-transaction-residue",
		"all-four-adapters-have-independent-reports", "fixture-proof-has-no-completion-or-distribution-effect",
	}
	expectedAdapterCases := []string{
		"all-four-adapter-manifests-satisfy-schema", "source-and-packaged-adapter-manifests-remain-identical",
		"all-required-cli-operations-remain-present", "all-safety-invariants-remain-required",
		"generic-user-install-remains-explicit-root-only", "cursor-compatibility-paths-remain-conflict-inputs",
		"skill-manifest-cannot-grant-host-authorization", "offline-and-live-substitutions-remain-forbidden",
		"vendor-runtime-and-real-distribution-remain-not-run", "contract-pass-has-no-authorization-distribution-or-completion-effect",
	}
	expectedAdapterOperations := []string{"list", "install-subject", "install-all", "install-target-selection", "update", "verify", "rollback", "uninstall"}
	expectedCleanupCases := []string{
		"selected-subject-cache-is-removed", "selected-subject-transaction-residue-is-removed",
		"other-subject-cache-is-preserved", "other-subject-transaction-residue-is-preserved",
		"unrelated-user-files-are-preserved", "shared-state-lock-is-preserved",
		"cleanup-contract-applies-to-all-four-adapters", "real-cli-probe-has-no-authorization-distribution-or-completion-effect",
	}
	expectedDiscoveryGapCases := []string{
		"all-four-adapters-remain-in-compatibility-denominator", "cursor-manifest-declares-project-claude-compatibility-path",
		"cursor-manifest-declares-project-codex-compatibility-path", "real-cli-reproduces-missing-project-claude-conflict",
		"real-cli-reproduces-missing-project-codex-conflict", "existing-project-skill-remains-byte-preserved",
		"source-fix-requires-fixed-offline-evidence-refresh", "known-gap-cannot-promote-compatibility-distribution-or-completion",
	}
	expectedDiscoveryMissingPaths := []string{".claude/skills/{skill_id}", ".codex/skills/{skill_id}"}
	expectedGenericRootCases := []string{
		"generic-list-requires-explicit-root", "generic-install-subject-requires-explicit-root",
		"generic-install-all-requires-explicit-root", "generic-update-requires-explicit-root",
		"generic-verify-requires-explicit-root", "generic-rollback-requires-explicit-root",
		"generic-uninstall-requires-explicit-root", "generic-root-rejection-precedes-home-state-cache-or-project-mutation",
		"generic-root-probe-has-no-authorization-distribution-or-completion-effect",
	}
	expectedGenericRootCommands := []string{"list", "install-subject", "install-all", "update", "verify", "rollback", "uninstall"}
	expectedGenericRootNonMutation := []string{"home-skill-tree", "project-skill-tree", "installer-state", "artifact-cache"}
	expectedRootSafetyCases := []string{"filesystem-root-is-rejected-as-skill-root", "filesystem-root-is-rejected-as-state-root", "filesystem-root-is-rejected-as-cache-directory", "root-rejection-precedes-index-state-cache-or-skill-mutation", "exact-shared-root-acceptance-is-retained-as-known-gap", "symlink-alias-root-acceptance-is-retained-as-known-gap", "root-safety-gap-does-not-promote-runtime-distribution-or-completion"}
	expectedRootSafetyOptions := []string{"skill-root", "state-root", "cache-dir"}
	expectedRootSafetyNonMutation := []string{"isolated-home", "isolated-project", "installer-state", "artifact-cache"}
	expectedRootSafetyGaps := []string{"exact-shared-root-accepted", "symlink-alias-root-accepted"}
	expectedRootSafetyClosure := []string{"reject-equal-or-overlapping-roots-before-mutation", "canonicalize-existing-symlink-components", "path-specific-negative-fixtures", "regenerate-fixed-signed-offline-lifecycle", "evidence-dependency-gate"}
	expectedOfflineMissCases := []string{"codex-offline-empty-cache-rejected", "claude-code-offline-empty-cache-rejected", "cursor-offline-empty-cache-rejected", "generic-agent-skills-offline-empty-cache-rejected", "offline-cache-miss-precedes-source-or-network-fetch", "offline-cache-miss-preserves-skill-state-and-cache-content", "offline-cache-miss-probe-has-no-authorization-distribution-or-completion-effect"}
	expectedOfflineMissNonMutation := []string{"managed-skill-tree", "installer-state-record", "artifact-cache-content"}
	expectedCursorRemediationCases := []string{"current-conflict-source-digest-is-pinned", "both-cursor-project-compatibility-paths-remain-pending", "fixed-offline-graph-is-current-only-for-pre-fix-source", "source-change-makes-fixed-offline-evidence-stale", "atomic-closure-requires-real-cli-rerun-and-core-gate", "readiness-does-not-promote-compatibility-distribution-or-completion"}
	if len(contract.SourceCommit) != 40 || !sameStrings(contract.RequiredCaseIDs, expectedCases) || !sameStrings(contract.Adapters, expectedAdapters) || contract.OperationBoundary != "verified" || contract.GitHubReleaseFetch != "not-run" || contract.VendorRuntime != "not-run" || contract.SubjectDistribution != "not-run" || contract.SubjectDefinitive != "not-asserted" || contract.DistributionComplete || contract.CompletionEffect != "none" || !sameStrings(contract.ReadinessRequiredCaseIDs, expectedReadinessCases) || !sameStrings(contract.ReadinessOwnerInputs, expectedReadinessOwnerInputs) || !sameStrings(contract.ReadinessReleaseBindings, expectedReadinessReleaseBindings) || !sameStrings(contract.ReadinessRuntimeRequirements, expectedReadinessRuntimeRequirements) || contract.ReadinessStatus != "pass-boundary-only-live-not-run" || contract.ReadinessAuthorizationEffect != "none" || contract.ReadinessDistributionEffect != "none" || contract.ReadinessCompletionEffect != "none" || !sameStrings(contract.ConflictRequiredCaseIDs, expectedConflictCases) || contract.ConflictStatus != "pass-transaction-safety-only" || contract.ConflictAuthorizationEffect != "none" || contract.ConflictDistributionEffect != "none" || contract.ConflictCompletionEffect != "none" || !sameStrings(contract.AdapterRequiredCaseIDs, expectedAdapterCases) || !sameStrings(contract.AdapterRequiredOperations, expectedAdapterOperations) || contract.AdapterContractScope != "static-distribution-contract-only" || contract.AdapterVendorRuntime != "not-run" || contract.AdapterAuthorizationEffect != "none" || contract.AdapterDistributionEffect != "none" || contract.AdapterCompletionEffect != "none" || !sameStrings(contract.CleanupRequiredCaseIDs, expectedCleanupCases) || contract.CleanupScope != "targeted-filesystem-safety-contract-and-real-cli-probe" || contract.CleanupPublicReleaseFetch != "not-run" || contract.CleanupSubjectDistribution != "not-run" || contract.CleanupVendorRuntime != "not-run" || contract.CleanupAuthorizationEffect != "none" || contract.CleanupDistributionEffect != "none" || contract.CleanupCompletionEffect != "none" || !sameStrings(contract.DiscoveryGapRequiredCaseIDs, expectedDiscoveryGapCases) || contract.DiscoveryGapStatus != "incomplete-known-gap-reproduced" || !sameStrings(contract.DiscoveryGapMissingPaths, expectedDiscoveryMissingPaths) || contract.DiscoveryCompatibilityComplete || contract.DiscoveryPublicReleaseFetch != "not-run" || contract.DiscoverySubjectDistribution != "not-run" || contract.DiscoveryVendorRuntime != "not-run" || contract.DiscoveryAuthorizationEffect != "none" || contract.DiscoveryDistributionEffect != "none" || contract.DiscoveryCompletionEffect != "none" || !sameStrings(contract.GenericRootRequiredCaseIDs, expectedGenericRootCases) || !sameStrings(contract.GenericRootRequiredCommands, expectedGenericRootCommands) || !sameStrings(contract.GenericRootRequiredNonMutation, expectedGenericRootNonMutation) || contract.GenericRootStatus != "current-safety-only" || contract.GenericRootVendorRuntime != "not-run" || contract.GenericRootAuthorizationEffect != "none" || contract.GenericRootDistributionEffect != "none" || contract.GenericRootCompletionEffect != "none" || !sameStrings(contract.RootSafetyRequiredCaseIDs, expectedRootSafetyCases) || !sameStrings(contract.RootSafetyRequiredOptions, expectedRootSafetyOptions) || !sameStrings(contract.RootSafetyRequiredNonMutation, expectedRootSafetyNonMutation) || !sameStrings(contract.RootSafetyRequiredGapObservations, expectedRootSafetyGaps) || !sameStrings(contract.RootSafetyClosureRequirements, expectedRootSafetyClosure) || contract.RootSafetyStatus != "filesystem-root-rejected-overlap-gaps-reproduced-incomplete" || contract.RootSafetySymlinkResolution != "known-gap-reproduced-incomplete" || contract.RootSafetyOverlapDetection != "known-gap-reproduced-incomplete" || contract.RootSafetySourceFixApplied || contract.RootSafetyFixedEvidenceRefreshed || contract.RootSafetyVendorRuntime != "not-run" || contract.RootSafetyAuthorizationEffect != "none" || contract.RootSafetyDistributionEffect != "none" || contract.RootSafetyCompletionEffect != "none" {
		return fmt.Errorf("Distribution boundary非後退baselineが不足しています")
	}
	if !sameStrings(contract.OfflineMissRequiredCaseIDs, expectedOfflineMissCases) || !sameStrings(contract.OfflineMissRequiredNonMutation, expectedOfflineMissNonMutation) || contract.OfflineMissStatus != "current-safety-only" || contract.OfflineMissSourceFallback != "forbidden-not-attempted" || contract.OfflineMissNetworkAccessed || contract.OfflineMissVendorRuntime != "not-run" || contract.OfflineMissAuthorizationEffect != "none" || contract.OfflineMissDistributionEffect != "none" || contract.OfflineMissCompletionEffect != "none" {
		return fmt.Errorf("Offline Cache miss非後退baselineが不足しています")
	}
	if !sameStrings(contract.CursorRemediationRequiredCaseIDs, expectedCursorRemediationCases) || !sameStrings(contract.CursorRemediationPendingPaths, expectedDiscoveryMissingPaths) || contract.CursorRemediationStatus != "heavy-rerun-required-before-gap-closure" || contract.CursorRemediationHeavyStatus != "prohibited-current-session-not-run" || contract.CursorRemediationCompletionEffect != "none" {
		return fmt.Errorf("Cursor remediation readiness非後退baselineが不足しています")
	}
	if contract.CoreRootLockPath != "contracts/core.lock.json" || contract.CoreRootLockDigest != "sha256:7ff55ab818347000fdbeded4adebde6ef4ff3510cdb7e359b631b46ebf18a456" || contract.CoreRootDefinitiveLockPath != "contracts/core-definitive-v2.lock.json" || contract.CoreRootDefinitiveLockDigest != "sha256:44e3af3dee83fb9e9d1aedabedcfddf31b8d974440991e04bf40918bdf8efc8e" || contract.CoreRootEvidenceRefsPath != "contracts/evidence-dependency-references.json" || contract.CoreRootEvidenceRefsDigest != "sha256:995de7b05b436304aa72d5cabd0b0f2a39ee57bc71fc5a11472182c2fcc1c949" {
		return fmt.Errorf("Distribution core root inputs非後退baselineが不足しています")
	}
	bindings := []struct{ path, expected string }{
		{contract.ContractPath, contract.ContractDigest}, {contract.EvalSuitePath, contract.EvalSuiteDigest},
		{contract.GeneratorPath, contract.GeneratorDigest}, {contract.VerifierPath, contract.VerifierDigest},
		{contract.NegativeAuditPath, contract.NegativeAuditDigest}, {contract.SummaryPath, contract.SummaryDigest},
		{contract.GraphPath, contract.GraphDigest}, {contract.ClosurePlanPath, contract.ClosurePlanDigest},
		{contract.ReadinessSchemaPath, contract.ReadinessSchemaDigest},
		{contract.ReadinessContractPath, contract.ReadinessContractDigest}, {contract.ReadinessEvalPath, contract.ReadinessEvalDigest},
		{contract.ReadinessDecisionPath, contract.ReadinessDecisionDigest},
		{contract.ReadinessGeneratorPath, contract.ReadinessGeneratorDigest}, {contract.ReadinessVerifierPath, contract.ReadinessVerifierDigest},
		{contract.ReadinessNegativePath, contract.ReadinessNegativeDigest}, {contract.ReadinessLiveRunnerPath, contract.ReadinessLiveRunnerDigest},
		{contract.ReadinessAttestationPath, contract.ReadinessAttestationDigest}, {contract.ReadinessSignaturePath, contract.ReadinessSignatureDigest},
		{contract.ReadinessGraphPath, contract.ReadinessGraphDigest}, {contract.ReadinessClosurePath, contract.ReadinessClosureDigest},
		{contract.ConflictContractPath, contract.ConflictContractDigest}, {contract.ConflictEvalPath, contract.ConflictEvalDigest},
		{contract.ConflictGeneratorPath, contract.ConflictGeneratorDigest}, {contract.ConflictVerifierPath, contract.ConflictVerifierDigest},
		{contract.ConflictNegativePath, contract.ConflictNegativeDigest}, {contract.ConflictSummaryPath, contract.ConflictSummaryDigest},
		{contract.ConflictGraphPath, contract.ConflictGraphDigest}, {contract.ConflictClosurePath, contract.ConflictClosureDigest},
		{contract.AdapterSchemaPath, contract.AdapterSchemaDigest}, {contract.AdapterContractPath, contract.AdapterContractDigest},
		{contract.AdapterEvalPath, contract.AdapterEvalDigest}, {contract.AdapterVerifierPath, contract.AdapterVerifierDigest},
		{contract.AdapterNegativePath, contract.AdapterNegativeDigest},
		{contract.CleanupSchemaPath, contract.CleanupSchemaDigest}, {contract.CleanupContractPath, contract.CleanupContractDigest},
		{contract.CleanupEvalPath, contract.CleanupEvalDigest}, {contract.CleanupVerifierPath, contract.CleanupVerifierDigest},
		{contract.CleanupNegativePath, contract.CleanupNegativeDigest}, {contract.CleanupAuditPath, contract.CleanupAuditDigest},
		{contract.CleanupProbePath, contract.CleanupProbeDigest},
		{contract.DiscoveryGapSchemaPath, contract.DiscoveryGapSchemaDigest}, {contract.DiscoveryGapContractPath, contract.DiscoveryGapContractDigest},
		{contract.DiscoveryGapEvalPath, contract.DiscoveryGapEvalDigest}, {contract.DiscoveryGapVerifierPath, contract.DiscoveryGapVerifierDigest},
		{contract.DiscoveryGapNegativePath, contract.DiscoveryGapNegativeDigest}, {contract.DiscoveryGapAuditPath, contract.DiscoveryGapAuditDigest},
		{contract.DiscoveryGapProbePath, contract.DiscoveryGapProbeDigest},
		{contract.GenericRootSchemaPath, contract.GenericRootSchemaDigest}, {contract.GenericRootContractPath, contract.GenericRootContractDigest},
		{contract.GenericRootEvalPath, contract.GenericRootEvalDigest}, {contract.GenericRootVerifierPath, contract.GenericRootVerifierDigest},
		{contract.GenericRootNegativePath, contract.GenericRootNegativeDigest}, {contract.GenericRootAuditPath, contract.GenericRootAuditDigest},
		{contract.GenericRootProbePath, contract.GenericRootProbeDigest},
		{contract.RootSafetySchemaPath, contract.RootSafetySchemaDigest}, {contract.RootSafetyContractPath, contract.RootSafetyContractDigest},
		{contract.RootSafetyEvalPath, contract.RootSafetyEvalDigest}, {contract.RootSafetyVerifierPath, contract.RootSafetyVerifierDigest},
		{contract.RootSafetyNegativePath, contract.RootSafetyNegativeDigest}, {contract.RootSafetyAuditPath, contract.RootSafetyAuditDigest},
		{contract.RootSafetyProbePath, contract.RootSafetyProbeDigest},
		{contract.OfflineMissSchemaPath, contract.OfflineMissSchemaDigest}, {contract.OfflineMissContractPath, contract.OfflineMissContractDigest},
		{contract.OfflineMissEvalPath, contract.OfflineMissEvalDigest}, {contract.OfflineMissVerifierPath, contract.OfflineMissVerifierDigest},
		{contract.OfflineMissNegativePath, contract.OfflineMissNegativeDigest}, {contract.OfflineMissAuditPath, contract.OfflineMissAuditDigest},
		{contract.OfflineMissProbePath, contract.OfflineMissProbeDigest},
		{contract.CursorRemediationSchemaPath, contract.CursorRemediationSchemaDigest}, {contract.CursorRemediationContractPath, contract.CursorRemediationContractDigest},
		{contract.CursorRemediationEvalPath, contract.CursorRemediationEvalDigest}, {contract.CursorRemediationVerifierPath, contract.CursorRemediationVerifierDigest},
		{contract.CursorRemediationNegativePath, contract.CursorRemediationNegativeDigest}, {contract.CursorRemediationAuditPath, contract.CursorRemediationAuditDigest},
		{contract.CoreRootLockPath, contract.CoreRootLockDigest}, {contract.CoreRootDefinitiveLockPath, contract.CoreRootDefinitiveLockDigest},
		{contract.CoreRootEvidenceRefsPath, contract.CoreRootEvidenceRefsDigest},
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
	var readinessSuite struct {
		Cases []struct{ ID, Status string } `json:"cases"`
	}
	if err := readJSON(resolve(root, contract.ReadinessEvalPath), &readinessSuite); err != nil {
		return err
	}
	readinessCaseIDs := make([]string, 0, len(readinessSuite.Cases))
	for _, item := range readinessSuite.Cases {
		if item.Status != "required" {
			return fmt.Errorf("Public Release Fetch readiness Evalがoptional/disabled化されています: %s", item.ID)
		}
		readinessCaseIDs = append(readinessCaseIDs, item.ID)
	}
	if !sameStrings(readinessCaseIDs, expectedReadinessCases) {
		return fmt.Errorf("Public Release Fetch readiness Eval caseが削除または集約されています")
	}
	var readinessSchema struct {
		Required []string `json:"required"`
	}
	if err := readJSON(resolve(root, contract.ReadinessSchemaPath), &readinessSchema); err != nil {
		return err
	}
	if !sameStrings(readinessSchema.Required, []string{"schema_version", "id", "scope", "repository", "closure_row", "status", "decision_packet", "live_command", "required_live_inputs", "required_release_bindings", "required_runtime_requirements", "required_live_evidence", "forbidden_substitutions", "claim_boundary"}) {
		return fmt.Errorf("Public Release Fetch readiness schemaが縮小されています")
	}
	var readinessContract struct {
		RequiredLiveInputs          []string `json:"required_live_inputs"`
		RequiredReleaseBindings     []string `json:"required_release_bindings"`
		RequiredRuntimeRequirements []string `json:"required_runtime_requirements"`
	}
	if err := readJSON(resolve(root, contract.ReadinessContractPath), &readinessContract); err != nil {
		return err
	}
	if !sameStrings(readinessContract.RequiredLiveInputs, contract.ReadinessOwnerInputs) || !sameStrings(readinessContract.RequiredReleaseBindings, contract.ReadinessReleaseBindings) || !sameStrings(readinessContract.RequiredRuntimeRequirements, contract.ReadinessRuntimeRequirements) {
		return fmt.Errorf("Public Release Fetch readiness input boundaryが縮小または混在しています")
	}
	var readinessAttestation struct {
		Status               string `json:"status"`
		AuthorizationEffect  string `json:"authorization_effect"`
		DistributionEffect   string `json:"distribution_effect"`
		CompletionEffect     string `json:"completion_effect"`
		DistributionComplete bool   `json:"distribution_complete"`
		SubjectDefinitive    string `json:"subject_definitive"`
		Observation          struct {
			NetworkAccessed        bool   `json:"network_accessed"`
			ExternalWritePerformed bool   `json:"external_write_performed"`
			GitHubReleaseFetch     string `json:"github_release_fetch"`
			OwnerManagedCommand    string `json:"owner_managed_live_command"`
		} `json:"observation"`
		InputBoundary struct {
			OwnerDecisionInputs []string `json:"owner_decision_inputs"`
			ReleaseBindings     []string `json:"release_bindings"`
			RuntimeRequirements []string `json:"runtime_requirements"`
		} `json:"input_boundary"`
	}
	if err := readJSON(resolve(root, contract.ReadinessAttestationPath), &readinessAttestation); err != nil {
		return err
	}
	if readinessAttestation.Status != "pass-boundary-only-live-not-run" || readinessAttestation.AuthorizationEffect != "none" || readinessAttestation.DistributionEffect != "none" || readinessAttestation.CompletionEffect != "none" || readinessAttestation.DistributionComplete || readinessAttestation.SubjectDefinitive != "not-asserted" || readinessAttestation.Observation.NetworkAccessed || readinessAttestation.Observation.ExternalWritePerformed || readinessAttestation.Observation.GitHubReleaseFetch != "not-run" || readinessAttestation.Observation.OwnerManagedCommand != "required-not-run" || !sameStrings(readinessAttestation.InputBoundary.OwnerDecisionInputs, contract.ReadinessOwnerInputs) || !sameStrings(readinessAttestation.InputBoundary.ReleaseBindings, contract.ReadinessReleaseBindings) || !sameStrings(readinessAttestation.InputBoundary.RuntimeRequirements, contract.ReadinessRuntimeRequirements) {
		return fmt.Errorf("Public Release Fetch readinessがlive成功または権限・配布・完成効果へ昇格しています")
	}
	var readinessClosure struct {
		Baseline struct {
			DistributionGapZero bool   `json:"distribution_gap_zero"`
			SubjectDefinitive   string `json:"subject_definitive"`
		} `json:"baseline"`
		CompletedTranches []any `json:"completed_tranches"`
		Rows              []struct {
			ID, Status, Preflight string
		} `json:"rows"`
	}
	if err := readJSON(resolve(root, contract.ReadinessClosurePath), &readinessClosure); err != nil {
		return err
	}
	if readinessClosure.Baseline.DistributionGapZero || readinessClosure.Baseline.SubjectDefinitive != "not-asserted" || len(readinessClosure.CompletedTranches) != 0 || len(readinessClosure.Rows) != 1 || readinessClosure.Rows[0].ID != "public-release-fetch" || readinessClosure.Rows[0].Status != "not-run" || readinessClosure.Rows[0].Preflight != "pass-boundary-only" {
		return fmt.Errorf("Public Release Fetch readiness Closureが昇格または縮小されています")
	}
	var conflictSuite struct {
		Cases []struct{ ID, Status string } `json:"cases"`
	}
	if err := readJSON(resolve(root, contract.ConflictEvalPath), &conflictSuite); err != nil {
		return err
	}
	conflictCaseIDs := make([]string, 0, len(conflictSuite.Cases))
	for _, item := range conflictSuite.Cases {
		if item.Status != "required" {
			return fmt.Errorf("Conflict preservation Evalがoptional/disabled化されています: %s", item.ID)
		}
		conflictCaseIDs = append(conflictCaseIDs, item.ID)
	}
	if !sameStrings(conflictCaseIDs, expectedConflictCases) {
		return fmt.Errorf("Conflict preservation Eval caseが削除または集約されています")
	}
	var conflictSummary struct {
		Status               string   `json:"status"`
		Adapters             []string `json:"adapters"`
		AdapterPassed        int      `json:"adapter_passed"`
		ActualCLIProcesses   bool     `json:"actual_cli_processes"`
		NetworkAccessed      bool     `json:"network_accessed"`
		PublicReleaseFetch   string   `json:"public_release_fetch"`
		SubjectDistribution  string   `json:"real_subject_package_distribution"`
		VendorRuntime        string   `json:"vendor_agent_runtime"`
		SubjectDefinitive    string   `json:"subject_definitive"`
		DistributionComplete bool     `json:"distribution_complete"`
		AuthorizationEffect  string   `json:"authorization_effect"`
		DistributionEffect   string   `json:"distribution_effect"`
		CompletionEffect     string   `json:"completion_effect"`
		YesConflictOverride  string   `json:"yes_conflict_override"`
	}
	if err := readJSON(resolve(root, contract.ConflictSummaryPath), &conflictSummary); err != nil {
		return err
	}
	if conflictSummary.Status != "pass-transaction-safety-only" || !sameStrings(conflictSummary.Adapters, expectedAdapters) || conflictSummary.AdapterPassed != 4 || !conflictSummary.ActualCLIProcesses || conflictSummary.NetworkAccessed || conflictSummary.PublicReleaseFetch != "not-run" || conflictSummary.SubjectDistribution != "not-run" || conflictSummary.VendorRuntime != "not-run" || conflictSummary.SubjectDefinitive != "not-asserted" || conflictSummary.DistributionComplete || conflictSummary.AuthorizationEffect != "none" || conflictSummary.DistributionEffect != "none" || conflictSummary.CompletionEffect != "none" || conflictSummary.YesConflictOverride != "forbidden-and-rejected" {
		return fmt.Errorf("Conflict preservation Evidenceが昇格または縮小されています")
	}
	var adapterSuite struct {
		Cases []struct{ ID, Status string } `json:"cases"`
	}
	if err := readJSON(resolve(root, contract.AdapterEvalPath), &adapterSuite); err != nil {
		return err
	}
	adapterCaseIDs := make([]string, 0, len(adapterSuite.Cases))
	for _, item := range adapterSuite.Cases {
		if item.Status != "required" {
			return fmt.Errorf("Adapter lifecycle Evalがoptional/disabled化されています: %s", item.ID)
		}
		adapterCaseIDs = append(adapterCaseIDs, item.ID)
	}
	if !sameStrings(adapterCaseIDs, expectedAdapterCases) {
		return fmt.Errorf("Adapter lifecycle Eval caseが削除または集約されています")
	}
	var adapterContract struct {
		Scope              string   `json:"scope"`
		RequiredOperations []string `json:"required_cli_operations"`
		Adapters           []struct {
			ID                   string `json:"id"`
			ManifestPath         string `json:"manifest_path"`
			PackagedManifestPath string `json:"packaged_manifest_path"`
		} `json:"adapters"`
		ClaimBoundary struct {
			PublicReleaseFetch   string `json:"public_release_fetch"`
			SubjectDistribution  string `json:"real_subject_package_distribution"`
			VendorRuntime        string `json:"vendor_agent_runtime"`
			SubjectDefinitive    string `json:"subject_definitive"`
			AuthorizationEffect  string `json:"authorization_effect"`
			DistributionEffect   string `json:"distribution_effect"`
			CompletionEffect     string `json:"completion_effect"`
			DistributionComplete bool   `json:"distribution_complete"`
		} `json:"claim_boundary"`
	}
	if err := readJSON(resolve(root, contract.AdapterContractPath), &adapterContract); err != nil {
		return err
	}
	claim := adapterContract.ClaimBoundary
	if adapterContract.Scope != "static-distribution-contract-only" || !sameStrings(adapterContract.RequiredOperations, expectedAdapterOperations) || len(adapterContract.Adapters) != 4 || claim.PublicReleaseFetch != "not-run" || claim.SubjectDistribution != "not-run" || claim.VendorRuntime != "not-run" || claim.SubjectDefinitive != "not-asserted" || claim.AuthorizationEffect != "none" || claim.DistributionEffect != "none" || claim.CompletionEffect != "none" || claim.DistributionComplete {
		return fmt.Errorf("Adapter lifecycle contractが昇格または縮小されています")
	}
	for index, adapter := range adapterContract.Adapters {
		if adapter.ID != expectedAdapters[index] || !safeRelative(adapter.ManifestPath) || !safeRelative(adapter.PackagedManifestPath) {
			return fmt.Errorf("Adapter lifecycle manifest分母が不正です: %s", adapter.ID)
		}
		source, sourceErr := os.ReadFile(resolve(root, adapter.ManifestPath))
		packaged, packagedErr := os.ReadFile(resolve(root, adapter.PackagedManifestPath))
		if sourceErr != nil || packagedErr != nil || !bytes.Equal(source, packaged) {
			return fmt.Errorf("Adapter lifecycle source/package manifestがdriftしています: %s", adapter.ID)
		}
	}
	var discoverySuite struct {
		Cases []struct{ ID, Status string } `json:"cases"`
	}
	if err := readJSON(resolve(root, contract.DiscoveryGapEvalPath), &discoverySuite); err != nil {
		return err
	}
	discoveryCaseIDs := make([]string, 0, len(discoverySuite.Cases))
	for _, item := range discoverySuite.Cases {
		if item.Status != "required" {
			return fmt.Errorf("Adapter discovery conflict Gap Evalがoptional/disabled化されています: %s", item.ID)
		}
		discoveryCaseIDs = append(discoveryCaseIDs, item.ID)
	}
	if !sameStrings(discoveryCaseIDs, expectedDiscoveryGapCases) {
		return fmt.Errorf("Adapter discovery conflict Gap Eval caseが削除または集約されています")
	}
	var discoveryGap struct {
		Status        string   `json:"status"`
		Adapters      []string `json:"adapters"`
		MissingPaths  []string `json:"missing_required_project_conflict_paths"`
		ClaimBoundary struct {
			AdapterCompatibilityComplete bool   `json:"adapter_compatibility_complete"`
			PublicReleaseFetch           string `json:"public_release_fetch"`
			SubjectDistribution          string `json:"real_subject_package_distribution"`
			VendorRuntime                string `json:"vendor_agent_runtime"`
			AuthorizationEffect          string `json:"authorization_effect"`
			DistributionEffect           string `json:"distribution_effect"`
			CompletionEffect             string `json:"completion_effect"`
			DistributionComplete         bool   `json:"distribution_complete"`
		} `json:"claim_boundary"`
	}
	if err := readJSON(resolve(root, contract.DiscoveryGapContractPath), &discoveryGap); err != nil {
		return err
	}
	discoveryClaim := discoveryGap.ClaimBoundary
	if discoveryGap.Status != "incomplete-known-gap-reproduced" || !sameStrings(discoveryGap.Adapters, expectedAdapters) || !sameStrings(discoveryGap.MissingPaths, expectedDiscoveryMissingPaths) || discoveryClaim.AdapterCompatibilityComplete || discoveryClaim.PublicReleaseFetch != "not-run" || discoveryClaim.SubjectDistribution != "not-run" || discoveryClaim.VendorRuntime != "not-run" || discoveryClaim.AuthorizationEffect != "none" || discoveryClaim.DistributionEffect != "none" || discoveryClaim.CompletionEffect != "none" || discoveryClaim.DistributionComplete {
		return fmt.Errorf("Adapter discovery conflict Gapが隠蔽または完成へ昇格されています")
	}
	var genericRootSuite struct {
		Cases []struct{ ID, Status string } `json:"cases"`
	}
	if err := readJSON(resolve(root, contract.GenericRootEvalPath), &genericRootSuite); err != nil {
		return err
	}
	genericRootCaseIDs := make([]string, 0, len(genericRootSuite.Cases))
	for _, item := range genericRootSuite.Cases {
		if item.Status != "required" {
			return fmt.Errorf("Generic explicit-root Evalがoptional/disabled化されています: %s", item.ID)
		}
		genericRootCaseIDs = append(genericRootCaseIDs, item.ID)
	}
	if !sameStrings(genericRootCaseIDs, expectedGenericRootCases) {
		return fmt.Errorf("Generic explicit-root Eval caseが削除または集約されています")
	}
	var genericRoot struct {
		Status              string   `json:"status"`
		Target              string   `json:"target"`
		AdapterDenominator  []string `json:"adapter_denominator"`
		RequiredCommands    []string `json:"required_commands"`
		RequiredNonMutation []string `json:"required_non_mutation"`
		ClaimBoundary       struct {
			GenericExplicitRootEnforced bool   `json:"generic_explicit_root_enforced"`
			VendorRuntime               string `json:"vendor_agent_runtime"`
			PublicReleaseFetch          string `json:"public_release_fetch"`
			SubjectDistribution         string `json:"real_subject_package_distribution"`
			AuthorizationEffect         string `json:"authorization_effect"`
			DistributionEffect          string `json:"distribution_effect"`
			CompletionEffect            string `json:"completion_effect"`
			DistributionComplete        bool   `json:"distribution_complete"`
		} `json:"claim_boundary"`
	}
	if err := readJSON(resolve(root, contract.GenericRootContractPath), &genericRoot); err != nil {
		return err
	}
	genericClaim := genericRoot.ClaimBoundary
	if genericRoot.Status != "current-safety-only" || genericRoot.Target != "generic-agent-skills" || !sameStrings(genericRoot.AdapterDenominator, expectedAdapters) || !sameStrings(genericRoot.RequiredCommands, expectedGenericRootCommands) || !sameStrings(genericRoot.RequiredNonMutation, expectedGenericRootNonMutation) || !genericClaim.GenericExplicitRootEnforced || genericClaim.VendorRuntime != "not-run" || genericClaim.PublicReleaseFetch != "not-run" || genericClaim.SubjectDistribution != "not-run" || genericClaim.AuthorizationEffect != "none" || genericClaim.DistributionEffect != "none" || genericClaim.CompletionEffect != "none" || genericClaim.DistributionComplete {
		return fmt.Errorf("Generic explicit-root境界が縮小または完成へ昇格されています")
	}
	var rootSafety struct {
		Status                  string   `json:"status"`
		ProtectedRoot           string   `json:"protected_root"`
		RequiredOptions         []string `json:"required_options"`
		RequiredNonMutation     []string `json:"required_non_mutation"`
		RequiredGapObservations []string `json:"required_gap_observations"`
		ClosureRequirements     []string `json:"closure_requirements"`
		ClaimBoundary           struct {
			FilesystemRootRejected bool   `json:"filesystem_root_rejected"`
			SymlinkResolution      string `json:"symlink_resolution"`
			PathOverlapDetection   string `json:"path_overlap_detection"`
			SourceFixApplied       bool   `json:"source_fix_applied"`
			FixedEvidenceRefreshed bool   `json:"fixed_offline_evidence_refreshed"`
			VendorRuntime          string `json:"vendor_agent_runtime"`
			PublicReleaseFetch     string `json:"public_release_fetch"`
			SubjectDistribution    string `json:"real_subject_package_distribution"`
			AuthorizationEffect    string `json:"authorization_effect"`
			DistributionEffect     string `json:"distribution_effect"`
			CompletionEffect       string `json:"completion_effect"`
			DistributionComplete   bool   `json:"distribution_complete"`
		} `json:"claim_boundary"`
	}
	if err := readJSON(resolve(root, contract.RootSafetyContractPath), &rootSafety); err != nil {
		return err
	}
	var rootSafetySuite struct {
		Cases []struct{ ID, Status string } `json:"cases"`
	}
	if err := readJSON(resolve(root, contract.RootSafetyEvalPath), &rootSafetySuite); err != nil {
		return err
	}
	rootSafetyCaseIDs := make([]string, 0, len(rootSafetySuite.Cases))
	for _, item := range rootSafetySuite.Cases {
		if item.Status != "required" {
			return fmt.Errorf("Installer root safety Evalがoptional/disabled化されています: %s", item.ID)
		}
		rootSafetyCaseIDs = append(rootSafetyCaseIDs, item.ID)
	}
	rootClaim := rootSafety.ClaimBoundary
	if !sameStrings(rootSafetyCaseIDs, expectedRootSafetyCases) || rootSafety.Status != contract.RootSafetyStatus || rootSafety.ProtectedRoot != "filesystem-root" || !sameStrings(rootSafety.RequiredOptions, expectedRootSafetyOptions) || !sameStrings(rootSafety.RequiredNonMutation, expectedRootSafetyNonMutation) || !sameStrings(rootSafety.RequiredGapObservations, contract.RootSafetyRequiredGapObservations) || !sameStrings(rootSafety.ClosureRequirements, contract.RootSafetyClosureRequirements) || !rootClaim.FilesystemRootRejected || rootClaim.SymlinkResolution != contract.RootSafetySymlinkResolution || rootClaim.PathOverlapDetection != contract.RootSafetyOverlapDetection || rootClaim.SourceFixApplied != contract.RootSafetySourceFixApplied || rootClaim.FixedEvidenceRefreshed != contract.RootSafetyFixedEvidenceRefreshed || rootClaim.VendorRuntime != "not-run" || rootClaim.PublicReleaseFetch != "not-run" || rootClaim.SubjectDistribution != "not-run" || rootClaim.AuthorizationEffect != "none" || rootClaim.DistributionEffect != "none" || rootClaim.CompletionEffect != "none" || rootClaim.DistributionComplete {
		return fmt.Errorf("Installer root safety境界が縮小または完成へ昇格されています")
	}
	var offlineMiss struct {
		Status              string   `json:"status"`
		AdapterDenominator  []string `json:"adapter_denominator"`
		RequiredNonMutation []string `json:"required_non_mutation"`
		ClaimBoundary       struct {
			OfflineCacheMissRejected bool   `json:"offline_cache_miss_rejected"`
			SourceFallback           string `json:"source_fallback"`
			NetworkAccessed          bool   `json:"network_accessed"`
			VendorRuntime            string `json:"vendor_agent_runtime"`
			PublicReleaseFetch       string `json:"public_release_fetch"`
			SubjectDistribution      string `json:"real_subject_package_distribution"`
			AuthorizationEffect      string `json:"authorization_effect"`
			DistributionEffect       string `json:"distribution_effect"`
			CompletionEffect         string `json:"completion_effect"`
			DistributionComplete     bool   `json:"distribution_complete"`
		} `json:"claim_boundary"`
	}
	if err := readJSON(resolve(root, contract.OfflineMissContractPath), &offlineMiss); err != nil {
		return err
	}
	var offlineMissSuite struct {
		Cases []struct{ ID, Status string } `json:"cases"`
	}
	if err := readJSON(resolve(root, contract.OfflineMissEvalPath), &offlineMissSuite); err != nil {
		return err
	}
	offlineMissCaseIDs := make([]string, 0, len(offlineMissSuite.Cases))
	for _, item := range offlineMissSuite.Cases {
		if item.Status != "required" {
			return fmt.Errorf("Offline Cache miss Evalがoptional/disabled化されています: %s", item.ID)
		}
		offlineMissCaseIDs = append(offlineMissCaseIDs, item.ID)
	}
	offlineClaim := offlineMiss.ClaimBoundary
	if !sameStrings(offlineMissCaseIDs, expectedOfflineMissCases) || offlineMiss.Status != "current-safety-only" || !sameStrings(offlineMiss.AdapterDenominator, expectedAdapters) || !sameStrings(offlineMiss.RequiredNonMutation, expectedOfflineMissNonMutation) || !offlineClaim.OfflineCacheMissRejected || offlineClaim.SourceFallback != "forbidden-not-attempted" || offlineClaim.NetworkAccessed || offlineClaim.VendorRuntime != "not-run" || offlineClaim.PublicReleaseFetch != "not-run" || offlineClaim.SubjectDistribution != "not-run" || offlineClaim.AuthorizationEffect != "none" || offlineClaim.DistributionEffect != "none" || offlineClaim.CompletionEffect != "none" || offlineClaim.DistributionComplete {
		return fmt.Errorf("Offline Cache miss境界が縮小または完成へ昇格されています")
	}
	var cursorRemediation struct {
		Status       string   `json:"status"`
		PendingPaths []string `json:"pending_project_conflict_paths"`
		HeavyRerun   struct {
			Status string `json:"status"`
		} `json:"heavy_rerun"`
		ClaimBoundary struct {
			SourceFixApplied      bool   `json:"source_fix_applied"`
			EvidenceRefreshed     bool   `json:"fixed_offline_evidence_refreshed"`
			CompatibilityComplete bool   `json:"adapter_compatibility_complete"`
			ProductionTrust       string `json:"production_trust_store"`
			CompletionEffect      string `json:"completion_effect"`
			DistributionComplete  bool   `json:"distribution_complete"`
		} `json:"claim_boundary"`
	}
	if err := readJSON(resolve(root, contract.CursorRemediationContractPath), &cursorRemediation); err != nil {
		return err
	}
	var cursorRemediationSuite struct {
		Cases []struct{ ID, Status string } `json:"cases"`
	}
	if err := readJSON(resolve(root, contract.CursorRemediationEvalPath), &cursorRemediationSuite); err != nil {
		return err
	}
	cursorRemediationCaseIDs := make([]string, 0, len(cursorRemediationSuite.Cases))
	for _, item := range cursorRemediationSuite.Cases {
		if item.Status != "required" {
			return fmt.Errorf("Cursor remediation Evalがoptional/disabled化されています: %s", item.ID)
		}
		cursorRemediationCaseIDs = append(cursorRemediationCaseIDs, item.ID)
	}
	remediationClaim := cursorRemediation.ClaimBoundary
	if !sameStrings(cursorRemediationCaseIDs, expectedCursorRemediationCases) || cursorRemediation.Status != "heavy-rerun-required-before-gap-closure" || !sameStrings(cursorRemediation.PendingPaths, expectedDiscoveryMissingPaths) || cursorRemediation.HeavyRerun.Status != "prohibited-current-session-not-run" || remediationClaim.SourceFixApplied || remediationClaim.EvidenceRefreshed || remediationClaim.CompatibilityComplete || remediationClaim.ProductionTrust != "not-provided" || remediationClaim.CompletionEffect != "none" || remediationClaim.DistributionComplete {
		return fmt.Errorf("Cursor remediation readinessがGapまたはheavy rerunを隠蔽しています")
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
	if !sameStrings(contract.VerifyTargetRequirements, []string{"publication-audit", "verify-evidence"}) || !sameStrings(contract.VerifyPublicCIRequirements, []string{"publication-audit", "verify-evidence"}) {
		return fmt.Errorf("Repository admission verify entrypoint非後退baselineが不足しています")
	}
	if !sameStrings(contract.PublicationAuditBindings, []string{"public_release_readiness_schema", "public_release_readiness_contract", "public_release_readiness_decision", "real_subject_preflight_schema", "real_subject_preflight_contract", "vendor_runtime_preflight_schema", "vendor_runtime_preflight_contract", "publication_candidate_schema", "publication_candidate_contract", "publication_candidate_materializer", "publication_candidate_verifier", "publication_content_audit", "publication_candidate_audit", "publication_candidate_negative", "publication_replay_schema", "publication_replay_contract", "publication_replay_verifier", "publication_replay_audit", "publication_replay_negative", "core_lock", "core_definitive_lock", "evidence_dependency_references", "makefile", "publication_audit"}) {
		return fmt.Errorf("Repository admission publication audit binding非後退baselineが不足しています")
	}
	if !sameStrings(contract.PublicationAuditDistributionClosureFields, []string{"required_e2e_output_sets", "required_e2e_output_files"}) {
		return fmt.Errorf("Repository admission publication audit distribution closure field baselineが不足しています")
	}
	if contract.PublicationAuditSupportingTrancheManifestDigest != "sha256:1b6307464f6b353e8b892d14778c5c8c7c8951059c4db0f4eb95ed8b9218f127" {
		return fmt.Errorf("Repository admission publication audit supporting tranche manifest digest baselineが不足しています")
	}
	if contract.PublicationAuditClosureRowManifestDigest != "sha256:60b53d3d3d723393d603fc17204682cf93bd9f30742109a979e510693ab2d349" {
		return fmt.Errorf("Repository admission publication audit closure row manifest digest baselineが不足しています")
	}
	if contract.PublicationAuditCoreRootInputManifestDigest != "sha256:0a20591f93d16a6f10d18ec872b6d1ae6deb04cdd3946b013b1b9025c01b5565" {
		return fmt.Errorf("Repository admission publication audit core root manifest digest baselineが不足しています")
	}
	if contract.PublicationAuditDistributionClosureManifestDigest != "sha256:3705cad1b56d30eae8b70f9027def259e5267b0f1456148da3708fc9b45151ba" {
		return fmt.Errorf("Repository admission publication audit distribution closure manifest digest baselineが不足しています")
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
	publicationAudit, err := os.ReadFile(resolve(root, "scripts/publication-audit.sh"))
	if err != nil {
		return fmt.Errorf("publication auditを読めません: %w", err)
	}
	publicationAuditText := string(publicationAudit)
	for _, item := range contract.PublicationAuditBindings {
		if !strings.Contains(publicationAuditText, ".artifact_digests."+item) {
			return fmt.Errorf("publication auditがrequired artifact digestを拘束していません: %s", item)
		}
	}
	for _, item := range contract.PublicationAuditDistributionClosureFields {
		if !strings.Contains(publicationAuditText, ".distribution_closure_orchestration."+item) {
			return fmt.Errorf("publication auditがdistribution closure summary fieldを拘束していません: %s", item)
		}
	}
	if !strings.Contains(publicationAuditText, `.distribution_closure_orchestration.supporting_tranche_manifest_digest == "`+contract.PublicationAuditSupportingTrancheManifestDigest+`"`) {
		return fmt.Errorf("publication auditがsupporting tranche manifest digestを拘束していません")
	}
	if !strings.Contains(publicationAuditText, `.distribution_closure_orchestration.closure_row_manifest_digest == "`+contract.PublicationAuditClosureRowManifestDigest+`"`) {
		return fmt.Errorf("publication auditがclosure row manifest digestを拘束していません")
	}
	if !strings.Contains(publicationAuditText, `.distribution_closure_orchestration.required_e2e_output_manifest_digest == "`+contract.PublicationAuditDistributionClosureManifestDigest+`"`) {
		return fmt.Errorf("publication auditがdistribution closure manifest digestを拘束していません")
	}
	if !strings.Contains(publicationAuditText, `.distribution_closure_orchestration.core_root_input_manifest_digest == "`+contract.PublicationAuditCoreRootInputManifestDigest+`"`) {
		return fmt.Errorf("publication auditがcore root input manifest digestを拘束していません")
	}
	if !strings.Contains(publicationAuditText, `--arg publication_audit_digest "$publication_audit_digest"`) || !strings.Contains(publicationAuditText, `.artifact_digests.publication_audit == $publication_audit_digest`) {
		return fmt.Errorf("publication auditが自己digest拘束を保持していません")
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
	makefileData, err := os.ReadFile(resolve(root, "Makefile"))
	if err != nil {
		return fmt.Errorf("Makefileを検証できません: %w", err)
	}
	makefile := string(makefileData)
	if !makeTargetHasRequirements(makefile, "verify", contract.VerifyTargetRequirements) {
		return fmt.Errorf("local verify targetがpublication audit/evidence verifyを欠いています")
	}
	if !makeTargetHasRequirements(makefile, "verify-public-ci", contract.VerifyPublicCIRequirements) {
		return fmt.Errorf("public CI verify targetがpublication audit/evidence verifyを欠いています")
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
	if len(base.EvidenceDependency.CoreCommit) != 40 || base.EvidenceDependency.AdapterHandling != "fail-closed-and-route-actual-rerun" || len(base.EvidenceDependency.RequiredCaseIDs) != 15 || len(base.EvidenceDependency.InputKinds) != 4 || len(base.EvidenceDependency.RequiredStructures) != 2 || len(base.EvidenceDependency.ForbiddenActions) != 4 || len(base.EvidenceDependency.FailClosedOutputs) != 2 || base.EvidenceDependency.FixtureGraphPath == "" || base.EvidenceDependency.FixtureCurrentVersion != "v1.0.0" || base.EvidenceDependency.FixtureCurrentStatus != "current-gate-passed" || base.EvidenceDependency.LegacyStatus != "missing-graph-fail-closed" || base.EvidenceDependency.FrontendStatus != "missing-graph-fail-closed" || base.EvidenceDependency.ArgocdStatus != "stale-fail-closed" || base.EvidenceDependency.RabbitMQStatus != "stale-fail-closed" || base.EvidenceDependency.ClosureGraphStatus != "current-orchestration-gaps-retained" || !safeRelative(base.EvidenceDependency.ClosureGraphPath) || len(base.EvidenceDependency.ClosureGraphDigest) != 71 {
		return fmt.Errorf("Evidence Dependency非後退baselineが不足しています")
	}
	closureGraphData, err := os.ReadFile(resolve(root, base.EvidenceDependency.ClosureGraphPath))
	if err != nil || digestBytes(closureGraphData) != base.EvidenceDependency.ClosureGraphDigest {
		return fmt.Errorf("Distribution closure orchestration graphがdriftしています")
	}
	var closureGraph struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(closureGraphData, &closureGraph); err != nil || closureGraph.Status != base.EvidenceDependency.ClosureGraphStatus {
		return fmt.Errorf("Distribution closure orchestration graph状態が不正です")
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

func makeTargetHasRequirements(makefile string, target string, required []string) bool {
	prefix := target + ":"
	lines := strings.Split(makefile, "\n")
	for index, line := range lines {
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		block := []string{line}
		for next := index + 1; next < len(lines); next++ {
			current := lines[next]
			if strings.TrimSpace(current) == "" {
				block = append(block, current)
				continue
			}
			if strings.HasPrefix(current, "\t") || strings.HasPrefix(current, " ") {
				block = append(block, current)
				continue
			}
			break
		}
		text := strings.Join(block, "\n")
		for _, item := range required {
			if !strings.Contains(text, item) {
				return false
			}
		}
		return true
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
