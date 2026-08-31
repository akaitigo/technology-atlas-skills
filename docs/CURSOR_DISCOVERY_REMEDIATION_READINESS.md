# Cursor discovery remediation readiness

Cursor Projectの`.claude/skills/{skill_id}`と`.codex/skills/{skill_id}`はmanifest上の互換Pathですが、現在のConflict scanには未接続です。本契約は現在のSourceと固定offline Evidence GraphのDigestを結び、Source修正後はGraphをstaleとして実再実行する境界を固定します。

軽量確認は`make cursor-discovery-remediation-readiness-audit`で行います。Source修正、Path別の実CLI negative、固定offline lifecycle Evidence再生成、Core Evidence Dependency Gateは原子的なClosure sequenceです。現在はheavy rerun禁止のため未実行です。

このreadinessは互換性、配布、完成を表しません。Public Release、Production Trust、実Subject、Vendor runtimeも未実施または未提供で、全効果は`none`です。
