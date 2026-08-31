# Publication Post-Commit Replay

`verify-publication-post-commit-replay.py` は、pre-commit の `publication-candidate-tree-audit` で記録した candidate manifest を使い、commit 後の clean tree が同じ内容であることを再確認します。

手順:

1. dirty な作業treeで `publication-candidate-tree-audit` を実行し、candidate manifest を repository 外へ保持する。
2. その内容を commit して clean tree にする。
3. `scripts/publication-post-commit-replay-audit.sh --candidate-manifest /absolute/path/to/candidate-manifest.json` を実行する。

この gate が固定すること:

- recorded candidate manifest が pre-commit 監査の出力であること
- post-commit tree が clean で HEAD を持つこと
- current tracked manifest が recorded candidate manifest と一致すること
- 一致後に既存の `publication-audit` を clean tree へ再実行すること

禁止すること:

- recorded candidate manifest なしに clean tree を再materializeして代用すること
- dirty tree のまま post-commit replay を通すこと
- pre-commit 監査後の内容 drift を見逃すこと
- candidate manifest を改ざんして一致したことにすること

この gate も `authorization_effect`、`distribution_effect`、`completion_effect` はすべて `none` です。署名commit、push admission、公開CI、live release は別 gate のままです。
