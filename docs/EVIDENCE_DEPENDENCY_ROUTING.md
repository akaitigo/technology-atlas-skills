# Evidence Dependency Routing

## 正本

Evidence Dependency Graph契約は`akaitigo/reference-atlas-core` main commit `072d7ca77981f51754e824d70c6d4ecd55ea67e5`を正本とします。固定PathとSHA-256は`contracts/evidence-dependency-references.json`に記録します。

共通Router Skillは知識やEvidenceを複製せず、`source`、`harness`、`runtime`、`profile`のいずれかが変わった場合に、Subject固有の実再実行手順へRouteします。再実行後に次を実行します。

```text
atlas audit <subject-atlas-directory> --gate evidence-dependency
```

## Fail closed

graphが`stale`、required rerun targetがmissing、実行Proofがない、現在の入力digestへ結ばれていない、またはCore gateが未合格の場合、RouterとCLIはCompletion回答および導入推奨回答を`fail-closed`と表示します。これはPackage自体の署名検証や既存の導入可否判定を代替しません。

次の操作は行いません。

- 実再実行を伴わないdigestの書換え
- Evidenceを`required_outputs`またはCoreが発見するrequired setの外へ移すこと
- Scenario ProofのID、denominator、row、Target、Variant、Source bindingを減らすこと
- Scenario Closure Planのrow、順序、risk、tranche、policyを縮小または緩和すること

## 配布先

Package Index schema v13は各PackageとArtifact未発行Subjectに`evidence_dependency` profileとCore v2 final Profileを必須化します。Installerは署名検証後、Codex、Claude Code、Cursor、generic Agent Skillsの全Targetへ`references/evidence-dependency.json`、`references/evidence-dependency-rerun.json`、`references/core-definitive-v2.json`をMaterializeし、`SKILL.md`へ同じ境界を追記します。新規生成PackageはTarget非依存の`references/evidence-dependency-contract.json`を含みます。各AdapterのCompatibilityは`fail-closed-and-route-actual-rerun`を署名対象にします。

独立Agent Fixture Evalは専用bundleのCore Evidence Dependency Graphが`current`であることを要求します。ただしbundle単位のcurrentをSubject全体のgraphとして扱いません。`fixture-router-atlas` v1.0は別途、実E2EとCore監査から生成した26 outputのSubject Graphを署名Indexへ束縛します。旧v0.9とFE Subjectのmissing graphは履歴・Gapとして残し、v1.0もbounded Completionと未評価112-cellを理由にCompletion／推奨回答をfail closedのまま維持します。

Argocd固定checkpointはgraph自体をcurrentとするSource側の記録を持ちますが、現在のrouter scriptがHarness required inputsに含まれず、記録済みForward Evalも旧router digestへ結ばれています。Skills側はこの差を`stale-fail-closed`として保持し、Subject側でrouterをrequired inputへ加えて実Harness、実Evidence、Core gateを再実行する手順へRouteします。digestだけの更新はClosureになりません。

RabbitMQ固定checkpointもgraph自体をcurrentとするSource側の記録を持ちますが、実Router scriptがHarness required inputsにありません。さらにSource Forward Evalは6/10 passで4 failureを保持します。Skills側はgraphを`stale-fail-closed`、配布Forwardを`not-run`として保持し、Subject側の実再実行へRouteします。

FE Subjectのrerun routeはSkills側のbounded replay監査を先に実行します。ただしこの成功はCore Subject graphの代替ではなく、最終Core gateがmissingの間はCompletion／推奨回答をfail closedのまま維持します。

`install --all`はArtifactがあるSubjectだけを導入しますが、Artifact未発行Subjectを黙って除外しません。Depth、routing gap、Forward Eval、Evidence Dependency、Completion／推奨回答、rerun resourceを`導入対象外保持`として表示します。

rerun resourceのcommandは実行権限を付与しません。全Adapterで`authorization=host-and-user-approval-required`を保持し、Host Sandbox、利用者承認、対象Scopeのいずれかを満たせなければ実行せずfail closedにします。

Repository rollout admissionは`repo.yaml`、repoctl実装binding、Host runtime、owner decision digestを4 input kindとして`evidence/admission/technology-atlas-skills-rollout/`へ分離します。`make repo-admission-audit`はfleet-write、workspace-write、contract validationを実再実行し、Core Evidence Dependency Gateを通します。この合格はRepository変更のadmissionだけを表し、Subject Completion、配布可否、公開許可を追加しません。

Repository Completion Certificateは署名済みPackage Indexのschema／sequence、Profile総数、`current-gate-passed`数、missing／stale fail-closed数、Core正式main commitを独立した`evidence_dependency` bindingとして保持します。契約監査の合格をSubject graph合格として表現しません。

独立Forward Evalのrun時刻はexternal oracleがbefore／after reportへ明示記録した秒精度UTCを使います。Evidence Graph generatorはfilesystem mtimeを時刻源にせず、mtimeだけを変更した二回の再materializeが同一になることをGateで検証します。

旧Core v1 PackageとCompletion Certificateのbytesおよび当時の意味は変更しません。現行IndexのOverlayが追加の警告とMigration routeを提供します。
