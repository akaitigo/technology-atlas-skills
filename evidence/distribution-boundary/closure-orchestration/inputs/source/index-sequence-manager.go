package skills

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var ErrApprovalRequired = errors.New("承認されなかったため変更していません")

type Manager struct {
	IndexPath         string
	TrustStore        string
	Target            string
	SkillRoot         string
	ExplicitSkillRoot bool
	StateRoot         string
	CacheDir          string
	Offline           bool
	Yes               bool
	In                io.Reader
	Out               io.Writer
}

func (manager *Manager) normalize() error {
	if manager.Target == "" {
		manager.Target = "codex"
	}
	var err error
	if manager.SkillRoot == "" {
		manager.SkillRoot, err = defaultSkillRoot(manager.Target)
		if err != nil {
			return err
		}
	}
	if manager.StateRoot == "" {
		manager.StateRoot, err = defaultStateRoot()
		if err != nil {
			return err
		}
	}
	if manager.CacheDir == "" {
		manager.CacheDir, err = defaultCacheDir()
		if err != nil {
			return err
		}
	}
	manager.SkillRoot, err = ensureSafeRoot(manager.SkillRoot)
	if err != nil {
		return err
	}
	manager.StateRoot, err = ensureSafeRoot(manager.StateRoot)
	if err != nil {
		return err
	}
	manager.CacheDir, err = ensureSafeRoot(manager.CacheDir)
	if err != nil {
		return err
	}
	if manager.In == nil {
		manager.In = os.Stdin
	}
	if manager.Out == nil {
		manager.Out = os.Stdout
	}
	if manager.IndexPath == "" || manager.TrustStore == "" {
		return fmt.Errorf("--indexと--trust-storeが必要です")
	}
	return nil
}

func (manager *Manager) indexAndState() (PackageIndex, StateStore, State, error) {
	if err := manager.normalize(); err != nil {
		return PackageIndex{}, StateStore{}, State{}, err
	}
	index, err := LoadVerifiedIndex(manager.IndexPath, manager.TrustStore)
	if err != nil {
		return PackageIndex{}, StateStore{}, State{}, err
	}
	store := StateStore{Root: manager.StateRoot}
	state, err := store.Load()
	if err == nil && state.HighestIndexSequence > index.Sequence {
		return PackageIndex{}, StateStore{}, State{}, fmt.Errorf("署名済みIndexのRollbackを拒否しました: highest=%d current=%d", state.HighestIndexSequence, index.Sequence)
	}
	return index, store, state, err
}

func adapterSupported(entry PackageEntry, target string) bool {
	for _, adapter := range entry.Adapters {
		if adapter == target {
			return true
		}
	}
	return false
}

func (manager *Manager) List() error {
	index, _, state, err := manager.indexAndState()
	if err != nil {
		return err
	}
	entries := append([]PackageEntry(nil), index.Packages...)
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Subject == entries[j].Subject {
			return versionLess(entries[i].Version, entries[j].Version)
		}
		return entries[i].Subject < entries[j].Subject
	})
	fmt.Fprintln(manager.Out, "SUBJECT\tVERSION\tATLAS_RELEASE\tTARGET\tSUPPORT\tCOMPLETION\tSUBJECT_DEFINITIVE\tCORE_DEFINITIVE_GATE\tDEPTH_VERIFIED\tDEPTH_STATUS\tINSTALL_ELIGIBLE\tREVIEW_PACKETS/HUMAN_DECISIONS\tREVIEW_MODE\tMATRIX_CONTRACT_ONLY\tROUTED/GAPS\tPARTIAL_COVERAGE_CELLS\tROUTING_GAP_IDS\tBOUNDED_REPLAY\tFORWARD_EVAL\tSKILL/COVERAGE_COMPLETION\tEVIDENCE_DEPENDENCY\tCOMPLETION/RECOMMENDATION_ANSWER\tWARNINGS\tINSTALLED\tCONFLICT\tSOURCE\tROUTER\tSOURCE_STATUS")
	for _, entry := range entries {
		if !adapterSupported(entry, manager.Target) {
			continue
		}
		installed := "-"
		if record, ok := state.Installs[installKey(manager.Target, entry.Subject)]; ok {
			installed = record.Version
		}
		conflict := manager.listConflict(entry, state)
		reviewMode := "-"
		if entry.AuthorityReview != nil {
			reviewMode = entry.AuthorityReview.Mode
		}
		fmt.Fprintf(manager.Out, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%t\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", entry.Subject, entry.Version, entry.AtlasRelease, manager.Target, entry.Compatibility[manager.Target].SupportLevel, completionLabel(entry.Completion), entry.Completion.SubjectDefinitive, coreDefinitiveLabel(entry.CoreDefinitive), depthLabel(entry.DepthParity), entry.DepthParity.Status, entry.DepthParity.InstallEligible, authorityReviewLabel(entry.AuthorityReview), reviewMode, definitiveContractLabel(entry.DefinitiveEval), definitiveRoutingLabel(entry.DefinitiveEval), definitivePartialLabel(entry.DefinitiveEval), definitiveGapIDsLabel(entry.DefinitiveEval), definitiveReplayLabel(entry.DefinitiveEval), definitiveForwardLabel(entry.DefinitiveEval), definitiveCompletionLabel(entry.DefinitiveEval), evidenceDependencyLabel(entry.EvidenceDependency), evidenceDependencyAnswerLabel(entry.EvidenceDependency), strings.Join(entry.Completion.WarningCodes, ","), installed, conflict, entry.Source, entry.RouterID, "artifact-release-bound")
	}
	for _, subject := range index.Subjects {
		if !stringSliceContains(subject.Adapters, manager.Target) {
			continue
		}
		reviewMode := "-"
		if subject.AuthorityReview != nil {
			reviewMode = subject.AuthorityReview.Mode
		}
		fmt.Fprintf(manager.Out, "%s\t-\t-\t%s\tunavailable\tincomplete\t%s\t%s\t%s\t%s\t%t\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t-\tnone\t%s\t%s\t%s\n", subject.Subject, manager.Target, subject.DepthParity.SubjectDefinitive, coreDefinitiveLabel(subject.CoreDefinitive), depthLabel(subject.DepthParity), subject.DepthParity.Status, subject.DepthParity.InstallEligible, authorityReviewLabel(subject.AuthorityReview), reviewMode, definitiveContractLabel(subject.DefinitiveEval), definitiveRoutingLabel(subject.DefinitiveEval), definitivePartialLabel(subject.DefinitiveEval), definitiveGapIDsLabel(subject.DefinitiveEval), definitiveReplayLabel(subject.DefinitiveEval), definitiveForwardLabel(subject.DefinitiveEval), definitiveCompletionLabel(subject.DefinitiveEval), evidenceDependencyLabel(subject.EvidenceDependency), evidenceDependencyAnswerLabel(subject.EvidenceDependency), strings.Join(subjectReasonCodes(subject.DepthParity, subject.DefinitiveEval), ","), subject.Source, subject.RouterID, subject.SourceStatus)
	}
	return nil
}

func stringSliceContains(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}

func subjectReasonCodes(depth DepthParity, definitive *DefinitiveEval) []string {
	result := append([]string(nil), depth.ReasonCodes...)
	if definitive != nil {
		for _, code := range definitive.ReasonCodes {
			if !stringSliceContains(result, code) {
				result = append(result, code)
			}
		}
	}
	return result
}

func (manager *Manager) listConflict(entry PackageEntry, state State) string {
	targetDirectory := filepath.Join(manager.SkillRoot, entry.RouterID)
	if _, err := os.Lstat(targetDirectory); err == nil {
		record, managed := state.Installs[installKey(manager.Target, entry.Subject)]
		if !managed {
			return "unmanaged-existing-skill"
		}
		if digest, digestErr := treeDigest(targetDirectory); digestErr != nil || digest != record.TreeDigest {
			return "managed-skill-modified"
		}
	}
	if !manager.ExplicitSkillRoot {
		if shadow, _ := findShadowConflict(manager.Target, manager.SkillRoot, entry.RouterID); shadow != "" {
			return "shadow-existing-skill:" + shadow
		}
	}
	return "none"
}

func selectPackage(index PackageIndex, subject, version, target string) (PackageEntry, error) {
	var candidates []PackageEntry
	for _, entry := range index.Packages {
		if entry.Subject == subject && (version == "" || entry.Version == version) && adapterSupported(entry, target) {
			candidates = append(candidates, entry)
		}
	}
	if len(candidates) == 0 {
		for _, candidate := range index.Subjects {
			if candidate.Subject == subject && stringSliceContains(candidate.Adapters, target) {
				return PackageEntry{}, fmt.Errorf("導入対象外です: subject=%s router=%s source_status=%s Depth Parity=%s reference_status=%s status=%s install_eligible=%t core_definitive_gate=%s authority_review=%s definitive_eval=%s routing=%s partial=%s gap_ids=%s bounded_replay=%s forward_eval=%s completion=%s evidence_dependency=%s answers=%s rerun=%s reasons=%s", subject, candidate.RouterID, candidate.SourceStatus, depthLabel(candidate.DepthParity), candidate.DepthParity.ReferenceStatus, candidate.DepthParity.Status, candidate.DepthParity.InstallEligible, coreDefinitiveLabel(candidate.CoreDefinitive), authorityReviewLabel(candidate.AuthorityReview), definitiveContractLabel(candidate.DefinitiveEval), definitiveRoutingLabel(candidate.DefinitiveEval), definitivePartialLabel(candidate.DefinitiveEval), definitiveGapIDsLabel(candidate.DefinitiveEval), definitiveReplayLabel(candidate.DefinitiveEval), definitiveForwardLabel(candidate.DefinitiveEval), definitiveCompletionLabel(candidate.DefinitiveEval), evidenceDependencyLabel(candidate.EvidenceDependency), evidenceDependencyAnswerLabel(candidate.EvidenceDependency), evidenceDependencyRerunLabel(candidate.EvidenceDependency), strings.Join(subjectReasonCodes(candidate.DepthParity, candidate.DefinitiveEval), ","))
			}
		}
		return PackageEntry{}, fmt.Errorf("対応Packageがありません: subject=%s version=%s target=%s", subject, version, target)
	}
	sort.Slice(candidates, func(i, j int) bool { return versionLess(candidates[i].Version, candidates[j].Version) })
	return candidates[len(candidates)-1], nil
}

func latestPackages(index PackageIndex, target string) []PackageEntry {
	latest := map[string]PackageEntry{}
	for _, entry := range index.Packages {
		if !adapterSupported(entry, target) {
			continue
		}
		current, ok := latest[entry.Subject]
		if !ok || versionLess(current.Version, entry.Version) {
			latest[entry.Subject] = entry
		}
	}
	var result []PackageEntry
	for _, entry := range latest {
		result = append(result, entry)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Subject < result[j].Subject })
	return result
}

func versionLess(left, right string) bool {
	var l1, l2, l3, r1, r2, r3 int
	if _, err := fmt.Sscanf(left, "v%d.%d.%d", &l1, &l2, &l3); err != nil {
		return left < right
	}
	if _, err := fmt.Sscanf(right, "v%d.%d.%d", &r1, &r2, &r3); err != nil {
		return left < right
	}
	if l1 != r1 {
		return l1 < r1
	}
	if l2 != r2 {
		return l2 < r2
	}
	return l3 < r3
}

func (manager *Manager) Install(subject, version, action string) error {
	return manager.withStateLock(func() error { return manager.installUnlocked(subject, version, action) })
}

func (manager *Manager) installUnlocked(subject, version, action string) error {
	index, store, state, err := manager.indexAndState()
	if err != nil {
		return err
	}
	entry, err := selectPackage(index, subject, version, manager.Target)
	if err != nil {
		return err
	}
	if !entry.DepthParity.InstallEligible {
		return fmt.Errorf("Depth Parity判定により導入対象外です: subject=%s status=%s core_definitive_gate=%s reasons=%s", entry.Subject, entry.DepthParity.Status, coreDefinitiveLabel(entry.CoreDefinitive), strings.Join(entry.DepthParity.ReasonCodes, ","))
	}
	return manager.installEntry(entry, index.Sequence, store, state, action)
}

func (manager *Manager) InstallAll() error {
	return manager.withStateLock(func() error {
		index, _, _, err := manager.indexAndState()
		if err != nil {
			return err
		}
		for _, entry := range latestPackages(index, manager.Target) {
			if err := manager.installUnlocked(entry.Subject, entry.Version, "install"); err != nil {
				return fmt.Errorf("%sのInstallに失敗しました: %w", entry.Subject, err)
			}
		}
		candidates := append([]SubjectEntry(nil), index.Subjects...)
		sort.Slice(candidates, func(i, j int) bool { return candidates[i].Subject < candidates[j].Subject })
		for _, candidate := range candidates {
			if !stringSliceContains(candidate.Adapters, manager.Target) {
				continue
			}
			manager.printCandidateRetention(candidate)
		}
		return nil
	})
}

func (manager *Manager) Update() error {
	return manager.withStateLock(manager.updateUnlocked)
}

func (manager *Manager) updateUnlocked() error {
	index, _, state, err := manager.indexAndState()
	if err != nil {
		return err
	}
	var subjects []string
	for _, record := range state.Installs {
		if record.Target == manager.Target {
			subjects = append(subjects, record.Subject)
		}
	}
	sort.Strings(subjects)
	for _, subject := range subjects {
		entry, err := selectPackage(index, subject, "", manager.Target)
		if err != nil {
			return err
		}
		if state.Installs[installKey(manager.Target, subject)].Version == entry.Version {
			fmt.Fprintf(manager.Out, "更新不要: %s %s\n", subject, entry.Version)
			manager.printCompletion(entry.Completion)
			manager.printDefinitiveEval(entry.DefinitiveEval)
			manager.printEvidenceDependency(entry.EvidenceDependency)
			continue
		}
		if err := manager.installUnlocked(subject, entry.Version, "update"); err != nil {
			return err
		}
	}
	candidates := append([]SubjectEntry(nil), index.Subjects...)
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].Subject < candidates[j].Subject })
	for _, candidate := range candidates {
		if stringSliceContains(candidate.Adapters, manager.Target) {
			manager.printCandidateRetention(candidate)
		}
	}
	return nil
}

func (manager *Manager) printCandidateRetention(candidate SubjectEntry) {
	fmt.Fprintf(manager.Out, "導入対象外保持: subject=%s router=%s source_status=%s depth=%s reference_status=%s status=%s core_definitive_gate=%s definitive_eval=%s routing=%s partial=%s gap_ids=%s bounded_replay=%s forward_eval=%s evidence_dependency=%s answers=%s rerun=%s\n",
		candidate.Subject, candidate.RouterID, candidate.SourceStatus, depthLabel(candidate.DepthParity), candidate.DepthParity.ReferenceStatus, candidate.DepthParity.Status, coreDefinitiveLabel(candidate.CoreDefinitive), definitiveContractLabel(candidate.DefinitiveEval), definitiveRoutingLabel(candidate.DefinitiveEval), definitivePartialLabel(candidate.DefinitiveEval), definitiveGapIDsLabel(candidate.DefinitiveEval), definitiveReplayLabel(candidate.DefinitiveEval), definitiveForwardLabel(candidate.DefinitiveEval), evidenceDependencyLabel(candidate.EvidenceDependency), evidenceDependencyAnswerLabel(candidate.EvidenceDependency), evidenceDependencyRerunLabel(candidate.EvidenceDependency))
}

func (manager *Manager) installEntry(entry PackageEntry, indexSequence int, store StateStore, state State, action string) error {
	artifactPath, err := obtainArtifact(manager.IndexPath, entry, manager.CacheDir, manager.TrustStore, manager.Offline)
	if err != nil {
		return err
	}
	workRoot, err := os.MkdirTemp(manager.StateRoot, ".package-work-"+entry.Subject+"-")
	if err != nil {
		if os.IsNotExist(err) {
			if mkdirErr := os.MkdirAll(manager.StateRoot, 0o700); mkdirErr != nil {
				return mkdirErr
			}
			workRoot, err = os.MkdirTemp(manager.StateRoot, ".package-work-"+entry.Subject+"-")
		}
		if err != nil {
			return err
		}
	}
	defer os.RemoveAll(workRoot)
	if err := extractPackage(artifactPath, workRoot); err != nil {
		return err
	}
	manifest, err := readPackageManifest(workRoot)
	if err != nil {
		return err
	}
	if manifest.AtlasID != entry.AtlasID || manifest.AtlasRelease != entry.AtlasRelease || manifest.Router.ID != entry.RouterID {
		return fmt.Errorf("Indexとskill.package.yamlが一致しません")
	}
	if !supportsAdapter(manifest, manager.Target) {
		return fmt.Errorf("skill.package.yamlがTargetを宣言していません: %s", manager.Target)
	}
	bindingDigest, err := validatePackageBinding(workRoot, entry)
	if err != nil {
		return err
	}
	if err := validateAdapterContract(workRoot, manager.Target, entry); err != nil {
		return err
	}
	if err := os.MkdirAll(manager.SkillRoot, 0o755); err != nil {
		return err
	}
	staging, err := os.MkdirTemp(manager.SkillRoot, ".atlas-staging-"+entry.Subject+"-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	if err := materializePackage(workRoot, staging, manager.Target, entry.Completion, entry.DepthParity, entry.AuthorityReview, entry.DefinitiveEval, entry.EvidenceDependency, entry.CoreDefinitive); err != nil {
		return err
	}
	newDigest, err := treeDigest(staging)
	if err != nil {
		return err
	}
	key := installKey(manager.Target, entry.Subject)
	current, managed := state.Installs[key]
	targetDirectory := filepath.Join(manager.SkillRoot, entry.RouterID)
	conflict := "none"
	if _, statErr := os.Stat(targetDirectory); statErr == nil {
		if !managed {
			conflict = "unmanaged-existing-skill"
		} else if actual, digestErr := treeDigest(targetDirectory); digestErr != nil || actual != current.TreeDigest {
			conflict = "managed-skill-modified"
		}
	} else if !os.IsNotExist(statErr) {
		return statErr
	}
	if conflict != "none" {
		manager.printPlan(action, entry, targetDirectory, conflict)
		return fmt.Errorf("Conflictを検出したため変更しません。既存Skillを手動移動するか別の--skill-rootを指定してください")
	}
	if !manager.ExplicitSkillRoot {
		if shadow, err := findShadowConflict(manager.Target, manager.SkillRoot, entry.RouterID); err != nil {
			return err
		} else if shadow != "" {
			conflict = "shadow-existing-skill:" + shadow
			manager.printPlan(action, entry, targetDirectory, conflict)
			return fmt.Errorf("別の探索Scopeに同名Skillがあるため変更しません。既存Skillを手動整理するか明示的な--skill-rootを指定してください")
		}
	}
	precondition, err := targetSnapshot(targetDirectory)
	if err != nil {
		return err
	}
	manager.printPlan(action, entry, targetDirectory, conflict)
	if err := manager.approve(); err != nil {
		return err
	}
	return manager.commitInstall(entry, indexSequence, staging, targetDirectory, newDigest, bindingDigest, precondition, conflict, current, managed, store, state)
}

func (manager *Manager) printPlan(action string, entry PackageEntry, targetDirectory, conflict string) {
	fmt.Fprintf(manager.Out, "変更予定: %s\nSubject: %s\nSource: %s\nVersion: %s\nAtlas Release: %s\nTarget: %s\nTarget Directory: %s\nConflict: %s\nArtifact Digest: %s\nSignature Key: %s\n",
		action, entry.Subject, entry.Source, entry.Version, entry.AtlasRelease, manager.Target, targetDirectory, conflict, entry.Artifact.Digest, entry.Artifact.KeyID)
	manager.printCompletion(entry.Completion)
	manager.printDepth(entry.DepthParity)
	manager.printDefinitiveEval(entry.DefinitiveEval)
	manager.printEvidenceDependency(entry.EvidenceDependency)
}

func (manager *Manager) printCompletion(profile CompletionSemantics) {
	for _, line := range completionWarningLines(profile) {
		fmt.Fprintln(manager.Out, line)
	}
}

func (manager *Manager) printDepth(profile DepthParity) {
	for _, line := range depthWarningLines(profile) {
		fmt.Fprintln(manager.Out, line)
	}
}

func (manager *Manager) printDefinitiveEval(profile *DefinitiveEval) {
	for _, line := range definitiveEvalWarningLines(profile) {
		fmt.Fprintln(manager.Out, line)
	}
}

func (manager *Manager) printEvidenceDependency(profile *EvidenceDependency) {
	for _, line := range evidenceDependencyWarningLines(profile) {
		fmt.Fprintln(manager.Out, line)
	}
}

func (manager *Manager) approve() error {
	if manager.Yes {
		fmt.Fprintln(manager.Out, "承認: --yes")
		return nil
	}
	fmt.Fprint(manager.Out, "実行しますか? [y/N]: ")
	line, err := bufio.NewReader(manager.In).ReadString('\n')
	if err != nil && err != io.EOF {
		return err
	}
	line = strings.TrimSpace(strings.ToLower(line))
	if line != "y" && line != "yes" {
		return ErrApprovalRequired
	}
	return nil
}

func targetSnapshot(path string) (string, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return "absent", nil
	} else if err != nil {
		return "", err
	}
	return treeDigest(path)
}

func (manager *Manager) commitInstall(entry PackageEntry, indexSequence int, staging, targetDirectory, digest, bindingDigest, precondition, conflict string, current InstallRecord, managed bool, store StateStore, state State) error {
	lockPath := filepath.Join(manager.SkillRoot, ".atlas-lock-"+entry.RouterID)
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("同じTargetの別Transactionが進行中です: %w", err)
	}
	lock.Close()
	defer os.Remove(lockPath)
	actualPrecondition, err := targetSnapshot(targetDirectory)
	if err != nil {
		return err
	}
	if actualPrecondition != precondition {
		return fmt.Errorf("承認後にTargetが変更されたためCommitしません: expected=%s actual=%s", precondition, actualPrecondition)
	}
	var backup string
	if _, err := os.Stat(targetDirectory); err == nil {
		if conflict == "unmanaged-existing-skill" {
			backup = filepath.Join(manager.SkillRoot, ".atlas-displaced-"+entry.Subject+"-"+strings.ReplaceAll(nowUTC(), ":", ""))
		} else {
			backup = filepath.Join(manager.SkillRoot, ".atlas-transaction-"+entry.Subject)
			_ = os.RemoveAll(backup)
		}
		if err := os.Rename(targetDirectory, backup); err != nil {
			return fmt.Errorf("既存Skillを安全に退避できません: %w", err)
		}
	}
	if err := os.Rename(staging, targetDirectory); err != nil {
		if backup != "" {
			_ = os.Rename(backup, targetDirectory)
		}
		return fmt.Errorf("Atomic Installに失敗しました: %w", err)
	}
	previous := append([]string(nil), current.PreviousVersions...)
	if managed && current.Version != "" && current.Version != entry.Version {
		previous = append(previous, current.Version)
	}
	displaced := current.DisplacedBackup
	if conflict == "unmanaged-existing-skill" {
		displaced = backup
	}
	record := InstallRecord{
		Subject: entry.Subject, Target: manager.Target, Version: entry.Version,
		AtlasID: entry.AtlasID, AtlasRelease: entry.AtlasRelease,
		TargetDirectory: targetDirectory, ArtifactDigest: entry.Artifact.Digest,
		ReleaseBindingDigest: bindingDigest, TreeDigest: digest, InstalledAt: nowUTC(), PreviousVersions: previous,
		DisplacedBackup: displaced,
	}
	state.Installs[installKey(manager.Target, entry.Subject)] = record
	if state.HighestIndexSequence < indexSequence {
		state.HighestIndexSequence = indexSequence
	}
	if err := store.Save(state); err != nil {
		_ = os.RemoveAll(targetDirectory)
		if backup != "" {
			_ = os.Rename(backup, targetDirectory)
		}
		return fmt.Errorf("State Commitに失敗しInstallをRollbackしました: %w", err)
	}
	if backup != "" && backup != displaced {
		if err := os.RemoveAll(backup); err != nil {
			return fmt.Errorf("Installは完了しましたがTransaction Backup Cleanupに失敗しました: %w", err)
		}
	}
	fmt.Fprintf(manager.Out, "完了: %s %s -> %s\n", entry.Subject, entry.Version, targetDirectory)
	manager.printCompletion(entry.Completion)
	manager.printEvidenceDependency(entry.EvidenceDependency)
	return nil
}

func (manager *Manager) Verify(subject string) error {
	return manager.withStateLock(func() error { return manager.verifyUnlocked(subject) })
}

func (manager *Manager) verifyUnlocked(subject string) error {
	index, _, state, err := manager.indexAndState()
	if err != nil {
		return err
	}
	verified := 0
	for _, record := range state.Installs {
		if record.Target != manager.Target || subject != "" && record.Subject != subject {
			continue
		}
		entry, err := selectPackage(index, record.Subject, record.Version, manager.Target)
		if err != nil {
			return err
		}
		expectedTarget := filepath.Join(manager.SkillRoot, entry.RouterID)
		if filepath.Clean(record.TargetDirectory) != expectedTarget || record.ArtifactDigest != entry.Artifact.Digest {
			return fmt.Errorf("Install Stateが署名済みIndexと一致しません: subject=%s", record.Subject)
		}
		cachedArtifact := filepath.Join(manager.CacheDir, cacheArtifactName(entry))
		if _, err := verifyArtifact(cachedArtifact, entry, manager.TrustStore); err != nil {
			return fmt.Errorf("%sのCache Artifact署名またはDigestを検証できません: %w", record.Subject, err)
		}
		if err := validateInstalledBinding(record.TargetDirectory, entry, record.ReleaseBindingDigest); err != nil {
			return fmt.Errorf("%sの固定Release Bindingを検証できません: %w", record.Subject, err)
		}
		if err := validateInstalledAdapterContract(record.TargetDirectory, manager.Target, entry); err != nil {
			return fmt.Errorf("%sのAdapter Contractを検証できません: %w", record.Subject, err)
		}
		digest, err := treeDigest(record.TargetDirectory)
		if err != nil {
			return fmt.Errorf("%sを検証できません: %w", record.Subject, err)
		}
		if digest != record.TreeDigest {
			return fmt.Errorf("Install Tree Digestが一致しません: subject=%s expected=%s actual=%s", record.Subject, record.TreeDigest, digest)
		}
		fmt.Fprintf(manager.Out, "検証済み: %s %s tree=%s artifact=%s\n", record.Subject, record.Version, digest, record.ArtifactDigest)
		manager.printCompletion(entry.Completion)
		manager.printDepth(entry.DepthParity)
		manager.printDefinitiveEval(entry.DefinitiveEval)
		manager.printEvidenceDependency(entry.EvidenceDependency)
		verified++
	}
	if verified == 0 {
		if subject != "" {
			if _, candidateErr := selectPackage(index, subject, "", manager.Target); candidateErr != nil && strings.Contains(candidateErr.Error(), "導入対象外です") {
				return fmt.Errorf("検証対象は未導入で配布Gapを保持しています: %w", candidateErr)
			}
		}
		return fmt.Errorf("検証対象のInstallがありません")
	}
	return nil
}

func (manager *Manager) Uninstall(subject string) error {
	return manager.withStateLock(func() error { return manager.uninstallUnlocked(subject) })
}

func (manager *Manager) uninstallUnlocked(subject string) error {
	index, store, state, err := manager.indexAndState()
	if err != nil {
		return err
	}
	key := installKey(manager.Target, subject)
	record, ok := state.Installs[key]
	if !ok {
		return fmt.Errorf("管理対象としてInstallされていません: %s", subject)
	}
	entry, err := selectPackage(index, record.Subject, record.Version, manager.Target)
	if err != nil {
		return err
	}
	expectedTarget := filepath.Join(manager.SkillRoot, entry.RouterID)
	if filepath.Clean(record.TargetDirectory) != expectedTarget || record.ArtifactDigest != entry.Artifact.Digest {
		return fmt.Errorf("Install Stateが署名済みIndexと一致しないため削除しません")
	}
	if err := validateInstalledBinding(record.TargetDirectory, entry, record.ReleaseBindingDigest); err != nil {
		return fmt.Errorf("固定Release Bindingが一致しないため削除しません: %w", err)
	}
	if err := validateInstalledAdapterContract(record.TargetDirectory, manager.Target, entry); err != nil {
		return fmt.Errorf("Adapter Contractが一致しないため削除しません: %w", err)
	}
	actual, digestErr := treeDigest(record.TargetDirectory)
	conflict := "none"
	if digestErr != nil || actual != record.TreeDigest {
		conflict = "managed-skill-modified"
		fmt.Fprintf(manager.Out, "変更予定: uninstall\nSubject: %s\nTarget Directory: %s\nConflict: %s\n", subject, record.TargetDirectory, conflict)
		return fmt.Errorf("利用者変更を検出したため削除しません。変更を退避または復元してから再実行してください")
	}
	fmt.Fprintf(manager.Out, "変更予定: uninstall\nSubject: %s\nVersion: %s\nTarget: %s\nTarget Directory: %s\nConflict: %s\nCleanup: install tree, cache, transaction residue\n", subject, record.Version, manager.Target, record.TargetDirectory, conflict)
	if record.DisplacedBackup != "" {
		fmt.Fprintf(manager.Out, "Restore displaced Skill: %s\n", record.DisplacedBackup)
	}
	if err := manager.approve(); err != nil {
		return err
	}
	removed := filepath.Join(manager.SkillRoot, ".atlas-uninstall-"+subject)
	_ = os.RemoveAll(removed)
	if err := os.Rename(record.TargetDirectory, removed); err != nil {
		return err
	}
	if record.DisplacedBackup != "" {
		if err := os.Rename(record.DisplacedBackup, record.TargetDirectory); err != nil {
			_ = os.Rename(removed, record.TargetDirectory)
			return fmt.Errorf("退避した既存Skillを復元できずUninstallをRollbackしました: %w", err)
		}
	}
	delete(state.Installs, key)
	if err := store.Save(state); err != nil {
		if record.DisplacedBackup != "" {
			_ = os.Rename(record.TargetDirectory, record.DisplacedBackup)
		}
		_ = os.Rename(removed, record.TargetDirectory)
		return fmt.Errorf("State Commitに失敗しUninstallをRollbackしました: %w", err)
	}
	if err := os.RemoveAll(removed); err != nil {
		return err
	}
	if err := manager.cleanupSubject(subject); err != nil {
		return err
	}
	fmt.Fprintf(manager.Out, "Uninstall完了: %s。管理対象Artifactと一時ResourceをCleanupしました\n", subject)
	return nil
}

func (manager *Manager) cleanupSubject(subject string) error {
	entries, err := os.ReadDir(manager.CacheDir)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), subject+"@") {
			if err := os.Remove(filepath.Join(manager.CacheDir, entry.Name())); err != nil {
				return err
			}
		}
	}
	for _, root := range []string{manager.SkillRoot, manager.StateRoot} {
		entries, _ := os.ReadDir(root)
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".atlas-staging-"+subject+"-") || strings.HasPrefix(entry.Name(), ".package-work-"+subject+"-") || entry.Name() == ".atlas-transaction-"+subject || entry.Name() == ".atlas-uninstall-"+subject {
				if err := os.RemoveAll(filepath.Join(root, entry.Name())); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (manager *Manager) withStateLock(operation func() error) error {
	if err := manager.normalize(); err != nil {
		return err
	}
	lock, err := acquireStateLock(manager.StateRoot)
	if err != nil {
		return err
	}
	defer releaseStateLock(lock)
	return operation()
}
