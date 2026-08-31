# Package Index sequence anti-rollback

Installer Stateは、正常に導入した署名済みPackage Indexの最大`sequence`を保持します。以後、署名検証に成功しても、その値より小さいIndexはSkill、Cache、Install recordを変更する前に拒否します。

`make index-sequence-anti-rollback-audit`はrepository外の隔離rootで現在のsequence 15をStateへ記録し、同じfixture鍵で正しく署名したsequence 14を実CLI processへ渡します。低sequence Index単体の署名検証成功、semantic rollback拒否、Skill／Cache未作成、State sequence／Install record不変を確認します。

このprobeは実CLI processを使用しますが、Public Release取得、Production Trust Store、実Subject配布、Vendor Agent runtimeは実行しません。fixture鍵をProduction Trustの代替にせず、権限・配布・Completionへの効果はありません。
