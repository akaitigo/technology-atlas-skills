# Definitive Eval Routing契約

Skills基盤はFrontend Behavior Atlas commit `8a9e34a89a55cc53702032783c06ede7246a286f`の`evals/fe-behavior-advisor.definitive-skill-eval.json`をcommit、path、SHA-256で固定参照します。参照元の知識や実装をPackageへ複製しません。

## 評価状態の分離

| 項目 | 固定値 | 意味 |
|---|---:|---|
| Outcome | 8 | 共通Mastery Outcome denominator |
| Surface | 14 | 共通Surface denominator |
| Matrix cell | 112 | Router contractの評価対象 |
| Contract pass | 112 | cellの契約assertionが通った数 |
| 実Route | 110 | TargetへRouteできたcell |
| Routing gap | 2 | `operate/troubleshoot × foundations-mechanics` |
| Partial coverage | 112 | Target completeではないcell |
| Boundary pass | 5/5 | fail-closed契約の結果 |
| 固定commit Router replay | pass-bounded-replay | 隔離snapshotで既存Harnessを再実行した再現Evidence |
| Independent Agent Forward Eval | not-run | 実Projectの変更品質は未評価 |

`112/112`はRouter contract conformanceであり、Skill完成、Coverage完成、`subject-definitive`、導入推奨、配布可否を意味しません。CLIは`112/112-contract-only`、`110/2`、gap IDの`skill.operate.foundations-mechanics`と`skill.troubleshoot.foundations-mechanics`、`not-run`、`not-asserted/not-asserted`を別列で表示します。配布判定はDepth Parity、Completion意味論、署名済みArtifactなどの独立Gateで行います。

`evidence/forward-eval/frontend-behavior-router-contract-replay.json`は固定commitをEphemeral workspaceへ展開し、`node --import tsx scripts/evaluate-router.ts`を再実行した結果です。19/19 Router case、8/8 Core Skill category、112-cell contract、5境界を再観測しますが、Source側Harnessの再実行であり独立Agentによる実Project変更評価ではありません。Package Index schema v13はこのdigest、2件のgap ID、Core v2 final Profileを署名し、CLIでは`ROUTING_GAP_IDS`、`PARTIAL_COVERAGE_CELLS`、`BOUNDED_REPLAY`、`FORWARD_EVAL`、`CORE_DEFINITIVE_GATE`を別列にします。したがってFEの`independent_forward_eval: not-run`、2 gap、112 partial、Completion／配布効果`none`を維持します。

Argocd固定checkpointは112/112 contract pass、111 route／1 gap（`skill.build.failure-recovery`）、48 partialです。ただし記録済みForward Evalのrouter digestは現在のrouter digestと一致せず、Subject Evidence Dependency GraphのHarness required inputsにもrouter scriptがありません。よって`independent_forward_eval=not-run`、`reproducible_replay=not-run`、`evidence_dependency=stale-fail-closed`を表示し、ReleaseやCompletionへ昇格しません。

RabbitMQ固定checkpointは20/112 contract pass、20 route／92 gap、0 partialです。Source Forward Evalは6/10 passで4 failureを保持し、配布側では実変更・外部oracleによる再実行を行っていません。Subject Evidence Dependency Graphも実Router scriptをrequired inputへ含めないため、`independent_forward_eval=not-run`、`reproducible_replay=not-run`、`evidence_dependency=stale-fail-closed`を表示し、ReleaseやCompletionへ昇格しません。

同schemaは`fixture-routing@v1.0.0`について、fresh-context Agentが隔離Projectへ実変更を行い、Agentへ非公開の外部oracleが変更前2/5 failと変更後5/5 passを判定したEvidenceを`pass-isolated-fixture`として署名します。これはRepository内Fixtureだけの結果で、8×14 matrix、Skill完成、Coverage完成、Subject definitive、FE正本へ転用しません。

## Route Binding

評価済みRouteは次の4要素を固定Releaseのpathとdigestへ結びます。

- Target: Coverage TargetとTarget Set
- Variant: 実装VariantのID、path、digest
- Authority: 一次資料URL、locked digest、bytes
- Runtime Evidence: Capture、Benchmark、Compatibility、Local/Container E2E record

いずれかが欠ける、staleである、またはdigestが一致しない場合は実証済みRouteとして扱いません。

## Fail closedとMutation

共通Subject templateはambiguous request、unknown request、未承認Mutation、人によるAuthority semantic decision、明示手続を伴わないstale source relockの5条件で停止します。Mutationは利用者が明示した変更Scopeに承認がある場合だけ実行します。

新規生成するSubject Skillは`references/definitive-eval-contract.json`に8×14の全cellを`unassessed`で保持します。Installerは署名済みIndexの評価Profileを`references/definitive-eval.json`へMaterializeします。旧Core v1 Packageは履歴bytesを変更せず、Materialize時のOverlayで同じ境界を追加します。
