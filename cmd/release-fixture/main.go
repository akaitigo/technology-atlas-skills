package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/akaitigo/technology-atlas-skills/internal/skills"
)

const (
	fixtureKeyID = "fixture-release-key-v1"
	fixedTime    = "2026-08-28T06:04:19Z"
)

func main() {
	root, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	if err := run(root); err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)
		os.Exit(1)
	}
}

func run(root string) error {
	seed := sha256.Sum256([]byte("technology-atlas-skills deterministic fixture key v1; never trust for production"))
	privateKey := ed25519.NewKeyFromSeed(seed[:])
	publicKey := privateKey.Public().(ed25519.PublicKey)
	if err := writeJSON(filepath.Join(root, "keys", "trusted.json"), map[string]any{
		"schema_version": 1,
		"keys": []map[string]any{{
			"id": fixtureKeyID, "algorithm": "ed25519",
			"public_key": base64.StdEncoding.EncodeToString(publicKey),
			"purpose":    "fixture-e2e-only; production releaseでは外部管理鍵へ置換する",
			"not_before": "2026-01-01T00:00:00Z", "not_after": "2099-12-31T23:59:59Z", "revoked": false,
		}},
	}); err != nil {
		return err
	}
	if err := prepareFixtureAtlas(root); err != nil {
		return err
	}
	bindingData, err := os.ReadFile(filepath.Join(root, "packages", "fixture-routing", "v1.0.0", "release.binding.json"))
	if err != nil {
		return err
	}
	var releaseBinding skills.ReleaseBinding
	if err := json.Unmarshal(bindingData, &releaseBinding); err != nil {
		return fmt.Errorf("Release Bindingが不正です: %w", err)
	}
	completion, err := completionSemantics(root)
	if err != nil {
		return err
	}
	coreDefinitive, err := coreDefinitiveContract(root)
	if err != nil {
		return err
	}
	depthParity, err := fixtureDepthParity(root)
	if err != nil {
		return err
	}
	depthSubjects, err := depthSubjectEntries(root)
	if err != nil {
		return err
	}
	if err := attachAuthorityReview(root, depthSubjects); err != nil {
		return err
	}
	if err := attachDefinitiveEval(root, depthSubjects); err != nil {
		return err
	}
	attachEvidenceDependency(depthSubjects)
	for position := range depthSubjects {
		profile := coreDefinitive
		depthSubjects[position].CoreDefinitive = &profile
	}
	compatibility := map[string]skills.AdapterCompatibility{}
	for _, adapter := range []string{"codex", "claude-code", "cursor", "generic-agent-skills"} {
		adapterData, err := os.ReadFile(filepath.Join(root, "adapters", adapter, "adapter.json"))
		if err != nil {
			return err
		}
		supportLevel := "native"
		if adapter == "generic-agent-skills" {
			supportLevel = "conditional"
		}
		compatibility[adapter] = skills.AdapterCompatibility{SupportLevel: supportLevel, Runtime: "deterministic-materialized-router-v1", EvidenceDigest: releaseBinding.SkillEvalDigest, ContractDigest: digest(adapterData), DefinitiveHandling: "warn-and-preserve-bounded-route", EvidenceDependencyHandling: "fail-closed-and-route-actual-rerun", BoundedReplayHandling: "separate-from-independent-forward-eval-and-completion", IndependentForwardHandling: "scope-and-evidence-without-completion-promotion"}
	}
	var packages []skills.PackageEntry
	for _, version := range []string{"v0.9.0", "v1.0.0"} {
		artifactName := "fixture-routing-" + version + ".tgz"
		archivePath := filepath.Join(root, "index", "artifacts", artifactName)
		if err := buildArchive(root, archivePath, version); err != nil {
			return err
		}
		if err := copyFile(archivePath, filepath.Join(root, "dist", artifactName), 0o644); err != nil {
			return err
		}
		artifactData, err := os.ReadFile(archivePath)
		if err != nil {
			return err
		}
		artifactDigest := digest(artifactData)
		artifactSignature := ed25519.Sign(privateKey, []byte(artifactDigest))
		definitive := skills.NewUnassessedDefinitiveEval()
		if version == "v1.0.0" {
			definitive.SemanticScope = "subject-template-contract-plus-isolated-fixture-independent-agent-forward-eval"
			definitive.IndependentForwardEval = "pass-isolated-fixture"
			definitive.IndependentForwardProof = &skills.IndependentForwardProof{
				EvaluationClass: "fresh-context-independent-agent-real-change-external-oracle",
				Scope:           "repository-isolated-fixture-only",
				Evidence: &skills.ArtifactProof{
					Path:   "evidence/forward-eval/fixture-routing-independent-agent/evidence/reports/summary.json",
					Digest: "sha256:ccc9ba0efb864f334441bcff351f7c64c44556b66c1b62cd84cc1696d7271b65",
				},
				ActualChange: true, ExternalOracle: true, FailureRetained: true,
				AuthorityBoundary: "allowed-path-only", CompletionEffect: "none", DistributionEffect: "none",
			}
			definitive.ReasonCodes = []string{"matrix-contract-not-assessed", "isolated-fixture-forward-eval-not-subject-completion", "contract-pass-not-completion"}
		}
		evidenceDependency := skills.NewUnassessedEvidenceDependency("fixture-routing", "fixture-router-atlas", "references/evidence-dependency-rerun.json", []string{"./scripts/independent-forward-eval-audit.sh", "make e2e", "atlas audit <subject-atlas-directory> --gate evidence-dependency"})
		if version == "v1.0.0" {
			graphPath := "fixtures/fixture-router-atlas/evidence/dependency-graph.json"
			graphData, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(graphPath)))
			if err != nil {
				return fmt.Errorf("Fixture Subject Evidence Dependency Graphがありません: %w", err)
			}
			evidenceDependency = skills.NewCurrentEvidenceDependency("fixture-routing", "fixture-router-atlas", "references/evidence-dependency-rerun.json", []string{"./scripts/independent-forward-eval-audit.sh", "make e2e", "atlas audit <subject-atlas-directory> --gate evidence-dependency"}, graphPath, digest(graphData))
		}
		packages = append(packages, skills.PackageEntry{
			Subject: "fixture-routing", AtlasID: "fixture-router-atlas", AtlasRelease: "v1.0.0",
			Version: version, RouterID: "fixture-routing-router",
			Adapters:   []string{"codex", "claude-code", "cursor", "generic-agent-skills"},
			Completion: completion, DepthParity: depthParity, DefinitiveEval: definitiveProfile(definitive),
			EvidenceDependency: evidenceDependencyProfile(evidenceDependency),
			CoreDefinitive:     coreDefinitiveProfile(coreDefinitive),
			Source:             "fixture-router-atlas@v1.0.0", Binding: releaseBinding,
			Compatibility: compatibility,
			Artifact: skills.ArtifactEntry{
				Path: "artifacts/" + artifactName, Digest: artifactDigest,
				Signature: base64.StdEncoding.EncodeToString(artifactSignature),
				KeyID:     fixtureKeyID, SizeBytes: int64(len(artifactData)),
			},
		})
	}
	denominatorPath := "contracts/subject-distribution-denominator.v1.json"
	denominatorData, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(denominatorPath)))
	if err != nil {
		return err
	}
	index := skills.PackageIndex{
		SchemaVersion:      13,
		Sequence:           15,
		GeneratedAt:        fixedTime,
		ExpiresAt:          "2099-12-31T23:59:59Z",
		SubjectDenominator: &skills.ArtifactProof{Path: denominatorPath, Digest: digest(denominatorData)},
		Subjects:           depthSubjects,
		Packages:           packages,
	}
	indexPath := filepath.Join(root, "index", "packages.json")
	indexData, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		return err
	}
	indexData = append(indexData, '\n')
	if err := writeFile(indexPath, indexData, 0o644); err != nil {
		return err
	}
	indexSignature := ed25519.Sign(privateKey, indexData)
	return writeJSON(indexPath+".sig", skills.DetachedSignature{
		KeyID: fixtureKeyID, Algorithm: "ed25519",
		Signature: base64.StdEncoding.EncodeToString(indexSignature),
	})
}

func definitiveProfile(profile skills.DefinitiveEval) *skills.DefinitiveEval { return &profile }
func coreDefinitiveProfile(profile skills.CoreDefinitiveContract) *skills.CoreDefinitiveContract {
	return &profile
}
func evidenceDependencyProfile(profile skills.EvidenceDependency) *skills.EvidenceDependency {
	return &profile
}

func coreDefinitiveContract(root string) (skills.CoreDefinitiveContract, error) {
	path := filepath.Join(root, "contracts", "core-definitive-v2.lock.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return skills.CoreDefinitiveContract{}, err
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
	}
	if err := json.Unmarshal(data, &lock); err != nil {
		return skills.CoreDefinitiveContract{}, err
	}
	profile := skills.CoreDefinitiveContract{
		SchemaVersion: lock.SchemaVersion, ContractState: lock.ContractState,
		CoreCommit: lock.Commit, DefinitiveGateVersion: lock.DefinitiveGateVersion,
		BoundedCompletionClass: lock.BoundedCompletionClass,
		SubjectDefinitiveClass: lock.SubjectDefinitiveClass,
		V1CertificateHandling:  lock.V1CertificateHandling,
		PromotionPolicy:        lock.PromotionPolicy,
		RequiredGapDimensions:  lock.RequiredGapDimensions,
		Reference:              skills.ArtifactProof{Path: "contracts/core-definitive-v2.lock.json", Digest: digest(data)},
	}
	if err := profile.Validate(); err != nil {
		return skills.CoreDefinitiveContract{}, err
	}
	return profile, nil
}

func attachEvidenceDependency(entries []skills.SubjectEntry) {
	for position := range entries {
		entry := &entries[position]
		procedure := "references/evidence-dependency-rerun.json"
		commands := []string{"make verify", "atlas audit <subject-atlas-directory> --gate evidence-dependency"}
		if entry.Subject == "frontend-behavior" {
			commands = []string{"./scripts/forward-eval-replay-audit.sh", "make verify", "atlas audit <subject-atlas-directory> --gate evidence-dependency"}
		}
		if entry.Subject == "argocd" {
			commands = []string{"make skill-definitive-eval", "make verify", "atlas audit <subject-atlas-directory> --gate evidence-dependency"}
		}
		if entry.Subject == "rabbitmq" {
			commands = []string{"make definitive-skill-eval", "make verify", "atlas audit <subject-atlas-directory> --gate evidence-dependency"}
		}
		profile := skills.NewUnassessedEvidenceDependency(entry.Subject, entry.AtlasID, procedure, commands)
		if entry.Subject == "argocd" || entry.Subject == "rabbitmq" {
			profile.Status = "stale-fail-closed"
		}
		entry.EvidenceDependency = evidenceDependencyProfile(profile)
	}
}

func attachDefinitiveEval(root string, entries []skills.SubjectEntry) error {
	data, err := os.ReadFile(filepath.Join(root, "contracts", "definitive-eval-references.json"))
	if err != nil {
		return err
	}
	var document struct {
		Subjects []struct {
			Subject string `json:"subject"`
			AtlasID string `json:"atlas_id"`
			skills.DefinitiveEval
		} `json:"subjects"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		return err
	}
	for _, evaluation := range document.Subjects {
		if err := evaluation.DefinitiveEval.Validate(); err != nil {
			return fmt.Errorf("%sのDefinitive Eval契約が不正です: %w", evaluation.Subject, err)
		}
		matched := false
		for position := range entries {
			if entries[position].Subject == evaluation.Subject && entries[position].AtlasID == evaluation.AtlasID {
				profile := evaluation.DefinitiveEval
				entries[position].DefinitiveEval = &profile
				entries[position].Source = profile.References[0].Repository + "@" + profile.References[0].Commit
				matched = true
			}
		}
		if !matched {
			return fmt.Errorf("Definitive Eval契約に対応するSubjectがありません: %s", evaluation.Subject)
		}
	}
	for position := range entries {
		if entries[position].DefinitiveEval == nil {
			entries[position].DefinitiveEval = definitiveProfile(skills.NewUnassessedDefinitiveEval())
		}
	}
	return nil
}

func attachAuthorityReview(root string, entries []skills.SubjectEntry) error {
	data, err := os.ReadFile(filepath.Join(root, "contracts", "authority-review-references.json"))
	if err != nil {
		return err
	}
	var document struct {
		Subjects []struct {
			Subject string `json:"subject"`
			AtlasID string `json:"atlas_id"`
			skills.AuthorityReview
		} `json:"subjects"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		return err
	}
	for _, review := range document.Subjects {
		if err := review.AuthorityReview.Validate(); err != nil {
			return fmt.Errorf("%sのAuthority Review契約が不正です: %w", review.Subject, err)
		}
		matched := false
		for position := range entries {
			if entries[position].Subject == review.Subject && entries[position].AtlasID == review.AtlasID {
				profile := review.AuthorityReview
				entries[position].AuthorityReview = &profile
				entries[position].Source = profile.References[0].Repository + "@" + profile.References[0].Commit
				matched = true
			}
		}
		if !matched {
			return fmt.Errorf("Authority Review契約に対応するSubjectがありません: %s", review.Subject)
		}
	}
	return nil
}

func fixtureDepthParity(root string) (skills.DepthParity, error) {
	data, err := os.ReadFile(filepath.Join(root, "fixtures", "fixture-router-atlas", "DEPTH_PARITY_MATRIX.json"))
	if err != nil {
		return skills.DepthParity{}, err
	}
	var profile skills.DepthParity
	if err := json.Unmarshal(data, &profile); err != nil {
		return skills.DepthParity{}, err
	}
	if err := profile.Validate(); err != nil {
		return skills.DepthParity{}, err
	}
	return profile, nil
}

func depthSubjectEntries(root string) ([]skills.SubjectEntry, error) {
	referenceData, err := os.ReadFile(filepath.Join(root, "contracts", "depth-parity-references.json"))
	if err != nil {
		return nil, err
	}
	var references struct {
		References []struct {
			Subject           string   `json:"subject"`
			AtlasID           string   `json:"atlas_id"`
			Repository        string   `json:"repository"`
			Commit            string   `json:"commit"`
			Path              string   `json:"path"`
			Digest            string   `json:"digest"`
			Status            string   `json:"status"`
			RoutingMode       string   `json:"routing_mode"`
			SubjectDefinitive string   `json:"subject_definitive"`
			TotalAxes         int      `json:"total_axes"`
			SatisfiedAxes     []string `json:"satisfied_axes"`
			PartialAxes       []string `json:"partial_axes"`
			MissingAxes       []string `json:"missing_axes"`
			InstallEligible   bool     `json:"install_eligible"`
			ReasonCodes       []string `json:"reason_codes"`
		} `json:"references"`
	}
	if err := json.Unmarshal(referenceData, &references); err != nil {
		return nil, err
	}
	bySubject := make(map[string]struct {
		Subject           string
		AtlasID           string
		Repository        string
		Commit            string
		Path              string
		Digest            string
		Status            string
		RoutingMode       string
		SubjectDefinitive string
		TotalAxes         int
		SatisfiedAxes     []string
		PartialAxes       []string
		MissingAxes       []string
		InstallEligible   bool
		ReasonCodes       []string
	}, len(references.References))
	for _, item := range references.References {
		bySubject[item.Subject] = struct {
			Subject           string
			AtlasID           string
			Repository        string
			Commit            string
			Path              string
			Digest            string
			Status            string
			RoutingMode       string
			SubjectDefinitive string
			TotalAxes         int
			SatisfiedAxes     []string
			PartialAxes       []string
			MissingAxes       []string
			InstallEligible   bool
			ReasonCodes       []string
		}{item.Subject, item.AtlasID, item.Repository, item.Commit, item.Path, item.Digest, item.Status, item.RoutingMode, item.SubjectDefinitive, item.TotalAxes, item.SatisfiedAxes, item.PartialAxes, item.MissingAxes, item.InstallEligible, item.ReasonCodes}
	}
	denominatorData, err := os.ReadFile(filepath.Join(root, "contracts", "subject-distribution-denominator.v1.json"))
	if err != nil {
		return nil, err
	}
	var denominator struct {
		RequiredDepthAxes []string `json:"required_depth_axes"`
		Subjects          []struct {
			Subject      string `json:"subject"`
			AtlasID      string `json:"atlas_id"`
			RouterID     string `json:"router_id"`
			Repository   string `json:"repository"`
			SourceStatus string `json:"source_status"`
		} `json:"subjects"`
	}
	if err := json.Unmarshal(denominatorData, &denominator); err != nil {
		return nil, err
	}
	entries := make([]skills.SubjectEntry, 0, len(denominator.Subjects))
	for _, candidate := range denominator.Subjects {
		profile := skills.DepthParity{SchemaVersion: 2, Status: "incomplete", TotalAxes: len(denominator.RequiredDepthAxes), SatisfiedAxes: []string{}, PartialAxes: []string{}, MissingAxes: append([]string{}, denominator.RequiredDepthAxes...), RoutingMode: "satisfied-only", InstallEligible: false, SubjectDefinitive: "not-asserted", ReferenceStatus: "missing-fail-closed", ReasonCodes: []string{"depth-reference-missing", "18-depth-axes-unassessed", "artifact-not-published", "source-release-unbound"}}
		source := candidate.Repository
		if item, ok := bySubject[candidate.Subject]; ok {
			if item.AtlasID != candidate.AtlasID || item.Repository != candidate.Repository {
				return nil, fmt.Errorf("%sのSubject denominatorとDepth Referenceが一致しません", candidate.Subject)
			}
			profile = skills.DepthParity{
				SchemaVersion: 2, Status: item.Status, TotalAxes: item.TotalAxes,
				SatisfiedAxes: item.SatisfiedAxes, PartialAxes: item.PartialAxes, MissingAxes: item.MissingAxes,
				RoutingMode: item.RoutingMode, InstallEligible: item.InstallEligible,
				SubjectDefinitive: item.SubjectDefinitive, ReasonCodes: item.ReasonCodes, ReferenceStatus: "bound",
				Reference: &skills.DepthReference{Repository: item.Repository, Commit: item.Commit, Path: item.Path, Digest: item.Digest},
			}
			source = item.Repository + "@" + item.Commit
		}
		if err := profile.Validate(); err != nil {
			return nil, fmt.Errorf("%sのDepth Referenceが不正です: %w", candidate.Subject, err)
		}
		entries = append(entries, skills.SubjectEntry{Subject: candidate.Subject, AtlasID: candidate.AtlasID, RouterID: candidate.RouterID,
			Source: source, SourceStatus: candidate.SourceStatus, Adapters: []string{"codex", "claude-code", "cursor", "generic-agent-skills"}, DepthParity: profile})
	}
	if len(bySubject) != 3 || len(entries) != 7 {
		return nil, fmt.Errorf("Subject denominatorまたは固定Depth Reference件数が不正です")
	}
	return entries, nil
}

func completionSemantics(root string) (skills.CompletionSemantics, error) {
	certificateData, err := os.ReadFile(filepath.Join(root, "fixtures", "fixture-router-atlas", "evidence", "completion-certificate.json"))
	if err != nil {
		return skills.CompletionSemantics{}, err
	}
	var certificate struct {
		CorePolicyVersion string `json:"core_policy_version"`
		CoverageEpoch     string `json:"coverage_epoch"`
	}
	if err := json.Unmarshal(certificateData, &certificate); err != nil {
		return skills.CompletionSemantics{}, err
	}
	coverageData, err := os.ReadFile(filepath.Join(root, "fixtures", "fixture-router-atlas", "coverage.yaml"))
	if err != nil {
		return skills.CompletionSemantics{}, err
	}
	var coverage struct {
		Targets []struct {
			ID    string `json:"id"`
			State string `json:"state"`
		} `json:"targets"`
	}
	if err := json.Unmarshal(coverageData, &coverage); err != nil {
		return skills.CompletionSemantics{}, err
	}
	var exceptions []skills.CoverageException
	for _, target := range coverage.Targets {
		if target.State == "excluded" || target.State == "infeasible" {
			exceptions = append(exceptions, skills.CoverageException{TargetID: target.ID, State: target.State})
		}
	}
	profile := skills.NewBoundedEpochCompletion(certificate.CorePolicyVersion, certificate.CoverageEpoch, exceptions)
	if err := profile.Validate(true); err != nil {
		return skills.CompletionSemantics{}, err
	}
	return profile, nil
}

func prepareFixtureAtlas(root string) error {
	fixture := filepath.Join(root, "fixtures", "fixture-router-atlas")
	coreLockData, err := os.ReadFile(filepath.Join(root, "contracts", "legacy-v1.lock.json"))
	if err != nil {
		return fmt.Errorf("Core Lockを読み込めません: %w", err)
	}
	var coreLock struct {
		Commit string `json:"core_commit"`
	}
	if err := json.Unmarshal(coreLockData, &coreLock); err != nil || len(coreLock.Commit) != 40 {
		return fmt.Errorf("Core Lockのcommitが不正です")
	}
	coreRoot := filepath.Join(root, "..", "reference-atlas-core")
	contractData, err := readCoreFileAtCommit(coreRoot, coreLock.Commit, "docs/SKILL_CONTRACT.md")
	if err != nil {
		return fmt.Errorf("ロック済みCore契約を読み込めません: %w", err)
	}
	sourcesPath := filepath.Join(fixture, "sources.lock.yaml")
	sources, err := os.ReadFile(sourcesPath)
	if err != nil {
		return err
	}
	var sourcesDocument map[string]any
	if err := json.Unmarshal(sources, &sourcesDocument); err != nil {
		return err
	}
	for _, raw := range sourcesDocument["sources"].([]any) {
		source := raw.(map[string]any)
		if source["id"] == "primary-routing-spec" {
			source["digest"] = digest(contractData)
			source["version"] = coreLock.Commit
			source["url"] = "https://github.com/akaitigo/reference-atlas-core/blob/" + coreLock.Commit + "/docs/SKILL_CONTRACT.md"
		}
	}
	sources, err = json.MarshalIndent(sourcesDocument, "", "  ")
	if err != nil {
		return err
	}
	sources = append(sources, '\n')
	if err := writeFile(sourcesPath, sources, 0o644); err != nil {
		return err
	}
	coveragePath := filepath.Join(fixture, "coverage.yaml")
	coverage, err := os.ReadFile(coveragePath)
	if err != nil {
		return err
	}
	var coverageDocument map[string]any
	if err := json.Unmarshal(coverage, &coverageDocument); err != nil {
		return err
	}
	coverageDocument["authority_lock_digest"] = digest(sources)
	coverage, err = json.MarshalIndent(coverageDocument, "", "  ")
	if err != nil {
		return err
	}
	coverage = append(coverage, '\n')
	if err := writeFile(coveragePath, coverage, 0o644); err != nil {
		return err
	}
	if err := copyFile(filepath.Join(root, "LICENSE"), filepath.Join(fixture, "LICENSE"), 0o644); err != nil {
		return err
	}
	if err := copyFile(filepath.Join(root, "evals", "cases.json"), filepath.Join(fixture, "evals", "cases.json"), 0o644); err != nil {
		return err
	}
	// Core v1のPackage、Router、Certificateは履歴Artifactとしてbyte固定する。
	// 現行Subject templateはscripts/validate-subject-generation.shで別に再生成・検証する。
	for _, required := range []string{
		filepath.Join(root, "packages", "fixture-routing", "v1.0.0", "skill.package.yaml"),
		filepath.Join(fixture, ".agents", "skills", "fixture-routing-router", "SKILL.md"),
	} {
		if _, err := os.Stat(required); err != nil {
			return fmt.Errorf("固定Core v1 Artifactがありません: %s", required)
		}
	}
	return nil
}

// readCoreFileAtCommit deliberately reads the historical v1 Git object rather
// than the sibling working tree. Core v2 is final, but it must never rewrite or
// re-sign the immutable Core v1 fixture release.
func readCoreFileAtCommit(coreRoot, commit, path string) ([]byte, error) {
	command := exec.Command("git", "-C", coreRoot, "show", commit+":"+path)
	data, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("git show %s:%s: %w", commit, path, err)
	}
	return data, nil
}

func buildArchive(root, destination, packageVersion string) error {
	packageRoot := filepath.Join(root, "packages", "fixture-routing", "v1.0.0")
	type source struct {
		path, name string
		data       []byte
	}
	var sources []source
	err := filepath.WalkDir(packageRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("Packageに非通常Fileがあります: %s", path)
		}
		relative, err := filepath.Rel(packageRoot, path)
		if err != nil {
			return err
		}
		sources = append(sources, source{path: path, name: filepath.ToSlash(relative)})
		return nil
	})
	if err != nil {
		return err
	}
	sources = append(sources, source{path: filepath.Join(root, "evals", "cases.json"), name: "evals/cases.json"})
	versionData, _ := json.MarshalIndent(map[string]any{"schema_version": 1, "package_version": packageVersion, "atlas_release": "v1.0.0"}, "", "  ")
	sources = append(sources, source{name: "portable/references/package-version.json", data: append(versionData, '\n')})
	sort.Slice(sources, func(i, j int) bool { return sources[i].name < sources[j].name })
	var buffer bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buffer, gzip.BestCompression)
	if err != nil {
		return err
	}
	gz.Header.ModTime = time.Unix(0, 0).UTC()
	gz.Header.OS = 255
	tarWriter := tar.NewWriter(gz)
	for _, item := range sources {
		data := item.data
		if data == nil {
			var err error
			data, err = os.ReadFile(item.path)
			if err != nil {
				return err
			}
		}
		mode := int64(0o644)
		if strings.HasSuffix(item.name, ".py") {
			mode = 0o755
		}
		header := &tar.Header{Name: item.name, Mode: mode, Size: int64(len(data)), ModTime: time.Unix(0, 0).UTC(), Typeflag: tar.TypeReg}
		if err := tarWriter.WriteHeader(header); err != nil {
			return err
		}
		if _, err := tarWriter.Write(data); err != nil {
			return err
		}
	}
	if err := tarWriter.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	return writeFile(destination, buffer.Bytes(), 0o644)
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, append(data, '\n'), 0o644)
}

func writeFile(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".release-*.tmp")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if err := temp.Chmod(mode); err != nil {
		temp.Close()
		return err
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(tempPath, path)
}

func copyFile(source, destination string, mode os.FileMode) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	var buffer bytes.Buffer
	if _, err := io.Copy(&buffer, input); err != nil {
		return err
	}
	return writeFile(destination, buffer.Bytes(), mode)
}

func copyTree(source, destination string) error {
	return filepath.WalkDir(source, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil || relative == "." {
			return err
		}
		target := filepath.Join(destination, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("Fixture Skillに非通常Fileがあります: %s", path)
		}
		mode := os.FileMode(0o644)
		if info.Mode()&0o111 != 0 {
			mode = 0o755
		}
		return copyFile(path, target, mode)
	})
}
