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

Package Index schema v6は各PackageとArtifact未発行Subjectに`evidence_dependency` profileを必須化します。Installerは署名検証後、Codex、Claude Code、Cursor、generic Agent Skillsの全Targetへ`references/evidence-dependency.json`をMaterializeし、`SKILL.md`へ同じ境界を追記します。新規生成PackageはTarget非依存の`references/evidence-dependency-contract.json`を含みます。

旧Core v1 PackageとCompletion Certificateのbytesおよび当時の意味は変更しません。現行IndexのOverlayが追加の警告とMigration routeを提供します。
