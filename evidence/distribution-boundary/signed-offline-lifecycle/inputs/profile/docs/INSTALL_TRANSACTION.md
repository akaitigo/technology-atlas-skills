# Install Transaction Contract

## 目的

`atlas skills list/install/update/verify/rollback/uninstall`の実装契約です。利用者向け文言は日本語、IDとSchema Keyは英語を正本とします。

一つのSubjectは一つのRouter Skillとして導入します。Install対象は固定`atlas_release`、署名済みIndex、署名/Digest検証済みArtifact、Adapter、Target Directory、管理Tree Digestを一つの状態として扱います。

## Command

| Command | 契約 |
|---|---|
| `atlas skills list` | 署名済みIndexからSubject、Version、Atlas Release、Target、Support、Completion、Subject Definitive、警告、Install状態、Conflict、Sourceを表示する |
| `atlas skills install <subject>` | 一つのRouterを検証、Plan表示、承認後にAtomic Installする |
| `atlas skills install --all` | 対応Targetの各配布Packageを決定論的順序で導入し、各Subjectを独立Atomic Transactionにする。Artifact未発行SubjectはGapを表示して保持する |
| `atlas skills install --target <adapter> <subject>` | `codex`、`claude-code`、`cursor`、`generic-agent-skills`を明示選択する |
| `atlas skills update` | 管理StateにあるSubjectだけを最新の署名済みVersionへ更新する |
| `atlas skills verify [subject]` | 署名済みIndex、Cache Artifact署名、Release Binding、Installed Tree Digestを非破壊で再検証する |
| `atlas skills rollback <subject> <version>` | 指定Versionを現在のTrust Policyで再検証し、通常Installと同じ手順で戻す |
| `atlas skills uninstall <subject>` | 管理TreeのDigest一致を確認し、承認後に削除とSubject Cache Cleanupを行う |

`--all`は複数Subject全体を一つのFilesystem Transactionにはしません。途中失敗時は完了済みSubjectをStateへ正確に残し、未開始Subjectへ進みません。曖昧な全件成功を表示しない契約です。

## State Record

`state.json`はTargetとSubjectの組ごとに次を保持します。

- `atlas_id`、`atlas_release`、Package Version、Subject、Adapter
- Canonical Target Directory
- Artifact Digest、Release Binding Digest、Installed Tree Digest
- 受理済みの最大Index Sequence
- Install時刻と以前のVersion

Stateは同じDirectoryのTemporary Fileへ`fsync`後、Atomic Renameで更新します。Credential、署名Private Key、Environment Secretは保存しません。

## Preflight

Target変更前に次を完了します。

1. IndexのEd25519署名をTrust Storeで検証する。
2. Subject、Version、Adapterを完全一致で解決する。
3. ArtifactのSize、SHA-256 Digest、Ed25519署名を検証する。
4. Offline時は検証済みCacheだけを使い、SourceやNetworkへFallbackしない。
5. ArchiveのAbsolute Path、`..`、Symlink、Hardlink、Device、File数/Size上限違反を拒否する。
6. `skill.package.yaml`とIndexの`atlas_id`、`atlas_release`、`router.id`、Adapterを照合する。
7. Completion Certificate、Authority Lock、Evidence Set、Skill Eval、Capability／Lab／Decision／Runbook／Evidence IndexのDigestを`release.binding.json`とIndex間で照合する。
8. IndexのCore v2 final ProfileとCompletion Profileを検証し、Core v1 Releaseは`bounded-complete`かつ`subject_definitive: not-asserted`として警告する。
9. Portable Coreへ選択Adapterと署名済みCompletion ProfileだけをOverlayし、最終Tree Digestを計算する。元ArtifactとCertificateは変更しない。

Package内`scripts/`は導入時に実行しません。

## PlanとApproval

CLIはCommit前に次を表示します。

- Operation、Subject、Source、Package Version、Atlas Release
- Target Adapter、Target Directory
- Conflict class
- Artifact Digest、Signature Key ID
- `bounded-complete`、Subject Definitive状態、Core Definitive Gate状態、警告Code、Migration経路

Interactive実行は`y`/`yes`だけを承認として扱います。`--yes`は表示済みPlanの非対話承認であり、署名、Digest、Conflict検査を省略しません。

## Conflict Policy

| Class | Result |
|---|---|
| `none` | 承認後に続行 |
| `unmanaged-existing-skill` | Abort。既存Skillを保持し、手動移動または別`--skill-root`を案内 |
| `managed-skill-modified` | Abort。利用者変更を保持し、手動退避または管理Digestへの復元を案内 |
| `shadow-existing-skill` | 既定探索Scopeの同名Skillを表示してAbort。明示rootまたは手動整理を案内 |

`--yes`でConflictを解除しません。同名、同内容、古いVersionという推測でInstaller所有にしません。Uninstallでも利用者変更を検出したTreeは削除しません。

## Atomic Commit

1. 全Subjectで共有するState File Lockを取得し、異なるSubject同士のlast-writer-winsを防ぐ。
2. Target Rootと同じFilesystemにSubject所有の`.atlas-staging-<subject>-*`を作る。
3. Targetごとの`.atlas-lock-<router-id>`を`O_EXCL`で取得する。
4. Plan時のTarget SnapshotをCommit直前に再計算し、承認後変更があればAbortする。
5. 既存の管理Treeを同一FilesystemのTransaction BackupへRenameする。
6. StagingをTargetへAtomic Renameする。
7. StateをAtomic Commitする。
8. State Commit失敗時は新Treeを除去しTransaction BackupをTargetへ戻す。
9. 成功後にTransaction Backup、Staging、LockをCleanupする。

State Commit故障注入Testは、旧Treeが復元され新Treeが残らないObservable Outcomeを検査します。Process停止をまたぐ汎用Journal Recoveryを成功済み機能として主張しません。残存する`.atlas-*`はUninstall Cleanup対象であり、自動で利用者Fileと推測統合しません。

## UpdateとRollback

Updateは管理StateのSubjectだけを対象にし、現在Versionと最新Versionが同じ場合は変更しません。RollbackはIndex内の指定Versionを再解決し、Offlineでも署名とDigestを再検証します。Cache不足、改ざん、未知鍵の場合はTargetを変更しません。

`install`、`update`、`verify`はCompletion、Subject Definitive、安定警告Code、Migration経路を表示します。`rollback`で旧Packageを再現する場合も警告を消さず、旧Package bytesとCertificateの意味は`contracts/legacy-v1.lock.json`で保持します。

## Verify

VerifyはState Lock内で署名済みIndexとAnti-rollback Sequence、Cache ArtifactのSize／Digest／署名、導入済みRelease Binding、現在Tree Digestを再検証します。MismatchはFailし、自動修復しません。

## UninstallとCleanup

Uninstallは次を満たす管理Treeだけを削除します。

- StateにTarget/Subjectの所有Recordがある。
- 現Tree DigestがExpected Digestと一致する。
- 利用者が表示Planを承認した。

Commit時は管理Treeを同一Filesystemへ一時退避し、State Commit失敗時に復元します。成功後、管理Tree、Subject Cache、Staging、Package Work、Transaction Backup、Lockを除去します。Target RootやState Rootそのもの、他Skill、Credential、利用者Fileは削除しません。

## Offline Cache

Cache File名はSubject、Version、完全なArtifact Digestから作ります。Cache HitでもSize、Digest、署名を毎回検証します。Poisoned CacheはOfflineではFail Closed、Onlineでは隔離試験用Cacheだけを再取得します。Uninstallは対象Subject所有のCacheだけをCleanupします。

## Evidence

合成Fixtureは次をE2Eで実証します。

- 4 AdapterのInstall、Verify、Route、Offline Rollback、Uninstall
- `install --all`のSubject解決
- Foreign Skillと未承認Installを変更しない
- 改ざんOffline Cacheを拒否する
- State Commit失敗時に直前Treeへ戻す
- Uninstall後に管理Tree、Cache File、一時Resourceを残さない
- Core Claim/Evidence/Skill Eval/Provenance/Certificate Gateを通す

Evidenceは`source_digest`をAuthority Lock、`harness_path`と`harness_digest`を実Harness、`artifact.uri`とDigest/SizeをRepository内Artifactへ束縛します。

加えて`signed-offline-lifecycle-001`は、既にpublic branchへ到達した署名commitのIndex／archiveを固定し、repository外の一時rootで4 AdapterのCLI processを実行します。Install、Verify、online Rollback、Update、Offline Rollback、改ざんCache拒否後のTree保持、Uninstall、Subject Cache／Transaction残渣CleanupをAdapter別reportへ記録し、Source／Harness／Runtime／Profileの4 input kindとCore Evidence Dependency Graphへ束縛します。

この証跡の鍵は`fixture-e2e-only`で、GitHub Release取得、Vendor Agent実行、実Subject Package配布は未実施です。したがってoperation boundaryの実装確認だけを閉じ、Production distribution、Subject completion、`subject-definitive`には効果を持ちません。残件は同bundleのClosure Planで`not-run`のまま保持します。
