package skills

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var semverPattern = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)
var supportedAdapters = map[string]bool{"codex": true, "claude-code": true, "cursor": true, "generic-agent-skills": true}

const (
	maxArchiveFiles = 2048
	maxFileBytes    = 16 << 20
	maxTotalBytes   = 64 << 20
)

func extractPackage(archivePath, destination string) error {
	file, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer file.Close()
	gz, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf("Artifactは有効なgzipではありません: %w", err)
	}
	defer gz.Close()
	reader := tar.NewReader(gz)
	count := 0
	var total int64
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("Artifact tarを読み込めません: %w", err)
		}
		count++
		if count > maxArchiveFiles {
			return fmt.Errorf("Artifact内のFile数が上限を超えています")
		}
		name := filepath.Clean(filepath.FromSlash(header.Name))
		if name == "." || filepath.IsAbs(name) || name == ".." || strings.HasPrefix(name, ".."+string(filepath.Separator)) {
			return fmt.Errorf("安全でないArchive Pathです: %s", header.Name)
		}
		target := filepath.Join(destination, name)
		relative, err := filepath.Rel(destination, target)
		if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return fmt.Errorf("Archive Pathが展開先を逸脱します: %s", header.Name)
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg, tar.TypeRegA:
			if header.Size < 0 || header.Size > maxFileBytes || total+header.Size > maxTotalBytes {
				return fmt.Errorf("Artifact File sizeが上限を超えています: %s", header.Name)
			}
			total += header.Size
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			mode := os.FileMode(0o644)
			if header.Mode&0o111 != 0 {
				mode = 0o755
			}
			output, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
			if err != nil {
				return err
			}
			_, copyErr := io.CopyN(output, reader, header.Size)
			closeErr := output.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
		default:
			return fmt.Errorf("Symlink等の非通常Fileは拒否します: %s", header.Name)
		}
	}
	return nil
}

func readPackageManifest(packageRoot string) (SkillPackageManifest, error) {
	path := filepath.Join(packageRoot, "skill.package.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return SkillPackageManifest{}, fmt.Errorf("skill.package.yamlがありません: %w", err)
	}
	var manifest SkillPackageManifest
	// JSONはYAML 1.2のsubset。外部Parserに依存せず決定論的に検証する。
	if err := json.Unmarshal(data, &manifest); err != nil {
		return SkillPackageManifest{}, fmt.Errorf("skill.package.yamlはJSON-compatible YAMLである必要があります: %w", err)
	}
	if manifest.SchemaVersion != 1 || validateID(manifest.AtlasID) != nil || !semverPattern.MatchString(manifest.AtlasRelease) {
		return SkillPackageManifest{}, fmt.Errorf("skill.package.yamlの必須Fieldが不正です")
	}
	if err := validateID(manifest.Router.ID); err != nil {
		return SkillPackageManifest{}, err
	}
	expectedRouterPath := ".agents/skills/" + manifest.Router.ID + "/SKILL.md"
	if manifest.Router.Path != expectedRouterPath || len(manifest.Router.Description) < 20 || len(manifest.Router.Description) > 400 || len(manifest.GeneratedFrom) == 0 || len(manifest.Adapters) == 0 {
		return SkillPackageManifest{}, fmt.Errorf("skill.package.yamlのRouter/生成元/Adapterが不足しています")
	}
	seenPaths := map[string]bool{}
	for _, path := range manifest.GeneratedFrom {
		if seenPaths[path] || !safePackageRelative(path) {
			return SkillPackageManifest{}, fmt.Errorf("skill.package.yamlのgenerated_fromが重複または不正です: %s", path)
		}
		seenPaths[path] = true
	}
	seenAdapters := map[string]bool{}
	for _, adapter := range manifest.Adapters {
		if seenAdapters[adapter] || !supportedAdapters[adapter] {
			return SkillPackageManifest{}, fmt.Errorf("skill.package.yamlのAdapterが重複または不正です: %s", adapter)
		}
		seenAdapters[adapter] = true
	}
	if manifest.Evals.MinimumPassRate < 0.9 || manifest.Evals.MinimumPassRate > 1 || !strings.HasPrefix(manifest.Evals.Path, "evals/") {
		return SkillPackageManifest{}, fmt.Errorf("skill.package.yamlのEval設定が不正です")
	}
	return manifest, nil
}

func safePackageRelative(path string) bool {
	clean := filepath.Clean(filepath.FromSlash(path))
	return path != "" && !filepath.IsAbs(clean) && clean != ".." && !strings.HasPrefix(clean, ".."+string(filepath.Separator))
}

func supportsAdapter(manifest SkillPackageManifest, target string) bool {
	for _, adapter := range manifest.Adapters {
		if adapter == target {
			return true
		}
	}
	return false
}

func copyRegularTree(source, destination string) error {
	return filepath.WalkDir(source, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		if relative == "." {
			return os.MkdirAll(destination, 0o755)
		}
		target := filepath.Join(destination, relative)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() && !info.IsDir() {
			return fmt.Errorf("非通常Fileを配布できません: %s", path)
		}
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		input, err := os.Open(path)
		if err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if info.Mode()&0o111 != 0 {
			mode = 0o755
		}
		output, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			input.Close()
			return err
		}
		_, copyErr := io.Copy(output, input)
		inputErr := input.Close()
		outputErr := output.Close()
		if copyErr != nil {
			return copyErr
		}
		if inputErr != nil {
			return inputErr
		}
		return outputErr
	})
}

func materializePackage(packageRoot, staging, target string, completion CompletionSemantics, depth DepthParity, review *AuthorityReview, definitive *DefinitiveEval, dependency *EvidenceDependency, coreDefinitive *CoreDefinitiveContract) error {
	portable := filepath.Join(packageRoot, "portable")
	adapter := filepath.Join(packageRoot, "adapters", target)
	if info, err := os.Stat(portable); err != nil || !info.IsDir() {
		return fmt.Errorf("Portable Coreがありません")
	}
	if info, err := os.Stat(adapter); err != nil || !info.IsDir() {
		return fmt.Errorf("Adapterがありません: %s", target)
	}
	if err := copyRegularTree(portable, staging); err != nil {
		return err
	}
	if err := overlayAdapter(adapter, staging); err != nil {
		return err
	}
	if err := materializeCompletionOverlay(staging, completion); err != nil {
		return err
	}
	if err := materializeDepthOverlay(staging, depth); err != nil {
		return err
	}
	if err := materializeAuthorityReviewOverlay(staging, review); err != nil {
		return err
	}
	if err := materializeDefinitiveEvalOverlay(staging, definitive); err != nil {
		return err
	}
	if err := materializeEvidenceDependencyOverlay(staging, dependency); err != nil {
		return err
	}
	return materializeCoreDefinitiveOverlay(staging, coreDefinitive)
}

func overlayAdapter(source, destination string) error {
	return filepath.WalkDir(source, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil || relative == "." {
			return err
		}
		target := filepath.Join(destination, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("Adapterに非通常Fileがあります: %s", path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
