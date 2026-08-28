package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCoreV1CannotClaimSubjectDefinitive(t *testing.T) {
	profile := NewBoundedEpochCompletion("1.0.0", "2026-08-28", nil)
	profile.SubjectDefinitive = subjectDefinitiveVerified
	if err := profile.Validate(true); err == nil || !strings.Contains(err.Error(), "Core v1") {
		t.Fatalf("Core v1のDefinitive主張が拒否されませんでした: %v", err)
	}
}

func TestCoverageExceptionsRemainNonDefinitive(t *testing.T) {
	profile := NewBoundedEpochCompletion("1.0.0", "2026-08-28", []CoverageException{
		{TargetID: "subject.hardware-live", State: "infeasible"},
		{TargetID: "subject.legacy-surface", State: "excluded"},
	})
	if err := profile.Validate(true); err != nil {
		t.Fatal(err)
	}
	if profile.SubjectDefinitive != subjectDefinitiveNotAsserted || !containsCompletionValue(profile.WarningCodes, coverageExceptionsWarning) || !containsCompletionValue(profile.WarningCodes, coverageGapVisibleWarning) {
		t.Fatalf("Coverage例外が非Definitive警告へ変換されませんでした: %+v", profile)
	}
}

func TestCompletionOverlayPreservesOriginalInstructionsAndAddsBoundary(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte("---\nname: fixture\ndescription: fixture description\n---\n\noriginal\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	profile := NewBoundedEpochCompletion("1.0.0", "2026-08-28", nil)
	if err := materializeCompletionOverlay(root, profile); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "original") || !strings.Contains(text, "subject-definitive: not-asserted") || !strings.Contains(text, "表現またはRouteしてはいけません") {
		t.Fatalf("RouterへCompletion境界が追加されませんでした: %s", text)
	}
	if _, err := os.Stat(filepath.Join(root, "references", "distribution-completion.json")); err != nil {
		t.Fatal(err)
	}
}
