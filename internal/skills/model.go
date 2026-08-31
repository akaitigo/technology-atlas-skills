package skills

import "time"

const StateSchemaVersion = 1

type PackageIndex struct {
	SchemaVersion      int            `json:"schema_version"`
	Sequence           int            `json:"sequence"`
	GeneratedAt        string         `json:"generated_at"`
	ExpiresAt          string         `json:"expires_at"`
	SubjectDenominator *ArtifactProof `json:"subject_denominator,omitempty"`
	Subjects           []SubjectEntry `json:"subjects"`
	Packages           []PackageEntry `json:"packages"`
}

type SubjectEntry struct {
	Subject            string                  `json:"subject"`
	AtlasID            string                  `json:"atlas_id"`
	RouterID           string                  `json:"router_id,omitempty"`
	Source             string                  `json:"source"`
	SourceStatus       string                  `json:"source_status,omitempty"`
	Adapters           []string                `json:"adapters"`
	DepthParity        DepthParity             `json:"depth_parity"`
	AuthorityReview    *AuthorityReview        `json:"authority_review,omitempty"`
	DefinitiveEval     *DefinitiveEval         `json:"definitive_eval"`
	EvidenceDependency *EvidenceDependency     `json:"evidence_dependency"`
	CoreDefinitive     *CoreDefinitiveContract `json:"core_definitive"`
}

type PackageEntry struct {
	Subject            string                          `json:"subject"`
	AtlasID            string                          `json:"atlas_id"`
	AtlasRelease       string                          `json:"atlas_release"`
	Version            string                          `json:"version"`
	RouterID           string                          `json:"router_id"`
	Adapters           []string                        `json:"adapters"`
	Compatibility      map[string]AdapterCompatibility `json:"compatibility"`
	Completion         CompletionSemantics             `json:"completion"`
	DepthParity        DepthParity                     `json:"depth_parity"`
	AuthorityReview    *AuthorityReview                `json:"authority_review,omitempty"`
	DefinitiveEval     *DefinitiveEval                 `json:"definitive_eval"`
	EvidenceDependency *EvidenceDependency             `json:"evidence_dependency"`
	CoreDefinitive     *CoreDefinitiveContract         `json:"core_definitive"`
	Source             string                          `json:"source"`
	Binding            ReleaseBinding                  `json:"release_binding"`
	Artifact           ArtifactEntry                   `json:"artifact"`
}

type CoreDefinitiveContract struct {
	SchemaVersion          int           `json:"schema_version"`
	ContractState          string        `json:"contract_state"`
	CoreCommit             string        `json:"core_commit"`
	DefinitiveGateVersion  int           `json:"definitive_gate_version"`
	BoundedCompletionClass string        `json:"bounded_completion_class"`
	SubjectDefinitiveClass string        `json:"subject_definitive_class"`
	V1CertificateHandling  string        `json:"v1_certificate_handling"`
	PromotionPolicy        string        `json:"promotion_policy"`
	RequiredGapDimensions  []string      `json:"required_gap_dimensions"`
	Reference              ArtifactProof `json:"reference"`
}

type EvidenceDependency struct {
	SchemaVersion        int                      `json:"schema_version"`
	Status               string                   `json:"status"`
	ContractState        string                   `json:"contract_state"`
	CoreCommit           string                   `json:"core_commit"`
	GateCommand          string                   `json:"gate_command"`
	InputKinds           []string                 `json:"input_kinds"`
	Policy               EvidenceDependencyPolicy `json:"policy"`
	RequiredStructures   []string                 `json:"required_structures"`
	ForbiddenActions     []string                 `json:"forbidden_actions"`
	CompletionAnswer     string                   `json:"completion_answer"`
	RecommendationAnswer string                   `json:"recommendation_answer"`
	Graph                *ArtifactProof           `json:"graph,omitempty"`
	RerunRoute           EvidenceRerunRoute       `json:"rerun_route"`
	References           []DepthReference         `json:"references"`
}

type EvidenceDependencyPolicy struct {
	TransitiveStaleness           bool `json:"transitive_staleness"`
	DigestOnlyClosureForbidden    bool `json:"digest_only_closure_forbidden"`
	ActualRerunRequired           bool `json:"actual_rerun_required"`
	MissingRerunTargetsFail       bool `json:"missing_rerun_targets_fail"`
	ProofStructureInvariant       bool `json:"proof_structure_invariant"`
	ClosurePlanStructureInvariant bool `json:"closure_plan_structure_invariant"`
}

type EvidenceRerunRoute struct {
	Status        string   `json:"status"`
	Subject       string   `json:"subject"`
	AtlasID       string   `json:"atlas_id"`
	Procedure     string   `json:"procedure"`
	Authorization string   `json:"authorization"`
	Commands      []string `json:"commands"`
}

type DefinitiveEval struct {
	SchemaVersion           int                      `json:"schema_version"`
	Status                  string                   `json:"status"`
	SemanticScope           string                   `json:"semantic_scope"`
	OutcomeCount            int                      `json:"outcome_count"`
	SurfaceCount            int                      `json:"surface_count"`
	MatrixCells             int                      `json:"matrix_cells"`
	ContractPassed          int                      `json:"contract_passed"`
	RoutedCells             int                      `json:"routed_cells"`
	RoutingGaps             int                      `json:"routing_gaps"`
	RoutingGapIDs           []string                 `json:"routing_gap_ids,omitempty"`
	PartialCoverageCells    int                      `json:"partial_coverage_cells"`
	BoundaryCases           int                      `json:"boundary_cases"`
	BoundaryPassed          int                      `json:"boundary_passed"`
	IndependentForwardEval  string                   `json:"independent_forward_eval"`
	IndependentForwardProof *IndependentForwardProof `json:"independent_forward_proof,omitempty"`
	ReproducibleReplay      *ForwardReplay           `json:"reproducible_replay,omitempty"`
	SkillCompletion         string                   `json:"skill_completion"`
	CoverageCompletion      string                   `json:"coverage_completion"`
	DistributionDecision    string                   `json:"distribution_decision"`
	MutationAuthorization   string                   `json:"mutation_authorization"`
	SourceDigestBinding     string                   `json:"source_digest_binding"`
	RequiredRouteBindings   []string                 `json:"required_route_bindings"`
	FailClosedConditions    []string                 `json:"fail_closed_conditions"`
	OutcomeIDs              []string                 `json:"outcome_ids"`
	SurfaceIDs              []string                 `json:"surface_ids"`
	ReasonCodes             []string                 `json:"reason_codes"`
	References              []DepthReference         `json:"references,omitempty"`
}

type ForwardReplay struct {
	Status                      string         `json:"status"`
	EvaluationClass             string         `json:"evaluation_class"`
	Evidence                    *ArtifactProof `json:"evidence,omitempty"`
	IndependentAgentForwardEval string         `json:"independent_agent_forward_eval"`
	CompletionEffect            string         `json:"completion_effect"`
	DistributionEffect          string         `json:"distribution_effect"`
}

type ArtifactProof struct {
	Path   string `json:"path"`
	Digest string `json:"digest"`
}

type IndependentForwardProof struct {
	EvaluationClass    string         `json:"evaluation_class"`
	Scope              string         `json:"scope"`
	Evidence           *ArtifactProof `json:"evidence"`
	ActualChange       bool           `json:"actual_change"`
	ExternalOracle     bool           `json:"external_oracle"`
	FailureRetained    bool           `json:"failure_retained"`
	AuthorityBoundary  string         `json:"authority_boundary"`
	CompletionEffect   string         `json:"completion_effect"`
	DistributionEffect string         `json:"distribution_effect"`
}

type AuthorityReview struct {
	SchemaVersion              int              `json:"schema_version"`
	Status                     string           `json:"status"`
	Mode                       string           `json:"mode"`
	PacketCount                int              `json:"packet_count"`
	DeepLinkCount              int              `json:"deep_link_count"`
	CandidateDomainProjections int              `json:"candidate_domain_projections"`
	MachineProposalClusters    int              `json:"machine_proposal_clusters"`
	PendingHuman               int              `json:"pending_human"`
	HumanDecisions             int              `json:"human_decisions"`
	StaleHolds                 int              `json:"stale_holds"`
	StaleCandidates            int              `json:"stale_candidates"`
	SourceLockUpdates          int              `json:"source_lock_updates"`
	HumanRelockChoices         int              `json:"human_relock_choices"`
	AllowedActions             []string         `json:"allowed_actions"`
	ForbiddenActions           []string         `json:"forbidden_actions"`
	References                 []DepthReference `json:"references"`
}

type DepthParity struct {
	SchemaVersion     int             `json:"schema_version"`
	Status            string          `json:"status"`
	TotalAxes         int             `json:"total_axes"`
	SatisfiedAxes     []string        `json:"satisfied_axes"`
	PartialAxes       []string        `json:"partial_axes"`
	MissingAxes       []string        `json:"missing_axes"`
	RoutingMode       string          `json:"routing_mode"`
	InstallEligible   bool            `json:"install_eligible"`
	SubjectDefinitive string          `json:"subject_definitive"`
	ReasonCodes       []string        `json:"reason_codes"`
	ReferenceStatus   string          `json:"reference_status,omitempty"`
	Reference         *DepthReference `json:"reference,omitempty"`
}

type DepthReference struct {
	Repository string `json:"repository"`
	Commit     string `json:"commit"`
	Path       string `json:"path"`
	Digest     string `json:"digest"`
}

type AdapterCompatibility struct {
	SupportLevel               string `json:"support_level"`
	Runtime                    string `json:"runtime"`
	EvidenceDigest             string `json:"evidence_digest"`
	ContractDigest             string `json:"contract_digest"`
	DefinitiveHandling         string `json:"definitive_handling"`
	EvidenceDependencyHandling string `json:"evidence_dependency_handling,omitempty"`
	BoundedReplayHandling      string `json:"bounded_replay_handling,omitempty"`
	IndependentForwardHandling string `json:"independent_forward_handling,omitempty"`
}

type CompletionSemantics struct {
	Scope              string              `json:"scope"`
	Status             string              `json:"status"`
	SubjectDefinitive  string              `json:"subject_definitive"`
	CorePolicyVersion  string              `json:"core_policy_version,omitempty"`
	CoverageEpoch      string              `json:"coverage_epoch,omitempty"`
	CoverageExceptions []CoverageException `json:"coverage_exceptions,omitempty"`
	WarningCodes       []string            `json:"warning_codes"`
	Migration          CompletionMigration `json:"migration"`
}

type CoverageException struct {
	TargetID string `json:"target_id"`
	State    string `json:"state"`
}

type CompletionMigration struct {
	Status string `json:"status"`
	Target string `json:"target"`
	Guide  string `json:"guide"`
}

type ReleaseBinding struct {
	CertificateDigest   string            `json:"certificate_digest"`
	AuthorityLockDigest string            `json:"authority_lock_digest"`
	EvidenceSetDigest   string            `json:"evidence_set_digest"`
	SkillEvalDigest     string            `json:"skill_eval_digest"`
	RouteIndexDigests   map[string]string `json:"route_index_digests"`
}

type ArtifactEntry struct {
	Path      string `json:"path"`
	Digest    string `json:"digest"`
	Signature string `json:"signature"`
	KeyID     string `json:"key_id"`
	SizeBytes int64  `json:"size_bytes"`
}

type TrustStore struct {
	SchemaVersion int          `json:"schema_version"`
	Keys          []TrustedKey `json:"keys"`
}

type TrustedKey struct {
	ID        string `json:"id"`
	Algorithm string `json:"algorithm"`
	PublicKey string `json:"public_key"`
	Purpose   string `json:"purpose"`
	NotBefore string `json:"not_before"`
	NotAfter  string `json:"not_after"`
	Revoked   bool   `json:"revoked"`
}

type DetachedSignature struct {
	KeyID     string `json:"key_id"`
	Algorithm string `json:"algorithm"`
	Signature string `json:"signature"`
}

type SkillPackageManifest struct {
	SchemaVersion int      `json:"schema_version"`
	AtlasID       string   `json:"atlas_id"`
	AtlasRelease  string   `json:"atlas_release"`
	Router        Router   `json:"router"`
	GeneratedFrom []string `json:"generated_from"`
	Adapters      []string `json:"adapters"`
	Evals         Evals    `json:"evals"`
}

type Router struct {
	ID          string `json:"id"`
	Path        string `json:"path"`
	Description string `json:"description"`
}

type Evals struct {
	Path            string  `json:"path"`
	MinimumPassRate float64 `json:"minimum_pass_rate"`
}

type State struct {
	SchemaVersion        int                      `json:"schema_version"`
	HighestIndexSequence int                      `json:"highest_index_sequence"`
	Installs             map[string]InstallRecord `json:"installs"`
}

type InstallRecord struct {
	Subject              string   `json:"subject"`
	Target               string   `json:"target"`
	Version              string   `json:"version"`
	AtlasID              string   `json:"atlas_id"`
	AtlasRelease         string   `json:"atlas_release"`
	TargetDirectory      string   `json:"target_directory"`
	ArtifactDigest       string   `json:"artifact_digest"`
	ReleaseBindingDigest string   `json:"release_binding_digest"`
	TreeDigest           string   `json:"tree_digest"`
	InstalledAt          string   `json:"installed_at"`
	PreviousVersions     []string `json:"previous_versions,omitempty"`
	DisplacedBackup      string   `json:"displaced_backup,omitempty"`
}

func newState() State {
	return State{SchemaVersion: StateSchemaVersion, Installs: map[string]InstallRecord{}}
}

func nowUTC() string { return time.Now().UTC().Format(time.RFC3339) }

func installKey(target, subject string) string { return target + ":" + subject }
