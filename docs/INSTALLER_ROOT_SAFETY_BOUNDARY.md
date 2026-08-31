# Installer Root安全境界

`--skill-root`、`--state-root`、`--cache-dir`へFilesystem rootを指定すると、InstallerはIndex、State、Cache、Skill Treeの変更前に拒否します。

`make installer-root-safety-boundary-audit`はrepository外の隔離HOME／Projectから実CLIを起動し、3 optionそれぞれの拒否と隔離Resourceの非変更を確認します。同じprobeでskill／state／cacheに同一rootを指定する場合と、skill rootとstate rootがsymlink aliasで同じ実体を指す場合が受理され、Resourceが混在する現状も再現します。

同一rootとsymlink aliasは`known-gap-reproduced-incomplete`です。Closureには、変更前の相互重複拒否、既存symlink componentのcanonicalize、Path別negative fixture、固定署名offline lifecycleの実再生成、Evidence Dependency Gateが必要です。`internal/skills/paths.go`は未変更で、source fixと固定Evidence再生成はいずれもfalseです。Vendor runtime、Public Release、実Subject配布、権限付与、Completionへの効果はありません。
