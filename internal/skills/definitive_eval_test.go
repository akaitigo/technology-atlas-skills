package skills

import "testing"

func TestDefinitiveEvalRejectsCompletionPromotion(t *testing.T) {
	profile := NewUnassessedDefinitiveEval()
	profile.SkillCompletion = "complete"
	if err := profile.Validate(); err == nil {
		t.Fatal("matrix contractからSkill完成へ昇格したProfileが受理されました")
	}
	profile = NewUnassessedDefinitiveEval()
	profile.CoverageCompletion = "complete"
	if err := profile.Validate(); err == nil {
		t.Fatal("matrix contractからCoverage完成へ昇格したProfileが受理されました")
	}
	profile = NewUnassessedDefinitiveEval()
	profile.DistributionDecision = "eligible"
	if err := profile.Validate(); err == nil {
		t.Fatal("matrix contractから配布可否を導出したProfileが受理されました")
	}
}

func TestDefinitiveEvalRejectsHiddenGapOrForwardEvalClaim(t *testing.T) {
	profile := NewUnassessedDefinitiveEval()
	profile.RoutingGaps = 0
	if err := profile.Validate(); err == nil {
		t.Fatal("未評価matrixのrouting gapを隠したProfileが受理されました")
	}
	profile = NewUnassessedDefinitiveEval()
	profile.IndependentForwardEval = "pass"
	if err := profile.Validate(); err == nil {
		t.Fatal("未実施Forward EvalをpassにしたProfileが受理されました")
	}
}

func TestDefinitiveEvalAcceptsOnlyBoundedIndependentFixtureProof(t *testing.T) {
	profile := NewUnassessedDefinitiveEval()
	profile.IndependentForwardEval = "pass-isolated-fixture"
	profile.ReasonCodes = []string{"matrix-contract-not-assessed", "isolated-fixture-forward-eval-not-subject-completion", "contract-pass-not-completion"}
	if err := profile.Validate(); err == nil {
		t.Fatal("Evidenceなしの独立Agent Forward Evalが受理されました")
	}
	profile.IndependentForwardProof = &IndependentForwardProof{
		EvaluationClass: "fresh-context-independent-agent-real-change-external-oracle",
		Scope:           "repository-isolated-fixture-only",
		Evidence:        &ArtifactProof{Path: "evidence/forward-eval/fixture-routing-independent-agent/evidence/reports/summary.json", Digest: "sha256:ef4691eb3cd45c2437a32fe07643a63a1e015c3446641ec0fd46111bef05731a"},
		ActualChange:    true, ExternalOracle: true, FailureRetained: true,
		AuthorityBoundary: "allowed-path-only", CompletionEffect: "none", DistributionEffect: "none",
	}
	if err := profile.Validate(); err != nil {
		t.Fatalf("限定された独立Agent Fixture Evidenceが拒否されました: %v", err)
	}
	profile.IndependentForwardProof.CompletionEffect = "complete"
	if err := profile.Validate(); err == nil {
		t.Fatal("独立Agent Fixture EvalがCompletionへ昇格されました")
	}
}

func TestDefinitiveEvalRejectsBoundedReplayPromotionOrMissingProof(t *testing.T) {
	profile := NewUnassessedDefinitiveEval()
	profile.ReproducibleReplay.CompletionEffect = "complete"
	if err := profile.Validate(); err == nil {
		t.Fatal("bounded replayがCompletionへ昇格されました")
	}
	profile = NewUnassessedDefinitiveEval()
	profile.ReproducibleReplay.Status = "pass-bounded-replay"
	profile.ReproducibleReplay.EvaluationClass = "isolated-fixed-commit-router-contract-replay"
	if err := profile.Validate(); err == nil {
		t.Fatal("Evidenceなしのbounded replay passが受理されました")
	}
}

func TestDefinitiveEvalRejectsMissingFailClosedOrBinding(t *testing.T) {
	profile := NewUnassessedDefinitiveEval()
	profile.FailClosedConditions = profile.FailClosedConditions[:4]
	if err := profile.Validate(); err == nil {
		t.Fatal("fail-closed境界を削除したProfileが受理されました")
	}
	profile = NewUnassessedDefinitiveEval()
	profile.RequiredRouteBindings = profile.RequiredRouteBindings[:3]
	if err := profile.Validate(); err == nil {
		t.Fatal("実Route Bindingを削除したProfileが受理されました")
	}
}
