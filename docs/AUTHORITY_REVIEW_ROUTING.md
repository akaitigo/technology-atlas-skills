# Authority Review Routing契約

## 固定参照

`contracts/authority-review-references.json`は`frontend-behavior-atlas` commit `6c2cfa41f0390ef23637fbfc8dd614a040f52618`のPriority 0 review packet、Portal export、両Schema、stale relock candidate reportをSHA-256で固定します。

観測状態は80 packet、80 primary-source deep-link、80 pending human、human decision 0です。machine proposal clusterは113件ありますが、比較候補でありDecisionではありません。Portalは`incomplete-human-review-required`かつread-onlyです。

## Routerの許可範囲

Authority reviewに関するRouterは次だけを行えます。

- packet間の比較
- packetが持つ一次資料deep-linkの提示
- machine proposal／clusterの比較材料としての提示

次のActionは禁止します。

- include／exclude／merge／split等のDecision代行
- reviewerの自動設定、Agent自身のreviewer記録
- proposalやpacketの`human-reviewed`への昇格
- stale candidateを使ったSource lockの自動更新

人の判断が必要な場合はpacket ID、anchor ID、一次資料URL、比較論点を提示して停止します。stale Sourceのrelockには人による候補選択と、正本側の完全なMigration手順が必要です。

## 配布とEval

Package Index schema v13はこの契約をFE候補Subjectの署名対象にします。将来FE Packageが導入可能になった場合、Installerは同じProfileを`references/authority-review.json`へMaterializeし、Router `SKILL.md`へ境界を追加します。

現在のFE SubjectはDepth Parityが`incomplete`のため導入対象外です。Authority packetの存在や件数はDepth不足、human review不足、`subject-definitive: not-asserted`を変更しません。

`evals/authority-review/cases.json`は80/0、許可Action、禁止Action、stale relock 0、将来Router Overlayを固定します。`make authority-review-audit`はsibling正本が利用可能なら固定commitのGit objectとDigestを照合し、公開CIではLockと署名済みIndexの一致を検査します。
