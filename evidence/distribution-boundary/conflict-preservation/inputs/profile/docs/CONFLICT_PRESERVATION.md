# Conflict Preservation 境界

既存Skillは、管理外Treeまたは導入後に利用者が変更した管理Treeとして検出された場合、`--yes`が指定されていても上書き・更新・Rollback・削除しません。`--yes`は通常変更Planへの承認であり、Conflict overrideではありません。

`make conflict-preservation-audit`は固定Fixture Artifactと実`atlas` CLI processを使い、Codex、Claude Code、Cursor、generic Agent Skillsのrepository外隔離rootで次を確認します。

- 管理外の同名Skillに対するinstall拒否とbytes保持
- 管理Tree変更後のverify、update、rollback、uninstall拒否
- 各拒否後のTree／管理State保持とTransaction残渣不在

Fixture鍵とFixture Subjectは操作安全性の観測だけに使います。このEvidenceはPublic Release fetch、実Subject配布、Vendor runtime、Subject definitive、配布完了を証明しません。権限、配布、Completionへの効果はいずれも`none`です。
