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
