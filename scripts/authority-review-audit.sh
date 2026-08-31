#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
frontend_root="$repo_root/../frontend-behavior-atlas"
lock="$repo_root/contracts/authority-review-references.json"
index="$repo_root/index/packages.json"

jq -e '
  .schema_version == 1 and (.subjects | length) == 1 and
  (.subjects[0] |
    .subject == "frontend-behavior" and
    .status == "incomplete-human-review-required" and
    .mode == "read-only-proposal-only" and
    .packet_count == 80 and .deep_link_count == 80 and
    .pending_human == 80 and .human_decisions == 0 and
    .machine_proposal_clusters == 113 and
    .stale_holds == 3 and .stale_candidates == 3 and
    .source_lock_updates == 0 and .human_relock_choices == 0 and
    .allowed_actions == ["compare-review-packets", "open-primary-source-deep-link", "show-machine-proposal"] and
    .forbidden_actions == ["make-semantic-decision", "set-reviewer-automatically", "promote-human-reviewed", "automatic-stale-relock"] and
    (.references | length) == 5 and
    (.references | all(.commit == "6c2cfa41f0390ef23637fbfc8dd614a040f52618"))
  )
' "$lock" >/dev/null

if git -C "$frontend_root" rev-parse --git-dir >/dev/null 2>&1; then
  snapshot_root="$(mktemp -d)"
  trap 'rm -rf "$snapshot_root"' EXIT
  while IFS=$'\t' read -r commit relative expected_digest; do
    output="$snapshot_root/$(printf '%s' "$relative" | tr '/' '_')"
    git -C "$frontend_root" show "$commit:$relative" >"$output"
    actual_digest="sha256:$(openssl dgst -sha256 "$output" | awk '{print $NF}')"
    test "$actual_digest" = "$expected_digest"
  done < <(jq -r '.subjects[].references[] | [.commit, .path, .digest] | @tsv' "$lock")

  jq -e '
    .status == "incomplete-human-review-required" and .mode == "read-only" and
    .summary.packets == 80 and .summary.pending_human == 80 and .summary.human_reviewed == 0 and
    .summary.semantic_decisions_by_export == 0 and .summary.proposed_clusters == 113 and
    .decision_boundary.decisions_observed == 0 and .decision_boundary.input_owner == "human-reviewer" and
    .decision_boundary.export_accepts_writes == false and
    .capabilities.open_primary_source_deep_link == true and
    .capabilities.show_machine_proposed_clusters == true and
    .capabilities.write_decisions == false and .capabilities.promote_human_review == false
  ' "$snapshot_root/authority_portal_review-export.v1.json" >/dev/null
  jq -e '.summary.packets == 80 and .summary.pending_human == 80 and .summary.human_reviewed == 0 and .summary.semantic_decisions_by_export == 0' "$snapshot_root/authority_review-packets_priority-0.snapshot.json" >/dev/null
  jq -e '.status == "proposal-only-explicit-relock-required" and .summary.stale_documents == 3 and .summary.locked_digests_updated == 0 and .summary.human_choices == 0' "$snapshot_root/authority_stale-relock-candidates.json" >/dev/null
fi

jq -e --slurpfile lock "$lock" '
  .schema_version == 13 and .sequence >= 15 and
  ($lock[0].subjects[0] | del(.subject, .atlas_id)) as $expected |
  (.subjects[] | select(.subject == "frontend-behavior")) as $subject |
  $subject.authority_review == $expected and
  $subject.source == "akaitigo/frontend-behavior-atlas@8a9e34a89a55cc53702032783c06ede7246a286f" and
  $subject.depth_parity.install_eligible == false and
  $subject.depth_parity.subject_definitive == "not-asserted"
' "$index" >/dev/null

echo "Authority Review監査済み: packet=80 human_decision=0 read-only proposal-only stale_relock=0"
