package skills

import "testing"

func validEvidenceDependencyProfile() EvidenceDependency {
	return NewUnassessedEvidenceDependency("fixture-routing", "fixture-router-atlas", evidenceDependencyRerunResource, []string{"make e2e", "atlas audit <subject-atlas-directory> --gate evidence-dependency"})
}

func TestEvidenceDependencyAcceptsConcreteRerunResource(t *testing.T) {
	profile := validEvidenceDependencyProfile()
	if err := profile.Validate("fixture-routing", "fixture-router-atlas"); err != nil {
		t.Fatal(err)
	}
}

func TestEvidenceDependencyRejectsPolicyWeakening(t *testing.T) {
	profile := validEvidenceDependencyProfile()
	profile.Policy.MissingRerunTargetsFail = false
	if err := profile.Validate("fixture-routing", "fixture-router-atlas"); err == nil {
		t.Fatal("missing rerun targetのfail-closed緩和が受理されました")
	}
}

func TestEvidenceDependencyRejectsCompletionAnswerWhenGraphMissing(t *testing.T) {
	profile := validEvidenceDependencyProfile()
	profile.CompletionAnswer = "allowed"
	if err := profile.Validate("fixture-routing", "fixture-router-atlas"); err == nil {
		t.Fatal("missing graphでCompletion回答が受理されました")
	}
}

func TestEvidenceDependencyRejectsForbiddenActionRemoval(t *testing.T) {
	profile := validEvidenceDependencyProfile()
	profile.ForbiddenActions = profile.ForbiddenActions[:3]
	if err := profile.Validate("fixture-routing", "fixture-router-atlas"); err == nil {
		t.Fatal("Proof/Closure保護の削除が受理されました")
	}
}

func TestEvidenceDependencyRequiresSubjectRerunRoute(t *testing.T) {
	profile := NewUnassessedEvidenceDependency("fixture-routing", "fixture-router-atlas", evidenceDependencyRerunResource, nil)
	if err := profile.Validate("fixture-routing", "fixture-router-atlas"); err == nil {
		t.Fatal("実再実行commandがないProfileが受理されました")
	}
}

func TestEvidenceDependencyRejectsRerunWithoutAuthorization(t *testing.T) {
	profile := validEvidenceDependencyProfile()
	profile.RerunRoute.Authorization = "none"
	if err := profile.Validate("fixture-routing", "fixture-router-atlas"); err == nil {
		t.Fatal("Hostと利用者の承認境界がないrerun routeが受理されました")
	}
}

func TestCurrentEvidenceDependencyRequiresGraphBinding(t *testing.T) {
	profile := validEvidenceDependencyProfile()
	profile.Status = "current-gate-passed"
	if err := profile.Validate("fixture-routing", "fixture-router-atlas"); err == nil {
		t.Fatal("graph bindingなしのcurrent statusが受理されました")
	}
	profile.Graph = &ArtifactProof{Path: "fixtures/fixture-router-atlas/evidence/dependency-graph.json", Digest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}
	if err := profile.Validate("fixture-routing", "fixture-router-atlas"); err != nil {
		t.Fatal(err)
	}
}

func TestMissingEvidenceDependencyRejectsCurrentGraphBinding(t *testing.T) {
	profile := validEvidenceDependencyProfile()
	profile.Graph = &ArtifactProof{Path: "fixtures/fixture-router-atlas/evidence/dependency-graph.json", Digest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}
	if err := profile.Validate("fixture-routing", "fixture-router-atlas"); err == nil {
		t.Fatal("missing statusにcurrent graph bindingが受理されました")
	}
}
