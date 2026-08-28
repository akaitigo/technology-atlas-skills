package subject

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

type agentSkillFrontmatter struct {
	Name          string         `yaml:"name"`
	Description   string         `yaml:"description"`
	License       string         `yaml:"license,omitempty"`
	Compatibility string         `yaml:"compatibility,omitempty"`
	Metadata      map[string]any `yaml:"metadata,omitempty"`
	AllowedTools  string         `yaml:"allowed-tools,omitempty"`
}

// ValidateAgentSkill validates the portable Agent Skills contract without
// relying on a validator installed in a particular user's home directory.
func ValidateAgentSkill(skillRoot string) error {
	info, err := os.Stat(skillRoot)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("Skill Directoryを読み込めません: %s", skillRoot)
	}
	if err := validateRegularTree(skillRoot); err != nil {
		return err
	}
	path := filepath.Join(skillRoot, "SKILL.md")
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("SKILL.mdを読み込めません: %w", err)
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(text, "\n")
	if len(lines) > 500 {
		return fmt.Errorf("SKILL.mdは500行以下である必要があります: %d", len(lines))
	}
	if len(lines) < 4 || lines[0] != "---" {
		return fmt.Errorf("SKILL.mdの先頭にYAML Frontmatterが必要です")
	}
	closing := -1
	for index := 1; index < len(lines); index++ {
		if lines[index] == "---" {
			closing = index
			break
		}
	}
	if closing < 2 {
		return fmt.Errorf("SKILL.mdのYAML Frontmatter終端がありません")
	}
	var frontmatter agentSkillFrontmatter
	if err := yaml.Unmarshal([]byte(strings.Join(lines[1:closing], "\n")), &frontmatter); err != nil {
		return fmt.Errorf("SKILL.mdのYAML Frontmatterが不正です: %w", err)
	}
	if !idPattern.MatchString(frontmatter.Name) || utf8.RuneCountInString(frontmatter.Name) > 64 {
		return fmt.Errorf("Skill nameは64文字以下の英語kebab-caseである必要があります")
	}
	descriptionLength := utf8.RuneCountInString(strings.TrimSpace(frontmatter.Description))
	if descriptionLength == 0 || descriptionLength > 1024 {
		return fmt.Errorf("Skill descriptionは1文字以上1024文字以下である必要があります")
	}
	if strings.TrimSpace(strings.Join(lines[closing+1:], "\n")) == "" {
		return fmt.Errorf("SKILL.mdのInstruction本文がありません")
	}
	return nil
}
