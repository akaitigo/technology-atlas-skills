package skills

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	coreDefinitiveCommit = "072d7ca77981f51754e824d70c6d4ecd55ea67e5"
	coreDefinitiveMarker = "<!-- atlas-core-definitive-v2-main-final -->"
)

var requiredCoreDefinitiveGapDimensions = []string{
	"depth-parity",
	"authority-human-decisions",
	"routing-gaps",
	"partial-coverage-cells",
	"independent-forward-eval",
	"evidence-dependency",
}

func (profile CoreDefinitiveContract) Validate() error {
	if profile.SchemaVersion != 1 || profile.ContractState != "main-final" || profile.CoreCommit != coreDefinitiveCommit || profile.DefinitiveGateVersion != 2 {
		return fmt.Errorf("Core Definitive v2契約が正式mainへ固定されていません")
	}
	if profile.BoundedCompletionClass != "bounded-complete" || profile.SubjectDefinitiveClass != "subject-definitive" || profile.V1CertificateHandling != "historical-bounded-complete-only" || profile.PromotionPolicy != "fail-closed-unless-core-definitive-gate-passes" {
		return fmt.Errorf("Core Definitive v2のCompletion意味論が不正です")
	}
	if !sameStringSet(profile.RequiredGapDimensions, requiredCoreDefinitiveGapDimensions) {
		return fmt.Errorf("Core Definitive v2の必須Gap次元が不足しています")
	}
	if profile.Reference.Path != "contracts/core-definitive-v2.lock.json" || !sha256Pattern.MatchString(profile.Reference.Digest) {
		return fmt.Errorf("Core Definitive v2の機械可読Referenceが不正です")
	}
	return nil
}

func coreDefinitiveLabel(profile *CoreDefinitiveContract) string {
	if profile == nil {
		return "missing-fail-closed"
	}
	return fmt.Sprintf("v%d-%s", profile.DefinitiveGateVersion, profile.ContractState)
}

func materializeCoreDefinitiveOverlay(staging string, profile *CoreDefinitiveContract) error {
	if profile == nil {
		return fmt.Errorf("Core Definitive v2契約がありません")
	}
	if err := profile.Validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	path := filepath.Join(staging, "references", "core-definitive-v2.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	skillPath := filepath.Join(staging, "SKILL.md")
	skillData, err := os.ReadFile(skillPath)
	if err != nil {
		return err
	}
	if strings.Contains(string(skillData), coreDefinitiveMarker) {
		return nil
	}
	overlay := `

<!-- atlas-core-definitive-v2-main-final -->
## Core Definitive v2境界

Core Definitive Gate v2の正式main契約は固定済みです。ただし、このv1 Releaseは履歴上の` + "`bounded-complete`" + `であり、` + "`subject-definitive`" + `へ自動昇格しません。

Depth、Human Authority decision、routing gap、partial coverage、独立Forward Eval、Evidence Dependencyのいずれかが未完なら、完成回答と導入推奨をfail closedにしてください。matrix pass、bounded replay、隔離Fixture EvalをGap 0の代替にしません。

- 機械可読契約: ` + "`references/core-definitive-v2.json`" + `
- Subject監査: ` + "`atlas audit <subject-atlas-directory> --gate definitive`" + `
`
	return os.WriteFile(skillPath, append(skillData, []byte(overlay)...), 0o644)
}
