# Depth Parity配布判定

## 契約

Package Index schema v13は、配布PackageとArtifact未発行の候補Subjectの両方に`depth_parity`を必須とします。固定Depth Referenceがある場合は正本Repository、commit、Path、SHA-256、軸ごとの`satisfied`／`partial`／`missing`を署名対象に含めます。固定Depth Referenceがない場合は、偽のcommitやdigestを作らず、`reference_status=missing-fail-closed`、18軸すべて`missing`、`source_status=release-unbound-fail-closed`として保持します。

Routerが実証済みとしてRouteできるのは`satisfied_axes`だけです。`partial_axes`と`missing_axes`は未実証として一覧、導入拒否理由、Evalに残し、Routing対象外やScope外への移動で隠しません。Depth Parityが`incomplete`のSubjectは`install_eligible=false`であり、Artifactが後から追加されてもMatrixが更新されるまで導入対象になりません。

Depth Parityの`satisfied`だけでは`subject-definitive`を意味しません。Core v2 Gateはmain-finalですが、全Entryは各SubjectのDefinitive Gateが実際に通るまで`subject_definitive=not-asserted`を保持します。

## Frontend Behavior固定参照

`contracts/depth-parity-references.json`は`frontend-behavior-atlas` commit `4a0b2df8e2091a963bd0e0e1bbccef9c84b49a45`の`FE_DEPTH_REFERENCE.json`を固定します。状態は次のとおりです。

- status: `incomplete`
- total: 18
- satisfied: 1（`non-regression-gate`）
- partial: 17
- install eligible: `false`
- subject definitive: `not-asserted`

`atlas skills list`はこのSubjectを候補として表示しますが、`install`はDepth不足とArtifact未発行の理由Codeを返して変更前に停止します。

## Argocd固定checkpoint

`argocd-reference-atlas` commit `9a92d451641c72671322690cbc6548afbab16a0d`は1 satisfied／15 partial／2 missingです。`scenario-performance`と`integrated-reference-system`がmissingであり、Release Artifactも未発行なので`install_eligible=false`です。固定commitとdigestを検証できることはDepth完成や配布可能性を意味しません。

## 既知Subject候補の分母

`contracts/subject-distribution-denominator.v1.json`は、Owner Decisionに列挙された既存RepositoryのうちSubject固有Routerを持つ7候補を固定します。この分母は世界全体のSubject集合や完成を主張せず、`global_subject_universe=not-asserted`と`completion_effect=none`を保持します。Core、この配布基盤、control-plane型Atlas、Interoperability LabはSubject分母とは別の役割として明示的に除外します。

Argocd、FE、RabbitMQを除く4候補はDepth Reference、固定Release、Definitive Eval、独立Agent Forward Eval、Evidence Dependency Graph、配布Artifactが未束縛です。`list`、`install --all`、個別`install`は0/18、0/112、Forward Eval `not-run`、Evidence Dependency `missing-graph-fail-closed`を表示し、Filesystem変更前に拒否します。RabbitMQ固定checkpointも1/18、20/92 routing、Source Forward 6/10、配布Forward `not-run`、Evidence Dependency `stale-fail-closed`のため導入対象外です。これは利用可能性の主張ではなく、未閉鎖Gapを非表示にしないための配布候補表示です。

## Gate

`make depth-parity-audit`はsibling正本Repositoryが利用可能な環境ではdirty working treeではなく固定commitのGit objectを読み、正本digest、status、全軸IDをLockと照合します。秘密情報を持たない公開CIでは非公開正本をcheckoutせず、追跡済みLockと署名済みIndexの一致、全Package／候補SubjectのMatrix、Fixture Packageだけが導入可能であることを検査します。正本Git objectとの再照合はローカルGateで必須です。

`evals/depth-parity/cases.json`とGo integration testは4 Adapterで分母、一覧境界、FE・Argocd・RabbitMQの導入拒否、未束縛4候補の拒否とFilesystem非変更、`update`でのGap保持、`verify`のfail-closed、Fixture Routerへの`references/depth-parity.json` Materializeを実行します。
