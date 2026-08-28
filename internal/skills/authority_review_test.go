package skills

import "testing"

func TestAuthorityReviewRejectsUnsafePromotion(t *testing.T) {
	profile := AuthorityReview{
		SchemaVersion: 1, Status: "incomplete-human-review-required", Mode: "read-only-proposal-only",
		PacketCount: 80, DeepLinkCount: 80, CandidateDomainProjections: 230, MachineProposalClusters: 113,
		PendingHuman: 80, HumanDecisions: 1, StaleHolds: 3, StaleCandidates: 3,
		AllowedActions:   append([]string(nil), requiredAllowedReviewActions...),
		ForbiddenActions: append([]string(nil), requiredForbiddenReviewActions...),
		References: []DepthReference{
			{Repository: "example/repository", Commit: "6c2cfa41f0390ef23637fbfc8dd614a040f52618", Path: "one.json", Digest: "sha256:0000000000000000000000000000000000000000000000000000000000000000"},
			{Repository: "example/repository", Commit: "6c2cfa41f0390ef23637fbfc8dd614a040f52618", Path: "two.json", Digest: "sha256:0000000000000000000000000000000000000000000000000000000000000000"},
			{Repository: "example/repository", Commit: "6c2cfa41f0390ef23637fbfc8dd614a040f52618", Path: "three.json", Digest: "sha256:0000000000000000000000000000000000000000000000000000000000000000"},
			{Repository: "example/repository", Commit: "6c2cfa41f0390ef23637fbfc8dd614a040f52618", Path: "four.json", Digest: "sha256:0000000000000000000000000000000000000000000000000000000000000000"},
			{Repository: "example/repository", Commit: "6c2cfa41f0390ef23637fbfc8dd614a040f52618", Path: "five.json", Digest: "sha256:0000000000000000000000000000000000000000000000000000000000000000"},
		},
	}
	if err := profile.Validate(); err == nil {
		t.Fatal("human decisionを機械的に増やした契約が受理されました")
	}
	profile.HumanDecisions = 0
	profile.SourceLockUpdates = 1
	if err := profile.Validate(); err == nil {
		t.Fatal("stale candidateによるSource lock更新が受理されました")
	}
}
