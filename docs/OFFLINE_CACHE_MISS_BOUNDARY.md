# Offline Cache miss境界

`--offline`は検証済みCacheだけを使用します。対象ArtifactがCacheにない場合、CLIはSource／Networkへ切り替えずに失敗し、管理対象Skill tree、Install state record（`state.json`）、Artifact Cache contentを変更しません。排他制御用の空の`.atlas-state.lock`は再利用されるため、Directory自体の完全不変は主張しません。

`make offline-cache-miss-boundary-audit`はrepository外の隔離rootで実CLIを起動し、Codex、Claude Code、Cursor、generic Agent Skillsの4 Adapterについて空Cacheからの`install --offline`拒否を確認します。Verifierは`internal/skills/artifact.go`のCache miss分岐がSource fetchより前にreturnすることも固定します。

このprobeは局所的な安全境界です。Public Release fetch、Production Trust、実Subject package、Vendor Agent runtimeは未実施であり、認可、配布、完成の効果はいずれも`none`です。
