# 自己監査

## 判定

`technology-atlas-skills`の基盤Gate Certificateは`local-complete`です。Subject配布はArgocd、FE、RabbitMQ、未束縛4候補のGapが残るためincompleteであり、全Subject配布完了を意味しません。Core Definitive Gate v2の正式main契約は固定済みですが、配布対象であるCore v1 Subject Certificateの意味は固定Epochに対する`bounded-complete`であり、`subject-definitive`を主張しません。GitHub公開、Remote作成、Organization Policyはローカル完成Gateへ混在させません。

## 合格Gate

- 共通契約: 一Subject一Router、日本語正本・英語識別子、知識非複製、固定Release Route。
- 生成: 任意の完成SubjectからCapability、Lab、Decision、Runbook、Evidence Indexを非破壊生成し、標準Skill validatorを通す。
- 互換: Codex、Claude Code、Cursor、generic Agent SkillsへPortable CoreとAdapter差分をMaterializeする。
- 導入: `list/install --all/install --target/update/verify/rollback/uninstall`、Plan、承認、Conflict、Atomic Rename、State Lock、Rollback、Offline Cache。`install --all`でもArtifact未発行SubjectのDepth／routing／Forward Eval／Evidence Dependency Gapを表示する。
- Supply Chain: Ed25519 Index／Artifact署名、SHA-256、Key lifecycle、Index anti-rollback、Completion Certificate／Route Index Binding。
- Eval: 署名Packageを4 Adapterへ実Materializeし、Router scriptとCanonical Record Digestを実行検証する12 Case／8 Category。
- Publication: LICENSE、NOTICE、SBOM、third-party manifest、provenance、秘密／内部Pathを含まないEvidence。
- 回復とCleanup: State Commit故障注入、改ざんCache拒否、未承認・管理外Skill保持、Subject所有ResourceだけのUninstall Cleanup。
- Completion意味論: Index、全CLI出力、全Adapter Routerで`bounded-complete`と`subject-definitive`を分離し、Core v2 final Profile、Core v1履歴警告、Migrationを付ける。
- 非後退: Skill、Eval case、Outcome／Surface、Failure Fixture、Required ProfileをBaselineに固定し、Coverage不足のScope外化、case集約、skip、optional化、閾値緩和を拒否する。
- Depth Parity: 固定参照のある全Package／候補SubjectのMatrixと既知Subject分母を署名し、Frontend Behaviorの1/18 satisfied・17 partial、Argocdの1 satisfied・15 partial・2 missing、RabbitMQの1 satisfied・14 partial・3 missingを保持する。固定Depth Referenceがない4候補は偽のcommit／digestを作らず0/18、source release unbound、導入拒否として4 Adapter Evalへ接続する。
- Authority Review: FE commitのPortal exportと80 packetを署名参照し、human decision 0、read-only proposal-only、Decision／reviewer設定／昇格／自動relock拒否をEvalへ接続する。
- Definitive Eval: FE commitの8×14 matrixをdigest固定し、112/112 contract passと110 route／2 gap／112 partial／Forward Eval未実施を分離する。Argocd固定checkpointの112/112、111 route／1 gap／48 partial、RabbitMQ固定checkpointの20/112、20 route／92 gap、Source Forward 4 failureも固定し、staleまたは失敗したForward bindingを独立Evalへ昇格しない。固定commit Router replayの再現Evidenceも独立Agent EvalやCompletionへ昇格させない。
- Independent Forward provenance: 隔離Fixtureのexternal oracleがbefore／after run時刻を秒精度UTCで明示記録し、Evidence Graphのobserved／generated／started／completed時刻をそのreportへ束縛する。filesystem mtime変更後の再materializeが同一bytesになる決定性testを保持する。
- Evidence Dependency: Core main commitをdigest固定し、4 input kind変更後の実再実行、required Evidence set、Proof/Closure構造、Completion／推奨回答のfail-closedをIndex、Router、全Adapter、Evalへ接続する。Certificateは署名済みIndex sequenceとcurrent／missing／stale件数を独立bindingし、契約合格とSubject graph合格を分離する。
- Fixture Subject Graph: `fixture-router-atlas` v1.0の実E2E/Core runを26 output、4 input kind、6 Scenario Proof、Closure Planへ束縛し、署名Indexではcurrent 1／stale 2／missing 6を保持する。ArgocdとRabbitMQのstale、旧v0.9、FE、未束縛Subject 4件のmissing状態、全Completion／推奨fail-closedを維持する。
- Distribution transaction: 固定public commit `937f603...`の署名Index／archiveをrepository外rootへ配置し、4 Adapterの実CLI install／verify／rollback／update／offline rollback／uninstallをAdapter別Evidenceへ束縛する。改ざんCacheを拒否して直前Treeを保持し、管理Tree、Subject Cache、Subject transaction残渣をCleanupする。Fixture鍵、GitHub Release未取得、Vendor runtime未実施、実Subject package未配布をClosure Planに残し、配布完了やSubject完成へ昇格しない。
- Repository admission: `repo.yaml`と承認済みrollout decision commit／digest、engineering-platform exact commitをrepoctlの実行結果へ結ぶ。sibling checkoutのbranch状態に依存せず、ローカルGit objectから一時git snapshotを作り、fleet-writeの既存Repository拒否、workspace-write／push（remote identity一致）許可、contract validationと専用Evidence Dependency Graphを実再検証する。Platform `340e5caf...`／Control Plane `0a95fec...`の全Gate済み暗号署名・DCO・main CI runをsource checkpointへ固定し、対象worktreeのclean条件はpush直前のlive admissionへ残す。一時snapshotは追跡成果物へ含めず、admission passをSubject Completionや新規public publication許可へ昇格しない。
- Public CI authority boundary: engineering-platform／private control-planeをcheckoutせず、ローカルowner decision結果、platform exact commit／source digest、`repo.yaml` digest、local-live report digestの署名attestationだけを検証する。attestationはpublic validator、workflow、trusted signer set自身のpath／digest、固定操作集合、source authority checkpointも固定し、signer追加、validator緩和、workflow bypass、push操作削除を拒否する。live owner decisionとlive `repoctl repo validate`はローカル必須Gateとして保持し、synthetic approval、private／platform checkout、GitHub Secretを代替にしない。
- DCO range: Pull Requestはbase..head、pushはbefore..shaだけを監査し、zero-beforeは`origin/main`とのmerge-base、初回で参照がなければhead単独へfail closedに限定する。`workflow_dispatch`はfetch済み`origin/main`とのmerge-baseを使い、feature／main同一HEADを検証し、default ref欠如とmerge-baseなしを拒否する。過去履歴のDCO欠如を新規rangeへ誤帰属せず、境界不正とrange内欠如をself-testで拒否する。

## 意図的な非主張

- Fixture鍵は合成E2E専用でありProduction Trust Rootではない。実公開時は外部管理鍵と別Indexを使う。
- `signed-offline-lifecycle-001`のpassは実CLI operation boundaryの証拠であり、GitHub Release fetch、Production署名鍵、Vendor Agent runtime、実Subject package lifecycleの代替ではない。
- Adapter Evalは`deterministic-materialized-router-v1`であり、Vendor LLM、Cloud Session、Enterprise Registryを起動した認証済みRuntime Testではない。
- 電源断をまたぐDurable Journal Recoveryは完成Claimに含めない。証明対象は通常Error PathとState Commit故障注入である。
- GitHub公開はローカル完成と分離し、Remote不在や外部権限不足でCompletion Certificateを失効させない。
- 公開CIの署名attestation合格は、private control-planeのlive owner decision再検証、追加の変更権限、Subject Completionのいずれも意味しない。
- Core v1の`complete`から`subject-definitive`を推論しない。Core v2 final Profileだけからも昇格せず、実Subject Gate、Gap 0、Definitive Certificateがそろうまで生成・受理しない。
- 未達のCoverage・Eval caseは削除やScope外化で合格へ変換せず、未完了・boundedの根拠として残す。
- Frontend Behavior Depth Referenceは`incomplete`であり、partial 17軸を実証済み能力または導入対象として扱わない。
- Authority review packet 80件とmachine proposalは人のDecisionではなく、human decisionは0件のままです。
- 現行SubjectのEvidence Dependency graphはArgocdをstale、他の未合格Subjectを未評価または欠落として保持し、Completion回答と推奨回答をfail closedにする。Index／Artifact署名合格をEvidence Dependency gate合格へ読み替えない。
- 既知Subject候補7件は現在のOwner Decisionに基づく限定分母であり、世界全体のSubject集合、全Repository、配布完了を意味しない。除外したcontrol-plane／Interoperability役割をCoverage外へ隠したとは扱わず、別役割として契約に列挙する。

## 再現

```console
make verify
./scripts/repository-certificate.sh
git status --short --branch
git log -1 --format=full
```

Repository Completion Certificateは`evidence/repository-completion-certificate.json`、Core準拠のSubject Completion Certificateは`fixtures/fixture-router-atlas/evidence/completion-certificate.json`です。

Repository Certificateのsource commitは`contracts/repository-release.lock.json`、履歴として保持するCore v1 Subject Certificateのsource commitは`contracts/release.lock.json`へ分離し、後者のbytesを更新しません。
