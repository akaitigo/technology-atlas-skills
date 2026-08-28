package skills

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func cacheArtifactName(entry PackageEntry) string {
	digest := strings.TrimPrefix(entry.Artifact.Digest, "sha256:")
	return entry.Subject + "@" + entry.Version + "@" + digest + ".tgz"
}

func obtainArtifact(indexPath string, entry PackageEntry, cacheDir, trustStorePath string, offline bool) (string, error) {
	cacheDir, err := ensureSafeRoot(cacheDir)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(cacheDir, 0o700); err != nil {
		return "", err
	}
	cached := filepath.Join(cacheDir, cacheArtifactName(entry))
	if _, err := os.Stat(cached); err == nil {
		_, verifyErr := verifyArtifact(cached, entry, trustStorePath)
		if verifyErr == nil {
			return cached, nil
		}
		if offline {
			return "", fmt.Errorf("Offline CacheのArtifact検証に失敗しました: %w", verifyErr)
		}
		_ = os.Remove(cached)
	}
	if offline {
		return "", fmt.Errorf("Offline CacheにArtifactがありません: %s@%s", entry.Subject, entry.Version)
	}
	temp, err := os.CreateTemp(cacheDir, ".artifact-*.tmp")
	if err != nil {
		return "", err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if err := fetchArtifact(indexPath, entry.Artifact.Path, temp); err != nil {
		temp.Close()
		return "", err
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return "", err
	}
	if err := temp.Close(); err != nil {
		return "", err
	}
	if _, err := verifyArtifact(tempPath, entry, trustStorePath); err != nil {
		return "", err
	}
	if err := os.Rename(tempPath, cached); err != nil {
		return "", err
	}
	return cached, nil
}

func fetchArtifact(indexPath, artifactPath string, destination *os.File) error {
	parsed, err := url.Parse(artifactPath)
	if err != nil {
		return fmt.Errorf("Artifact URLが不正です: %w", err)
	}
	if parsed.Scheme == "https" {
		client := &http.Client{Timeout: 30 * time.Second}
		response, err := client.Get(artifactPath)
		if err != nil {
			return fmt.Errorf("Artifactを取得できません: %w", err)
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return fmt.Errorf("Artifact取得が失敗しました: HTTP %d", response.StatusCode)
		}
		limited := io.LimitReader(response.Body, maxTotalBytes+1)
		written, err := io.Copy(destination, limited)
		if err != nil {
			return err
		}
		if written > maxTotalBytes {
			return fmt.Errorf("Artifact sizeが上限を超えています")
		}
		return nil
	}
	if parsed.Scheme != "" && parsed.Scheme != "file" {
		return fmt.Errorf("Artifact Schemeはhttpsまたはlocal fileのみ対応します")
	}
	path := artifactPath
	if parsed.Scheme == "file" {
		path = parsed.Path
	}
	resolved, err := resolveSibling(indexPath, path)
	if err != nil {
		return err
	}
	input, err := os.Open(resolved)
	if err != nil {
		return fmt.Errorf("Artifactを開けません: %w", err)
	}
	defer input.Close()
	written, err := io.Copy(destination, io.LimitReader(input, maxTotalBytes+1))
	if err != nil {
		return err
	}
	if written > maxTotalBytes {
		return fmt.Errorf("Artifact sizeが上限を超えています")
	}
	return nil
}
