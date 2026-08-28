# Contributing

利用者向け文書とCLIメッセージは日本語、Schema Key、ID、Path、API名は英語Canonical表記を使います。

変更は`contracts/core.lock.json`のCore契約を緩和せず、次を満たしてください。

1. Atlas知識をRouterへ手書き複製せず、固定Release内のCanonical RecordへRouteする。
2. 既存Skill、利用者変更、権利不明素材、秘密を変更または配布しない。
3. CLI変更には成功、拒否、Rollback、CleanupのObservable Testを追加する。
4. Adapter固有Path、Tool、Sandbox差分をPortable Coreへ入れない。
5. `make verify`でUnit、E2E、Skill Validation、Core Audit、Evidence検証を通す。

Schema変更が必要な場合は、先に`reference-atlas-core`へ互換性分類とMigrationを提案し、このRepositoryだけで派生Schemaを正本化しません。
