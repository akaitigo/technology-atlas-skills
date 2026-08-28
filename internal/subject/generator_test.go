package subject

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateFixtureAndValidate(t *testing.T) {
	repository := repositoryRoot(t)
	atlas := filepath.Join(repository, "fixtures", "fixture-router-atlas")
	out := filepath.Join(t.TempDir(), "fixture-routing")
	if err := Generate(atlas, "fixture-routing", out); err != nil {
		t.Fatal(err)
	}
	if err := ValidatePackage(atlas, out); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(out, "portable", "references", "capability-index.json"))
	if err != nil || !strings.Contains(string(data), "atlas://fixture-router-atlas/v1.0.0/") {
		t.Fatalf("固定Release URIが生成されませんでした: %v", err)
	}
}

func TestGenerateNeverOverwrites(t *testing.T) {
	repository := repositoryRoot(t)
	out := filepath.Join(t.TempDir(), "existing")
	if err := os.Mkdir(out, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(out, "user-owned.txt")
	if err := os.WriteFile(marker, []byte("preserve"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Generate(filepath.Join(repository, "fixtures", "fixture-router-atlas"), "fixture-routing", out)
	if err == nil || !strings.Contains(err.Error(), "上書きしません") {
		t.Fatalf("既存出力先が拒否されませんでした: %v", err)
	}
	data, _ := os.ReadFile(marker)
	if string(data) != "preserve" {
		t.Fatal("既存Fileが変更されました")
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	current, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(current, "go.mod")); err == nil {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			t.Fatal("Repository rootが見つかりません")
		}
		current = parent
	}
}
