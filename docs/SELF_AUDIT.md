# 自己監査

## 判定

`technology-atlas-skills`のローカル完成条件は、`contracts/core.lock.json`が固定するCore v1に対して`local-complete`です。GitHub公開、Remote作成、Organization Policyはローカル完成Gateへ混在させません。

## 合格Gate

- 共通契約: 一Subject一Router、日本語正本・英語識別子、知識非複製、固定Release Route。
- 生成: 任意の完成SubjectからCapability、Lab、Decision、Runbook、Evidence Indexを非破壊生成し、標準Skill validatorを通す。
- 互換: Codex、Claude Code、Cursor、generic Agent SkillsへPortable CoreとAdapter差分をMaterializeする。
- 導入: `list/install --all/install --target/update/verify/rollback/uninstall`、Plan、承認、Conflict、Atomic Rename、State Lock、Rollback、Offline Cache。
- Supply Chain: Ed25519 Index／Artifact署名、SHA-256、Key lifecycle、Index anti-rollback、Completion Certificate／Route Index Binding。
- Eval: 署名Packageを4 Adapterへ実Materializeし、Router scriptとCanonical Record Digestを実行検証する12 Case／8 Category。
- Publication: LICENSE、NOTICE、SBOM、third-party manifest、provenance、秘密／内部Pathを含まないEvidence。
- 回復とCleanup: State Commit故障注入、改ざんCache拒否、未承認・管理外Skill保持、Subject所有ResourceだけのUninstall Cleanup。

## 意図的な非主張

- Fixture鍵は合成E2E専用でありProduction Trust Rootではない。実公開時は外部管理鍵と別Indexを使う。
- Adapter Evalは`deterministic-materialized-router-v1`であり、Vendor LLM、Cloud Session、Enterprise Registryを起動した認証済みRuntime Testではない。
- 電源断をまたぐDurable Journal Recoveryは完成Claimに含めない。証明対象は通常Error PathとState Commit故障注入である。
- GitHub公開はローカル完成と分離し、Remote不在や外部権限不足でCompletion Certificateを失効させない。

## 再現

```console
make verify
./scripts/repository-certificate.sh
git status --short --branch
git log -1 --format=full
```

Repository Completion Certificateは`evidence/repository-completion-certificate.json`、Core準拠のSubject Completion Certificateは`fixtures/fixture-router-atlas/evidence/completion-certificate.json`です。
