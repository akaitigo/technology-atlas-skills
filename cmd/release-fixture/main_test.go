package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadCoreFileAtCommitIgnoresWorkingTreeChanges(t *testing.T) {
	repository := t.TempDir()
	runGit(t, repository, "init", "-q")
	runGit(t, repository, "config", "user.name", "Fixture Test")
	runGit(t, repository, "config", "user.email", "fixture@example.invalid")
	contractPath := filepath.Join(repository, "docs", "SKILL_CONTRACT.md")
	if err := os.MkdirAll(filepath.Dir(contractPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(contractPath, []byte("Core v1 locked\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repository, "add", "docs/SKILL_CONTRACT.md")
	runGit(t, repository, "commit", "-q", "-m", "fixture")
	commit := strings.TrimSpace(runGit(t, repository, "rev-parse", "HEAD"))
	if err := os.WriteFile(contractPath, []byte("Core v2 uncommitted\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	data, err := readCoreFileAtCommit(repository, commit, "docs/SKILL_CONTRACT.md")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), "Core v1 locked\n"; got != want {
		t.Fatalf("locked object = %q, want %q", got, want)
	}
}

func runGit(t *testing.T, repository string, arguments ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", repository}, arguments...)...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", arguments, err, output)
	}
	return string(output)
}
