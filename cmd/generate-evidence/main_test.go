package main

import (
	"strings"
	"testing"
)

func TestStableE2ELogRemovesHostSpecificMakeChatter(t *testing.T) {
	input := strings.Join([]string{
		"make[1]: Entering directory '/workspace/technology-atlas-skills'",
		"mkdir -p bin",
		"make[1]: Leaving directory '/workspace/technology-atlas-skills'",
		"Completion: bounded-complete",
		"Subject Definitive: not-asserted",
		"警告[legacy-v1-not-subject-definitive]: historical warning",
		"Migration: required -> core-v2-subject-definitive",
		"Bounded Router replay: pass-bounded-replay (Completion effect: none)",
		"adapter-pass:codex",
		"",
	}, "\n")

	got := stableE2ELog(input)
	want := "mkdir -p bin\nadapter-pass:codex\n"
	if got != want {
		t.Fatalf("stableE2ELog() mismatch\nwant: %q\n got: %q", want, got)
	}
}

func TestStableE2ELogNormalizesVolatileVerificationValues(t *testing.T) {
	input := strings.Join([]string{
		"digest sha256:" + strings.Repeat("a", 64),
		"mismatch expected=123 actual=456",
		"ok\texample.test/package\t1.234s",
		"go: writing stat cache: transient-path",
		"",
	}, "\n")

	got := stableE2ELog(input)
	want := strings.Join([]string{
		"digest <verified-sha256>",
		"mismatch expected=<verified-size> actual=<verified-size>",
		"ok\texample.test/package\t<verified>",
		"",
	}, "\n")
	if got != want {
		t.Fatalf("stableE2ELog() mismatch\nwant: %q\n got: %q", want, got)
	}
}

func TestStableE2ELogPreservesLegacyReleaseFixtureObservation(t *testing.T) {
	input := strings.Join([]string{
		"ok  \tgithub.com/akaitigo/technology-atlas-skills/cmd/non-regression-gate\t0.100s",
		"ok  \tgithub.com/akaitigo/technology-atlas-skills/cmd/independent-forward-oracle\t0.101s",
		"?   \tgithub.com/akaitigo/technology-atlas-skills/evidence/forward-eval/fixture-routing-independent-agent/inputs/harness\t[no test files]",
		"ok  \tgithub.com/akaitigo/technology-atlas-skills/cmd/release-fixture\t0.123s",
		"",
	}, "\n")
	want := "?   \tgithub.com/akaitigo/technology-atlas-skills/cmd/release-fixture\t[no test files]\n"
	if got := stableE2ELog(input); got != want {
		t.Fatalf("stableE2ELog() mismatch\nwant: %q\n got: %q", want, got)
	}
}

func TestStableE2ELogKeepsDistributorSubjectGapsOutOfCoreV1Evidence(t *testing.T) {
	input := strings.Join([]string{
		"argocd\t-\t-\tcodex\tunavailable\tincomplete\tnot-asserted\tv2-main-final\t0/18",
		"導入対象外保持: subject=argocd source_status=release-unbound-fail-closed",
		"エラー: 導入対象外です: subject=argocd Depth Parity=0/18",
		"エラー: 検証対象は未導入で配布Gapを保持しています: 導入対象外です: subject=argocd",
		"adapter-pass:codex",
		"",
	}, "\n")
	want := "adapter-pass:codex\n"
	if got := stableE2ELog(input); got != want {
		t.Fatalf("distributor v11 GapがCore v1 Evidenceへ混入しました\nwant: %q\n got: %q", want, got)
	}
}
