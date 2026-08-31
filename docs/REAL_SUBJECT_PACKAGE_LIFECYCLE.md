# Real Subject Package Lifecycle Preflight

`real-subject-package-lifecycle` は未完rowであり、現在の状態は `not-run` です。ここで固定するのは live 実行結果ではなく、将来の実Subject package導入で必要になる入力、4 Adapter分母、操作列、出力分母、fail-closed境界です。

## 前提

- `public-release-fetch` の8出力が current であること
- ownerが選択した `real-subject` が non-fixture であること
- 対象Subjectのsource checkpointが current であること
- 対象SubjectのEvidence Dependency gateが current-gate-passed であること
- 4 Adapterそれぞれで repository外の隔離install rootを使うこと
- Evidence出力先が repository外であること

## 固定分母

- Adapter: `codex` / `claude-code` / `cursor` / `generic-agent-skills`
- Operation sequence: `install` → `verify` → `update` → `offline-cache-tamper-rejection` → `rollback` → `uninstall-cleanup`
- Output files: 10 files
  - `live-summary.json`
  - `adapter-codex-lifecycle.json`
  - `adapter-claude-code-lifecycle.json`
  - `adapter-cursor-lifecycle.json`
  - `adapter-generic-agent-skills-lifecycle.json`
  - `offline-cache-tamper-rejection.json`
  - `rollback-retains-last-verified-tree.json`
  - `uninstall-cleanup-isolation.json`
  - `dependency-graph.json`
  - `real-subject-package-lifecycle.proof.json`

## 非主張

- まだ実行していないため、`real_subject_package_distribution` は `not-run`
- `vendor_agent_runtime` は別rowであり、このpreflightから昇格しない
- `authorization_effect` / `distribution_effect` / `completion_effect` はすべて `none`
- fixture鍵、tracked archive、local cache、synthetic receiptは代替として使わない
