# Public Release Fetch 境界

`public-release-fetch`は、GitHub Release上の実Assetをowner-managed hostから取得し、外部管理のProduction Trust StoreでIndexとArtifactを検証した実行証跡が揃うまで`not-run`です。

`make public-release-fetch-readiness-audit`はネットワークアクセスや外部書込みを行いません。実行前提、禁止代替、署名済みpreflight attestation、Evidence Dependency Graphだけを検証します。このpassには権限付与、配布Gap解消、Subject definitive、配布完了の効果がありません。

実取得では、owner decision packetで明示する6入力として、Release tag、40桁のtarget commit、公開済み非Draft Release ID、Release外で事前配布されたProduction Trust Store、real subject、repository外evidence出力先が必要です。これに加えて、署名済みPackage Index、detached signature、実Subject archive、repository外の隔離install rootを別系統の必須bindingとして保持します。Fixture鍵、tracked archive、local cache、synthetic receiptは代替になりません。

実行入口は次の形に固定します。現段階ではlive inputがないため実行しません。

```text
scripts/run-public-release-fetch-evidence.sh --tag <immutable-tag> --expected-commit <40-hex-commit> --expected-release-id <positive-integer> --subject <real-subject-id> --production-trust-store <owner-managed-path> --output <repository-external-evidence-root>
```

実runは次の8 fileを`--output`で指定したrepository外root配下へ保存します。

- `public-release-fetch/evidence/reports/live-summary.json`
- `public-release-fetch/evidence/reports/release-metadata.json`
- `public-release-fetch/evidence/reports/release-assets.json`
- `public-release-fetch/evidence/reports/index-signature-verification.json`
- `public-release-fetch/evidence/reports/subject-artifact-verification.json`
- `public-release-fetch/evidence/reports/managed-cleanup-probe.json`
- `public-release-fetch/evidence/dependency-graph.json`
- `public-release-fetch/evidence/scenarios/public-release-fetch-live.proof.json`

これらはRelease metadata、Asset名・size・digest、Index署名、CurrentなSource／Evidence Graphへ束縛された実Subject Artifactの署名とdigest、隔離rootでの実CLI fetch／verify／管理対象Cleanup、CurrentなEvidence Dependency Graphを保持します。これは`public-release-fetch`だけのEvidenceであり、4 Adapterのinstall/update/verify/rollback/uninstall、Offline、Vendor runtime、Subject definitiveを昇格しません。

入力判断、License、Secret、Authorityの機械可読境界は`contracts/public-release-fetch-decision-packet.v1.json`に固定します。Production Trust Storeは公開鍵だけを含み、Private signing key、GitHub token、環境変数dumpをEvidenceへ含めません。Release作成・編集・Asset upload・Production Trust変更はこのcommandの権限外です。
