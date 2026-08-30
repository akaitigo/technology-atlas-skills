# Subject Router Skill共通契約

## 正本と境界

正本は`contracts/core.lock.json`と`contracts/core-definitive-v2.lock.json`が固定する`reference-atlas-core`正式main `072d7ca77981f51754e824d70c6d4ecd55ea67e5`のSkill Contract、Mastery、Schema、Definitive Gate v2です。本配布基盤はAtlasの技術知識を複製せず、固定EpochのCompletion Gateを通過した一つのSubject Atlas Releaseにつき一つのRouter Skillを生成します。履歴上のCore v1 `complete`は`bounded-complete`であり、`subject-definitive`ではありません。利用者向け説明は日本語、Atlas、Subject、Router、Capabilityなどの機械識別子は英語kebab-caseです。

## 生成入力

`atlas skills generate`は次を必須とします。

- `atlas.yaml`の`status`が`complete`である。
- Core v1 Certificateを`subject-definitive`として扱わず、署名済み配布Profileで`not-asserted`、警告、Migrationを付与する。
- `language.primary=ja`、`language.identifiers=en`である。
- `atlas.yaml`と`skill.package.yaml`のAtlas ID、Router ID、Router Pathが一致する。
- Atlas ReleaseがSemVerで固定される。
- `generated_from`に`coverage.yaml`、`mastery.yaml`、`sources.lock.yaml`があり、全Pathの実体がAtlas内に存在する。
- `DEPTH_PARITY_MATRIX.json`が全軸`satisfied`、`routing_mode=satisfied-only`、`install_eligible=true`である。partial／missing軸があるSubjectは生成・導入対象にしないが、候補一覧とEvalから削除しない。
- Adapterは`codex`、`claude-code`、`cursor`、`generic-agent-skills`の宣言済みSubsetである。
- 既存の出力Pathは存在しない。空Directoryを含め、暗黙上書きはしない。

## 生成出力

```text
<package>/
├── skill.package.yaml
├── release.binding.json
├── portable/
│   ├── SKILL.md
│   ├── LICENSE / NOTICE
│   ├── references/
│   │   ├── capability-index.json
│   │   ├── lab-index.json
│   │   ├── decision-index.json
│   │   ├── runbook-index.json
│   │   └── evidence-index.json
│   └── scripts/route.py
└── adapters/<adapter>/
```

各Reference RecordはID、固定`atlas://<atlas-id>/<release>/<path>`、元RecordのSHA-256、Record間Route IDだけを持ちます。解説本文、Manual、一般知識は含めません。空Categoryも空Indexとして明示し、存在しない機能を生成しません。`release.binding.json`はCompletion Certificate、Authority Lock、Evidence Set、Skill Eval、5 Route IndexのDigestを束縛し、同じ内容をPortable Referenceへ含めます。

InstallerはArtifact検証後、IndexのCompletion Profileを`references/distribution-completion.json`、Depth Parity Profileを`references/depth-parity.json`、Core v2 final Profileを`references/core-definitive-v2.json`としてMaterializeし、Routerへ`subject-definitive`と表現しない境界とsatisfied軸だけをRouteする境界を追加します。この配布Overlayは元PackageやCertificateを変更せず、旧bytesは`contracts/legacy-v1.lock.json`とGit履歴で検証します。

SubjectがAuthority Review Profileを持つ場合、Installerは`references/authority-review.json`もMaterializeします。Routerはpacket比較、一次資料deep-link、machine proposal提示に限定され、Decision代行、reviewer自動設定、human-reviewed昇格、stale candidateによる自動relockを拒否します。

全Subject Skill templateは`references/definitive-eval-contract.json`に8 Outcome × 14 Surfaceの112 cellを保持します。未評価cellは`unassessed`であり、実Target、Variant、Authority、Runtime Evidenceのdigest bindingがそろうまで実証済みにしません。Installerは署名済み`definitive_eval`を`references/definitive-eval.json`へMaterializeします。contract passはSkill完成、Coverage完成、配布可否へ昇格せず、routing gap、partial、独立Agent Forward Eval未実施を残します。

`definitive_eval.reproducible_replay`は固定commit Harnessのbounded再実行を独立欄で保持します。`pass-bounded-replay`でも`independent_agent_forward_eval`は`not-run`のままで、Completion／配布効果は`none`です。Evidence pathとdigestが欠けるpass、またはbounded replayからCompletionを導くProfileは受理しません。

`independent_forward_eval: pass-isolated-fixture`は、fresh-context Agentの実変更、Agentへ非公開の外部oracle、変更前failure Artifact、許可Path限定、専用Evidence Dependency Graphがすべて揃う場合だけ受理します。ScopeはEvidenceに記録された隔離Fixtureへ限定し、8×14 matrix、他Subject、Completion、配布判定へ外挿しません。

全Subject Skill templateは`references/evidence-dependency-contract.json`も保持します。正本はCore main commit `072d7ca77981f51754e824d70c6d4ecd55ea67e5`です。Source、Harness、Runtime、Profile変更後はSubject固有の実再実行手順へRouteし、Core `atlas audit <subject-atlas-directory> --gate evidence-dependency`を実行します。stale、missing rerun target、実行Proof不足ではCompletion回答と推奨回答をfail closedにします。digestのみの更新、required Evidence setの縮小、Scenario Proof/Closure Plan構造の縮小は禁止します。

`portable/SKILL.md`はProgressive Disclosure、Coverage Gap、読取Taskでの非変更、Hostの権限・承認・Sandbox維持を規定します。Codex固有の`agents/openai.yaml`はAdapterだけに置き、Portable Coreへ混入させません。

## 検証

`atlas skills validate`は次を読取専用で横断検査します。

- Source AtlasとPackageの固定Release／Router一致
- 通常Fileだけで構成され、Symlinkがないこと
- Portable `SKILL.md`と5つの段階Route Index
- 全Route URIのAtlas ID／Release固定と期待SHA-256
- Completion CertificateとRelease Binding、5 Route Index Digestの一致
- 宣言した全Adapter Overlayの存在
- 配布Artifact単体の`LICENSE`と`NOTICE`
- Source AtlasのDepth Parity MatrixとPackage Indexの導入対象判定

Fixture Gateは同じ共通Generatorで`fixture-router-atlas@v1.0.0`から一時Packageを作成し、再検証、標準Skill validator、Coverage Gap、既存出力の非上書きを実行します。一時出力だけを試験終了時に破棄し、Repository Evidence、ユーザーデータ、Docker Resourceには触れません。
