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
		"contracts/non-regression-baseline.v1.json",
		"contracts/core-definitive-v2.lock.json",
		"contracts/depth-parity-references.json",
		"contracts/subject-distribution-denominator.v1.json",
		"contracts/authority-review-references.json",
		"contracts/definitive-eval-references.json",
		"contracts/evidence-dependency-references.json",
		"contracts/argocd-source-checkpoint.v1.json",
		"contracts/rabbitmq-source-checkpoint.v1.json",
		"contracts/distribution-boundary.v1.json",
		"migrations/non-regression-replacements.json",
		"evals/cases.json",
		"evals/depth-parity/cases.json",
		"evals/authority-review/cases.json",
		"evals/definitive-routing/cases.json",
		"evals/definitive-gate-v2-preparation/cases.json",
		"evals/evidence-dependency/cases.json",
		"evals/distribution-boundary/cases.json",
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
