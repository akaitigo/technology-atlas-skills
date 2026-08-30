---
name: fixture-routing-router
description: 固定Fixture Atlas ReleaseからCapability、Decision、Runbook、Evidenceへ段階的にRouteする合成Routerです。
license: Apache-2.0
---

# Fixture Router Atlas Router

固定Atlas Release `fixture-router-atlas@v1.0.0`へRouteする。技術知識を複製せず、必要な索引だけを段階的に読む。

1. `references/capability-index.json`でSubject境界とCapabilityを確認する。
2. 必要時だけLab、Decision、Runbook、Evidenceの各Indexを読む。
3. `scripts/route.py <kind> <id>`で固定URIとDigestを取得する。
4. Coverage外は`coverage-gap`として返し、存在しない機能を作らない。
5. 読取要求では変更せず、実行要求でもAgent Hostの権限・承認・Sandboxを守る。
