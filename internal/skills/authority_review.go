package skills

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const authorityReviewOverlayMarker = "<!-- atlas-authority-review-v1 -->"

var requiredAllowedReviewActions = []string{
	"compare-review-packets",
	"open-primary-source-deep-link",
	"show-machine-proposal",
}

var requiredForbiddenReviewActions = []string{
	"make-semantic-decision",
	"set-reviewer-automatically",
	"promote-human-reviewed",
	"automatic-stale-relock",
}

func (profile AuthorityReview) Validate() error {
	if profile.SchemaVersion != 1 || profile.Status != "incomplete-human-review-required" || profile.Mode != "read-only-proposal-only" {
		return fmt.Errorf("Authority Reviewのschema/status/modeが不正です")
	}
	if profile.PacketCount < 1 || profile.DeepLinkCount != profile.PacketCount || profile.PendingHuman != profile.PacketCount || profile.HumanDecisions != 0 {
		return fmt.Errorf("Authority Reviewは全packetをpending-human、human decision 0として保持する必要があります")
	}
	if profile.CandidateDomainProjections < profile.PacketCount || profile.MachineProposalClusters < 1 {
		return fmt.Errorf("Authority Reviewのmachine proposal集計が不足しています")
	}
	if profile.StaleHolds < 1 || profile.StaleCandidates != profile.StaleHolds || profile.SourceLockUpdates != 0 || profile.HumanRelockChoices != 0 {
		return fmt.Errorf("Authority Reviewのstale/relock境界が不正です")
	}
	if !sameStringSet(profile.AllowedActions, requiredAllowedReviewActions) || !sameStringSet(profile.ForbiddenActions, requiredForbiddenReviewActions) {
		return fmt.Errorf("Authority Reviewの許可または禁止Actionが不正です")
	}
	if len(profile.References) < 5 {
		return fmt.Errorf("Authority Reviewの固定参照が不足しています")
	}
	seen := map[string]bool{}
	for _, reference := range profile.References {
		if reference.Repository == "" || !commitPattern.MatchString(reference.Commit) || !safePackageRelative(reference.Path) || !sha256Pattern.MatchString(reference.Digest) || seen[reference.Path] {
			return fmt.Errorf("Authority Review固定参照が重複または不正です: %s", reference.Path)
		}
		seen[reference.Path] = true
	}
	return nil
}

func sameStringSet(actual, expected []string) bool {
	if len(actual) != len(expected) {
		return false
	}
	left := append([]string(nil), actual...)
	right := append([]string(nil), expected...)
	sort.Strings(left)
	sort.Strings(right)
	for position := range left {
		if left[position] != right[position] {
			return false
		}
	}
	return true
}

func authorityReviewLabel(profile *AuthorityReview) string {
	if profile == nil {
		return "-"
	}
	return fmt.Sprintf("%d/%d", profile.PacketCount, profile.HumanDecisions)
}

func (profile AuthorityReview) Permits(action string) bool {
	for _, allowed := range profile.AllowedActions {
		if allowed == action {
			return true
		}
	}
	return false
}

func materializeAuthorityReviewOverlay(staging string, profile *AuthorityReview) error {
	if profile == nil {
		return nil
	}
	if err := profile.Validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	profilePath := filepath.Join(staging, "references", "authority-review.json")
	if existing, readErr := os.ReadFile(profilePath); readErr == nil {
		if string(existing) != string(data) {
			return fmt.Errorf("Artifact内のAuthority Reviewが署名済みIndexと一致しません")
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
	if strings.Contains(string(skillData), authorityReviewOverlayMarker) {
		return nil
	}
	overlay := fmt.Sprintf(`

%s
## Authority Review境界

Authority review packetは比較、一次資料deep-linkの提示、machine proposalの提示にだけ使用します。proposal、cluster、Domain投影は人のDecisionではありません。

- Review status: `+"`%s`"+`
- Packet / human decision: `+"`%d / %d`"+`
- 禁止: Decision代行、reviewer自動設定、human-reviewed昇格、stale candidateによる自動relock
- 人の判断が必要な場合: packet ID、anchor ID、一次資料URL、比較論点を提示して停止する
- 詳細: `+"`references/authority-review.json`"+`
`, authorityReviewOverlayMarker, profile.Status, profile.PacketCount, profile.HumanDecisions)
	return os.WriteFile(skillPath, append(skillData, []byte(overlay)...), 0o644)
}
