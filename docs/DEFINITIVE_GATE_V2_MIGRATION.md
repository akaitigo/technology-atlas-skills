# Core Definitive Gate v2 移行契約

## 現在の意味

`contracts/core.lock.json`と`contracts/core-definitive-v2.lock.json`は、Core正式main `072d7ca77981f51754e824d70c6d4ecd55ea67e5`のDefinitive Gate v2を固定します。履歴として残すCore v1の`complete`は、固定Authority、Coverage Epoch、Required Profile、Evidence Setに対する`bounded-complete`です。Subject全体の将来を含む`subject-definitive`を証明しません。

Core v1では必須Targetの`excluded`と`infeasible`がCompletion Closureを満たせます。したがって、それらを含むReleaseをAgentが`subject-definitive`と表現またはRouteすることを禁止します。例外が0件でも、Core v1 Certificateだけから`subject-definitive`へ昇格しません。

Coverage不足を解消したように見せるため、対象をRouting対象外やScope外へ移すことも禁止します。既存caseとSurfaceは[非後退Baseline](NON_REGRESSION_BASELINE.md)で固定し、未達caseは未達のまま保持します。

## 配布時の保守的解釈

Package Index schema v13は各PackageにCompletion意味論、Depth Parity、Definitive Eval、Evidence Dependency Profile、Core v2 final Profileを署名対象として持ち、Artifact未発行の候補Subjectも`subjects`に残します。既知Subject分母もdigestで束縛し、Depth Referenceや固定Releaseがない候補は偽の参照を作らずmissing／unboundとしてfail closedにします。Authority Review対象Subjectはread-only Review Profileも署名対象にします。Definitive Evalはrouting gap ID、partial、Source Forward failure、bounded replay、独立Agent Forward Evalを分離し、matrix contract pass、bounded replay pass、隔離Fixture Forward Eval passをCompletionや配布可否へ変換しません。

- `scope: bounded`
- `status: epoch-complete`
- `subject_definitive: not-asserted`
- `core_policy_version`と`coverage_epoch`
- `excluded`／`infeasible`のTarget IDと状態
- 安定した警告Codeと、Materializeされる`references/definitive-gate-migration.md`へのMigration経路
- Depth正本commit／digest、全軸状態、`routing_mode=satisfied-only`、導入可否

Installerは署名済みProfileを`references/distribution-completion.json`としてMaterializeし、Routerの`SKILL.md`へ配布境界を追記します。これは元PackageやCompletion Certificateの意味を変更する処理ではなく、現在の配布判断を別Layerで明示するものです。

## Core v2 final契約へのMigration

1. Core v2の確定commit、Completion Schema、Definitive Gate、Migration Guideを`contracts/core.lock.json`と`contracts/core-definitive-v2.lock.json`へ固定する。
2. v1 Certificateを自動継承せず、元Subjectをv2 Gateで再監査する。
3. 各SubjectのDepth Parity Matrixを再評価し、partial／missing軸を残したまま導入対象へ昇格しない。
4. `excluded`／`infeasible`を含むTargetを解消するか、Core v2が定める非Definitive状態のまま保持する。解消のためにBaseline TargetやcaseをScope外化してはならない。
5. `subject-definitive`に合格した場合だけ、新しいAtlas Release、Package Version、Certificate、Index sequence、Adapter Evalを発行する。
6. 旧Releaseは削除・上書きせず、`contracts/legacy-v1.lock.json`とGit履歴から同一bytesを検証可能に保つ。

Core v2 final Profileが固定されても、`subject_definitive: verified`という値だけでは昇格しません。実Subjectに対するCore Definitive Gate合格、全Gap 0、独立したDefinitive Certificateの成立がそろわない入力を生成・受理せず、現在のv1 Releaseは`bounded-complete`のまま保持します。
