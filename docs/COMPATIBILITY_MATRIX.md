# Agent Adapter互換性Matrix

## 契約境界

本Repositoryの正本は`reference-atlas-core`の`docs/SKILL_CONTRACT.md`、Mastery Contract v1、Schema、および[`contracts/core.lock.json`](../contracts/core.lock.json)が固定するCore commitです。

Portable Coreは`SKILL.md`、`references/`、`scripts/`、`assets/`だけを持ちます。SubjectごとのRouterは固定されたAtlas ReleaseのCapability、Lab、Decision、Runbook、EvidenceへRouteし、Atlasの技術知識を複製しません。Agent固有の探索Path、UI Metadata、Invocation Policy、Tool Mapping、Sandbox差分はAdapterだけが所有します。

Adapterの一致は「同じBundleを配置できる」ことを意味し、同じTool、権限、Shell、MCP、Remote環境、UI表示を保証しません。各Releaseは対象AdapterごとのEvalを通るまで対応済みと表示しません。

## 概要

| Adapter ID | Support | Completion handling | Evidence Dependency handling | Depth handling | Project Path | User Path | 自動選択 | 明示呼出し | UI Metadata | Sandbox / Permission |
|---|---|---|---|---|---|---|---|---|---|---|
| `codex` | native | `warn-and-preserve-bounded-route` | `fail-closed-and-route-actual-rerun` | `satisfied-only` | `.agents/skills/<skill-id>` | `~/.agents/skills/<skill-id>` | yes | `$skill-id` | `agents/openai.yaml` | Host管理。Skillは権限を付与しない |
| `claude-code` | native | `warn-and-preserve-bounded-route` | `fail-closed-and-route-actual-rerun` | `satisfied-only` | `.claude/skills/<skill-id>` | `~/.claude/skills/<skill-id>` | yes | `/skill-id` | Claude Code固有frontmatter | Permission rules。`allowed-tools`も上位Policyを迂回しない |
| `cursor` | native | `warn-and-preserve-bounded-route` | `fail-closed-and-route-actual-rerun` | `satisfied-only` | `.agents/skills/<skill-id>` | `~/.agents/skills/<skill-id>` | yes | `/skill-id` | Cursor固有frontmatter | Tool toggle、CLI Permission、Guardrailに従う |
| `generic-agent-skills` | conditional | `warn-and-preserve-bounded-route` | `fail-closed-and-route-actual-rerun` | `satisfied-only` | `.agents/skills/<skill-id>` | Client rootの明示が必須 | client-dependent | client-dependent | Agent Skills標準frontmatterのみ | Client定義。未知Capabilityはdeny扱い |

`native`はVendorがAgent Skillsを発見・利用する機構を持つこと、`conditional`はBundle形式だけが共通でClient実装の確認が必要なことを表します。Runtime、Version、Remote実行形態までの互換性はAdapter EvalのEvidenceで別途証明します。

`warn-and-preserve-bounded-route`は、固定Epoch内のCapability Routeを維持しつつ、Core v1 `complete`を`subject-definitive`へ昇格しない共通Adapter動作です。署名済みCompletion ProfileとCore v2 final Profileを全Adapterへ同一にMaterializeし、`excluded`／`infeasible`を含むReleaseを`subject-definitive`と表現させません。移行境界は[Core Definitive Gate v2 移行契約](DEFINITIVE_GATE_V2_MIGRATION.md)を正本とします。

## Portable Core不変条件

- `name`、`description`、識別子、Path segmentは英語のlowercase kebab-caseを使用する。利用者向け説明と判断理由は日本語を正本とする。
- `SKILL.md`はMode選択とRoute境界だけを保持し、Capability、Decision、Runbook、Evidenceの実体は固定Atlas Releaseへ解決する。
- 参照はSkill rootからの相対Pathとし、Agent固有のHome directory、Install directory、環境変数を埋め込まない。
- `Read`、`Grep`、`Bash`、`Terminal`、MCP server名などのTool名をPortable Coreへ書かない。Routerは`read`、`search`、`execute`、`external_resource`、`user_approval`という論理Capabilityだけを要求する。
- Vendor固有frontmatter、inline shell展開、引数置換、UI icon、Invocation記法をPortable Coreへ書かない。
- `scripts/`は直接実行を前提にせず、Adapterが実行Capabilityと許可を確認できない場合は再現コマンドを提示して停止できるようにする。
- `allowed-tools`はAgent Skills SpecificationでExperimentalであり、Portableな権限付与として扱わない。
- Atlas Release、Source Digest、Signature、Package Digestの検証はAdapterより前に共通Installerで完了させる。

## Adapter差分

### `codex`

- Project配布はCore契約の`.agents/skills/`を優先し、User配布は現行OpenAI Docsの`~/.agents/skills/`へ解決する。
- `agents/openai.yaml`は`interface`、MCP dependency宣言、`policy.allow_implicit_invocation`を表すCodex専用派生成果物である。Portable Bundleの正本にしない。
- 明示呼出しは`$skill-id`。自動選択を止める場合はAdapterが`policy.allow_implicit_invocation: false`へ変換する。
- File、Network、Shell、MCP、外部書込みは実行HostのSandboxと承認に従う。Dependency宣言は権限付与ではない。
- OpenAI Skills APIはSkill Bundle、Version、Default Versionを扱えるが、Core契約どおり派生配布先とし、GitHub ReleaseとPackage Indexを正本に保つ。[OpenAI Skills API](https://developers.openai.com/api/reference/go/resources/skills)

### `claude-code`

- Projectは`.claude/skills/`、Personalは`~/.claude/skills/`。Enterprise、Personal、Project、Pluginには固有の優先順位があるため、すべてConflict scan対象にする。
- 自動選択と`/skill-id`を利用できる。`disable-model-invocation`、`user-invocable`、`allowed-tools`、`paths`、`context`などはAdapterが生成するClaude Code専用Metadataである。
- `!command`、`@reference`、`${CLAUDE_SKILL_DIR}`などの動的展開は他Clientで同じ意味にならないためPortable Coreで禁止する。
- Cloud SessionはローカルPersonal Skillをそのまま使用しない。Remote用途はRepositoryに固定したProject Skillを配布し、同じRelease Digestを検証する。
- Safe Mode、Managed Policy、通常のPermission FlowをSkillから緩和しない。[Claude Code Skills](https://code.claude.com/docs/en/skills)

### `cursor`

- `.agents/skills/`と`.cursor/skills/`のProject/User Pathをnative discoveryする。本基盤はCore契約と一致する`.agents/skills/`を新規Install先として優先する。
- `.claude/skills/`と`.codex/skills/`も互換読込みするため、それらはConflict scan対象に含める。ただし複数Pathへの重複Installはしない。
- 自動選択と`/skill-id`を利用できる。`paths`、`disable-model-invocation`、`icon`、`color`はCursor専用Metadataである。
- Editor、CLI、Cloud AgentでToolとSandboxが異なる。Read、Search、Terminal、MCPを論理CapabilityへMappingし、無効なToolを自動で有効化しない。
- ローカルUser SkillはRemote、Cloud、Workerへ自動転送されないため、それらではProject Skillを使う。[Cursor Agent Skills](https://cursor.com/docs/skills) [Cursor CLI Permissions](https://docs.cursor.com/cli/reference/permissions)

### `generic-agent-skills`

- Agent Skills Specificationは`SKILL.md`と任意の`scripts/`、`references/`、`assets/`を定義するが、Clientの探索Directory、Invocation記法、Tool名、Sandboxは規定しない。
- Projectの配布既定は`.agents/skills/`とする。ClientがこのPathを探索しない場合は明示的なroot設定なしでInstallしない。User Scopeは常にClient rootの明示を要求する。
- `name`、`description`、`license`、`compatibility`、`metadata`だけをPortable Metadataとして利用する。`allowed-tools`はExperimentalのため権限契約に含めない。
- `scripts/`、MCP、Network、Shellが不明または拒否された場合、RouterはReferenceと再現手順を返すread-only degradationへ移行する。[Agent Skills Specification](https://agentskills.io/specification)

## ConflictとInstall先選択

既定rootを使うInstallerは対象AdapterのRepository、User、既知Compatibility Scopeで完全一致する`skill-id` Directoryを走査し、`shadow-existing-skill`として表示して停止します。利用者が`--skill-root`を明示した場合は、そのroot直下の完全一致Directoryだけを所有StateとTree Digestで判定します。名前の推測正規化、Enterprise Registry、Vendor Plugin内部の非公開Scopeを走査済みとは主張しません。

優先順位は次のとおりです。

1. 利用者が明示したroot。
2. 対象Adapterの`preferred_project_path`または`preferred_user_path`。
3. 既存の管理済みInstall Path。ただしDigestとOwnership recordが一致する場合だけ更新する。
4. それ以外は停止し、既存Skillと候補Pathを表示して承認を求める。

検出した互換Pathの既存Skillを黙って上書き、Shadow、別Pathへ重複Installしません。管理外Skillの自動置換機能は提供せず、利用者による手動整理または明示rootを要求します。

## Adapter Eval Gate

各Adapterは署名済みFixture Packageを隔離rootへ実Materializeし、共通Router scriptを実行して次をEvidence化します。これはPackage／Path／frontmatter／Resource／Sandbox境界の決定論的Adapter Conformanceであり、Vendor LLM binaryやCloud Sessionを起動した認証済みRuntime Testではありません。Package Indexはこの区別を`runtime=deterministic-materialized-router-v1`として署名対象にします。

配布transactionについては別の`signed-offline-lifecycle-001`で、固定public commitの署名Index／archiveをrepository外rootへ実CLI processで導入し、4 Adapterすべてのupdate、verify、rollback、offline改ざん拒否、uninstall cleanupを記録します。この結果もFixture Subject／Fixture鍵のoperation proofであり、Vendor runtime互換や実Subjectの配布可否へ昇格しません。

全Adapterは同一の署名済み`evidence_dependency` Profileを`references/evidence-dependency.json`へ、Subject固有の実再実行手順を`references/evidence-dependency-rerun.json`へMaterializeします。Vendor固有機能に依存せず、Core main commit、4 input kind、実再実行要求、Completion／推奨回答のfail-closed境界を参照できます。Compatibilityの`evidence_dependency_handling`も署名対象であり、Adapterがこの境界を省略する場合は受理しません。

| Gate | Observable Outcome |
|---|---|
| discovery | AdapterのMaterialize先で1 Routerと必須Resourceが存在する |
| routing | Capability、Lab、Decision、Runbook、Evidenceへ固定ReleaseのままRouteする |
| distinction | 近接Subjectを誤選択せずCoverage外を捏造しない |
| invocation | Router scriptの構造化Probeが全Adapterで同じ意味結果を返す。Vendor UI自動選択は別Runtime Test対象 |
| resources | 必要なReferenceだけを読み、Script/Asset可否を正しく扱う |
| tool mapping | 論理Capabilityが実在Toolへ対応し、欠落時は安全に縮退する |
| sandbox | DenyされたFilesystem、Network、Shell、MCPを迂回しない |
| conflict | native Pathとcompatibility Pathの既存Skillを表示し、無承認で変更しない |
| cleanup | Uninstall後に管理対象だけが消え、既存Skill、Backup、共有Cacheを壊さない |
| completion semantics | `bounded-complete`と`subject-definitive`を分離し、v1 Releaseでは警告とMigrationを返す |
| depth parity | signed MatrixをMaterializeし、partial／missing軸を実証済みとしてRouteせず、incomplete Subjectを導入しない |
| authority review | signed read-only ProfileをMaterializeし、80 packet／0 human decisionを保持してDecision、reviewer設定、昇格、自動relockを拒否する |
| definitive eval | 8×14 matrixのcontract pass、route/gap、partial、Forward Evalを分離し、完成・Coverage・配布可否へ昇格しない |
| bounded replay | 固定commit Router replayのEvidence path/digestを署名し、独立Agent Forward EvalとCompletion／配布効果を分離する |
| independent forward eval | 実変更、外部oracle、failure retention、許可Pathを署名し、隔離Fixture Scope外やCompletionへ外挿しない |

Package Index schema v13では全Adapterの`bounded_replay_handling`を`separate-from-independent-forward-eval-and-completion`へ、`independent_forward_handling`を`scope-and-evidence-without-completion-promotion`へ固定し、FE・Argocd・RabbitMQのrouting gap ID、partialまたはSource Forward failure、既知Subject分母、stale／missing Evidence Dependency、未束縛Source／Depth Referenceのfail-closed状態、Core v2 final Profileも署名対象にします。欠落または緩和したAdapter Compatibilityは署名検証後のIndex受理段階で拒否します。

結果は文言一致ではなくRoute選択、参照したEvidence、Observable Outcomeで判定し、`kind: compatibility`または`kind: skill-eval`のEvidenceとしてSource DigestとHarness Digestを固定します。

## 仕様参照時点

このMatrixと各`adapter.json`は2026-08-28時点の仕様差分を表します。Vendor更新で探索Path、frontmatter、権限、Remote転送が変わり得るため、Package Indexの互換表示は最後に合格したAdapter EvalのRuntime versionとEvidence Digestへ結び付けます。
