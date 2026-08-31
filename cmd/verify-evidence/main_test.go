package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifyRepositoryCertificateRejectsMissingCoreRootDigest(t *testing.T) {
	root := repositoryRoot(t)
	certificate := loadRepositoryCertificate(t, root)
	digests := certificate["artifact_digests"].(map[string]any)
	delete(digests, "core_lock")

	err := verifyRepositoryCertificateDocument(root, certificate)
	if err == nil || !strings.Contains(err.Error(), "Artifact Digest") {
		t.Fatalf("missing core root digest was not rejected: %v", err)
	}
}

func TestVerifyRepositoryCertificateRejectsMissingMakefileDigest(t *testing.T) {
	root := repositoryRoot(t)
	certificate := loadRepositoryCertificate(t, root)
	digests := certificate["artifact_digests"].(map[string]any)
	delete(digests, "makefile")

	err := verifyRepositoryCertificateDocument(root, certificate)
	if err == nil || !strings.Contains(err.Error(), "Artifact Digest") {
		t.Fatalf("missing makefile digest was not rejected: %v", err)
	}
}

func TestVerifyRepositoryCertificateRejectsMissingPublicationAuditDigest(t *testing.T) {
	root := repositoryRoot(t)
	certificate := loadRepositoryCertificate(t, root)
	digests := certificate["artifact_digests"].(map[string]any)
	delete(digests, "publication_audit")

	err := verifyRepositoryCertificateDocument(root, certificate)
	if err == nil || !strings.Contains(err.Error(), "Artifact Digest") {
		t.Fatalf("missing publication audit digest was not rejected: %v", err)
	}
}

func TestVerifyRepositoryCertificateRejectsMissingPublicationCandidateContractDigest(t *testing.T) {
	root := repositoryRoot(t)
	certificate := loadRepositoryCertificate(t, root)
	digests := certificate["artifact_digests"].(map[string]any)
	delete(digests, "publication_candidate_contract")

	err := verifyRepositoryCertificateDocument(root, certificate)
	if err == nil || !strings.Contains(err.Error(), "Artifact Digest") {
		t.Fatalf("missing publication candidate contract digest was not rejected: %v", err)
	}
}

func TestVerifyRepositoryCertificateRejectsMissingPublicationContentAuditDigest(t *testing.T) {
	root := repositoryRoot(t)
	certificate := loadRepositoryCertificate(t, root)
	digests := certificate["artifact_digests"].(map[string]any)
	delete(digests, "publication_content_audit")

	err := verifyRepositoryCertificateDocument(root, certificate)
	if err == nil || !strings.Contains(err.Error(), "Artifact Digest") {
		t.Fatalf("missing publication content audit digest was not rejected: %v", err)
	}
}

func TestVerifyRepositoryCertificateRejectsMissingPublicationReplayContractDigest(t *testing.T) {
	root := repositoryRoot(t)
	certificate := loadRepositoryCertificate(t, root)
	digests := certificate["artifact_digests"].(map[string]any)
	delete(digests, "publication_replay_contract")

	err := verifyRepositoryCertificateDocument(root, certificate)
	if err == nil || !strings.Contains(err.Error(), "Artifact Digest") {
		t.Fatalf("missing publication replay contract digest was not rejected: %v", err)
	}
}

func TestVerifyRepositoryCertificateRejectsMissingPublicationReplayAuditDigest(t *testing.T) {
	root := repositoryRoot(t)
	certificate := loadRepositoryCertificate(t, root)
	digests := certificate["artifact_digests"].(map[string]any)
	delete(digests, "publication_replay_audit")

	err := verifyRepositoryCertificateDocument(root, certificate)
	if err == nil || !strings.Contains(err.Error(), "Artifact Digest") {
		t.Fatalf("missing publication replay audit digest was not rejected: %v", err)
	}
}

func TestVerifyRepositoryCertificateRejectsMissingPublicationReplayNegativeDigest(t *testing.T) {
	root := repositoryRoot(t)
	certificate := loadRepositoryCertificate(t, root)
	digests := certificate["artifact_digests"].(map[string]any)
	delete(digests, "publication_replay_negative")

	err := verifyRepositoryCertificateDocument(root, certificate)
	if err == nil || !strings.Contains(err.Error(), "Artifact Digest") {
		t.Fatalf("missing publication replay negative digest was not rejected: %v", err)
	}
}

func TestVerifyRepositoryCertificateRejectsReadinessInputBoundaryDrift(t *testing.T) {
	root := repositoryRoot(t)
	certificate := loadRepositoryCertificate(t, root)
	readiness := certificate["public_release_fetch_readiness"].(map[string]any)
	inputBoundary := readiness["input_boundary"].(map[string]any)
	inputBoundary["owner_decision_inputs"] = []any{
		"immutable-release-tag",
		"exact-target-commit",
		"published-release-id",
		"production-trust-store",
		"real-subject",
	}

	err := verifyRepositoryCertificateDocument(root, certificate)
	if err == nil || !strings.Contains(err.Error(), "Public Release Fetch readiness境界が不正") {
		t.Fatalf("readiness input boundary drift was not rejected: %v", err)
	}
}

func TestVerifyRepositoryCertificateRejectsAntiRollbackEffectPromotion(t *testing.T) {
	root := repositoryRoot(t)
	certificate := loadRepositoryCertificate(t, root)
	antiRollback := certificate["index_sequence_anti_rollback"].(map[string]any)
	claim := antiRollback["claim_boundary"].(map[string]any)
	claim["completion_effect"] = "complete"

	err := verifyRepositoryCertificateDocument(root, certificate)
	if err == nil || !strings.Contains(err.Error(), "Index sequence anti-rollback境界が不正") {
		t.Fatalf("anti-rollback effect promotion was not rejected: %v", err)
	}
}

func TestVerifyRepositoryCertificateRejectsDistributionClosureGapErasure(t *testing.T) {
	root := repositoryRoot(t)
	certificate := loadRepositoryCertificate(t, root)
	distributionClosure := certificate["distribution_closure_orchestration"].(map[string]any)
	distributionClosure["distribution_gap_zero"] = true

	err := verifyRepositoryCertificateDocument(root, certificate)
	if err == nil || !strings.Contains(err.Error(), "Distribution closure orchestration境界が不正") {
		t.Fatalf("distribution closure gap erasure was not rejected: %v", err)
	}
}

func TestVerifyRepositoryCertificateRejectsDistributionClosureManifestDrift(t *testing.T) {
	root := repositoryRoot(t)
	tests := []struct {
		name  string
		field string
	}{
		{name: "supporting-tranche-manifest", field: "supporting_tranche_manifest_digest"},
		{name: "closure-row-manifest", field: "closure_row_manifest_digest"},
		{name: "core-root-input-manifest", field: "core_root_input_manifest_digest"},
		{name: "required-e2e-output-manifest", field: "required_e2e_output_manifest_digest"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			certificate := loadRepositoryCertificate(t, root)
			distributionClosure := certificate["distribution_closure_orchestration"].(map[string]any)
			distributionClosure[test.field] = "sha256:" + strings.Repeat("0", 64)

			err := verifyRepositoryCertificateDocument(root, certificate)
			if err == nil || !strings.Contains(err.Error(), "Distribution closure orchestration境界が不正") {
				t.Fatalf("%s drift was not rejected: %v", test.field, err)
			}
		})
	}
}

func TestVerifyRepositoryCertificateRejectsPublicCITrustBoundaryDrift(t *testing.T) {
	root := repositoryRoot(t)
	tests := []struct {
		name string
		key  string
	}{
		{name: "validator", key: "validator"},
		{name: "workflow", key: "workflow"},
		{name: "signers", key: "signers"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			certificate := loadRepositoryCertificate(t, root)
			publicAdmission := certificate["repository_admission_public_ci"].(map[string]any)
			trust := publicAdmission["public_ci_trust_boundary"].(map[string]any)
			entry := trust[test.key].(map[string]any)
			entry["digest"] = "sha256:" + strings.Repeat("0", 64)

			err := verifyRepositoryCertificateDocument(root, certificate)
			if err == nil || !strings.Contains(err.Error(), "public CI trust binding") {
				t.Fatalf("%s trust boundary drift was not rejected: %v", test.key, err)
			}
		})
	}
}

func TestVerifyRepositoryCertificateRejectsPublicCIBoundaryPromotion(t *testing.T) {
	root := repositoryRoot(t)
	tests := []struct {
		name   string
		key    string
		value  any
		errSub string
	}{
		{name: "private-checkout", key: "private_checkout", value: "requested", errSub: "public CI authority"},
		{name: "verification-mode", key: "verification_mode", value: "live-owner-decision-recheck", errSub: "public CI authority"},
		{name: "synthetic-approval", key: "synthetic_approval", value: "allowed", errSub: "public CI authority"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			certificate := loadRepositoryCertificate(t, root)
			publicAdmission := certificate["repository_admission_public_ci"].(map[string]any)
			boundary := publicAdmission["public_ci_boundary"].(map[string]any)
			boundary[test.key] = test.value

			err := verifyRepositoryCertificateDocument(root, certificate)
			if err == nil || !strings.Contains(err.Error(), test.errSub) {
				t.Fatalf("%s public CI boundary promotion was not rejected: %v", test.key, err)
			}
		})
	}
}

func TestVerifyRepositoryCertificateRejectsPushAuthorityRequirementDrift(t *testing.T) {
	root := repositoryRoot(t)
	certificate := loadRepositoryCertificate(t, root)
	publicAdmission := certificate["repository_admission_public_ci"].(map[string]any)
	publicAdmission["push_authority_requirements"] = []any{
		"platform-cryptographic-signature",
		"platform-dco",
		"platform-ci",
		"control-plane-cryptographic-signature",
		"control-plane-dco",
	}

	err := verifyRepositoryCertificateDocument(root, certificate)
	if err == nil || !strings.Contains(err.Error(), "public CI authority") {
		t.Fatalf("push authority requirement drift was not rejected: %v", err)
	}
}

func TestVerifyRepositoryCertificateRejectsSourceAuthorityCheckpointDrift(t *testing.T) {
	root := repositoryRoot(t)
	tests := []struct {
		name   string
		target string
		field  string
		value  any
	}{
		{name: "platform-commit", target: "platform", field: "commit", value: strings.Repeat("0", 40)},
		{name: "platform-ci-run", target: "platform", field: "ci_run_id", value: float64(1)},
		{name: "control-plane-signature", target: "control_plane", field: "cryptographic_signature", value: "missing"},
		{name: "control-plane-ci", target: "control_plane", field: "main_ci", value: "failed"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			certificate := loadRepositoryCertificate(t, root)
			publicAdmission := certificate["repository_admission_public_ci"].(map[string]any)
			checkpoints := publicAdmission["source_authority_checkpoints"].(map[string]any)
			entry := checkpoints[test.target].(map[string]any)
			entry[test.field] = test.value

			err := verifyRepositoryCertificateDocument(root, certificate)
			if err == nil || !strings.Contains(err.Error(), "public CI authority") {
				t.Fatalf("%s checkpoint drift was not rejected: %v", test.name, err)
			}
		})
	}
}

func loadRepositoryCertificate(t *testing.T, root string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "evidence", "repository-completion-certificate.json"))
	if err != nil {
		t.Fatal(err)
	}
	var certificate map[string]any
	if err := json.Unmarshal(data, &certificate); err != nil {
		t.Fatal(err)
	}
	return certificate
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	current, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(current, "go.mod")); err == nil {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			t.Fatal("repository root not found")
		}
		current = parent
	}
}
