package skills

import (
	"os"
	"path/filepath"
)

func findShadowConflict(target, selectedRoot, routerID string) (string, error) {
	roots, err := discoveryRoots(target)
	if err != nil {
		return "", err
	}
	selected := filepath.Clean(selectedRoot)
	seen := map[string]bool{}
	for _, root := range roots {
		root = filepath.Clean(root)
		if root == selected || seen[root] {
			continue
		}
		seen[root] = true
		candidate := filepath.Join(root, routerID)
		if _, err := os.Lstat(candidate); err == nil {
			return candidate, nil
		} else if !os.IsNotExist(err) {
			return "", err
		}
	}
	return "", nil
}

func discoveryRoots(target string) ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	current, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	var roots []string
	for directory := current; ; directory = filepath.Dir(directory) {
		switch target {
		case "codex", "cursor", "generic-agent-skills":
			roots = append(roots, filepath.Join(directory, ".agents", "skills"))
		}
		if target == "claude-code" {
			roots = append(roots, filepath.Join(directory, ".claude", "skills"))
		}
		if target == "cursor" {
			roots = append(roots, filepath.Join(directory, ".cursor", "skills"))
		}
		parent := filepath.Dir(directory)
		if parent == directory || isRepositoryRoot(directory) {
			break
		}
	}
	switch target {
	case "codex":
		roots = append(roots, filepath.Join(home, ".agents", "skills"), filepath.Join(string(filepath.Separator), "etc", "codex", "skills"))
	case "claude-code":
		roots = append(roots, filepath.Join(home, ".claude", "skills"))
	case "cursor":
		roots = append(roots, filepath.Join(home, ".agents", "skills"), filepath.Join(home, ".cursor", "skills"), filepath.Join(home, ".claude", "skills"), filepath.Join(home, ".codex", "skills"))
	case "generic-agent-skills":
		// Generic clients require an explicit root, so no implicit user roots are assumed.
	}
	return roots, nil
}

func isRepositoryRoot(path string) bool {
	_, err := os.Stat(filepath.Join(path, ".git"))
	return err == nil
}
