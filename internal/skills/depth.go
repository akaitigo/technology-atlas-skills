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

const depthOverlayMarker = "<!-- atlas-depth-parity-v1 -->"

var commitPattern = regexp.MustCompile(`^[a-f0-9]{40}$`)

func (profile DepthParity) Validate() error {
	if profile.SchemaVersion != 1 && profile.SchemaVersion != 2 {
		return fmt.Errorf("Depth Parity schema_versionが不正です")
	}
	if profile.Status != "satisfied" && profile.Status != "incomplete" {
		return fmt.Errorf("Depth Parity statusが不正です: %s", profile.Status)
	}
	if profile.TotalAxes < 1 || len(profile.SatisfiedAxes)+len(profile.PartialAxes)+len(profile.MissingAxes) != profile.TotalAxes {
		return fmt.Errorf("Depth Parity軸数が一致しません")
	}
	if profile.RoutingMode != "satisfied-only" || profile.SubjectDefinitive != subjectDefinitiveNotAsserted {
		return fmt.Errorf("Depth ParityのRoutingまたはsubject_definitive境界が不正です")
	}
	if profile.SchemaVersion == 1 {
		if profile.ReferenceStatus != "" || !validDepthReference(profile.Reference) {
			return fmt.Errorf("Depth Parity正本参照が不正です")
		}
	} else {
		switch profile.ReferenceStatus {
		case "bound":
			if !validDepthReference(profile.Reference) {
				return fmt.Errorf("Depth Parity正本参照が不正です")
			}
		case "missing-fail-closed":
			if profile.Reference != nil || profile.Status != "incomplete" || profile.InstallEligible || len(profile.SatisfiedAxes) != 0 || len(profile.PartialAxes) != 0 || len(profile.MissingAxes) != profile.TotalAxes || !containsString(profile.ReasonCodes, "depth-reference-missing") {
				return fmt.Errorf("Depth Parity欠落参照のfail-closed境界が不正です")
			}
		default:
			return fmt.Errorf("Depth Parity reference_statusが不正です: %s", profile.ReferenceStatus)
		}
	}
	seen := map[string]bool{}
	for _, group := range [][]string{profile.SatisfiedAxes, profile.PartialAxes, profile.MissingAxes} {
		for _, axis := range group {
			if !completionTargetPattern.MatchString(axis) || seen[axis] {
				return fmt.Errorf("Depth Parity軸が重複または不正です: %s", axis)
			}
			seen[axis] = true
		}
	}
	if profile.Status == "satisfied" && (len(profile.PartialAxes) > 0 || len(profile.MissingAxes) > 0) {
		return fmt.Errorf("satisfied Depth Parityに未実証軸があります")
	}
	if profile.Status == "incomplete" && len(profile.PartialAxes)+len(profile.MissingAxes) == 0 {
		return fmt.Errorf("incomplete Depth Parityに未実証軸がありません")
	}
	if profile.InstallEligible && profile.Status != "satisfied" {
		return fmt.Errorf("incomplete Depth Parityは導入対象にできません")
	}
	if len(profile.ReasonCodes) == 0 {
		return fmt.Errorf("Depth Parity reason_codesがありません")
	}
	return nil
}

func validDepthReference(reference *DepthReference) bool {
	return reference != nil && reference.Repository != "" && commitPattern.MatchString(reference.Commit) && safePackageRelative(reference.Path) && sha256Pattern.MatchString(reference.Digest)
}

func containsString(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}

func legacyUnknownDepthParity() DepthParity {
	return DepthParity{SchemaVersion: 1, Status: "incomplete", TotalAxes: 1,
		PartialAxes: []string{"legacy-depth-parity-unknown"}, RoutingMode: "satisfied-only",
		InstallEligible: false, SubjectDefinitive: subjectDefinitiveNotAsserted,
		ReasonCodes: []string{"legacy-index-without-depth-parity"},
		Reference:   &DepthReference{Repository: "legacy-index", Commit: strings.Repeat("0", 40), Path: "depth-parity-unavailable.json", Digest: "sha256:" + strings.Repeat("0", 64)}}
}

func depthLabel(profile DepthParity) string {
	return fmt.Sprintf("%d/%d", len(profile.SatisfiedAxes), profile.TotalAxes)
}

func depthWarningLines(profile DepthParity) []string {
	lines := []string{
		"Depth Parity: " + depthLabel(profile) + " satisfied; status=" + profile.Status,
		"Depth Routing: satisfied-only",
		fmt.Sprintf("Depth Install Eligible: %t", profile.InstallEligible),
	}
	if len(profile.PartialAxes) > 0 {
		lines = append(lines, "未実証(partial): "+strings.Join(profile.PartialAxes, ","))
	}
	if len(profile.MissingAxes) > 0 {
		lines = append(lines, "未実証(missing): "+strings.Join(profile.MissingAxes, ","))
	}
	for _, code := range profile.ReasonCodes {
		lines = append(lines, "Depth理由["+code+"]")
	}
	return lines
}

func materializeDepthOverlay(staging string, profile DepthParity) error {
	if err := profile.Validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	profilePath := filepath.Join(staging, "references", "depth-parity.json")
	if existing, readErr := os.ReadFile(profilePath); readErr == nil {
		if string(existing) != string(data) {
			return fmt.Errorf("Artifact内のDepth Parityが署名済みIndexと一致しません")
		}
	} else if !os.IsNotExist(readErr) {
		return readErr
	} else if err := os.WriteFile(profilePath, data, 0o644); err != nil {
		return err
	}
	skillPath := filepath.Join(staging, "SKILL.md")
	skillData, err := os.ReadFile(skillPath)
	if err != nil {
		return err
	}
	if strings.Contains(string(skillData), depthOverlayMarker) {
		return nil
	}
	satisfied := append([]string(nil), profile.SatisfiedAxes...)
	partial := append([]string(nil), profile.PartialAxes...)
	missing := append([]string(nil), profile.MissingAxes...)
	sort.Strings(satisfied)
	sort.Strings(partial)
	sort.Strings(missing)
	value := func(items []string) string {
		if len(items) == 0 {
			return "none"
		}
		return strings.Join(items, ", ")
	}
	overlay := fmt.Sprintf(`

%s
## Depth Parity境界

このRouterはDepth Parity Matrixでsatisfiedの軸だけを実証済みとしてRouteします。partialまたはmissingの軸を実証済みとして案内せず、未実証状態を可視のまま保持してください。

- Status: `+"`%s`"+`
- Satisfied: `+"`%s`"+`
- Partial: `+"`%s`"+`
- Missing: `+"`%s`"+`
- Install Eligible: `+"`%t`"+`
- 詳細: `+"`references/depth-parity.json`"+`
`, depthOverlayMarker, profile.Status, value(satisfied), value(partial), value(missing), profile.InstallEligible)
	return os.WriteFile(skillPath, append(skillData, []byte(overlay)...), 0o644)
}
