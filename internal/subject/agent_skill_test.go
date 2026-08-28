package subject

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateAgentSkill(t *testing.T) {
	root := t.TempDir()
	valid := "---\nname: fixture-router\ndescription: 固定Atlas Releaseへ段階的にRouteするSkillです。\nlicense: Apache-2.0\n---\n\n# Router\n\n固定根拠へRouteします。\n"
	if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte(valid), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ValidateAgentSkill(root); err != nil {
		t.Fatalf("有効なSkillが拒否されました: %v", err)
	}
}

func TestValidateAgentSkillRejectsInvalidFrontmatter(t *testing.T) {
	root := t.TempDir()
	invalid := "---\nname: Invalid Name\ndescription: " + strings.Repeat("x", 1025) + "\n---\n\nbody\n"
	if err := os.WriteFile(filepath.Join(root, "SKILL.md"), []byte(invalid), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ValidateAgentSkill(root); err == nil {
		t.Fatal("不正なSkill Frontmatterが受理されました")
	}
}
