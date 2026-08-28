# Security Model

## Scope

固定Subject Atlas ReleaseのRouter SkillをCodex、Claude Code、Cursor、`generic-agent-skills`へ配布する際のSecurity、Supply Chain、権利、回復境界を定めます。Skillは技術知識を複製せず、`skill.package.yaml`で固定したCapability、Lab、Decision、Runbook、EvidenceへRouteします。

保護対象は利用者の既存Skill、Agent設定、Credential、Package/Cacheの完全性、Atlas Releaseとの対応、第三者素材の権利です。

## Trust Boundaries

| Boundary | Trust | Untrusted |
|---|---|---|
| Core | `contracts/core.lock.json`の固定commitとSchema | Mutable branch名だけの主張 |
| Index | Trust Storeで検証したEd25519署名、Sequence、Expiry | Network応答、mtime、File名、古い正規署名Index |
| Artifact | 署名済みIndexが束縛するDigest、Artifact署名 | Archive内Path、自己申告Version、Script |
| Cache | 利用時に再検証したContent | Cacheに存在する事実 |
| Target | StateのTarget DirectoryとExpected Tree Digest | 同名SkillをInstaller所有とする推測 |
| Adapter | 明示宣言された探索Path、UI/Tool/Sandbox差分 | Agent間の暗黙互換性 |

TLSだけをAuthenticity根拠にしません。Index署名、Artifact署名、SHA-256 Digestのいずれかが一致しなければTargetへ触れる前に拒否します。

## Security Invariants

### Fixed identity

- `atlas_id`、`atlas_release`、`router.id`、AdapterをIndexとPackage Manifest間で完全一致させる。
- Completion Certificate、Authority Lock、Evidence Set、Skill Eval、5 Route IndexのDigestを署名済みIndex、`release.binding.json`、導入Treeの三者で一致させる。
- Mutable `latest`やDefault BranchをPackageの技術的主張へ解決しない。
- Skill Versionだけを変えて参照Atlas Releaseの主張を書き換えない。

### No silent overwrite

- Stateにない既存Router Directoryは`unmanaged-existing-skill`として拒否する。
- StateにあるTreeでもExpected Digestと異なれば`managed-skill-modified`として拒否する。
- `--yes`はConflict解除Optionではない。
- Update/Uninstallが変更できるのは、Installerが管理し現在Digestも一致するTreeだけである。
- Target Snapshotを承認後かつCommit直前に再計算し、変化していればAbortする。

### Authenticity and archive safety

- IndexとArtifactはEd25519、Artifact contentはSHA-256で検証する。
- Trust Keyの用途、有効期間、失効状態を検証し、Stateが記録した最大Index Sequenceより古いIndexを拒否する。
- Offline Cache Hitでも検証を繰り返し、Networkへ暗黙Fallbackしない。
- Absolute Path、`..`、Symlink、Hardlink、Device、File数/単一File/総Size上限違反を拒否する。
- Package内ScriptをInstall Hookとして自動実行しない。

### Approval

Commit前にOperation、Source、Version、Atlas Release、Adapter、Target Directory、Conflict、Artifact Digest、Key IDを表示します。Interactive実行は明示承認が必要です。`--yes`でも全検証とPlan表示を行います。

### Atomicity and recovery

- Staging、Transaction Backup、Targetを同一Filesystemへ置く。
- 全Subjectで共有するState File LockとTarget lockを取得し、Precondition再確認後にAtomic Renameする。
- StateはTemporary Fileへ書き`fsync`後にAtomic Renameする。
- State Commit失敗時は新Treeを除去し旧Treeを復元する。
- 失敗時Cleanupは当該Transactionの`.atlas-*`だけを対象にし、利用者Fileを推測削除しない。

本Releaseが証明するFailure Recoveryは、State Commit故障注入と通常Error Pathです。電源断後の汎用Durable Journal Recoveryは完成済みClaimに含めません。

### Rollback and cache

- Rollbackは指定Versionを署名済みIndexから再解決し、現在のTrust Policyで再検証する。
- Cache Keyへ完全なArtifact Digestを含め、Partial Fileは有効CacheへRenameする前に検証する。
- Poisoned Offline Cacheは削除やNetwork利用へ勝手に切り替えずFail Closedにする。

### Cleanup

- Uninstallは管理Tree Digest一致と承認を必須にする。
- 管理Tree、対象Subjectが所有するCache、Staging、Package Work、Transaction Backup、Lockを除去する。他Subjectの進行中Transactionは対象にしない。
- 他Skill、Target Root、Credential、利用者変更済みTreeは削除しない。
- Cleanup失敗は成功扱いにせず残存PathをErrorとして返す。

## Adapter Security

Portable CoreはAgent固有Tool名、Install Path、Permission意味論を持ちません。Adapterは探索Path、UI Metadata、Invocation、Tool Mapping、Sandbox差分だけを持ちます。AdapterはHostやClientのSandbox/Permissionを付与・迂回できません。

Compatibility Matrixの`support_level`と`verification.required_checks`を配布時の差分正本とし、未知ClientではRead-only Routeへ縮退します。

## Rights and Publication

独自Code/DocumentはApache-2.0です。`LICENSE`、`NOTICE`、SPDX 2.3 SBOM、Core Schema準拠の`third_party/manifest.yaml`、Artifact Digestを持つ`provenance.yaml`をRelease Gateにします。

`metadata-only`、`link-only`、`review-required`のAuthority本文やAssetをBundleへ複製しません。権利不明素材、秘密、個人情報、内部URL、実資格情報を含むReleaseは拒否します。Agent製品名は互換Adapter識別のためだけに用い、提携や保証を主張しません。

## Security Task Boundary

Fixture Security Taskは防御、検証、教育用の`fixture://local-ephemeral/`だけを対象にし、外部Network Actionを0件に保ちます。第三者Targetや所有権不明Targetへの能動試験は、非公開条件でも許可しません。

## Evidence

Release Evidenceは次を含みます。

- Index/Artifact署名とDigest、改ざんCache拒否
- Foreign Skill、未承認Install、承認後Target変更の拒否
- State Commit失敗からの直前Tree復元
- 4 AdapterのInstall/Verify/Route/Uninstall
- Semantic Eval 12 CaseとCore必須8 Category
- License、NOTICE、SBOM、Third-party、Provenance、Certificate
- Uninstall後の管理Tree、Cache、一時Resource Cleanup

EvidenceはCoreの`evidence.schema.json`に従い、Authority Lock、Harness実体、Claim専用Observation ArtifactへDigestで束縛します。Compatibility、Supply Chain、Failure Recovery、Rights、Cleanupは共通Logの自己申告ではなく、それぞれ必要Markerを検査して独立Artifactへ固定します。Claim/Evidenceに接続しない孤立RecordはCore Auditで拒否します。

## Incident Response

悪性Artifact、鍵侵害、権利誤りを検出した場合は該当Index/Key/Artifactを配布対象から外し、新規InstallとUpdateをFail Closedにします。既存Installは`verify`で対象、Version、Target、Digestを特定し、利用者承認のもとRollbackまたはUninstallします。自動削除は行いません。
