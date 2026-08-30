# Depth Parity配布判定

## 契約

Package Index schema v10は、配布PackageとArtifact未発行の候補Subjectの両方に`depth_parity`を必須とします。Matrixは正本Repository、commit、Path、SHA-256、軸ごとの`satisfied`／`partial`／`missing`を署名対象に含めます。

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

## Gate

`make depth-parity-audit`はsibling正本Repositoryが利用可能な環境ではdirty working treeではなく固定commitのGit objectを読み、正本digest、status、全軸IDをLockと照合します。秘密情報を持たない公開CIでは非公開正本をcheckoutせず、追跡済みLockと署名済みIndexの一致、全Package／候補SubjectのMatrix、Fixture Packageだけが導入可能であることを検査します。正本Git objectとの再照合はローカルGateで必須です。

`evals/depth-parity/cases.json`とGo integration testは4 Adapterで一覧境界、FE導入拒否、Filesystem非変更、Fixture Routerへの`references/depth-parity.json` Materializeを実行します。
