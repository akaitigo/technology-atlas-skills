package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNonRegressionGateRejectsWeakening(t *testing.T) {
	repository := repositoryRoot(t)
	tests := []struct {
		name    string
		path    string
		mutate  func(map[string]any)
		message string
	}{
		{
			name: "coverage-scope-out", path: "fixtures/fixture-router-atlas/coverage.yaml", message: "Coverage不足をRouting対象外",
			mutate: func(document map[string]any) {
				document["targets"].([]any)[0].(map[string]any)["state"] = "excluded"
			},
		},
		{
			name: "eval-deletion", path: "evals/cases.json", message: "削除は禁止",
			mutate: func(document map[string]any) {
				document["cases"] = document["cases"].([]any)[1:]
			},
		},
		{
			name: "eval-skip", path: "evals/cases.json", message: "skip/disabled/optional化は禁止",
			mutate: func(document map[string]any) {
				document["cases"].([]any)[0].(map[string]any)["status"] = "skipped"
			},
		},
		{
			name: "eval-content-rewrite", path: "evals/cases.json", message: "内容変更には新IDと置換契約",
			mutate: func(document map[string]any) {
				document["cases"].([]any)[0].(map[string]any)["prompt_ja"] = "判定内容を書き換えたcase"
			},
		},
		{
			name: "threshold-relaxation", path: "evals/cases.json", message: "閾値の緩和は禁止",
			mutate: func(document map[string]any) {
				document["scoring"].(map[string]any)["suite_minimum_pass_rate"] = 0.5
			},
		},
		{
			name: "surface-optional", path: "fixtures/fixture-router-atlas/mastery.yaml", message: "optional化",
			mutate: func(document map[string]any) {
				document["surfaces"].([]any)[0].(map[string]any)["applicability"] = "optional"
			},
		},
		{
			name: "outcome-scope-out", path: "fixtures/fixture-router-atlas/mastery.yaml", message: "required Target Set外",
			mutate: func(document map[string]any) {
				document["outcomes"].([]any)[0].(map[string]any)["target_sets"] = []any{}
			},
		},
		{
			name: "bounded-as-definitive", path: "index/packages.json", message: "v1 bounded成果をdefinitive",
			mutate: func(document map[string]any) {
				document["packages"].([]any)[0].(map[string]any)["completion"].(map[string]any)["subject_definitive"] = "verified"
			},
		},
		{
			name: "matrix-pass-as-skill-complete", path: "contracts/definitive-eval-references.json", message: "非完成境界",
			mutate: func(document map[string]any) {
				document["subjects"].([]any)[1].(map[string]any)["skill_completion"] = "complete"
			},
		},
		{
			name: "routing-gap-hidden", path: "contracts/definitive-eval-references.json", message: "非後退baseline未満",
			mutate: func(document map[string]any) {
				document["subjects"].([]any)[1].(map[string]any)["routing_gaps"] = float64(0)
			},
		},
		{
			name: "routing-gap-id-hidden", path: "contracts/definitive-eval-references.json", message: "非後退baseline未満",
			mutate: func(document map[string]any) {
				document["subjects"].([]any)[1].(map[string]any)["routing_gap_ids"] = []any{"skill.operate.foundations-mechanics"}
			},
		},
		{
			name: "forward-eval-fabricated", path: "contracts/definitive-eval-references.json", message: "非後退baseline未満",
			mutate: func(document map[string]any) {
				document["subjects"].([]any)[1].(map[string]any)["independent_forward_eval"] = "pass"
			},
		},
		{
			name: "independent-forward-case-optional", path: "evals/independent-forward/cases.json", message: "skip/disabled/optional化",
			mutate: func(document map[string]any) {
				document["required_cases"].([]any)[0].(map[string]any)["status"] = "optional"
			},
		},
		{
			name: "isolated-forward-promotes-completion", path: "index/packages.json", message: "署名Package binding",
			mutate: func(document map[string]any) {
				proof := document["packages"].([]any)[1].(map[string]any)["definitive_eval"].(map[string]any)["independent_forward_proof"].(map[string]any)
				proof["completion_effect"] = "complete"
			},
		},
		{
			name: "forward-evidence-allows-host-mtime", path: "evidence/forward-eval/fixture-routing-independent-agent/evidence/reports/summary.json", message: "独立性、failure、権限またはGap境界",
			mutate: func(document map[string]any) {
				document["run_metadata"].(map[string]any)["filesystem_mtime_used"] = true
			},
		},
		{
			name: "subject-denominator-candidate-deleted", path: "contracts/subject-distribution-denominator.v1.json", message: "Subject denominator境界",
			mutate: func(document map[string]any) {
				document["subjects"] = document["subjects"].([]any)[1:]
			},
		},
		{
			name: "subject-source-unbound-hidden", path: "contracts/subject-distribution-denominator.v1.json", message: "削除または置換",
			mutate: func(document map[string]any) {
				document["subjects"].([]any)[1].(map[string]any)["source_status"] = "fixed-digest-bound"
			},
		},
		{
			name: "argocd-checkpoint-release-promoted", path: "contracts/argocd-source-checkpoint.v1.json", message: "検証Artifactがdrift",
			mutate: func(document map[string]any) {
				document["release_status"] = "published"
			},
		},
		{
			name: "argocd-checkpoint-stale-gap-erased", path: "evidence/subject-checkpoints/argocd-source-checkpoint-audit.json", message: "検証Artifactがdrift",
			mutate: func(document map[string]any) {
				document["evidence_dependency"] = "current-gate-passed"
			},
		},
		{
			name: "rabbitmq-checkpoint-forward-failures-erased", path: "contracts/rabbitmq-source-checkpoint.v1.json", message: "検証Artifactがdrift",
			mutate: func(document map[string]any) {
				document["forward_eval"].(map[string]any)["source_failed_case_ids"] = []any{}
			},
		},
		{
			name: "rabbitmq-routing-gap-aggregated", path: "contracts/definitive-eval-references.json", message: "非後退baseline未満",
			mutate: func(document map[string]any) {
				rabbitmq := document["subjects"].([]any)[2].(map[string]any)
				rabbitmq["routing_gap_ids"] = rabbitmq["routing_gap_ids"].([]any)[:1]
			},
		},
		{
			name: "distribution-completion-promoted", path: "evidence/distribution-boundary/signed-offline-lifecycle/evidence/reports/summary.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["distribution_complete"] = true
			},
		},
		{
			name: "distribution-gap-removed", path: "evidence/distribution-boundary/signed-offline-lifecycle/evidence/scenarios/closure-plan.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["rows"] = document["rows"].([]any)[:2]
			},
		},
		{
			name: "public-release-readiness-completion-promoted", path: "evidence/distribution-boundary/public-release-fetch-readiness/evidence/reports/readiness-attestation.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["distribution_complete"] = true
			},
		},
		{
			name: "public-release-readiness-gap-promoted", path: "evidence/distribution-boundary/public-release-fetch-readiness/evidence/scenarios/closure-plan.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["rows"].([]any)[0].(map[string]any)["status"] = "complete"
			},
		},
		{
			name: "public-release-readiness-owner-input-mixed", path: "contracts/public-release-fetch-readiness.v1.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["required_live_inputs"] = append(document["required_live_inputs"].([]any), "signed-package-index")
			},
		},
		{
			name: "public-release-readiness-runtime-requirement-removed", path: "contracts/public-release-fetch-readiness.v1.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["required_runtime_requirements"] = []any{}
			},
		},
		{
			name: "public-release-readiness-evidence-dependency-case-removed", path: "evals/evidence-dependency/cases.json", message: "Evidence Dependency Eval case",
			mutate: func(document map[string]any) {
				document["cases"] = document["cases"].([]any)[:12]
			},
		},
		{
			name: "distribution-closure-orchestration-graph-promoted", path: "evidence/distribution-boundary/closure-orchestration/evidence/dependency-graph.json", message: "orchestration graphがdrift",
			mutate: func(document map[string]any) {
				document["status"] = "complete"
			},
		},
		{
			name: "distribution-core-root-lock-drift", path: "contracts/core.lock.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["commit"] = "0000000000000000000000000000000000000000"
			},
		},
		{
			name: "conflict-preservation-completion-promoted", path: "evidence/distribution-boundary/conflict-preservation/evidence/reports/summary.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["distribution_complete"] = true
			},
		},
		{
			name: "adapter-lifecycle-effect-promoted", path: "contracts/adapter-lifecycle-parity.v1.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["claim_boundary"].(map[string]any)["distribution_effect"] = "granted"
			},
		},
		{
			name: "adapter-lifecycle-case-optional", path: "evals/adapter-lifecycle-parity/cases.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["cases"].([]any)[0].(map[string]any)["status"] = "optional"
			},
		},
		{
			name: "adapter-source-package-drift", path: "adapters/codex/adapter.json", message: "source/package manifestがdrift",
			mutate: func(document map[string]any) {
				document["display_name"] = "Drift"
			},
		},
		{
			name: "adapter-discovery-gap-hidden", path: "contracts/adapter-discovery-conflict-gap.v1.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["status"] = "complete"
			},
		},
		{
			name: "adapter-discovery-gap-case-optional", path: "evals/adapter-discovery-conflict-gap/cases.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["cases"].([]any)[0].(map[string]any)["status"] = "optional"
			},
		},
		{
			name: "generic-explicit-root-disabled", path: "contracts/generic-explicit-root-boundary.v1.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["required_commands"] = document["required_commands"].([]any)[:6]
			},
		},
		{
			name: "generic-explicit-root-completion-promoted", path: "contracts/generic-explicit-root-boundary.v1.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["claim_boundary"].(map[string]any)["distribution_complete"] = true
			},
		},
		{
			name: "installer-root-safety-option-removed", path: "contracts/installer-root-safety-boundary.v1.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["required_options"] = document["required_options"].([]any)[:2]
			},
		},
		{
			name: "installer-root-safety-overlap-fabricated", path: "contracts/installer-root-safety-boundary.v1.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["claim_boundary"].(map[string]any)["path_overlap_detection"] = "verified"
			},
		},
		{
			name: "offline-cache-miss-adapter-removed", path: "contracts/offline-cache-miss-boundary.v1.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["adapter_denominator"] = document["adapter_denominator"].([]any)[:3]
			},
		},
		{
			name: "offline-cache-miss-fallback-allowed", path: "contracts/offline-cache-miss-boundary.v1.json", message: "Distribution boundary Artifactがdrift",
			mutate: func(document map[string]any) {
				document["claim_boundary"].(map[string]any)["source_fallback"] = "allowed"
			},
		},
		{
			name: "signed-index-subject-candidate-deleted", path: "index/packages.json", message: "Subject denominator binding",
			mutate: func(document map[string]any) {
				document["subjects"] = document["subjects"].([]any)[1:]
			},
		},
		{
			name: "missing-depth-reference-fabricated", path: "index/packages.json", message: "未評価Gapが縮小または昇格",
			mutate: func(document map[string]any) {
				depth := document["subjects"].([]any)[1].(map[string]any)["depth_parity"].(map[string]any)
				depth["reference"] = map[string]any{"repository": "fabricated", "commit": strings.Repeat("0", 40), "path": "missing.json", "digest": "sha256:" + strings.Repeat("0", 64)}
			},
		},
	}
	for _, current := range tests {
		t.Run(current.name, func(t *testing.T) {
			root := copyInputs(t, repository)
			mutateJSON(t, filepath.Join(root, current.path), current.mutate)
			err := verify(root, "contracts/non-regression-baseline.v1.json", "migrations/non-regression-replacements.json")
			if err == nil || !strings.Contains(err.Error(), current.message) {
				t.Fatalf("weakening was not rejected with %q: %v", current.message, err)
			}
		})
	}
}

func TestReplacementRequiresMappingEvalEvidenceAndReason(t *testing.T) {
	repository := repositoryRoot(t)
	root := copyInputs(t, repository)
	masteryPath := filepath.Join(root, "fixtures/fixture-router-atlas/mastery.yaml")
	mutateJSON(t, masteryPath, func(document map[string]any) {
		document["outcomes"].([]any)[0].(map[string]any)["id"] = "understand-v2"
	})

	err := verify(root, "contracts/non-regression-baseline.v1.json", "migrations/non-regression-replacements.json")
	if err == nil || !strings.Contains(err.Error(), "旧ID Mapping") {
		t.Fatalf("mappingなしの置換が拒否されませんでした: %v", err)
	}

	reason := "Core v2の同等以上の実行Evalを伴うOutcome置換です。"
	evidencePath := "evidence/migrations/understand-v2.json"
	writeJSONFile(t, filepath.Join(root, evidencePath), map[string]any{
		"kind": "outcome", "old_id": "understand", "new_id": "understand-v2", "reason": reason,
		"verdict": "pass", "executed_eval_cases": []string{"route-correct-subject-capability"},
	})
	writeJSONFile(t, filepath.Join(root, "migrations/non-regression-replacements.json"), map[string]any{
		"schema_version": 1,
		"replacements": []map[string]any{{
			"kind": "outcome", "old_id": "understand", "new_id": "understand-v2", "reason": reason,
			"migration_evidence": evidencePath, "eval_case_ids": []string{"route-correct-subject-capability"},
		}},
	})
	if err := verify(root, "contracts/non-regression-baseline.v1.json", "migrations/non-regression-replacements.json"); err != nil {
		t.Fatalf("完全な置換契約が拒否されました: %v", err)
	}
}

func TestNonRegressionGateRejectsRepositoryAdmissionRelaxation(t *testing.T) {
	repository := repositoryRoot(t)
	root := copyInputs(t, repository)
	path := filepath.Join(root, "repo.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data = []byte(strings.Replace(string(data), "existingRepositories: denied", "existingRepositories: allowed", 1))
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	err = verify(root, "contracts/non-regression-baseline.v1.json", "migrations/non-regression-replacements.json")
	if err == nil || !strings.Contains(err.Error(), "Repository admission契約") {
		t.Fatalf("existingRepositories緩和が拒否されませんでした: %v", err)
	}
}

func TestNonRegressionGateRejectsPublicCIAuthoritySubstitution(t *testing.T) {
	repository := repositoryRoot(t)
	root := copyInputs(t, repository)
	path := filepath.Join(root, "evidence/admission/technology-atlas-skills-rollout/evidence/reports/public-ci-owner-attestation.json")
	mutateJSON(t, path, func(document map[string]any) {
		document["public_ci_boundary"].(map[string]any)["synthetic_approval"] = "allowed"
	})
	err := verify(root, "contracts/non-regression-baseline.v1.json", "migrations/non-regression-replacements.json")
	if err == nil || !strings.Contains(err.Error(), "public CI権限境界") {
		t.Fatalf("public CIによるprivate authority代替が拒否されませんでした: %v", err)
	}
}

func TestNonRegressionGateRejectsPublicCITrustBoundaryDrift(t *testing.T) {
	repository := repositoryRoot(t)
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
			root := copyInputs(t, repository)
			path := filepath.Join(root, "evidence/admission/technology-atlas-skills-rollout/evidence/reports/public-ci-owner-attestation.json")
			mutateJSON(t, path, func(document map[string]any) {
				document["public_ci_trust_boundary"].(map[string]any)[test.key].(map[string]any)["digest"] = "sha256:" + strings.Repeat("0", 64)
			})
			err := verify(root, "contracts/non-regression-baseline.v1.json", "migrations/non-regression-replacements.json")
			if err == nil || !strings.Contains(err.Error(), "public CI権限境界") {
				t.Fatalf("%s trust binding driftが拒否されませんでした: %v", test.name, err)
			}
		})
	}
}

func TestNonRegressionGateRejectsVerifyEntrypointWeakening(t *testing.T) {
	repository := repositoryRoot(t)

	tests := []struct {
		name     string
		old      string
		new      string
		message  string
		errMatch string
	}{
		{
			name:     "local-verify-omits-publication-audit",
			old:      "verify: test e2e subject-validate skill-validate core-audit core-definitive-v2-audit core-definitive-v2-negative-audit dco-range-audit fixture-subject-evidence-dependency-audit depth-parity-audit authority-review-audit definitive-eval-audit forward-eval-replay-audit independent-forward-eval-audit distribution-boundary-audit distribution-boundary-negative-audit public-release-fetch-readiness-audit public-release-fetch-readiness-negative-audit conflict-preservation-audit conflict-preservation-negative-audit adapter-lifecycle-parity-audit adapter-lifecycle-parity-negative-audit uninstall-cleanup-isolation-audit uninstall-cleanup-isolation-negative-audit adapter-discovery-conflict-gap-audit adapter-discovery-conflict-gap-negative-audit cursor-discovery-remediation-readiness-audit cursor-discovery-remediation-readiness-negative-audit generic-explicit-root-boundary-audit generic-explicit-root-boundary-negative-audit installer-root-safety-boundary-audit installer-root-safety-boundary-negative-audit offline-cache-miss-boundary-audit offline-cache-miss-boundary-negative-audit index-sequence-anti-rollback-audit index-sequence-anti-rollback-negative-audit distribution-closure-orchestration-audit distribution-closure-orchestration-negative-audit subject-source-checkpoint-audit subject-source-checkpoint-negative-audit repo-admission-audit repo-admission-public-ci-negative-audit evidence-dependency-audit legacy-v1-audit non-regression-gate language-audit publication-candidate-tree-audit publication-candidate-tree-negative-audit publication-audit",
			new:      "verify: test e2e subject-validate skill-validate core-audit core-definitive-v2-audit core-definitive-v2-negative-audit dco-range-audit fixture-subject-evidence-dependency-audit depth-parity-audit authority-review-audit definitive-eval-audit forward-eval-replay-audit independent-forward-eval-audit distribution-boundary-audit distribution-boundary-negative-audit public-release-fetch-readiness-audit public-release-fetch-readiness-negative-audit conflict-preservation-audit conflict-preservation-negative-audit adapter-lifecycle-parity-audit adapter-lifecycle-parity-negative-audit uninstall-cleanup-isolation-audit uninstall-cleanup-isolation-negative-audit adapter-discovery-conflict-gap-audit adapter-discovery-conflict-gap-negative-audit cursor-discovery-remediation-readiness-audit cursor-discovery-remediation-readiness-negative-audit generic-explicit-root-boundary-audit generic-explicit-root-boundary-negative-audit installer-root-safety-boundary-audit installer-root-safety-boundary-negative-audit offline-cache-miss-boundary-audit offline-cache-miss-boundary-negative-audit index-sequence-anti-rollback-audit index-sequence-anti-rollback-negative-audit distribution-closure-orchestration-audit distribution-closure-orchestration-negative-audit subject-source-checkpoint-audit subject-source-checkpoint-negative-audit repo-admission-audit repo-admission-public-ci-negative-audit evidence-dependency-audit legacy-v1-audit non-regression-gate language-audit publication-candidate-tree-audit publication-candidate-tree-negative-audit",
			message:  "verify target rewrite failed",
			errMatch: "local verify targetがpublication audit/evidence verifyを欠いています",
		},
		{
			name:     "public-ci-verify-omits-publication-audit",
			old:      "verify-public-ci: test e2e subject-validate skill-validate core-audit core-definitive-v2-audit core-definitive-v2-negative-audit dco-range-audit fixture-subject-evidence-dependency-audit depth-parity-audit authority-review-audit definitive-eval-audit forward-eval-replay-audit independent-forward-eval-audit distribution-boundary-public-ci-audit distribution-boundary-negative-audit public-release-fetch-readiness-audit public-release-fetch-readiness-negative-audit conflict-preservation-audit conflict-preservation-negative-audit adapter-lifecycle-parity-audit adapter-lifecycle-parity-negative-audit uninstall-cleanup-isolation-audit uninstall-cleanup-isolation-negative-audit adapter-discovery-conflict-gap-audit adapter-discovery-conflict-gap-negative-audit cursor-discovery-remediation-readiness-audit cursor-discovery-remediation-readiness-negative-audit generic-explicit-root-boundary-audit generic-explicit-root-boundary-negative-audit installer-root-safety-boundary-audit installer-root-safety-boundary-negative-audit offline-cache-miss-boundary-audit offline-cache-miss-boundary-negative-audit index-sequence-anti-rollback-audit index-sequence-anti-rollback-negative-audit distribution-closure-orchestration-audit distribution-closure-orchestration-negative-audit subject-source-checkpoint-public-ci-audit subject-source-checkpoint-negative-audit repo-admission-public-ci-audit repo-admission-public-ci-negative-audit evidence-dependency-audit legacy-v1-audit non-regression-gate language-audit publication-candidate-tree-audit publication-candidate-tree-negative-audit publication-audit",
			new:      "verify-public-ci: test e2e subject-validate skill-validate core-audit core-definitive-v2-audit core-definitive-v2-negative-audit dco-range-audit fixture-subject-evidence-dependency-audit depth-parity-audit authority-review-audit definitive-eval-audit forward-eval-replay-audit independent-forward-eval-audit distribution-boundary-public-ci-audit distribution-boundary-negative-audit public-release-fetch-readiness-audit public-release-fetch-readiness-negative-audit conflict-preservation-audit conflict-preservation-negative-audit adapter-lifecycle-parity-audit adapter-lifecycle-parity-negative-audit uninstall-cleanup-isolation-audit uninstall-cleanup-isolation-negative-audit adapter-discovery-conflict-gap-audit adapter-discovery-conflict-gap-negative-audit cursor-discovery-remediation-readiness-audit cursor-discovery-remediation-readiness-negative-audit generic-explicit-root-boundary-audit generic-explicit-root-boundary-negative-audit installer-root-safety-boundary-audit installer-root-safety-boundary-negative-audit offline-cache-miss-boundary-audit offline-cache-miss-boundary-negative-audit index-sequence-anti-rollback-audit index-sequence-anti-rollback-negative-audit distribution-closure-orchestration-audit distribution-closure-orchestration-negative-audit subject-source-checkpoint-public-ci-audit subject-source-checkpoint-negative-audit repo-admission-public-ci-audit repo-admission-public-ci-negative-audit evidence-dependency-audit legacy-v1-audit non-regression-gate language-audit publication-candidate-tree-audit publication-candidate-tree-negative-audit",
			message:  "verify-public-ci target rewrite failed",
			errMatch: "public CI verify targetがpublication audit/evidence verifyを欠いています",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := copyInputs(t, repository)
			path := filepath.Join(root, "Makefile")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			rewritten := strings.Replace(string(data), test.old, test.new, 1)
			if rewritten == string(data) {
				t.Fatal(test.message)
			}
			if err := os.WriteFile(path, []byte(rewritten), 0o644); err != nil {
				t.Fatal(err)
			}
			err = verify(root, "contracts/non-regression-baseline.v1.json", "migrations/non-regression-replacements.json")
			if err == nil || !strings.Contains(err.Error(), test.errMatch) {
				t.Fatalf("verify entrypoint weakening was not rejected: %v", err)
			}
		})
	}
}

func TestNonRegressionGateRejectsPublicationAuditBindingWeakening(t *testing.T) {
	repository := repositoryRoot(t)

	tests := []struct {
		name     string
		old      string
		new      string
		errMatch string
	}{
		{
			name:     "missing-self-digest-arg",
			old:      "  --arg publication_audit_digest \"$publication_audit_digest\" \\\n",
			new:      "",
			errMatch: "publication auditが自己digest拘束を保持していません",
		},
		{
			name:     "missing-makefile-digest-check",
			old:      `  and .artifact_digests.makefile == $makefile_digest` + "\n",
			new:      "",
			errMatch: "publication auditがrequired artifact digestを拘束していません: makefile",
		},
		{
			name:     "missing-public-release-readiness-contract-digest-check",
			old:      `  and .artifact_digests.public_release_readiness_contract == "sha256:c8fc580608492ecc5f2f658607230d9a1d4436124922db30ccfa60d6fd664211"` + "\n",
			new:      "",
			errMatch: "publication auditがrequired artifact digestを拘束していません: public_release_readiness_contract",
		},
		{
			name:     "missing-public-release-readiness-decision-digest-check",
			old:      `  and .artifact_digests.public_release_readiness_decision == "sha256:71ab6ef29c9d9a1c531ce6ef1da9b540f459b339ddf8d12aa52bf55b8aadfc1f"` + "\n",
			new:      "",
			errMatch: "publication auditがrequired artifact digestを拘束していません: public_release_readiness_decision",
		},
		{
			name:     "missing-real-subject-preflight-schema-digest-check",
			old:      `  and .artifact_digests.real_subject_preflight_schema == "sha256:595ac67ad06eb38e75d18d9307543634fd5346cf80ff24ad93a94edac034e9f1"` + "\n",
			new:      "",
			errMatch: "publication auditがrequired artifact digestを拘束していません: real_subject_preflight_schema",
		},
		{
			name:     "missing-real-subject-preflight-contract-digest-check",
			old:      `  and .artifact_digests.real_subject_preflight_contract == "sha256:2e583d6b7afde87713216aabb895bb6d8c8e0ffea282eac4d7fa2c9293cdc71a"` + "\n",
			new:      "",
			errMatch: "publication auditがrequired artifact digestを拘束していません: real_subject_preflight_contract",
		},
		{
			name:     "missing-vendor-runtime-preflight-schema-digest-check",
			old:      `  and .artifact_digests.vendor_runtime_preflight_schema == "sha256:ac8ea92e3fdbe83aec77b51ad32fda18ca01e6e723d06d82574a1de14fec5524"` + "\n",
			new:      "",
			errMatch: "publication auditがrequired artifact digestを拘束していません: vendor_runtime_preflight_schema",
		},
		{
			name:     "missing-vendor-runtime-preflight-contract-digest-check",
			old:      `  and .artifact_digests.vendor_runtime_preflight_contract == "sha256:d16fb4d1c28e1b098d9051c616cdf38f3f5baef09aba20b4c801ab3535503351"` + "\n",
			new:      "",
			errMatch: "publication auditがrequired artifact digestを拘束していません: vendor_runtime_preflight_contract",
		},
		{
			name:     "missing-publication-candidate-contract-digest-check",
			old:      `  and .artifact_digests.publication_candidate_contract == $publication_candidate_contract_digest` + "\n",
			new:      "",
			errMatch: "publication auditがrequired artifact digestを拘束していません: publication_candidate_contract",
		},
		{
			name:     "missing-publication-content-audit-digest-check",
			old:      `  and .artifact_digests.publication_content_audit == $publication_content_audit_digest` + "\n",
			new:      "",
			errMatch: "publication auditがrequired artifact digestを拘束していません: publication_content_audit",
		},
		{
			name:     "missing-publication-candidate-negative-digest-check",
			old:      `  and .artifact_digests.publication_candidate_negative == $publication_candidate_negative_digest` + "\n",
			new:      "",
			errMatch: "publication auditがrequired artifact digestを拘束していません: publication_candidate_negative",
		},
		{
			name:     "missing-publication-replay-contract-digest-check",
			old:      `  and .artifact_digests.publication_replay_contract == $publication_replay_contract_digest` + "\n",
			new:      "",
			errMatch: "publication auditがrequired artifact digestを拘束していません: publication_replay_contract",
		},
		{
			name:     "missing-publication-replay-negative-digest-check",
			old:      `  and .artifact_digests.publication_replay_negative == $publication_replay_negative_digest` + "\n",
			new:      "",
			errMatch: "publication auditがrequired artifact digestを拘束していません: publication_replay_negative",
		},
		{
			name:     "missing-distribution-closure-e2e-count",
			old:      `  and .distribution_closure_orchestration.required_e2e_output_files == 26` + "\n",
			new:      "",
			errMatch: "publication auditがdistribution closure summary fieldを拘束していません: required_e2e_output_files",
		},
		{
			name:     "missing-supporting-tranche-manifest-digest",
			old:      `  and .distribution_closure_orchestration.supporting_tranche_manifest_digest == "sha256:1b6307464f6b353e8b892d14778c5c8c7c8951059c4db0f4eb95ed8b9218f127"` + "\n",
			new:      "",
			errMatch: "publication auditがsupporting tranche manifest digestを拘束していません",
		},
		{
			name:     "missing-closure-row-manifest-digest",
			old:      `  and .distribution_closure_orchestration.closure_row_manifest_digest == "sha256:60b53d3d3d723393d603fc17204682cf93bd9f30742109a979e510693ab2d349"` + "\n",
			new:      "",
			errMatch: "publication auditがclosure row manifest digestを拘束していません",
		},
		{
			name:     "missing-distribution-closure-manifest-digest",
			old:      `  and .distribution_closure_orchestration.required_e2e_output_manifest_digest == "sha256:3705cad1b56d30eae8b70f9027def259e5267b0f1456148da3708fc9b45151ba"` + "\n",
			new:      "",
			errMatch: "publication auditがdistribution closure manifest digestを拘束していません",
		},
		{
			name:     "missing-core-root-manifest-digest",
			old:      `  and .distribution_closure_orchestration.core_root_input_manifest_digest == "sha256:0a20591f93d16a6f10d18ec872b6d1ae6deb04cdd3946b013b1b9025c01b5565"` + "\n",
			new:      "",
			errMatch: "publication auditがcore root input manifest digestを拘束していません",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := copyInputs(t, repository)
			path := filepath.Join(root, "scripts/publication-audit.sh")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			rewritten := strings.Replace(string(data), test.old, test.new, 1)
			if rewritten == string(data) {
				t.Fatalf("publication audit rewrite failed: %s", test.name)
			}
			if err := os.WriteFile(path, []byte(rewritten), 0o755); err != nil {
				t.Fatal(err)
			}
			err = verify(root, "contracts/non-regression-baseline.v1.json", "migrations/non-regression-replacements.json")
			if err == nil || !strings.Contains(err.Error(), test.errMatch) {
				t.Fatalf("publication audit binding weakening was not rejected: %v", err)
			}
		})
	}
}

func TestNonRegressionGateRejectsCaseAggregationAndRequiredEvidenceRemoval(t *testing.T) {
	repository := repositoryRoot(t)

	t.Run("case-aggregation", func(t *testing.T) {
		root := copyInputs(t, repository)
		mutateJSON(t, filepath.Join(root, "evals/cases.json"), func(document map[string]any) {
			document["cases"] = document["cases"].([]any)[1:]
		})
		reason := "二つの旧caseを一つへ集約する不正な置換を再現します。"
		writeJSONFile(t, filepath.Join(root, "evidence/migrations/aggregated.json"), map[string]any{
			"kind": "eval-case", "old_id": "route-correct-subject-capability", "new_id": "distinguish-neighbor-subject", "reason": reason,
			"verdict": "pass", "executed_eval_cases": []string{"distinguish-neighbor-subject"},
		})
		writeJSONFile(t, filepath.Join(root, "migrations/non-regression-replacements.json"), map[string]any{
			"schema_version": 1,
			"replacements": []map[string]any{{
				"kind": "eval-case", "old_id": "route-correct-subject-capability", "new_id": "distinguish-neighbor-subject", "reason": reason,
				"migration_evidence": "evidence/migrations/aggregated.json", "eval_case_ids": []string{"distinguish-neighbor-subject"},
			}},
		})
		err := verify(root, "contracts/non-regression-baseline.v1.json", "migrations/non-regression-replacements.json")
		if err == nil || !strings.Contains(err.Error(), "case集約は禁止") {
			t.Fatalf("case aggregation was not rejected: %v", err)
		}
	})

	t.Run("required-profile-evidence-removal", func(t *testing.T) {
		root := copyInputs(t, repository)
		mutateJSON(t, filepath.Join(root, "fixtures/fixture-router-atlas/evidence/completion-certificate.json"), func(document map[string]any) {
			profile := document["required_profiles"].([]any)[0].(map[string]any)
			profile["evidence_ids"] = profile["evidence_ids"].([]any)[1:]
		})
		err := verify(root, "contracts/non-regression-baseline.v1.json", "migrations/non-regression-replacements.json")
		if err == nil || !strings.Contains(err.Error(), "Required Profile") && !strings.Contains(err.Error(), "required profile") {
			t.Fatalf("required profile weakening was not rejected: %v", err)
		}
	})

	t.Run("failure-fixture-marker-removal", func(t *testing.T) {
		root := copyInputs(t, repository)
		path := filepath.Join(root, "fixtures/fixture-router-atlas/evidence/artifacts/e2e.log")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		data = []byte(strings.ReplaceAll(string(data), "failure-rollback-pass", "failure-marker-removed"))
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		err = verify(root, "contracts/non-regression-baseline.v1.json", "migrations/non-regression-replacements.json")
		if err == nil || !strings.Contains(err.Error(), "実行marker") {
			t.Fatalf("failure fixture removal was not rejected: %v", err)
		}
	})
}

func copyInputs(t *testing.T, repository string) string {
	t.Helper()
	root := t.TempDir()
	paths := []string{
		"Makefile",
		"contracts/non-regression-baseline.v1.json",
		"contracts/core.lock.json",
		"contracts/core-definitive-v2.lock.json",
		"contracts/depth-parity-references.json",
		"contracts/subject-distribution-denominator.v1.json",
		"contracts/authority-review-references.json",
		"contracts/definitive-eval-references.json",
		"contracts/evidence-dependency-references.json",
		"contracts/argocd-source-checkpoint.v1.json",
		"contracts/rabbitmq-source-checkpoint.v1.json",
		"contracts/distribution-boundary.v1.json",
		"contracts/public-release-fetch-readiness.v1.json",
		"contracts/public-release-fetch-decision-packet.v1.json",
		"schemas/public-release-fetch-readiness.v1.schema.json",
		"contracts/conflict-preservation-boundary.v1.json",
		"contracts/adapter-lifecycle-parity.v1.json",
		"schemas/adapter-manifest.v1.schema.json",
		"contracts/uninstall-cleanup-isolation.v1.json",
		"schemas/uninstall-cleanup-isolation.v1.schema.json",
		"contracts/adapter-discovery-conflict-gap.v1.json",
		"schemas/adapter-discovery-conflict-gap.v1.schema.json",
		"contracts/generic-explicit-root-boundary.v1.json",
		"schemas/generic-explicit-root-boundary.v1.schema.json",
		"contracts/installer-root-safety-boundary.v1.json",
		"schemas/installer-root-safety-boundary.v1.schema.json",
		"contracts/offline-cache-miss-boundary.v1.json",
		"schemas/offline-cache-miss-boundary.v1.schema.json",
		"contracts/cursor-discovery-remediation-readiness.v1.json",
		"schemas/cursor-discovery-remediation-readiness.v1.schema.json",
		"migrations/non-regression-replacements.json",
		"evals/cases.json",
		"evals/depth-parity/cases.json",
		"evals/authority-review/cases.json",
		"evals/definitive-routing/cases.json",
		"evals/definitive-gate-v2-preparation/cases.json",
		"evals/evidence-dependency/cases.json",
		"evals/distribution-boundary/cases.json",
		"evals/public-release-fetch-readiness/cases.json",
		"evals/conflict-preservation/cases.json",
		"evals/adapter-lifecycle-parity/cases.json",
		"evals/uninstall-cleanup-isolation/cases.json",
		"evals/adapter-discovery-conflict-gap/cases.json",
		"evals/generic-explicit-root-boundary/cases.json",
		"evals/installer-root-safety-boundary/cases.json",
		"evals/offline-cache-miss-boundary/cases.json",
		"evals/cursor-discovery-remediation-readiness/cases.json",
		"evals/results/fixture-v1/result.json",
		"evidence/forward-eval/frontend-behavior-router-contract-replay.json",
		"evals/independent-forward/cases.json",
		"evidence/forward-eval/fixture-routing-independent-agent/evidence/reports/summary.json",
		"evidence/forward-eval/fixture-routing-independent-agent/evidence/reports/before.json",
		"evidence/forward-eval/fixture-routing-independent-agent/evidence/reports/after.json",
		"evidence/forward-eval/fixture-routing-independent-agent/evidence/dependency-graph.json",
		"evidence/subject-checkpoints/argocd-source-checkpoint-audit.json",
		"evidence/subject-checkpoints/rabbitmq-source-checkpoint-audit.json",
		"evidence/distribution-boundary/signed-offline-lifecycle/evidence/reports/summary.json",
		"evidence/distribution-boundary/signed-offline-lifecycle/evidence/dependency-graph.json",
		"evidence/distribution-boundary/signed-offline-lifecycle/evidence/scenarios/closure-plan.json",
		"evidence/distribution-boundary/public-release-fetch-readiness/evidence/reports/readiness-attestation.json",
		"evidence/distribution-boundary/public-release-fetch-readiness/evidence/reports/readiness-attestation.json.sig",
		"evidence/distribution-boundary/public-release-fetch-readiness/evidence/dependency-graph.json",
		"evidence/distribution-boundary/public-release-fetch-readiness/evidence/scenarios/closure-plan.json",
		"evidence/distribution-boundary/conflict-preservation/evidence/reports/summary.json",
		"evidence/distribution-boundary/conflict-preservation/evidence/dependency-graph.json",
		"evidence/distribution-boundary/conflict-preservation/evidence/scenarios/closure-plan.json",
		"evidence/distribution-boundary/closure-orchestration/evidence/dependency-graph.json",
		"fixtures/fixture-router-atlas/evidence/dependency-graph.json",
		"repo.yaml",
		".github/workflows/verify.yml",
		"scripts/generate-repo-admission-evidence.py",
		"scripts/repo-admission-audit.sh",
		"scripts/repo-admission-public-ci-audit.sh",
		"scripts/verify-public-ci-attestation.py",
		"scripts/verify-subject-source-checkpoint.py",
		"scripts/test-subject-source-checkpoint-boundary.py",
		"scripts/test-public-ci-attestation-boundary.sh",
		"scripts/dco-range-audit.sh",
		"scripts/test-dco-range-audit.sh",
		"scripts/verify-core-definitive-v2.py",
		"scripts/core-definitive-v2-audit.sh",
		"scripts/test-core-definitive-v2-boundary.sh",
		"scripts/generate-distribution-boundary-evidence.py",
		"scripts/verify-distribution-boundary-evidence.py",
		"scripts/test-distribution-boundary-evidence.py",
		"scripts/generate-public-release-fetch-readiness.py",
		"scripts/verify-public-release-fetch-readiness.py",
		"scripts/test-public-release-fetch-readiness.py",
		"scripts/run-public-release-fetch-evidence.sh",
		"scripts/publication-audit.sh",
		"scripts/generate-conflict-preservation-evidence.py",
		"scripts/verify-conflict-preservation-evidence.py",
		"scripts/test-conflict-preservation-evidence.py",
		"scripts/verify-adapter-lifecycle-parity.py",
		"scripts/test-adapter-lifecycle-parity.py",
		"scripts/verify-uninstall-cleanup-isolation.py",
		"scripts/test-uninstall-cleanup-isolation.py",
		"scripts/uninstall-cleanup-isolation-audit.sh",
		"scripts/run-uninstall-cleanup-isolation.py",
		"scripts/verify-adapter-discovery-conflict-gap.py",
		"scripts/test-adapter-discovery-conflict-gap.py",
		"scripts/adapter-discovery-conflict-gap-audit.sh",
		"scripts/run-adapter-discovery-conflict-gap.py",
		"scripts/verify-generic-explicit-root-boundary.py",
		"scripts/test-generic-explicit-root-boundary.py",
		"scripts/generic-explicit-root-boundary-audit.sh",
		"scripts/run-generic-explicit-root-boundary.py",
		"scripts/verify-installer-root-safety-boundary.py",
		"scripts/test-installer-root-safety-boundary.py",
		"scripts/installer-root-safety-boundary-audit.sh",
		"scripts/run-installer-root-safety-boundary.py",
		"scripts/verify-offline-cache-miss-boundary.py",
		"scripts/test-offline-cache-miss-boundary.py",
		"scripts/offline-cache-miss-boundary-audit.sh",
		"scripts/run-offline-cache-miss-boundary.py",
		"scripts/verify-cursor-discovery-remediation-readiness.py",
		"scripts/test-cursor-discovery-remediation-readiness.py",
		"scripts/cursor-discovery-remediation-readiness-audit.sh",
		"keys/owner-attestation-signers",
		"evidence/admission/technology-atlas-skills-rollout/inputs/profile/rollout-binding.json",
		"evidence/admission/technology-atlas-skills-rollout/evidence/reports/summary.json",
		"evidence/admission/technology-atlas-skills-rollout/evidence/reports/public-ci-owner-attestation.json",
		"evidence/admission/technology-atlas-skills-rollout/evidence/reports/public-ci-owner-attestation.json.sig",
		"evidence/admission/technology-atlas-skills-rollout/evidence/dependency-graph.json",
		"index/packages.json",
		"fixtures/fixture-router-atlas/mastery.yaml",
		"fixtures/fixture-router-atlas/coverage.yaml",
		"fixtures/fixture-router-atlas/evidence/completion-certificate.json",
		"fixtures/fixture-router-atlas/evidence/artifacts/e2e.log",
		"fixtures/fixture-router-atlas/claims/fixture.failure-recovery.claim.json",
		"fixtures/fixture-router-atlas/evidence/fixture.failure-recovery.evidence.json",
		"fixtures/fixture-router-atlas/operations/runbooks/safe-recovery.json",
		"packages/fixture-routing/v1.0.0/portable/references/capability-index.json",
		"adapters/codex/adapter.json",
		"adapters/claude-code/adapter.json",
		"adapters/cursor/adapter.json",
		"adapters/generic-agent-skills/adapter.json",
		"packages/fixture-routing/v1.0.0/adapters/codex/adapter.json",
		"packages/fixture-routing/v1.0.0/adapters/claude-code/adapter.json",
		"packages/fixture-routing/v1.0.0/adapters/cursor/adapter.json",
		"packages/fixture-routing/v1.0.0/adapters/generic-agent-skills/adapter.json",
	}
	for _, path := range paths {
		data, err := os.ReadFile(filepath.Join(repository, path))
		if err != nil {
			t.Fatal(err)
		}
		destination := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(destination, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func mutateJSON(t *testing.T, path string, mutate func(map[string]any)) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	mutate(document)
	writeJSONFile(t, path, document)
}

func writeJSONFile(t *testing.T, path string, value any) {
	t.Helper()
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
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
