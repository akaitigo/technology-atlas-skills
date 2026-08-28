package skills

import "testing"

func TestEvidenceDependencyRejectsPolicyWeakening(t *testing.T) {
	profile := NewUnassessedEvidenceDependency("fixture-routing", "fixture-router-atlas", "operations/runbooks/rerun.json", []string{"make e2e"})
	profile.Policy.MissingRerunTargetsFail = false
	if err := profile.Validate("fixture-routing", "fixture-router-atlas"); err == nil {
		t.Fatal("missing rerun targetのfail-closed緩和が受理されました")
	}
}

func TestEvidenceDependencyRejectsCompletionAnswerWhenGraphMissing(t *testing.T) {
	profile := NewUnassessedEvidenceDependency("fixture-routing", "fixture-router-atlas", "operations/runbooks/rerun.json", []string{"make e2e"})
	profile.CompletionAnswer = "allowed"
	if err := profile.Validate("fixture-routing", "fixture-router-atlas"); err == nil {
		t.Fatal("missing graphでCompletion回答が受理されました")
	}
}

func TestEvidenceDependencyRejectsForbiddenActionRemoval(t *testing.T) {
	profile := NewUnassessedEvidenceDependency("fixture-routing", "fixture-router-atlas", "operations/runbooks/rerun.json", []string{"make e2e"})
	profile.ForbiddenActions = profile.ForbiddenActions[:3]
	if err := profile.Validate("fixture-routing", "fixture-router-atlas"); err == nil {
		t.Fatal("Proof/Closure保護の削除が受理されました")
	}
}

func TestEvidenceDependencyRequiresSubjectRerunRoute(t *testing.T) {
	profile := NewUnassessedEvidenceDependency("fixture-routing", "fixture-router-atlas", "operations/runbooks/rerun.json", nil)
	if err := profile.Validate("fixture-routing", "fixture-router-atlas"); err == nil {
		t.Fatal("実再実行commandがないProfileが受理されました")
	}
}
