# Generic Agent Skills明示Root境界

Agent Skills SpecificationはBundle形式を定義しますが、Client共通のUser Skill Directoryは定義しません。このため`generic-agent-skills` Targetは、`--skill-root`が明示されるまで既定HOME、Project、Installer State、Artifact Cacheへ書き込みません。

`make generic-explicit-root-boundary-audit`はrepository外の隔離HOME／Projectで実CLIを実行し、`list`、個別／一括`install`、`update`、`verify`、`rollback`、`uninstall`の7経路が明示root不足でfail closedとなることを確認します。

このprobeはFilesystem安全性だけを対象とします。Generic Clientによる実探索、Vendor runtime、Public Release取得、実Subject配布、権限付与、配布完了、Subject definitiveの証拠ではありません。
