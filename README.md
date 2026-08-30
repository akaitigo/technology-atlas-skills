# Technology Atlas Skills

[![verify](https://github.com/akaitigo/technology-atlas-skills/actions/workflows/verify.yml/badge.svg)](https://github.com/akaitigo/technology-atlas-skills/actions/workflows/verify.yml)

固定されたSubject Atlas Releaseを、知識を複製せずAgent Skillへ段階的にRouteする配布基盤です。利用者向け文書とCLIメッセージは日本語、機械識別子は英語を正本とします。

公開正本は[akaitigo/technology-atlas-skills](https://github.com/akaitigo/technology-atlas-skills)の`main`です。GitHub Actionsは固定Action SHAとCore lock commitを使い、秘密情報なし・`contents: read`で公開再現可能なGateを実行します。公開CIはengineering-platformやprivate control-planeをcheckoutせず、ローカル必須Gateの結果、固定platform commit／source digest、`repo.yaml`、report digestを束縛した署名attestationだけをfail closed検証します。

本Repositoryは`reference-atlas-core`の`docs/SKILL_CONTRACT.md`、Mastery Contract v1、Schemaを正本とし、Core commitは`contracts/core.lock.json`に固定します。

## Quick start

```console
make build
./bin/atlas skills list --index index/packages.json --trust-store keys/trusted.json
./bin/atlas skills install --target codex --yes --index index/packages.json --trust-store keys/trusted.json fixture-routing
./bin/atlas skills verify --target codex fixture-routing
./bin/atlas skills rollback --target codex --yes fixture-routing v1.0.0
./bin/atlas skills uninstall --target codex --yes fixture-routing
```

`install`、`update`、`rollback`、`uninstall`は変更予定、Source、Version、Target Directory、Conflictを表示し、対話承認または明示的な`--yes`なしでは変更しません。未管理の既存Skillと利用者変更済みSkillは、`--yes`でも置換・削除しません。

任意の固定Epoch完成Subject Atlasから、既存出力先を上書きせず共通Router Packageを生成・検証できます。Core v1の`complete`はCore v2正式契約の分類に従って`bounded-complete`と表示し、`subject-definitive`とは扱いません。生成・導入には`satisfied`の`DEPTH_PARITY_MATRIX.json`が必要で、partial／missing軸は未実証として保持されます。

```console
./bin/atlas skills generate \
  --atlas /path/to/fixed-subject-atlas \
  --subject subject-id \
  --out /new/path/subject-id-v1
./bin/atlas skills validate \
  --atlas /path/to/fixed-subject-atlas \
  --package /new/path/subject-id-v1
```

生成物はCapability、Lab、Decision、Runbook、Evidenceの識別子、固定`atlas://` URI、SHA-256だけを持ち、Atlas本文を複製しません。詳細は`docs/SUBJECT_SKILL_CONTRACT.md`を参照してください。

## Repository boundaries

- `packages/`はPortable RouterとAdapter差分だけを持ち、Atlasの技術知識を複製しません。
- `index/packages.json`は固定Release ArtifactのDigestと署名をIndexします。
- `evals/`は文言一致でなくRoute、Evidence、Observable Outcomeを評価します。
- `evidence/`はE2E、Security、Supply Chain、Rights、Failure Recovery、Cleanupの再現可能な記録を持ちます。
- `evidence/distribution-boundary/`は固定public commitの署名Index／archiveをrepository外の隔離rootへ実CLIで配布したtransaction証跡を持ちます。Fixture鍵とFixture Subjectを使うため、Production Releaseや実Subject配布の完了証明ではありません。
- `contracts/core.lock.json`は正本CoreのCommitと契約集合を固定し、GitHub公開可否とローカル完成判定を分離します。
- `contracts/depth-parity-references.json`は各SubjectのDepth正本commit、Digest、実証済み／未実証軸、導入判定を固定します。
- `contracts/subject-distribution-denominator.v1.json`はOwner Decision内の既知Subject Router候補7件を固定し、世界全体のSubject分母や完成は主張しません。

## Verification

```console
make verify
make publication-audit
```

Workspace admissionの正本は`repo.yaml`です。`make repo-admission-audit`は承認済みrollout decisionのdigest、repoctl binding、fleet-write／workspace-write／push admission（remote identity一致）、contract validation、Core Evidence Dependency Graphを再検証します。Platform `340e5caf...`とControl Plane `0a95fec...`の暗号署名・DCO・main CI成功はsource checkpointとして固定し、実際のpush可否は対象worktreeがcleanな時点のlive admissionで別途fail-closed判定します。

`make verify-public-ci`はprivate control-planeとengineering-platformを取得しない公開runner向けです。署名付きowner attestationから記録済みplatform exact commit、entrypoint／admission／contract source digest、`repo.yaml` digest、fleet／workspace／push／repo-validate／summary report digestを照合します。この入口はlive owner decision、live `repoctl`、有効なpush権限を再検証したとは主張せず、synthetic approval、private／platform checkout、GitHub Secretによる権限代替を禁止します。署名、各digest、`repo.yaml`、操作集合、push checkpoint、checkout非再導入はnegative fixtureでも拒否します。ローカルの`make verify`と`make repo-admission-audit`はlive `repoctl`必須のままです。

Core契約監査を含む完全な再生成は`./scripts/release-fixture.sh`で行います。`make publication-audit`はDCO、Completion Certificate、追跡ファイル限定の公開情報、配布archiveのDigest／sizeを検証します。自己監査は`docs/SELF_AUDIT.md`、Repository証明書は`evidence/repository-completion-certificate.json`、Core準拠Subject証明書は`fixtures/fixture-router-atlas/evidence/completion-certificate.json`です。GitHub公開状態はローカル完成判定と分離します。

`make distribution-boundary-audit`は固定commit `937f6031cd147ee11024d44351ceaaf16e0066ef`の署名Indexとtracked archiveについて、4 Adapterの実CLI install／verify／rollback／update／offline rollback／uninstall証跡とCore Evidence Dependency Graphを検証します。GitHub Release fetch、Vendor Agent runtime、実Subject package lifecycleは`not-run`としてClosure Planに残ります。

Core Definitive Gate v2はCore main `072d7ca77981f51754e824d70c6d4ecd55ea67e5`へ固定しています。旧v1 Package／Certificateは`bounded-complete`履歴としてbyte検証し、v2へ自動昇格しません。移行条件は[`docs/DEFINITIVE_GATE_V2_MIGRATION.md`](docs/DEFINITIVE_GATE_V2_MIGRATION.md)を参照してください。

Coverage不足はRouting対象外やScope外にして回避せず、[非後退Baseline Gate](docs/NON_REGRESSION_BASELINE.md)が既存case、Outcome／Surface、Failure Fixture、Required Profileを保持します。

Frontend Behaviorの固定Depth Referenceは18軸中1 satisfied／17 partialで`incomplete`です。`list`では可視ですが、`subject-definitive`としてRouteせず、導入対象にもなりません。判定契約は[Depth Parity配布判定](docs/DEPTH_PARITY.md)を参照してください。

既知Subject候補7件のうち4件は固定ReleaseとDepth Referenceが未束縛です。CLIはこれらを0/18、0/112、Forward Eval `not-run`、Evidence Dependency `missing-graph-fail-closed`として4 Adapterすべてで表示し、個別導入と`install --all`でFilesystem変更前にfail closedにします。

Argocdはsource commit `9a92d451641c72671322690cbc6548afbab16a0d`の署名・DCO・同一SHA CIと主要Artifact digestを固定checkpointとして参照します。ただしRelease Artifactは未発行、Depthは1 satisfied／15 partial／2 missing、Routingは111/112で1 gap、48 partialです。既存Forward Evalのrouter digestは現routerと一致せず、Evidence Dependency Graphのrequired inputにもrouter scriptがないため`stale-fail-closed`です。固定checkpointをRelease、独立Agent Forward Eval、Completion、導入推奨へ昇格しません。

RabbitMQはsource commit `9c7a9a3a504e68c15554276565e5913a028bd99a`の署名・DCO・同一SHA CIと主要Artifact digestを固定checkpointとして参照します。Release Artifactは未発行、Depthは1 satisfied／14 partial／3 missing、Routingは20/112で92 gapです。Source Forward Evalの4/10 failureを保持し、配布側の独立Forward Evalは`not-run`、router scriptをrequired inputに含まないEvidence Dependency Graphは`stale-fail-closed`です。固定checkpointをRelease、Completion、導入推奨へ昇格しません。

FE Authority review packet／Portal exportは80 packet・human decision 0のread-only比較資料として接続しています。Skillはpacket比較、一次資料deep-link、machine proposal提示だけを行い、Decision代行、reviewer自動設定、human-reviewed昇格、stale candidateによる自動relockを行いません。詳細は[Authority Review Routing契約](docs/AUTHORITY_REVIEW_ROUTING.md)を参照してください。

FE Definitive Evalは8 Outcome × 14 Surfaceの112/112 contract passですが、実Route 110、routing gap 2、全112 cell partial、独立Agent Forward Eval未実施です。`112/112`をSkill完成、Coverage完成、配布判定として扱いません。共通Subject template、CLI、Index、Evalの分離規則は[Definitive Eval Routing契約](docs/DEFINITIVE_EVAL_ROUTING.md)を参照してください。

固定FE commitのRouter HarnessはEphemeral snapshotで再実行可能で、19/19 Router case、8/8 Core Skill category、112-cell contract、5/5境界を再観測しています。このbounded replayは独立Agent Forward Evalではなく、2 routing gap、112 partial、human decision 0、stale relock停止、Completion effectなしを保持します。

Evidence Dependency GraphはCore main commit `072d7ca77981f51754e824d70c6d4ecd55ea67e5`へ固定しています。Source／Harness／Runtime／Profile変更後はSubject固有rerun resourceによる実再実行とCore gateを要求し、staleまたはmissing rerun targetではCompletion回答と推奨回答をfail closedにします。Certificateは契約監査合格、Argocdのstale graph、他Subjectのmissing graphを分離し、`install --all`も未発行SubjectのGapを表示します。機械可読参照、禁止操作、Adapter共通境界は[Evidence Dependency Routing契約](docs/EVIDENCE_DEPENDENCY_ROUTING.md)を参照してください。

SKILL.md、CLI、Docs、Metadataは[編集方針](docs/EDITORIAL_POLICY.md)に従い、能力、条件、制約、Eval結果、導入・更新・削除手順を事実ベースで記載します。
