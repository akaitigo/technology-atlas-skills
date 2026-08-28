package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

var idPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func validateID(value string) error {
	if len(value) == 0 || len(value) > 100 || !idPattern.MatchString(value) {
		return fmt.Errorf("英小文字・数字・hyphenのIDではありません: %q", value)
	}
	return nil
}

func defaultSkillRoot(target string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch target {
	case "codex":
		return filepath.Join(home, ".agents", "skills"), nil
	case "claude-code":
		return filepath.Join(home, ".claude", "skills"), nil
	case "cursor":
		return filepath.Join(home, ".agents", "skills"), nil
	case "generic-agent-skills":
		return "", fmt.Errorf("generic-agent-skillsは探索Directoryを規定しないため--skill-rootが必要です")
	default:
		return "", fmt.Errorf("未対応Targetです: %s", target)
	}
}

func defaultStateRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "state", "technology-atlas-skills"), nil
}

func defaultCacheDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".cache", "technology-atlas-skills"), nil
}

func ensureSafeRoot(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("空のDirectoryは使用できません")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	clean := filepath.Clean(abs)
	if clean == string(filepath.Separator) {
		return "", fmt.Errorf("Root Directoryは使用できません")
	}
	return clean, nil
}
