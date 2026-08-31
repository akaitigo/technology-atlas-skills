# 非後退Baseline Gate

`contracts/non-regression-baseline.v1.json`はCore Definitive Gate v2 final契約への移行前から存在するSkill、実行Eval case、Mastery Outcome／Surface、Coverage Target、Failure Fixture、Required Profileを固定します。`make verify`はこのBaselineを現在の成果物と実行結果へ照合します。

同BaselineはFrontend BehaviorのDepth正本commit、18軸、1 satisfied／17 partial、導入非対象、およびDepth Parity Eval 4 caseも固定します。軸やcaseの削除、partialの可視性喪失、`subject-definitive`または導入対象への根拠なしの変更はGateで拒否します。

Authority ReviewについてもFE commit、80 packet／0 human decision、許可Action 3件、禁止Action 4件、Eval 6 caseを固定します。packetをDecisionとして扱う変更、reviewer自動設定、human-reviewed昇格、stale自動relock、case削除を拒否します。

Definitive EvalについてはFE commit、8 Outcome、14 Surface、112 cell、112 contract pass、110 route、2 routing gapとその固定ID、112 partial、5 fail-closed、Forward Eval未実施、実Route Binding 4種を固定します。RabbitMQの20/112、92個別routing gap ID、Source Forward 4 failure、配布Forward未実施も固定します。固定commit Router replayはEvidence path/digestを含む署名済みbounded Profileとして保持し、独立Agent Eval、Completion、配布判定へ昇格させません。gap ID／partial／失敗／未実施状態の削除・改名、caseのskip・optional化、matrix passからSkill完成・Coverage完成・配布可否を導く変更を拒否します。

独立Agent Forward Evalについては、`fixture-routing`の5 required case、fresh context、外部oracle非開示、実変更1 Path、変更前failure保持、権限境界、専用Evidence Dependency Graph、Completion／配布効果`none`を固定します。Fixture結果をFE正本へ転用する変更、case削除・skip・optional化、failure Artifact削除、Scope拡大を拒否します。

Adapter lifecycle parityについては4 Adapter manifest、共通Schema、Source／Package copy一致、8 lifecycle操作、8 safety invariant、10 required caseを固定します。探索Pathやexplicit-rootの緩和、Cursor compatibility conflictの削除、SkillによるHost権限付与、fixture鍵・tracked archive・cache・synthetic receiptによるlive配布代替、Vendor runtime／実Subject配布の根拠なしの昇格を拒否します。

Uninstall cleanup isolationについては4 Adapter、5 cleanup selector、削除対象5分類、保持対象6分類、8 required case、repository外rootの実CLI probeを固定します。対象Subject名に似た利用者ファイル、別SubjectのCache／Transaction、共有State lockまで削除するselector拡大と、局所probeからの配布・完成昇格を拒否します。

Adapter discovery conflict coverageについては4 Adapter分母、Cursor manifestのProject互換Path、実装済み2 Path、未実装の`.claude/skills`／`.codex/skills`、8 required case、repository外rootの実CLI再現を固定します。既知Gapの削除、optional化、互換性passへの昇格、Source修正後の固定offline Evidence再生成要件の省略を拒否します。

Generic explicit-root境界については7 CLI経路、4非変更対象、9 required case、`requires_explicit_root: true`、暗黙User root不在を固定します。command削除、暗黙root追加、局所的安全性からVendor runtime／配布／Completionへの昇格を拒否します。

Installer root safetyについてはskill／state／cacheの3 option、4非変更対象、7 required case、Filesystem root拒否、同一root／symlink alias受理の2既知Gap、5段階のClosure要件を固定します。option／case／Gap／Closure要件削除、source fix／固定offline再生成の偽装、局所的安全性からruntime／配布／Completionへの昇格を拒否します。

Offline Cache miss境界については4 Adapter、7 required case、3非変更対象、Source fallback禁止、Network未使用を固定します。Adapter／case／非変更対象の削除、fallback許可、局所的probeからVendor runtime／配布／Completionへの昇格を拒否します。

Cursor discovery remediation readinessについては現在Source／固定offline GraphのDigest、required 4 Path、implemented 2 Path、pending 2 Path、6 required case、5段階の原子的Closure sequenceを固定します。Digestだけの書換え、pending Path削除、heavy rerunの実施済み化、互換性／配布／Completion昇格を拒否します。

Repository admissionについては、`repo.yaml`のclassification、lifecycle、sensitivity、Host class、`make verify`、External Write境界、承認decision commit／digest、engineering-platform exact commit、fleet-writeの既存Repository拒否、workspace-write／push（remote identity一致）許可、contract validation結果、専用Evidence Dependency Graphを固定します。local Gateは両commitのローカルGit objectから一時snapshotを作って実`repoctl`を再実行し、sibling checkoutのbranch変更をauthority変更として誤認しません。Platform／Control Plane双方の暗号署名・DCO・main CI runを`source-authority-checkpoints-verified`として固定し、rawの`push=allowed`と対象worktreeの最終clean判定を分離します。`existingRepositories`またはcloud writeの許可、新規public publication許可への読み替え、admission結果のCompletion昇格、再実行入口やEvidenceの削除を拒否します。

Evidence DependencyについてはCore正式main、4 input kind、2 structure、4禁止操作、Completion／推奨回答fail-closed、全Adapter machine reference、Subject固有rerun resource、`install --all`の未発行Subject Gap表示を12 caseで固定します。Fixture v1.0のcurrent Subject graph、Argocd／RabbitMQのstale graph、旧v0.9／FE／未束縛4 Subjectのmissing graphを別状態として固定し、rerun resourceの権限境界、Gap表示、caseの削除・集約・optional化を拒否します。

Public CI admissionは署名attestationと追跡済みdigestだけを検証し、engineering-platform／private control-plane checkoutとlive `repoctl`を禁止します。platform exact commit／entrypoint・admission・contract digest、`repo.yaml` digest、local-live report digest、固定操作集合、source authority checkpoint、local-only Gate非代替に加え、public validator、workflow、trusted signer set自身のpath／digestをowner署名へ固定します。`Makefile`の`verify`と`verify-public-ci`は`publication-audit`と`verify-evidence`を必須にし、workflowから`make verify-public-ci`を維持したまま公開監査だけ外す回避を拒否します。signer追加、validator緩和、workflow bypass、操作集合縮小、checkoutや権限代替の再導入を拒否します。DCO監査はPRのbase..head、pushのbefore..shaへ限定し、zero-beforeと`workflow_dispatch`の安全なmerge-base／main同一HEAD方針、境界不正、default ref欠如、merge-baseなし、range内signoff欠如、過去履歴の非誤検出をself-testで固定します。

Distribution Closure Orchestrationはrepository admissionを9件目のsupporting trancheとして固定し、local live Gate必須、public側は署名・digestのみ、private／platform checkoutなし、権限・配布・Completion効果`none`を同一Graphで検証します。さらに `public-release-fetch` の decision packet、`real-subject-package-lifecycle` の preflight、`vendor-agent-runtime` の preflight を machine-readable な未完 row 入力として固定し、public attestationをlive authorityへ昇格する変更やtranche削除を拒否します。

Publication candidate replayについては、recorded candidate manifest、clean tree replay verifier、post-commit replay audit、negative fixtureを固定します。dirty treeのままclean replay扱いにすること、recorded manifestなしの再materialize代用、candidate manifest改ざん、pre-commit監査後driftの隠蔽、clean replay前の`publication-audit` pass主張を拒否します。

Index sequence anti-rollbackについてはcurrent 15／rejected 14、署名検証後のsemantic拒否順序、4非変更対象、6 required case、repository外隔離rootの実CLI、fixture鍵限定、Production Trust未実施を10件目のsupporting trancheとして固定します。sequence同値化、署名検証省略、非変更対象削除、実CLI非実施への後退、Production Trust／Completion昇格を拒否します。

## 禁止する回避

- Coverage不足を`excluded`、`infeasible`、`optional`、`out-of-scope`等へ変更し、Routing対象外またはScope外として閉じること。
- Baseline IDの削除、Evalのskip／disabled／optional化、複数caseの一caseへの集約。
- `case_pass_score`、`suite_minimum_pass_rate`、critical policy、dimension weightの緩和。
- Required Surface、deliverable、Completion-required Target Set、Required Profile Evidenceの削減。
- Core v2 final Profileだけを根拠に、Gapを残すv1 bounded成果を`subject-definitive`として案内すること。

満たせないcaseは削除せず、実行結果をfailのまま残します。これはGate全体が未完了であることを表し、Scope縮小でpassへ変換してはいけません。

## 置換契約

ID置換が必要な場合は`migrations/non-regression-replacements.json`へ一対一の旧ID Mappingを追加します。各Mappingには次の全項目が必要です。

1. `kind`、`old_id`、`new_id`
2. 具体的な`reason`
3. Baselineと同数以上で、実行Resultがpassの`eval_case_ids`
4. 同じID、理由、実行caseを記録し`verdict: pass`となる`migration_evidence`

複数の旧IDを一つの新IDへ集約するMappingは拒否されます。Migration Evidenceは追跡対象の相対Pathとし、旧成果物そのものを上書きしません。

## 実行

```console
make non-regression-gate
```

このGateは実Subjectに対するCore v2 Definitive Gateの代替ではありません。Core契約状態は`main-final`ですが、Subject GapとDefinitive Certificateが未成立の間、Completionは`bounded-complete`かつ`subject-definitive: not-asserted`に固定されます。
