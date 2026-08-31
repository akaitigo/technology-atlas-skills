# Publication Candidate Tree

`publication-candidate-tree-audit` は dirty な live repository をそのまま公開監査対象にせず、pre-commit の exact candidate tree を repository 外へ materialize して検証します。

この gate が固定すること:

- tracked current files を現在の filesystem content で束縛する
- untracked non-ignored files を候補へ含める
- tracked deletion を候補では不在として保持する
- candidate root を live repository 外の一時 root に置く
- candidate root を一時 git repository として clean 化する
- source manifest と candidate manifest を記録し、現在の再導出結果と byte-equal に照合する

禁止すること:

- dirty live root を直接 `publication-audit` へ渡すこと
- `git write-tree` 相当の index-only snapshot で untracked files を落とすこと
- candidate root を live repository 内へ作ること
- manifest 取得後の source drift を無視すること
- secret/private scan の回避
- absolute user path の例外扱い

この gate は pre-commit content safety の確認だけです。DCO、署名 commit、clean worktree、push admission、公開 CI、release 作成は別 gate のままです。`authorization_effect`、`distribution_effect`、`completion_effect` はすべて `none` を維持します。

commit 後の clean tree で同内容を再監査する手順は [PUBLICATION_POST_COMMIT_REPLAY.md](PUBLICATION_POST_COMMIT_REPLAY.md) を参照してください。
