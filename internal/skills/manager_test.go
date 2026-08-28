package skills

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractPackageRejectsTraversalAndSymlink(t *testing.T) {
	for _, fixture := range []struct {
		name     string
		header   tar.Header
		contents string
	}{
		{"traversal", tar.Header{Name: "../escape", Typeflag: tar.TypeReg, Mode: 0o644, Size: 1}, "x"},
		{"symlink", tar.Header{Name: "portable/link", Typeflag: tar.TypeSymlink, Linkname: "/tmp/escape"}, ""},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			archive := filepath.Join(t.TempDir(), "malicious.tgz")
			file, _ := os.Create(archive)
			gz := gzip.NewWriter(file)
			writer := tar.NewWriter(gz)
			if err := writer.WriteHeader(&fixture.header); err != nil {
				t.Fatal(err)
			}
			if fixture.contents != "" {
				writer.Write([]byte(fixture.contents))
			}
			writer.Close()
			gz.Close()
			file.Close()
			if err := extractPackage(archive, filepath.Join(t.TempDir(), "out")); err == nil {
				t.Fatalf("安全でないArchiveが受理されました: %s", fixture.name)
			}
		})
	}
}

func TestVerifySignatureRejectsTamper(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	store := TrustStore{SchemaVersion: 1, Keys: []TrustedKey{{
		ID: "test", Algorithm: "ed25519", PublicKey: base64.StdEncoding.EncodeToString(publicKey),
		Purpose: "test", NotBefore: "2020-01-01T00:00:00Z", NotAfter: "2099-12-31T23:59:59Z",
	}}}
	message := []byte("signed index")
	signature := base64.StdEncoding.EncodeToString(ed25519.Sign(privateKey, message))
	if err := verifySignature(store, "test", signature, message); err != nil {
		t.Fatalf("正しい署名が拒否されました: %v", err)
	}
	if err := verifySignature(store, "test", signature, []byte("tampered index")); err == nil {
		t.Fatal("改ざんしたmessageが受理されました")
	}
}

func TestOfflineCacheReportsArtifactVerificationCause(t *testing.T) {
	cacheDir := filepath.Join(t.TempDir(), "cache")
	if err := os.MkdirAll(cacheDir, 0o700); err != nil {
		t.Fatal(err)
	}
	entry := PackageEntry{
		Subject: "fixture-routing", Version: "v1.0.0",
		Artifact: ArtifactEntry{Digest: "sha256:" + strings.Repeat("0", 64), SizeBytes: 99},
	}
	if err := os.WriteFile(filepath.Join(cacheDir, cacheArtifactName(entry)), []byte("tampered"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := obtainArtifact("", entry, cacheDir, "", true)
	if err == nil || !strings.Contains(err.Error(), "Artifact sizeが一致しません") || strings.Contains(err.Error(), "%!w") {
		t.Fatalf("Offline Cacheの検証原因が正しく伝播されませんでした: %v", err)
	}
}

func TestCommitInstallRollsBackWhenStateCommitFails(t *testing.T) {
	root := t.TempDir()
	skillRoot := filepath.Join(root, "skills")
	stateRoot := filepath.Join(root, "state")
	if err := os.MkdirAll(skillRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(stateRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	// Rename先をDirectoryにしてStateのAtomic commitだけを意図的に失敗させる。
	if err := os.Mkdir(filepath.Join(stateRoot, "state.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(skillRoot, "fixture-routing-router")
	staging := filepath.Join(skillRoot, ".atlas-staging-test")
	if err := os.Mkdir(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "old.txt"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(staging, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staging, "new.txt"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldDigest, _ := treeDigest(target)
	newDigest, _ := treeDigest(staging)
	entry := PackageEntry{Subject: "fixture-routing", RouterID: "fixture-routing-router", Version: "v1.0.0", AtlasID: "fixture-router-atlas", AtlasRelease: "v1.0.0", Artifact: ArtifactEntry{Digest: "sha256:test"}}
	current := InstallRecord{Subject: entry.Subject, Target: "codex", Version: "v0.9.0", TreeDigest: oldDigest}
	state := newState()
	state.Installs[installKey("codex", entry.Subject)] = current
	manager := Manager{Target: "codex", SkillRoot: skillRoot, StateRoot: stateRoot, Out: &bytes.Buffer{}}
	err := manager.commitInstall(entry, 1, staging, target, newDigest, "sha256:binding", oldDigest, "none", current, true, StateStore{Root: stateRoot}, state)
	if err == nil || !strings.Contains(err.Error(), "Rollback") {
		t.Fatalf("State失敗がRollbackされませんでした: %v", err)
	}
	data, readErr := os.ReadFile(filepath.Join(target, "old.txt"))
	if readErr != nil || string(data) != "old" {
		t.Fatalf("直前状態が復元されませんでした: data=%q err=%v", data, readErr)
	}
	if _, err := os.Stat(filepath.Join(target, "new.txt")); !os.IsNotExist(err) {
		t.Fatal("失敗した新状態が残りました")
	}
}

func TestCommitRejectsTargetChangedAfterPlan(t *testing.T) {
	root := t.TempDir()
	skillRoot := filepath.Join(root, "skills")
	target := filepath.Join(skillRoot, "fixture-routing-router")
	staging := filepath.Join(skillRoot, ".atlas-staging-test")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(staging, 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(target, "user.txt"), []byte("changed-after-plan"), 0o644)
	os.WriteFile(filepath.Join(staging, "new.txt"), []byte("new"), 0o644)
	newDigest, _ := treeDigest(staging)
	manager := Manager{Target: "codex", SkillRoot: skillRoot, StateRoot: filepath.Join(root, "state"), Out: &bytes.Buffer{}}
	entry := PackageEntry{Subject: "fixture-routing", RouterID: "fixture-routing-router", Version: "v1.0.0"}
	err := manager.commitInstall(entry, 1, staging, target, newDigest, "sha256:binding", "absent", "none", InstallRecord{}, false, StateStore{Root: manager.StateRoot}, newState())
	if err == nil || !strings.Contains(err.Error(), "承認後") {
		t.Fatalf("TOCTOUが拒否されませんでした: %v", err)
	}
	data, readErr := os.ReadFile(filepath.Join(target, "user.txt"))
	if readErr != nil || string(data) != "changed-after-plan" {
		t.Fatal("変更後Targetが破壊されました")
	}
}

func TestUnmanagedConflictDoesNotOverwriteWithoutExplicitReplace(t *testing.T) {
	root := t.TempDir()
	repositoryRoot := findRepositoryRoot(t)
	indexPath := filepath.Join(repositoryRoot, "index", "packages.json")
	trustPath := filepath.Join(repositoryRoot, "keys", "trusted.json")
	skillRoot := filepath.Join(root, "skills")
	target := filepath.Join(skillRoot, "fixture-routing-router")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(target, "user-skill.txt")
	if err := os.WriteFile(marker, []byte("do-not-overwrite"), 0o644); err != nil {
		t.Fatal(err)
	}
	manager := Manager{
		IndexPath: indexPath, TrustStore: trustPath, Target: "codex",
		SkillRoot: skillRoot, StateRoot: filepath.Join(root, "state"), CacheDir: filepath.Join(root, "cache"),
		Yes: true, Out: &bytes.Buffer{},
	}
	err := manager.Install("fixture-routing", "", "install")
	if err == nil || !strings.Contains(err.Error(), "Conflict") {
		t.Fatalf("Conflictが拒否されませんでした: %v", err)
	}
	data, readErr := os.ReadFile(marker)
	if readErr != nil || string(data) != "do-not-overwrite" {
		t.Fatalf("既存Skillが変更されました: %q %v", data, readErr)
	}
}

func TestIndexSignatureRejectsTamper(t *testing.T) {
	repositoryRoot := findRepositoryRoot(t)
	data, err := os.ReadFile(filepath.Join(repositoryRoot, "index", "packages.json"))
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	document["generated_at"] = "tampered"
	tampered, _ := json.Marshal(document)
	indexPath := filepath.Join(t.TempDir(), "packages.json")
	if err := os.WriteFile(indexPath, tampered, 0o644); err != nil {
		t.Fatal(err)
	}
	signature, _ := os.ReadFile(filepath.Join(repositoryRoot, "index", "packages.json.sig"))
	if err := os.WriteFile(indexPath+".sig", signature, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadVerifiedIndex(indexPath, filepath.Join(repositoryRoot, "keys", "trusted.json")); err == nil {
		t.Fatal("改ざんしたIndexが受理されました")
	}
}

func TestStateLockSerializesDifferentSubjects(t *testing.T) {
	root := t.TempDir()
	first, err := acquireStateLock(root)
	if err != nil {
		t.Fatal(err)
	}
	defer releaseStateLock(first)
	if second, err := acquireStateLock(root); err == nil {
		releaseStateLock(second)
		t.Fatal("共有Stateへの並行Transactionが拒否されませんでした")
	}
}

func findRepositoryRoot(t *testing.T) string {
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
