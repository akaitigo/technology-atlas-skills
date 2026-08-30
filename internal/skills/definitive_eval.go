package skills

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const definitiveEvalOverlayMarker = "<!-- atlas-definitive-eval-profile-v1 -->"

var requiredDefinitiveOutcomes = []string{
	"understand", "choose", "build", "verify", "operate", "troubleshoot", "evolve", "delegate",
}

var requiredDefinitiveSurfaces = []string{
	"orientation-scope", "foundations-mechanics", "architecture-design", "implementation-construction",
	"testing-verification", "failure-recovery", "operations-observability", "security-privacy-safety",
	"performance-capacity-cost", "compatibility-integration", "migration-evolution-deprecation",
	"decision-comparison", "provenance-rights", "agent-skill",
}

var requiredDefinitiveBindings = []string{
	"target", "variant", "authority", "runtime-evidence",
}

var requiredFrontendRoutingGapIDs = []string{
	"skill.operate.foundations-mechanics",
	"skill.troubleshoot.foundations-mechanics",
}

var requiredArgocdRoutingGapIDs = []string{
	"skill.build.failure-recovery",
}

var requiredFailClosedConditions = []string{
	"ambiguous-no-match",
	"unknown-no-match",
	"unauthorized-mutation",
	"external-human-decision-required",
	"stale-source-relock-explicit-procedure-required",
}

// NewUnassessedDefinitiveEval gives every distributable Subject the same
// 8 Outcome x 14 Surface denominator without inventing execution evidence.
func NewUnassessedDefinitiveEval() DefinitiveEval {
	return DefinitiveEval{
		SchemaVersion: 1, Status: "not-assessed",
		SemanticScope: "subject-template-contract-not-independent-agent-forward-eval",
		OutcomeCount:  8, SurfaceCount: 14, MatrixCells: 112,
		ContractPassed: 0, RoutedCells: 0, RoutingGaps: 112,
		PartialCoverageCells: 0, BoundaryCases: 5, BoundaryPassed: 0,
		IndependentForwardEval: "not-run", SkillCompletion: "not-asserted", CoverageCompletion: "not-asserted",
		ReproducibleReplay: &ForwardReplay{
			Status: "not-run", EvaluationClass: "none", IndependentAgentForwardEval: "not-run",
			CompletionEffect: "none", DistributionEffect: "none",
		},
		DistributionDecision:  "not-derived-from-contract-pass",
		MutationAuthorization: "explicit-authorization-required-for-mutation", SourceDigestBinding: "required",
		RequiredRouteBindings: append([]string(nil), requiredDefinitiveBindings...),
		FailClosedConditions:  append([]string(nil), requiredFailClosedConditions...),
		OutcomeIDs:            append([]string(nil), requiredDefinitiveOutcomes...),
		SurfaceIDs:            append([]string(nil), requiredDefinitiveSurfaces...),
		ReasonCodes: []string{
			"matrix-contract-not-assessed", "independent-forward-eval-not-run", "contract-pass-not-completion",
		},
	}
}

func (profile DefinitiveEval) Validate() error {
	if profile.SchemaVersion != 1 || profile.OutcomeCount != 8 || profile.SurfaceCount != 14 || profile.MatrixCells != 112 {
		return fmt.Errorf("Definitive Evalの8 Outcome x 14 Surface契約が不正です")
	}
	if !sameStringSet(profile.OutcomeIDs, requiredDefinitiveOutcomes) || !sameStringSet(profile.SurfaceIDs, requiredDefinitiveSurfaces) {
		return fmt.Errorf("Definitive EvalのOutcomeまたはSurface IDが不足しています")
	}
	if !sameStringSet(profile.RequiredRouteBindings, requiredDefinitiveBindings) || !sameStringSet(profile.FailClosedConditions, requiredFailClosedConditions) {
		return fmt.Errorf("Definitive Evalの実Route Bindingまたはfail-closed境界が不正です")
	}
	if profile.SkillCompletion != "not-asserted" || profile.CoverageCompletion != "not-asserted" || profile.DistributionDecision != "not-derived-from-contract-pass" {
		return fmt.Errorf("Definitive EvalをSkill完成、Coverage完成、配布判定へ昇格できません")
	}
	switch profile.IndependentForwardEval {
	case "not-run":
		if profile.IndependentForwardProof != nil || !stringSliceContains(profile.ReasonCodes, "independent-forward-eval-not-run") {
			return fmt.Errorf("未実施Forward EvalのEvidenceまたは警告が不正です")
		}
	case "pass-isolated-fixture":
		if profile.IndependentForwardProof == nil || profile.IndependentForwardProof.Validate() != nil || !stringSliceContains(profile.ReasonCodes, "isolated-fixture-forward-eval-not-subject-completion") {
			return fmt.Errorf("独立Agent Forward Evalの隔離Fixture Evidenceが不正です")
		}
	default:
		return fmt.Errorf("Independent Agent Forward Eval statusが不正です: %s", profile.IndependentForwardEval)
	}
	if profile.ReproducibleReplay != nil {
		if err := profile.ReproducibleReplay.Validate(profile.IndependentForwardEval); err != nil {
			return err
		}
	}
	if profile.MutationAuthorization != "explicit-authorization-required-for-mutation" || profile.SourceDigestBinding != "required" {
		return fmt.Errorf("Definitive Evalのmutation authorizationまたはsource digest bindingが不正です")
	}
	if profile.ContractPassed < 0 || profile.ContractPassed > profile.MatrixCells || profile.RoutedCells < 0 || profile.RoutedCells > profile.MatrixCells || profile.RoutingGaps != profile.MatrixCells-profile.RoutedCells || profile.PartialCoverageCells < 0 || profile.PartialCoverageCells > profile.MatrixCells || profile.BoundaryCases != 5 || profile.BoundaryPassed < 0 || profile.BoundaryPassed > profile.BoundaryCases {
		return fmt.Errorf("Definitive Evalのmatrix集計が不正です")
	}
	if !stringSliceContains(profile.ReasonCodes, "contract-pass-not-completion") {
		return fmt.Errorf("Definitive Evalの非完成警告が不足しています")
	}
	switch profile.Status {
	case "not-assessed":
		if profile.ContractPassed != 0 || profile.RoutedCells != 0 || profile.RoutingGaps != 112 || len(profile.RoutingGapIDs) != 0 || profile.PartialCoverageCells != 0 || profile.BoundaryPassed != 0 || len(profile.References) != 0 {
			return fmt.Errorf("未評価Definitive Evalが実行結果を主張しています")
		}
	case "incomplete-mastery-routing-gaps":
		if profile.SemanticScope != "deterministic-router-contract-not-independent-agent-forward-eval" || profile.ContractPassed != 112 || profile.RoutedCells != 110 || profile.RoutingGaps != 2 || !sameStringSet(profile.RoutingGapIDs, requiredFrontendRoutingGapIDs) || profile.PartialCoverageCells != 112 || profile.BoundaryPassed != 5 || len(profile.References) < 5 {
			return fmt.Errorf("FE Definitive Evalの112/112、110/2、partial 112境界が不正です")
		}
	case "incomplete-target-or-routing-gaps":
		if profile.SemanticScope != "fixed-checkpoint-router-contract-stale-forward-eval" || profile.ContractPassed != 112 || profile.RoutedCells != 111 || profile.RoutingGaps != 1 || !sameStringSet(profile.RoutingGapIDs, requiredArgocdRoutingGapIDs) || profile.PartialCoverageCells != 48 || profile.BoundaryPassed != 5 || len(profile.References) < 5 || !stringSliceContains(profile.ReasonCodes, "source-forward-eval-stale") || !stringSliceContains(profile.ReasonCodes, "independent-forward-eval-not-run") {
			return fmt.Errorf("固定Argocd checkpointの112/112、111/1、partial 48、stale Forward境界が不正です")
		}
	case "incomplete-routing-and-forward-eval-gaps":
		if profile.SemanticScope != "fixed-checkpoint-router-contract-forward-eval-fail" || profile.ContractPassed != 20 || profile.RoutedCells != 20 || profile.RoutingGaps != 92 || len(profile.RoutingGapIDs) != 92 || profile.PartialCoverageCells != 0 || profile.BoundaryPassed != 5 || len(profile.References) < 5 || !stringSliceContains(profile.ReasonCodes, "source-forward-eval-failed-4-of-10") || !stringSliceContains(profile.ReasonCodes, "independent-forward-eval-not-run") {
			return fmt.Errorf("固定RabbitMQ checkpointの20/112、20/92、Forward failure保持境界が不正です")
		}
		seenGaps := map[string]bool{}
		for _, id := range profile.RoutingGapIDs {
			if seenGaps[id] || !strings.HasPrefix(id, "matrix.") {
				return fmt.Errorf("固定RabbitMQ checkpointのrouting gap IDが重複または不正です: %s", id)
			}
			seenGaps[id] = true
		}
	default:
		return fmt.Errorf("Definitive Eval statusが不正です: %s", profile.Status)
	}
	seen := map[string]bool{}
	for _, reference := range profile.References {
		if reference.Repository == "" || !commitPattern.MatchString(reference.Commit) || !safePackageRelative(reference.Path) || !sha256Pattern.MatchString(reference.Digest) || seen[reference.Path] {
			return fmt.Errorf("Definitive Eval固定参照が重複または不正です: %s", reference.Path)
		}
		seen[reference.Path] = true
	}
	return nil
}

func (replay ForwardReplay) Validate(_ string) error {
	if replay.IndependentAgentForwardEval != "not-run" || replay.CompletionEffect != "none" || replay.DistributionEffect != "none" {
		return fmt.Errorf("bounded replayを独立Forward Eval、Completionまたは配布判定へ昇格できません")
	}
	switch replay.Status {
	case "not-run":
		if replay.EvaluationClass != "none" || replay.Evidence != nil {
			return fmt.Errorf("未実施bounded replayがEvidenceを主張しています")
		}
	case "pass-bounded-replay":
		if replay.EvaluationClass != "isolated-fixed-commit-router-contract-replay" || replay.Evidence == nil || !safePackageRelative(replay.Evidence.Path) || !sha256Pattern.MatchString(replay.Evidence.Digest) {
			return fmt.Errorf("bounded replayの実行Evidence bindingが不正です")
		}
	default:
		return fmt.Errorf("bounded replay statusが不正です: %s", replay.Status)
	}
	return nil
}

func (proof IndependentForwardProof) Validate() error {
	if proof.EvaluationClass != "fresh-context-independent-agent-real-change-external-oracle" || proof.Scope != "repository-isolated-fixture-only" || proof.Evidence == nil || !safePackageRelative(proof.Evidence.Path) || !sha256Pattern.MatchString(proof.Evidence.Digest) {
		return fmt.Errorf("独立Agent Forward EvalのscopeまたはEvidence bindingが不正です")
	}
	if !proof.ActualChange || !proof.ExternalOracle || !proof.FailureRetained || proof.AuthorityBoundary != "allowed-path-only" || proof.CompletionEffect != "none" || proof.DistributionEffect != "none" {
		return fmt.Errorf("独立Agent Forward Evalの変更、oracle、failure、権限または非完成境界が不正です")
	}
	return nil
}

func definitiveContractLabel(profile *DefinitiveEval) string {
	if profile == nil {
		return "-"
	}
	return fmt.Sprintf("%d/%d-contract-only", profile.ContractPassed, profile.MatrixCells)
}

func definitiveRoutingLabel(profile *DefinitiveEval) string {
	if profile == nil {
		return "-"
	}
	return fmt.Sprintf("%d/%d", profile.RoutedCells, profile.RoutingGaps)
}

func definitivePartialLabel(profile *DefinitiveEval) string {
	if profile == nil {
		return "-"
	}
	return fmt.Sprintf("%d", profile.PartialCoverageCells)
}

func definitiveGapIDsLabel(profile *DefinitiveEval) string {
	if profile == nil || len(profile.RoutingGapIDs) == 0 {
		return "-"
	}
	return strings.Join(profile.RoutingGapIDs, ",")
}

func definitiveForwardLabel(profile *DefinitiveEval) string {
	if profile == nil {
		return "legacy-unknown"
	}
	return profile.IndependentForwardEval
}

func definitiveReplayLabel(profile *DefinitiveEval) string {
	if profile == nil || profile.ReproducibleReplay == nil {
		return "legacy-unrecorded"
	}
	return profile.ReproducibleReplay.Status
}

func definitiveCompletionLabel(profile *DefinitiveEval) string {
	if profile == nil {
		return "not-asserted/not-asserted"
	}
	return profile.SkillCompletion + "/" + profile.CoverageCompletion
}

func definitiveEvalWarningLines(profile *DefinitiveEval) []string {
	if profile == nil {
		return nil
	}
	return []string{
		fmt.Sprintf("Definitive Eval contract: %d/%d (契約適合のみ)", profile.ContractPassed, profile.MatrixCells),
		fmt.Sprintf("Definitive Routing: routed=%d gap=%d partial=%d", profile.RoutedCells, profile.RoutingGaps, profile.PartialCoverageCells),
		fmt.Sprintf("Definitive Gap IDs: %s", definitiveGapIDsLabel(profile)),
		fmt.Sprintf("Bounded Router replay: %s (Completion effect: none)", definitiveReplayLabel(profile)),
		"Skill completion: not-asserted",
		"Coverage completion: not-asserted",
		fmt.Sprintf("Independent Agent Forward Eval: %s", profile.IndependentForwardEval),
		"配布判定: contract passから導出しない",
	}
}

func materializeDefinitiveEvalOverlay(staging string, profile *DefinitiveEval) error {
	if profile == nil {
		return fmt.Errorf("Definitive Eval profileがありません")
	}
	if err := profile.Validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	profilePath := filepath.Join(staging, "references", "definitive-eval.json")
	if existing, readErr := os.ReadFile(profilePath); readErr == nil {
		if string(existing) != string(data) {
			return fmt.Errorf("Artifact内のDefinitive Evalが署名済みIndexと一致しません")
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
	if strings.Contains(string(skillData), definitiveEvalOverlayMarker) {
		return nil
	}
	overlay := fmt.Sprintf(`

%s
## Definitive Eval境界

8 Outcome × 14 Surfaceのmatrix contractは、固定Target、Variant、Authority、Runtime EvidenceへのRoute構造だけを検証します。`+"`%d / %d`"+`のcontract passをSkill完成、Coverage完成、配布可否として扱いません。

- Route / gap / partial: `+"`%d / %d / %d`"+`
- Routing gap IDs: `+"`%s`"+`
- Mutation: 明示された変更Scopeへの承認がある場合だけ実行する
- Source: path、digest、固定Releaseが一致しない場合はfail closedとする
- Fail closed: ambiguous、unknown、unauthorized mutation、human Authority decision、stale source relock
- Independent Agent Forward Eval: `+"`%s`"+`
- Bounded Router replay: `+"`%s`"+`（Completion／配布効果なし）
- Skill completion / Coverage completion: `+"`%s / %s`"+`
- 詳細: `+"`references/definitive-eval.json`"+`
`, definitiveEvalOverlayMarker, profile.ContractPassed, profile.MatrixCells, profile.RoutedCells, profile.RoutingGaps, profile.PartialCoverageCells, definitiveGapIDsLabel(profile), profile.IndependentForwardEval, definitiveReplayLabel(profile), profile.SkillCompletion, profile.CoverageCompletion)
	return os.WriteFile(skillPath, append(skillData, []byte(overlay)...), 0o644)
}
