package skills

import (
	"strings"
	"testing"
)

func TestMissingDepthReferenceFailsClosedWithoutFabricatedDigest(t *testing.T) {
	profile := DepthParity{
		SchemaVersion: 2, Status: "incomplete", TotalAxes: 2,
		SatisfiedAxes: []string{}, PartialAxes: []string{}, MissingAxes: []string{"skill-eval", "rights-provenance"},
		RoutingMode: "satisfied-only", InstallEligible: false, SubjectDefinitive: "not-asserted",
		ReasonCodes: []string{"depth-reference-missing"}, ReferenceStatus: "missing-fail-closed",
	}
	if err := profile.Validate(); err != nil {
		t.Fatalf("参照欠落を明示したfail-closed Profileが拒否されました: %v", err)
	}
	profile.Reference = &DepthReference{Repository: "fabricated", Commit: strings.Repeat("0", 40), Path: "missing.json", Digest: "sha256:" + strings.Repeat("0", 64)}
	if err := profile.Validate(); err == nil {
		t.Fatal("参照欠落Profileへの偽Reference追加が受理されました")
	}
}

func TestBoundDepthReferenceRequiresRealShape(t *testing.T) {
	profile := DepthParity{
		SchemaVersion: 2, Status: "incomplete", TotalAxes: 1,
		SatisfiedAxes: []string{}, PartialAxes: []string{"skill-eval"}, MissingAxes: []string{},
		RoutingMode: "satisfied-only", InstallEligible: false, SubjectDefinitive: "not-asserted",
		ReasonCodes: []string{"depth-reference-incomplete"}, ReferenceStatus: "bound",
	}
	if err := profile.Validate(); err == nil {
		t.Fatal("正本Referenceのないbound Profileが受理されました")
	}
}
