# Adapter Discovery Conflict Gap

Cursor Adapter manifestはProject Scopeの`.claude/skills/{skill_id}`と`.codex/skills/{skill_id}`を互換Conflict Pathとして宣言しています。現CLIはProject Scopeでは`.agents/skills/{skill_id}`と`.cursor/skills/{skill_id}`だけを探索しており、前者2件を検出しません。

`make adapter-discovery-conflict-gap-audit`は隔離HOMEとrepository外の一時Projectを使い、両Pathの既存Skillが保持される一方、Default User rootへのInstallが進んでしまう現在のGapを実CLIで再現します。このGateのpassは互換性passではなく、未実装Gapが隠されていないことだけを意味します。

修正時は2つのProject互換rootをConflict scanへ追加し、各Pathの実CLI negativeを実行します。CLI Source変更で固定offline Evidenceがstaleになるため、そのEvidenceを実再生成してCore Evidence Dependency Gateを通すまでGapを閉じません。Public Release、Production Trust、実Subject、Vendor runtime、配布・完成効果はいずれも未実施または`none`です。
