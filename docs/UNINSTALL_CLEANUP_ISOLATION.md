# Uninstall Cleanup Isolation

`atlas skills uninstall`のCleanupは、選択したSubjectの管理対象CacheとTransaction残渣だけを対象にします。同じrootにある別SubjectのCache／Transaction、利用者が作成した任意ファイル、共有State lockは削除対象ではありません。

`make uninstall-cleanup-isolation-audit`は、このselector分母をSchemaとContractで固定し、repository外の一時rootで4 Adapterそれぞれの実CLI install／uninstallを実行して、削除対象と保持対象を同時に観測します。probe終了後は一時rootを破棄します。

このGateはFilesystem安全性だけを確認します。Public Release取得、Production Trust、実Subject配布、Vendor Agent runtimeは実行せず、権限・配布・完成効果はいずれも`none`です。
