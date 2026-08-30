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
