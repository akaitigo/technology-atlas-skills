package skills

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	completionScopeBounded        = "bounded"
	completionStatusEpochComplete = "epoch-complete"
	subjectDefinitiveNotAsserted  = "not-asserted"
	subjectDefinitiveVerified     = "verified"
	definitiveHandlingWarn        = "warn-and-preserve-bounded-route"
	legacyCompletionWarning       = "legacy-v1-not-subject-definitive"
	coverageExceptionsWarning     = "coverage-exceptions-not-definitive"
	coverageGapVisibleWarning     = "coverage-gap-must-remain-visible"
	definitiveMigrationGuide      = "references/definitive-gate-migration.md"
	definitiveMigrationTarget     = "core-v2-subject-definitive"
	completionOverlayMarker       = "<!-- atlas-completion-semantics-v2-preparation -->"
)

var policyVersionPattern = regexp.MustCompile(`^[1-9][0-9]*\.[0-9]+\.[0-9]+$`)
var coverageEpochPattern = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
var completionTargetPattern = regexp.MustCompile(`^[a-z0-9]+(?:[.-][a-z0-9]+)*$`)

func NewBoundedEpochCompletion(corePolicyVersion, coverageEpoch string, exceptions []CoverageException) CompletionSemantics {
	ordered := append([]CoverageException(nil), exceptions...)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].TargetID == ordered[j].TargetID {
			return ordered[i].State < ordered[j].State
		}
		return ordered[i].TargetID < ordered[j].TargetID
	})
	warnings := []string{legacyCompletionWarning, coverageGapVisibleWarning}
	if len(ordered) > 0 {
		warnings = append(warnings, coverageExceptionsWarning)
	}
	return CompletionSemantics{
		Scope: completionScopeBounded, Status: completionStatusEpochComplete,
		SubjectDefinitive: subjectDefinitiveNotAsserted,
		CorePolicyVersion: corePolicyVersion, CoverageEpoch: coverageEpoch,
		CoverageExceptions: ordered, WarningCodes: warnings,
		Migration: CompletionMigration{Status: "required", Target: definitiveMigrationTarget, Guide: definitiveMigrationGuide},
	}
}

func legacyIndexCompletion() CompletionSemantics {
	profile := NewBoundedEpochCompletion("", "", nil)
	profile.WarningCodes = []string{"legacy-index-without-completion-semantics", legacyCompletionWarning, coverageGapVisibleWarning}
	return profile
}

func (profile CompletionSemantics) Validate(requireVersionedBasis bool) error {
	if profile.Scope != completionScopeBounded || profile.Status != completionStatusEpochComplete {
		return fmt.Errorf("履歴Completion fieldはscope=bounded/status=epoch-completeである必要があります（表示class: bounded-complete）")
	}
	if profile.SubjectDefinitive != subjectDefinitiveNotAsserted && profile.SubjectDefinitive != subjectDefinitiveVerified {
		return fmt.Errorf("subject_definitiveが不正です: %s", profile.SubjectDefinitive)
	}
	if requireVersionedBasis && (!policyVersionPattern.MatchString(profile.CorePolicyVersion) || !coverageEpochPattern.MatchString(profile.CoverageEpoch)) {
		return fmt.Errorf("CompletionのCore Policy VersionまたはCoverage Epochが不正です")
	}
	seen := map[string]bool{}
	for _, exception := range profile.CoverageExceptions {
		if !completionTargetPattern.MatchString(exception.TargetID) || exception.State != "excluded" && exception.State != "infeasible" || seen[exception.TargetID] {
			return fmt.Errorf("Coverage Exceptionが不正です: %s/%s", exception.TargetID, exception.State)
		}
		seen[exception.TargetID] = true
	}
	if profile.SubjectDefinitive == subjectDefinitiveVerified {
		if strings.HasPrefix(profile.CorePolicyVersion, "1.") || len(profile.CoverageExceptions) > 0 {
			return fmt.Errorf("Core v1またはCoverage例外を含むReleaseはsubject-definitiveを主張できません")
		}
		return fmt.Errorf("Core v2確定仕様へのsubject-definitive mappingは未実装です")
	}
	if !containsCompletionValue(profile.WarningCodes, legacyCompletionWarning) {
		return fmt.Errorf("非Definitive Releaseに必須警告がありません")
	}
	if !containsCompletionValue(profile.WarningCodes, coverageGapVisibleWarning) {
		return fmt.Errorf("Coverage不足を可視状態で保つ必須警告がありません")
	}
	if len(profile.CoverageExceptions) > 0 && !containsCompletionValue(profile.WarningCodes, coverageExceptionsWarning) {
		return fmt.Errorf("Coverage例外警告がありません")
	}
	if profile.Migration.Status != "required" || profile.Migration.Target != definitiveMigrationTarget || profile.Migration.Guide != definitiveMigrationGuide {
		return fmt.Errorf("subject-definitiveへのMigration経路が不足しています")
	}
	return nil
}

func containsCompletionValue(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}

func completionLabel(profile CompletionSemantics) string {
	if profile.Scope == completionScopeBounded && profile.Status == completionStatusEpochComplete {
		return "bounded-complete"
	}
	return profile.Scope + "/" + profile.Status
}

func completionWarningLines(profile CompletionSemantics) []string {
	lines := []string{
		"Completion: " + completionLabel(profile),
		"Subject Definitive: " + profile.SubjectDefinitive,
	}
	for _, code := range profile.WarningCodes {
		message := "固定Epochに対する証明であり、Subject全体のsubject-definitiveを証明しません。"
		if code == coverageExceptionsWarning {
			message = "excluded/infeasibleを含むCoverage例外はSubject DefinitiveとしてRouteできません。"
		}
		if code == coverageGapVisibleWarning {
			message = "Coverage不足をRouting対象外やScope外にせず、coverage-gapと未達caseを可視状態で保ちます。"
		}
		if code == "legacy-index-without-completion-semantics" {
			message = "旧IndexにはCompletion意味論がないため保守的に非Definitiveとして扱います。"
		}
		lines = append(lines, fmt.Sprintf("警告[%s]: %s", code, message))
	}
	lines = append(lines, fmt.Sprintf("Migration: %s -> %s (%s)", profile.Migration.Status, profile.Migration.Target, profile.Migration.Guide))
	return lines
}

func materializeCompletionOverlay(staging string, profile CompletionSemantics) error {
	if err := profile.Validate(false); err != nil {
		return err
	}
	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	profilePath := filepath.Join(staging, "references", "distribution-completion.json")
	if existing, readErr := os.ReadFile(profilePath); readErr == nil {
		if string(existing) != string(data) {
			return fmt.Errorf("Artifact内のCompletion Profileが署名済みIndexと一致しません")
		}
	} else if !os.IsNotExist(readErr) {
		return readErr
	} else {
		if err := os.MkdirAll(filepath.Dir(profilePath), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(profilePath, data, 0o644); err != nil {
			return err
		}
	}
	migrationPath := filepath.Join(staging, "references", "definitive-gate-migration.md")
	migration := []byte("# Subject Definitive Migration\n\nこのReleaseは固定Epochのbounded completionです。Core v2確定後、確定commitへLockを更新し、元Subjectを新Gateで再監査し、新しいAtlas Release・Package Version・Certificateを発行してください。旧PackageとCertificateは上書きまたは削除しません。\n")
	if existing, readErr := os.ReadFile(migrationPath); readErr == nil {
		if string(existing) != string(migration) {
			return fmt.Errorf("Artifact内のMigration Guideが配布Policyと一致しません")
		}
	} else if !os.IsNotExist(readErr) {
		return readErr
	} else if err := os.WriteFile(migrationPath, migration, 0o644); err != nil {
		return err
	}
	skillPath := filepath.Join(staging, "SKILL.md")
	skillData, err := os.ReadFile(skillPath)
	if err != nil {
		return err
	}
	if strings.Contains(string(skillData), completionOverlayMarker) {
		return nil
	}
	var exceptions []string
	for _, exception := range profile.CoverageExceptions {
		exceptions = append(exceptions, exception.TargetID+"="+exception.State)
	}
	exceptionText := "none"
	if len(exceptions) > 0 {
		exceptionText = strings.Join(exceptions, ", ")
	}
	overlay := fmt.Sprintf(`

%s
## Completion境界

このReleaseは固定Coverage Epochに対する **%s** です。`+"`subject-definitive: %s`"+`のため、Subject全体の`+"`subject-definitive`"+`と表現またはRouteしてはいけません。

Coverage不足をRouting対象外・Scope外として隠すことも禁止します。`+"`coverage-gap`"+`と未達Eval caseは削除せず、非Definitiveの根拠として保持してください。

- Core Policy: `+"`%s`"+`
- Coverage Epoch: `+"`%s`"+`
- Coverage Exceptions: `+"`%s`"+`
- 詳細: `+"`references/distribution-completion.json`"+`
- Migration: `+"`%s`"+`
`, completionOverlayMarker, completionLabel(profile), profile.SubjectDefinitive, profile.CorePolicyVersion, profile.CoverageEpoch, exceptionText, profile.Migration.Guide)
	return os.WriteFile(skillPath, append(skillData, []byte(overlay)...), 0o644)
}
