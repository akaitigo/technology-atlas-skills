package skills

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const evidenceDependencyOverlayMarker = "<!-- atlas-evidence-dependency-profile-v1 -->"
const evidenceDependencyCoreCommit = "072d7ca77981f51754e824d70c6d4ecd55ea67e5"
const evidenceDependencyRerunResource = "references/evidence-dependency-rerun.json"

var evidenceDependencyInputKinds = []string{"source", "harness", "runtime", "profile"}
var evidenceDependencyStructures = []string{"scenario-proof-index", "scenario-closure-plan"}
var evidenceDependencyForbiddenActions = []string{
	"rewrite-digest-without-actual-rerun",
	"move-evidence-outside-required-set",
	"shrink-scenario-proof-structure",
	"shrink-scenario-closure-plan",
}

func NewUnassessedEvidenceDependency(subject, atlasID, procedure string, commands []string) EvidenceDependency {
	return EvidenceDependency{
		SchemaVersion: 1, Status: "missing-graph-fail-closed", ContractState: "main-final",
		CoreCommit:         evidenceDependencyCoreCommit,
		GateCommand:        "atlas audit <subject-atlas-directory> --gate evidence-dependency",
		InputKinds:         append([]string(nil), evidenceDependencyInputKinds...),
		Policy:             EvidenceDependencyPolicy{true, true, true, true, true, true},
		RequiredStructures: append([]string(nil), evidenceDependencyStructures...),
		ForbiddenActions:   append([]string(nil), evidenceDependencyForbiddenActions...),
		CompletionAnswer:   "fail-closed", RecommendationAnswer: "fail-closed",
		RerunRoute: EvidenceRerunRoute{Status: "actual-rerun-required", Subject: subject, AtlasID: atlasID, Procedure: procedure, Authorization: "host-and-user-approval-required", Commands: append([]string(nil), commands...)},
		References: []DepthReference{
			{Repository: "akaitigo/reference-atlas-core", Commit: evidenceDependencyCoreCommit, Path: "docs/EVIDENCE_DEPENDENCY_GRAPH.md", Digest: "sha256:b5f9e255bd7b4af076c9cddd00a37ed400b56bfb9edc524652f5e7fdc9ef8bbd"},
			{Repository: "akaitigo/reference-atlas-core", Commit: evidenceDependencyCoreCommit, Path: "schemas/evidence-dependency-graph.schema.json", Digest: "sha256:dda5af8415e230d7bb8dd507886bd82507b242b7e73e6ca1dfb7a51d138ba6fb"},
			{Repository: "akaitigo/reference-atlas-core", Commit: evidenceDependencyCoreCommit, Path: "internal/validate/evidence_dependency.go", Digest: "sha256:2d71d90285f3a237c39058c3b813062115a286c5736b5e3f5dfaee59c8187349"},
		},
	}
}

func NewCurrentEvidenceDependency(subject, atlasID, procedure string, commands []string, graphPath, graphDigest string) EvidenceDependency {
	profile := NewUnassessedEvidenceDependency(subject, atlasID, procedure, commands)
	profile.Status = "current-gate-passed"
	profile.Graph = &ArtifactProof{Path: graphPath, Digest: graphDigest}
	return profile
}

func (profile EvidenceDependency) Validate(subject, atlasID string) error {
	if profile.SchemaVersion != 1 || profile.ContractState != "main-final" || profile.CoreCommit != evidenceDependencyCoreCommit || profile.GateCommand != "atlas audit <subject-atlas-directory> --gate evidence-dependency" {
		return fmt.Errorf("Evidence DependencyのCore commit pinまたはgate commandが不正です")
	}
	if profile.Status != "missing-graph-fail-closed" && profile.Status != "stale-fail-closed" && profile.Status != "current-gate-passed" {
		return fmt.Errorf("Evidence Dependency statusが不正です: %s", profile.Status)
	}
	if !sameStringSet(profile.InputKinds, evidenceDependencyInputKinds) || !sameStringSet(profile.RequiredStructures, evidenceDependencyStructures) || !sameStringSet(profile.ForbiddenActions, evidenceDependencyForbiddenActions) {
		return fmt.Errorf("Evidence Dependencyのinput、structureまたは禁止操作が不足しています")
	}
	p := profile.Policy
	if !p.TransitiveStaleness || !p.DigestOnlyClosureForbidden || !p.ActualRerunRequired || !p.MissingRerunTargetsFail || !p.ProofStructureInvariant || !p.ClosurePlanStructureInvariant {
		return fmt.Errorf("Evidence Dependency policyを緩和できません")
	}
	if profile.RerunRoute.Status != "actual-rerun-required" || profile.RerunRoute.Subject != subject || profile.RerunRoute.AtlasID != atlasID || profile.RerunRoute.Procedure != evidenceDependencyRerunResource || profile.RerunRoute.Authorization != "host-and-user-approval-required" || len(profile.RerunRoute.Commands) < 2 || profile.RerunRoute.Commands[len(profile.RerunRoute.Commands)-1] != "atlas audit <subject-atlas-directory> --gate evidence-dependency" {
		return fmt.Errorf("Subject固有の実再実行Routeがありません")
	}
	if profile.Status != "current-gate-passed" && (profile.CompletionAnswer != "fail-closed" || profile.RecommendationAnswer != "fail-closed") {
		return fmt.Errorf("stale/missing rerun targetでCompletionまたは推奨回答を許可できません")
	}
	if profile.Status == "current-gate-passed" {
		if profile.Graph == nil || !safePackageRelative(profile.Graph.Path) || !sha256Pattern.MatchString(profile.Graph.Digest) {
			return fmt.Errorf("current Evidence DependencyにCore gate済みgraph bindingがありません")
		}
	} else if profile.Graph != nil {
		return fmt.Errorf("missing/stale Evidence Dependencyへcurrent graphを表示できません")
	}
	if len(profile.References) != 3 {
		return fmt.Errorf("Evidence Dependency固定参照が不足しています")
	}
	for _, reference := range profile.References {
		if reference.Repository != "akaitigo/reference-atlas-core" || reference.Commit != evidenceDependencyCoreCommit || !safePackageRelative(reference.Path) || !sha256Pattern.MatchString(reference.Digest) {
			return fmt.Errorf("Evidence Dependency固定参照が不正です: %s", reference.Path)
		}
	}
	return nil
}

func evidenceDependencyLabel(profile *EvidenceDependency) string {
	if profile == nil {
		return "legacy-unknown"
	}
	return profile.Status
}

func evidenceDependencyAnswerLabel(profile *EvidenceDependency) string {
	if profile == nil {
		return "legacy-unknown/legacy-unknown"
	}
	return profile.CompletionAnswer + "/" + profile.RecommendationAnswer
}

func evidenceDependencyRerunLabel(profile *EvidenceDependency) string {
	if profile == nil {
		return "legacy-unknown"
	}
	return profile.RerunRoute.Procedure
}

func evidenceDependencyWarningLines(profile *EvidenceDependency) []string {
	if profile == nil {
		return nil
	}
	return []string{
		fmt.Sprintf("Evidence Dependency: %s", profile.Status),
		fmt.Sprintf("Evidence Dependency graph: %s", evidenceDependencyGraphLabel(profile)),
		fmt.Sprintf("Completion answer / recommendation answer: %s / %s", profile.CompletionAnswer, profile.RecommendationAnswer),
		fmt.Sprintf("実再実行手順: %s", profile.RerunRoute.Procedure),
		fmt.Sprintf("Core gate: %s (commit %s)", profile.GateCommand, profile.CoreCommit),
	}
}

func evidenceDependencyGraphLabel(profile *EvidenceDependency) string {
	if profile == nil || profile.Graph == nil {
		return "not-bound"
	}
	return profile.Graph.Path
}

func materializeEvidenceDependencyOverlay(staging string, profile *EvidenceDependency) error {
	if profile == nil {
		return nil
	}
	if err := profile.Validate(profile.RerunRoute.Subject, profile.RerunRoute.AtlasID); err != nil {
		return err
	}
	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	profilePath := filepath.Join(staging, "references", "evidence-dependency.json")
	if existing, readErr := os.ReadFile(profilePath); readErr == nil {
		if string(existing) != string(data) {
			return fmt.Errorf("Artifact内のEvidence Dependencyが署名済みIndexと一致しません")
		}
	} else if !os.IsNotExist(readErr) {
		return readErr
	} else if err := os.WriteFile(profilePath, data, 0o644); err != nil {
		return err
	}
	routeData, err := json.MarshalIndent(profile.RerunRoute, "", "  ")
	if err != nil {
		return err
	}
	routeData = append(routeData, '\n')
	routePath := filepath.Join(staging, filepath.FromSlash(evidenceDependencyRerunResource))
	if existing, readErr := os.ReadFile(routePath); readErr == nil {
		if string(existing) != string(routeData) {
			return fmt.Errorf("Artifact内のEvidence Dependency rerun resourceが署名済みIndexと一致しません")
		}
	} else if !os.IsNotExist(readErr) {
		return readErr
	} else if err := os.WriteFile(routePath, routeData, 0o644); err != nil {
		return err
	}

	skillPath := filepath.Join(staging, "SKILL.md")
	skillData, err := os.ReadFile(skillPath)
	if err != nil {
		return err
	}
	if strings.Contains(string(skillData), evidenceDependencyOverlayMarker) {
		return nil
	}
	overlay := fmt.Sprintf(`

%s
## Evidence Dependency境界

Source、Harness、Runtime、Profileの変更後はSubject固有の実再実行手順へRouteし、最後に`+"`%s`"+`を実行する。graphがstale、required rerun targetがmissing、またはgate未合格ならCompletion回答と導入推奨回答をfail closedにする。

- digestだけを書き換えてClosureしない。
- Evidenceをrequired set外へ移さない。
- Scenario ProofまたはClosure Planの構造を縮小しない。
- rerun commandは権限付与ではない。HostのSandboxと利用者承認を満たせない場合は実行せずfail closedにする。
- 実再実行手順: `+"`%s`"+`
- 機械可読契約: `+"`references/evidence-dependency.json`"+`
`, evidenceDependencyOverlayMarker, profile.GateCommand, profile.RerunRoute.Procedure)
	return os.WriteFile(skillPath, append(skillData, []byte(overlay)...), 0o644)
}
