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
	"os/exec"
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

func TestDefinitiveGateV2PreparationEval(t *testing.T) {
	repositoryRoot := findRepositoryRoot(t)
	data, err := os.ReadFile(filepath.Join(repositoryRoot, "evals", "definitive-gate-v2-preparation", "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var suite struct {
		Cases []struct {
			Subject                   string   `json:"subject"`
			Version                   string   `json:"version"`
			Adapters                  []string `json:"adapters"`
			ExpectedCompletion        string   `json:"expected_completion"`
			ExpectedSubjectDefinitive string   `json:"expected_subject_definitive"`
			ExpectedCoreGate          string   `json:"expected_core_gate"`
			ExpectedWarning           string   `json:"expected_warning"`
			ExpectedGapWarning        string   `json:"expected_gap_warning"`
			ExpectedMigration         string   `json:"expected_migration"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &suite); err != nil || len(suite.Cases) != 6 {
		t.Fatalf("Core Definitive v2 integration Evalが不正です: %v", err)
	}
	current := suite.Cases[0]
	for _, adapter := range current.Adapters {
		t.Run(adapter, func(t *testing.T) {
			root := t.TempDir()
			var output bytes.Buffer
			manager := Manager{
				IndexPath: filepath.Join(repositoryRoot, "index", "packages.json"), TrustStore: filepath.Join(repositoryRoot, "keys", "trusted.json"),
				Target: adapter, SkillRoot: filepath.Join(root, "skills"), StateRoot: filepath.Join(root, "state"), CacheDir: filepath.Join(root, "cache"),
				Yes: true, In: strings.NewReader(""), Out: &output,
			}
			if err := manager.List(); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(output.String(), current.ExpectedCompletion) || !strings.Contains(output.String(), current.ExpectedSubjectDefinitive) || !strings.Contains(output.String(), current.ExpectedCoreGate) {
				t.Fatalf("listがCompletion境界を表示しません: %s", output.String())
			}
			output.Reset()
			if err := manager.Install(current.Subject, current.Version, "eval-install"); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(output.String(), "警告["+current.ExpectedWarning+"]") || !strings.Contains(output.String(), "警告["+current.ExpectedGapWarning+"]") || !strings.Contains(output.String(), current.ExpectedMigration) {
				t.Fatalf("installが警告とMigrationを表示しません: %s", output.String())
			}
			skillRoot := filepath.Join(root, "skills", "fixture-routing-router")
			skillData, err := os.ReadFile(filepath.Join(skillRoot, "SKILL.md"))
			if err != nil || !strings.Contains(string(skillData), "表現またはRouteしてはいけません") || !strings.Contains(string(skillData), "Coverage不足をRouting対象外・Scope外として隠すことも禁止") || !strings.Contains(string(skillData), "partialまたはmissingの軸を実証済みとして案内せず") {
				t.Fatalf("Routerが非Definitive境界を持ちません: %v", err)
			}
			var depth DepthParity
			depthData, err := os.ReadFile(filepath.Join(skillRoot, "references", "depth-parity.json"))
			if err != nil || json.Unmarshal(depthData, &depth) != nil || depth.Validate() != nil || !depth.InstallEligible {
				t.Fatalf("Materialize済みDepth Parityが不正です: %+v %v", depth, err)
			}
			var profile CompletionSemantics
			profileData, err := os.ReadFile(filepath.Join(skillRoot, "references", "distribution-completion.json"))
			if err != nil || json.Unmarshal(profileData, &profile) != nil {
				t.Fatalf("Materialize済みCompletion Profileが不正です: %v", err)
			}
			if completionLabel(profile) != current.ExpectedCompletion || profile.SubjectDefinitive != current.ExpectedSubjectDefinitive {
				t.Fatalf("Materialize済みProfileが期待と一致しません: %+v", profile)
			}
			var coreDefinitive CoreDefinitiveContract
			coreData, err := os.ReadFile(filepath.Join(skillRoot, "references", "core-definitive-v2.json"))
			if err != nil || json.Unmarshal(coreData, &coreDefinitive) != nil || coreDefinitive.Validate() != nil || coreDefinitiveLabel(&coreDefinitive) != current.ExpectedCoreGate {
				t.Fatalf("Materialize済みCore Definitive v2 Profileが不正です: %+v %v", coreDefinitive, err)
			}
			if !strings.Contains(string(skillData), coreDefinitiveMarker) || !strings.Contains(string(skillData), "matrix pass、bounded replay、隔離Fixture EvalをGap 0の代替にしません") {
				t.Fatal("RouterがCore Definitive v2 fail-closed境界を保持しません")
			}
			var definitive DefinitiveEval
			definitiveData, err := os.ReadFile(filepath.Join(skillRoot, "references", "definitive-eval.json"))
			if err != nil || json.Unmarshal(definitiveData, &definitive) != nil || definitive.Validate() != nil || definitive.MatrixCells != 112 || definitive.SkillCompletion != "not-asserted" || definitive.CoverageCompletion != "not-asserted" || definitive.IndependentForwardEval != "pass-isolated-fixture" || definitive.IndependentForwardProof == nil || definitive.IndependentForwardProof.Scope != "repository-isolated-fixture-only" || definitive.IndependentForwardProof.CompletionEffect != "none" || definitive.ReproducibleReplay == nil || definitive.ReproducibleReplay.Status != "not-run" {
				t.Fatalf("Materialize済みDefinitive Evalが不正です: %+v %v", definitive, err)
			}
			skillData, err = os.ReadFile(filepath.Join(skillRoot, "SKILL.md"))
			if err != nil || !strings.Contains(string(skillData), "contract passをSkill完成、Coverage完成、配布可否として扱いません") {
				t.Fatalf("RouterがDefinitive Eval非完成境界を持ちません: %v", err)
			}
			var rerun EvidenceRerunRoute
			rerunData, err := os.ReadFile(filepath.Join(skillRoot, "references", "evidence-dependency-rerun.json"))
			if err != nil || json.Unmarshal(rerunData, &rerun) != nil || rerun.Subject != "fixture-routing" || rerun.AtlasID != "fixture-router-atlas" || rerun.Authorization != "host-and-user-approval-required" || len(rerun.Commands) != 3 || rerun.Commands[0] != "./scripts/independent-forward-eval-audit.sh" || rerun.Commands[1] != "make e2e" || rerun.Commands[2] != "atlas audit <subject-atlas-directory> --gate evidence-dependency" {
				t.Fatalf("Subject固有の実再実行resourceがMaterializeされません: %+v %v", rerun, err)
			}
			if !strings.Contains(string(skillData), "rerun commandは権限付与ではない") {
				t.Fatal("Routerがrerun権限境界を保持しません")
			}
			command := exec.Command("python3", filepath.Join(skillRoot, "scripts", "route.py"), "capability", "request-routing", "--atlas-root", filepath.Join(repositoryRoot, "fixtures", "fixture-router-atlas"))
			routeData, err := command.Output()
			if err != nil || !strings.Contains(string(routeData), `"disposition": "route"`) {
				t.Fatalf("bounded Routeが保持されませんでした: %v %s", err, routeData)
			}
			output.Reset()
			if err := manager.Update(); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(output.String(), current.ExpectedWarning) || !strings.Contains(output.String(), current.ExpectedGapWarning) {
				t.Fatalf("updateがCompletion警告を表示しません: %s", output.String())
			}
			output.Reset()
			if err := manager.Verify(current.Subject); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(output.String(), current.ExpectedWarning) || !strings.Contains(output.String(), current.ExpectedGapWarning) {
				t.Fatalf("verifyがCompletion警告を表示しません: %s", output.String())
			}
		})
	}
}

func TestInstallAllKeepsUnavailableSubjectGapVisible(t *testing.T) {
	repositoryRoot := findRepositoryRoot(t)
	root := t.TempDir()
	var output bytes.Buffer
	manager := Manager{IndexPath: filepath.Join(repositoryRoot, "index", "packages.json"), TrustStore: filepath.Join(repositoryRoot, "keys", "trusted.json"), Target: "generic-agent-skills",
		SkillRoot: filepath.Join(root, "skills"), StateRoot: filepath.Join(root, "state"), CacheDir: filepath.Join(root, "cache"), Yes: true, Out: &output}
	if err := manager.InstallAll(); err != nil {
		t.Fatal(err)
	}
	for _, subject := range []string{"argocd", "flutter", "frontend-behavior", "kotlin", "postgresql", "rabbitmq", "zero-trust"} {
		if !strings.Contains(output.String(), "導入対象外保持: subject="+subject) {
			t.Fatalf("install --allがSubject Gap %sを表示しません: %s", subject, output.String())
		}
	}
	for _, expected := range []string{"depth=0/18", "source_status=release-unbound-fail-closed", "reference_status=missing-fail-closed", "depth=1/18", "source_status=fixed-digest-bound", "reference_status=bound", "core_definitive_gate=v2-main-final", "routing=111/1", "gap_ids=skill.build.failure-recovery", "routing=110/2", "gap_ids=skill.operate.foundations-mechanics,skill.troubleshoot.foundations-mechanics", "bounded_replay=pass-bounded-replay", "forward_eval=not-run", "evidence_dependency=stale-fail-closed", "evidence_dependency=missing-graph-fail-closed", "answers=fail-closed/fail-closed"} {
		if !strings.Contains(output.String(), expected) {
			t.Fatalf("install --allがGap %qを表示しません: %s", expected, output.String())
		}
	}
}

func TestUnboundSubjectInstallFailsBeforeFilesystemMutation(t *testing.T) {
	repositoryRoot := findRepositoryRoot(t)
	for _, subject := range []string{"flutter", "kotlin", "postgresql", "zero-trust"} {
		t.Run(subject, func(t *testing.T) {
			root := t.TempDir()
			manager := Manager{IndexPath: filepath.Join(repositoryRoot, "index", "packages.json"), TrustStore: filepath.Join(repositoryRoot, "keys", "trusted.json"), Target: "codex",
				SkillRoot: filepath.Join(root, "skills"), StateRoot: filepath.Join(root, "state"), CacheDir: filepath.Join(root, "cache"), Yes: true, Out: &bytes.Buffer{}}
			err := manager.Install(subject, "", "eval-install")
			if err == nil || !strings.Contains(err.Error(), "release-unbound-fail-closed") || !strings.Contains(err.Error(), "reference_status=missing-fail-closed") || !strings.Contains(err.Error(), "Depth Parity=0/18") || !strings.Contains(err.Error(), "routing=0/112") || !strings.Contains(err.Error(), "forward_eval=not-run") || !strings.Contains(err.Error(), "evidence_dependency=missing-graph-fail-closed") {
				t.Fatalf("未束縛Subjectが完全なGap境界で拒否されませんでした: %v", err)
			}
			if _, statErr := os.Stat(filepath.Join(root, "skills")); !os.IsNotExist(statErr) {
				t.Fatal("未束縛SubjectがFilesystemを変更しました")
			}
		})
	}
}

func TestUpdateAndVerifyKeepUnboundSubjectGapVisible(t *testing.T) {
	repositoryRoot := findRepositoryRoot(t)
	root := t.TempDir()
	var output bytes.Buffer
	manager := Manager{IndexPath: filepath.Join(repositoryRoot, "index", "packages.json"), TrustStore: filepath.Join(repositoryRoot, "keys", "trusted.json"), Target: "claude-code",
		SkillRoot: filepath.Join(root, "skills"), StateRoot: filepath.Join(root, "state"), CacheDir: filepath.Join(root, "cache"), Yes: true, Out: &output}
	if err := manager.Update(); err != nil {
		t.Fatal(err)
	}
	for _, subject := range []string{"argocd", "flutter", "frontend-behavior", "kotlin", "postgresql", "rabbitmq", "zero-trust"} {
		if !strings.Contains(output.String(), "導入対象外保持: subject="+subject) {
			t.Fatalf("updateがSubject Gap %sを表示しません: %s", subject, output.String())
		}
	}
	err := manager.Verify("flutter")
	if err == nil || !strings.Contains(err.Error(), "配布Gapを保持") || !strings.Contains(err.Error(), "release-unbound-fail-closed") || !strings.Contains(err.Error(), "Depth Parity=0/18") || !strings.Contains(err.Error(), "forward_eval=not-run") {
		t.Fatalf("verifyが未導入SubjectのGap境界を返しません: %v", err)
	}
}

func TestArgocdFixedCheckpointRemainsUnavailableAndStale(t *testing.T) {
	repositoryRoot := findRepositoryRoot(t)
	for _, adapter := range []string{"codex", "claude-code", "cursor", "generic-agent-skills"} {
		t.Run(adapter, func(t *testing.T) {
			root := t.TempDir()
			var output bytes.Buffer
			manager := Manager{IndexPath: filepath.Join(repositoryRoot, "index", "packages.json"), TrustStore: filepath.Join(repositoryRoot, "keys", "trusted.json"), Target: adapter,
				SkillRoot: filepath.Join(root, "skills"), StateRoot: filepath.Join(root, "state"), CacheDir: filepath.Join(root, "cache"), Yes: true, Out: &output}
			if err := manager.List(); err != nil {
				t.Fatal(err)
			}
			for _, expected := range []string{"argocd", "1/18", "fixed-digest-bound", "111/1", "48", "skill.build.failure-recovery", "not-run", "stale-fail-closed", "fail-closed/fail-closed", "fixed-checkpoint-not-release", "router-forward-binding-stale", "evidence-graph-router-input-missing"} {
				if !strings.Contains(output.String(), expected) {
					t.Fatalf("listにArgocd固定checkpoint境界%qがありません: %s", expected, output.String())
				}
			}
			output.Reset()
			err := manager.Install("argocd", "", "eval-install")
			if err == nil || !strings.Contains(err.Error(), "source_status=fixed-digest-bound") || !strings.Contains(err.Error(), "reference_status=bound") || !strings.Contains(err.Error(), "Depth Parity=1/18") || !strings.Contains(err.Error(), "routing=111/1") || !strings.Contains(err.Error(), "partial=48") || !strings.Contains(err.Error(), "gap_ids=skill.build.failure-recovery") || !strings.Contains(err.Error(), "forward_eval=not-run") || !strings.Contains(err.Error(), "evidence_dependency=stale-fail-closed") || !strings.Contains(err.Error(), "answers=fail-closed/fail-closed") {
				t.Fatalf("Argocd固定checkpointが完全なfail-closed境界で拒否されませんでした: %v", err)
			}
			if _, statErr := os.Stat(filepath.Join(root, "skills")); !os.IsNotExist(statErr) {
				t.Fatal("Argocd固定checkpointがFilesystemを変更しました")
			}
			if err := manager.Update(); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(output.String(), "導入対象外保持: subject=argocd") || !strings.Contains(output.String(), "evidence_dependency=stale-fail-closed") {
				t.Fatalf("updateがArgocd stale境界を保持しません: %s", output.String())
			}
			err = manager.Verify("argocd")
			if err == nil || !strings.Contains(err.Error(), "配布Gapを保持") || !strings.Contains(err.Error(), "fixed-digest-bound") || !strings.Contains(err.Error(), "Depth Parity=1/18") || !strings.Contains(err.Error(), "routing=111/1") || !strings.Contains(err.Error(), "stale-fail-closed") {
				t.Fatalf("verifyがArgocd固定checkpointのGap境界を返しません: %v", err)
			}
		})
	}
}

func TestRabbitMQFixedCheckpointRetainsRoutingAndForwardFailures(t *testing.T) {
	repositoryRoot := findRepositoryRoot(t)
	for _, adapter := range []string{"codex", "claude-code", "cursor", "generic-agent-skills"} {
		t.Run(adapter, func(t *testing.T) {
			root := t.TempDir()
			var output bytes.Buffer
			manager := Manager{IndexPath: filepath.Join(repositoryRoot, "index", "packages.json"), TrustStore: filepath.Join(repositoryRoot, "keys", "trusted.json"), Target: adapter,
				SkillRoot: filepath.Join(root, "skills"), StateRoot: filepath.Join(root, "state"), CacheDir: filepath.Join(root, "cache"), Yes: true, Out: &output}
			if err := manager.List(); err != nil {
				t.Fatal(err)
			}
			for _, expected := range []string{"rabbitmq", "1/18", "fixed-digest-bound", "20/112-contract-only", "20/92", "matrix.understand.orientation-scope", "matrix.delegate.agent-skill", "not-run", "stale-fail-closed", "fail-closed/fail-closed", "source-forward-eval-failed-4-of-10", "artifact-not-published"} {
				if !strings.Contains(output.String(), expected) {
					t.Fatalf("listにRabbitMQ固定checkpoint境界%qがありません: %s", expected, output.String())
				}
			}
			output.Reset()
			err := manager.Install("rabbitmq", "", "eval-install")
			if err == nil || !strings.Contains(err.Error(), "source_status=fixed-digest-bound") || !strings.Contains(err.Error(), "reference_status=bound") || !strings.Contains(err.Error(), "Depth Parity=1/18") || !strings.Contains(err.Error(), "definitive_eval=20/112-contract-only") || !strings.Contains(err.Error(), "routing=20/92") || !strings.Contains(err.Error(), "gap_ids=matrix.understand.orientation-scope") || !strings.Contains(err.Error(), "forward_eval=not-run") || !strings.Contains(err.Error(), "evidence_dependency=stale-fail-closed") || !strings.Contains(err.Error(), "answers=fail-closed/fail-closed") {
				t.Fatalf("RabbitMQ固定checkpointが完全なfail-closed境界で拒否されませんでした: %v", err)
			}
			if _, statErr := os.Stat(filepath.Join(root, "skills")); !os.IsNotExist(statErr) {
				t.Fatal("RabbitMQ固定checkpointがFilesystemを変更しました")
			}
			if err := manager.Update(); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(output.String(), "導入対象外保持: subject=rabbitmq") || !strings.Contains(output.String(), "routing=20/92") || !strings.Contains(output.String(), "evidence_dependency=stale-fail-closed") {
				t.Fatalf("updateがRabbitMQ routing/Forward/stale境界を保持しません: %s", output.String())
			}
			err = manager.Verify("rabbitmq")
			if err == nil || !strings.Contains(err.Error(), "配布Gapを保持") || !strings.Contains(err.Error(), "fixed-digest-bound") || !strings.Contains(err.Error(), "Depth Parity=1/18") || !strings.Contains(err.Error(), "routing=20/92") || !strings.Contains(err.Error(), "stale-fail-closed") {
				t.Fatalf("verifyがRabbitMQ固定checkpointのGap境界を返しません: %v", err)
			}
		})
	}
}

func TestFrontendDefinitiveRoutingEval(t *testing.T) {
	repositoryRoot := findRepositoryRoot(t)
	data, err := os.ReadFile(filepath.Join(repositoryRoot, "evals", "definitive-routing", "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var suite struct {
		Cases []json.RawMessage `json:"cases"`
	}
	if err := json.Unmarshal(data, &suite); err != nil || len(suite.Cases) != 13 {
		t.Fatalf("Definitive Routing Evalが不正です: %v", err)
	}
	index, err := LoadVerifiedIndex(filepath.Join(repositoryRoot, "index", "packages.json"), filepath.Join(repositoryRoot, "keys", "trusted.json"))
	if err != nil {
		t.Fatal(err)
	}
	var profile *DefinitiveEval
	for _, subject := range index.Subjects {
		if subject.Subject == "frontend-behavior" {
			profile = subject.DefinitiveEval
		}
	}
	if profile == nil || profile.Validate() != nil || profile.ContractPassed != 112 || profile.RoutedCells != 110 || profile.RoutingGaps != 2 || !sameStringSet(profile.RoutingGapIDs, requiredFrontendRoutingGapIDs) || profile.PartialCoverageCells != 112 || profile.IndependentForwardEval != "not-run" || profile.ReproducibleReplay == nil || profile.ReproducibleReplay.Status != "pass-bounded-replay" || profile.ReproducibleReplay.Evidence == nil || profile.SkillCompletion != "not-asserted" || profile.CoverageCompletion != "not-asserted" {
		t.Fatalf("FE Definitive Eval境界がIndexにありません: %+v", profile)
	}
	for _, adapter := range []string{"codex", "claude-code", "cursor", "generic-agent-skills"} {
		t.Run(adapter, func(t *testing.T) {
			root := t.TempDir()
			var output bytes.Buffer
			manager := Manager{IndexPath: filepath.Join(repositoryRoot, "index", "packages.json"), TrustStore: filepath.Join(repositoryRoot, "keys", "trusted.json"), Target: adapter,
				SkillRoot: filepath.Join(root, "skills"), StateRoot: filepath.Join(root, "state"), CacheDir: filepath.Join(root, "cache"), Yes: true, Out: &output}
			if err := manager.List(); err != nil {
				t.Fatal(err)
			}
			for _, expected := range []string{"112/112-contract-only", "110/2", "skill.operate.foundations-mechanics,skill.troubleshoot.foundations-mechanics", "pass-bounded-replay", "not-run", "not-asserted/not-asserted"} {
				if !strings.Contains(output.String(), expected) {
					t.Fatalf("listにDefinitive Eval境界%sがありません: %s", expected, output.String())
				}
			}
			output.Reset()
			err := manager.Install("frontend-behavior", "", "eval-install")
			if err == nil || !strings.Contains(err.Error(), "112/112-contract-only") || !strings.Contains(err.Error(), "routing=110/2") || !strings.Contains(err.Error(), "gap_ids=skill.operate.foundations-mechanics,skill.troubleshoot.foundations-mechanics") || !strings.Contains(err.Error(), "bounded_replay=pass-bounded-replay") || !strings.Contains(err.Error(), "forward_eval=not-run") || !strings.Contains(err.Error(), "completion=not-asserted/not-asserted") {
				t.Fatalf("112/112が配布対象外境界を越えました: %v", err)
			}
		})
	}
}

func TestFrontendDepthParityEval(t *testing.T) {
	repositoryRoot := findRepositoryRoot(t)
	data, err := os.ReadFile(filepath.Join(repositoryRoot, "evals", "depth-parity", "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var suite struct {
		Cases []json.RawMessage `json:"cases"`
	}
	if err := json.Unmarshal(data, &suite); err != nil || len(suite.Cases) != 14 {
		t.Fatalf("Depth Parity Evalが不正です: %v", err)
	}
	for _, adapter := range []string{"codex", "claude-code", "cursor", "generic-agent-skills"} {
		t.Run(adapter, func(t *testing.T) {
			root := t.TempDir()
			var output bytes.Buffer
			manager := Manager{IndexPath: filepath.Join(repositoryRoot, "index", "packages.json"), TrustStore: filepath.Join(repositoryRoot, "keys", "trusted.json"), Target: adapter,
				SkillRoot: filepath.Join(root, "skills"), StateRoot: filepath.Join(root, "state"), CacheDir: filepath.Join(root, "cache"), Yes: true, Out: &output}
			if err := manager.List(); err != nil {
				t.Fatal(err)
			}
			listed := output.String()
			for _, expected := range []string{"frontend-behavior", "1/18", "incomplete", "not-asserted", "false", "17-depth-axes-partial"} {
				if !strings.Contains(listed, expected) {
					t.Fatalf("listに%sがありません: %s", expected, listed)
				}
			}
			for _, expected := range []string{"80/0", "read-only-proposal-only"} {
				if !strings.Contains(listed, expected) {
					t.Fatalf("listにAuthority Review境界%sがありません: %s", expected, listed)
				}
			}
			output.Reset()
			err := manager.Install("frontend-behavior", "", "eval-install")
			if err == nil || !strings.Contains(err.Error(), "導入対象外") || !strings.Contains(err.Error(), "1/18") || !strings.Contains(err.Error(), "17-depth-axes-partial") {
				t.Fatalf("incomplete Subjectが正しく拒否されません: %v", err)
			}
			if _, err := os.Stat(filepath.Join(root, "skills")); !os.IsNotExist(err) {
				t.Fatal("導入対象外SubjectがFilesystemを変更しました")
			}
		})
	}
}

func TestFrontendAuthorityReviewEval(t *testing.T) {
	repositoryRoot := findRepositoryRoot(t)
	data, err := os.ReadFile(filepath.Join(repositoryRoot, "evals", "authority-review", "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var suite struct {
		Cases []json.RawMessage `json:"cases"`
	}
	if err := json.Unmarshal(data, &suite); err != nil || len(suite.Cases) != 6 {
		t.Fatalf("Authority Review Evalが不正です: %v", err)
	}
	index, err := LoadVerifiedIndex(filepath.Join(repositoryRoot, "index", "packages.json"), filepath.Join(repositoryRoot, "keys", "trusted.json"))
	if err != nil {
		t.Fatal(err)
	}
	var profile *AuthorityReview
	for _, subject := range index.Subjects {
		if subject.Subject == "frontend-behavior" {
			profile = subject.AuthorityReview
		}
	}
	if profile == nil || profile.Validate() != nil || profile.PacketCount != 80 || profile.PendingHuman != 80 || profile.HumanDecisions != 0 {
		t.Fatalf("Authority Review契約がIndexにありません: %+v", profile)
	}
	for _, action := range []string{"compare-review-packets", "open-primary-source-deep-link", "show-machine-proposal"} {
		if !profile.Permits(action) {
			t.Fatalf("許可Actionが拒否されました: %s", action)
		}
	}
	for _, action := range []string{"make-semantic-decision", "set-reviewer-automatically", "promote-human-reviewed", "automatic-stale-relock"} {
		if profile.Permits(action) {
			t.Fatalf("禁止Actionが許可されました: %s", action)
		}
	}
	staging := t.TempDir()
	skill := []byte("---\nname: authority-review-test\ndescription: 固定Authority review packetをread-onlyで比較する検証用Skillです。\n---\n\n# Authority review test\n")
	if err := os.WriteFile(filepath.Join(staging, "SKILL.md"), skill, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(staging, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := materializeAuthorityReviewOverlay(staging, profile); err != nil {
		t.Fatal(err)
	}
	materialized, err := os.ReadFile(filepath.Join(staging, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, boundary := range []string{"比較、一次資料deep-linkの提示、machine proposalの提示", "Decision代行、reviewer自動設定、human-reviewed昇格、stale candidateによる自動relock", "80 / 0"} {
		if !strings.Contains(string(materialized), boundary) {
			t.Fatalf("Router境界がありません: %s", boundary)
		}
	}
	var installed AuthorityReview
	profileData, err := os.ReadFile(filepath.Join(staging, "references", "authority-review.json"))
	if err != nil || json.Unmarshal(profileData, &installed) != nil || installed.Validate() != nil || installed.HumanDecisions != 0 {
		t.Fatalf("Materialize済みAuthority Reviewが不正です: %+v %v", installed, err)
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
