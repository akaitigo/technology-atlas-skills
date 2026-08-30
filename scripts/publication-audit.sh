#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$repo_root"

test -z "$(git status --porcelain)"
git rev-parse --verify HEAD >/dev/null

./scripts/dco-range-audit.sh
./scripts/test-dco-range-audit.sh

secret_pattern='(gh[pousr]_[A-Za-z0-9_]{20,}|github_pat_[A-Za-z0-9_]{20,}|AKIA[0-9A-Z]{16}|ASIA[0-9A-Z]{16}|AIza[0-9A-Za-z_-]{30,}|sk-(proj-)?[0-9A-Za-z_-]{20,}|xox[baprs]-[0-9A-Za-z-]{10,}|-----BEGIN [A-Z ]*PRIVATE KEY-----|aws_secret_access_key[[:space:]]*[:=]|_authToken[[:space:]]*=)'
user_path='/'"Users/"
home_path='/'"home/"
personal_name='nakayama''ryuuukei'
private_workspace='private''-code'
internal_suffix='inter''nal'
corp_suffix='co''rp'
private_pattern="($user_path|$home_path[^<[:space:]]+|$personal_name|$private_workspace|@[A-Za-z0-9.-]+\\.($internal_suffix|$corp_suffix)([^A-Za-z0-9.-]|$))"

if git grep -nIE "$secret_pattern" -- .; then
  echo "追跡Fileに秘密情報候補があります" >&2
  exit 1
fi
if git grep -nIE "$private_pattern" -- .; then
  echo "追跡Fileに個人・内部情報候補があります" >&2
  exit 1
fi
if git ls-files | grep -E -i '(^|/)(\.env($|\.)|id_(rsa|ed25519)|credentials?|secrets?|.*\.pem$|.*\.p12$|.*\.key$)'; then
  echo "追跡対象に秘密File名候補があります" >&2
  exit 1
fi
test -z "$(git ls-files -s | awk '$1 == 120000 {print $4}')"

archive_count=0
while IFS= read -r -d '' archive; do
  archive_count=$((archive_count + 1))
  tar -tzf "$archive" >/dev/null
  if tar -xOzf "$archive" | LC_ALL=C grep -aE "$secret_pattern|$private_pattern"; then
    echo "配布Archiveに公開不可情報候補があります: $archive" >&2
    exit 1
  fi
done < <(git ls-files -z '*.tgz')
test "$archive_count" -gt 0

while IFS=$'\t' read -r relative expected_digest expected_size; do
  archive="index/$relative"
  git ls-files --error-unmatch "$archive" >/dev/null
  actual_digest="sha256:$(openssl dgst -sha256 "$archive" | awk '{print $NF}')"
  actual_size="$(wc -c <"$archive" | tr -d ' ')"
  test "$actual_digest" = "$expected_digest"
  test "$actual_size" = "$expected_size"
done < <(jq -r '.packages[] | [.artifact.path, .artifact.digest, (.artifact.size_bytes | tostring)] | @tsv' index/packages.json)

jq -e '
  .schema_version == 13 and .sequence >= 15 and
  (.packages | all(
    .completion.scope == "bounded" and
    .completion.status == "epoch-complete" and
    .completion.subject_definitive == "not-asserted" and
    .core_definitive.contract_state == "main-final" and
    .core_definitive.core_commit == "072d7ca77981f51754e824d70c6d4ecd55ea67e5" and
    .core_definitive.bounded_completion_class == "bounded-complete" and
    .core_definitive.promotion_policy == "fail-closed-unless-core-definitive-gate-passes" and
    (.completion.warning_codes | index("legacy-v1-not-subject-definitive")) and
    (.completion.warning_codes | index("coverage-gap-must-remain-visible")) and
    .completion.migration.status == "required" and
    .completion.migration.target == "core-v2-subject-definitive" and
    (.compatibility | to_entries | all(.value.definitive_handling == "warn-and-preserve-bounded-route")) and
    (.compatibility | to_entries | all(.value.evidence_dependency_handling == "fail-closed-and-route-actual-rerun")) and
    (.compatibility | to_entries | all(.value.bounded_replay_handling == "separate-from-independent-forward-eval-and-completion")) and
    (.compatibility | to_entries | all(.value.independent_forward_handling == "scope-and-evidence-without-completion-promotion")) and
    .depth_parity.status == "satisfied" and
    .depth_parity.install_eligible == true and
    .depth_parity.routing_mode == "satisfied-only" and
    .depth_parity.subject_definitive == "not-asserted"
    and .definitive_eval.matrix_cells == 112
    and (.version == "v0.9.0" and .definitive_eval.independent_forward_eval == "not-run" or
      .version == "v1.0.0" and .definitive_eval.independent_forward_eval == "pass-isolated-fixture" and
      .definitive_eval.independent_forward_proof.scope == "repository-isolated-fixture-only" and
      .definitive_eval.independent_forward_proof.completion_effect == "none" and
      .definitive_eval.independent_forward_proof.distribution_effect == "none")
    and .definitive_eval.reproducible_replay.status == "not-run"
    and .definitive_eval.skill_completion == "not-asserted"
    and .definitive_eval.coverage_completion == "not-asserted"
    and .definitive_eval.distribution_decision == "not-derived-from-contract-pass"
    and .evidence_dependency.contract_state == "main-final"
    and .evidence_dependency.core_commit == "072d7ca77981f51754e824d70c6d4ecd55ea67e5"
    and .evidence_dependency.completion_answer == "fail-closed"
    and .evidence_dependency.recommendation_answer == "fail-closed"
  )) and
  (.subjects | any(
    .subject == "frontend-behavior" and
    .depth_parity.status == "incomplete" and
    .depth_parity.total_axes == 18 and
    (.depth_parity.satisfied_axes | length) == 1 and
    (.depth_parity.partial_axes | length) == 17 and
    .depth_parity.install_eligible == false and
    .depth_parity.subject_definitive == "not-asserted" and
    .core_definitive.contract_state == "main-final" and
    .core_definitive.core_commit == "072d7ca77981f51754e824d70c6d4ecd55ea67e5" and
    .authority_review.status == "incomplete-human-review-required" and
    .authority_review.mode == "read-only-proposal-only" and
    .authority_review.packet_count == 80 and
    .authority_review.pending_human == 80 and
    .authority_review.human_decisions == 0 and
    .authority_review.source_lock_updates == 0
    and .definitive_eval.status == "incomplete-mastery-routing-gaps"
    and .definitive_eval.contract_passed == 112
    and .definitive_eval.routed_cells == 110
    and .definitive_eval.routing_gaps == 2
    and .definitive_eval.routing_gap_ids == ["skill.operate.foundations-mechanics", "skill.troubleshoot.foundations-mechanics"]
    and .definitive_eval.partial_coverage_cells == 112
    and .definitive_eval.independent_forward_eval == "not-run"
    and .definitive_eval.reproducible_replay.status == "pass-bounded-replay"
    and .definitive_eval.reproducible_replay.independent_agent_forward_eval == "not-run"
    and .definitive_eval.reproducible_replay.completion_effect == "none"
    and .definitive_eval.reproducible_replay.distribution_effect == "none"
    and .definitive_eval.skill_completion == "not-asserted"
    and .definitive_eval.coverage_completion == "not-asserted"
    and .evidence_dependency.status == "missing-graph-fail-closed"
    and .evidence_dependency.rerun_route.status == "actual-rerun-required"
  )) and
  (.subjects | any(
    .subject == "argocd" and
    .source == "akaitigo/argocd-reference-atlas@9a92d451641c72671322690cbc6548afbab16a0d" and
    .source_status == "fixed-digest-bound" and
    .depth_parity.status == "incomplete" and
    .depth_parity.total_axes == 18 and
    (.depth_parity.satisfied_axes | length) == 1 and
    (.depth_parity.partial_axes | length) == 15 and
    (.depth_parity.missing_axes | length) == 2 and
    .depth_parity.reference_status == "bound" and
    .depth_parity.install_eligible == false and
    .depth_parity.subject_definitive == "not-asserted" and
    .definitive_eval.contract_passed == 112 and
    .definitive_eval.routed_cells == 111 and
    .definitive_eval.routing_gaps == 1 and
    .definitive_eval.routing_gap_ids == ["skill.build.failure-recovery"] and
    .definitive_eval.partial_coverage_cells == 48 and
    .definitive_eval.independent_forward_eval == "not-run" and
    .definitive_eval.skill_completion == "not-asserted" and
    .definitive_eval.coverage_completion == "not-asserted" and
    .evidence_dependency.status == "stale-fail-closed" and
    .evidence_dependency.completion_answer == "fail-closed" and
    .evidence_dependency.recommendation_answer == "fail-closed" and
    .evidence_dependency.rerun_route.status == "actual-rerun-required"
  )) and
  (.subjects | any(
    .subject == "rabbitmq" and
    .source == "akaitigo/rabbitmq-reference-atlas@9c7a9a3a504e68c15554276565e5913a028bd99a" and
    .source_status == "fixed-digest-bound" and
    .depth_parity.status == "incomplete" and
    .depth_parity.total_axes == 18 and
    (.depth_parity.satisfied_axes | length) == 1 and
    (.depth_parity.partial_axes | length) == 14 and
    (.depth_parity.missing_axes | length) == 3 and
    .depth_parity.reference_status == "bound" and
    .depth_parity.install_eligible == false and
    .depth_parity.subject_definitive == "not-asserted" and
    .definitive_eval.contract_passed == 20 and
    .definitive_eval.routed_cells == 20 and
    .definitive_eval.routing_gaps == 92 and
    (.definitive_eval.routing_gap_ids | length) == 92 and
    .definitive_eval.independent_forward_eval == "not-run" and
    .definitive_eval.skill_completion == "not-asserted" and
    .definitive_eval.coverage_completion == "not-asserted" and
    .evidence_dependency.status == "stale-fail-closed" and
    .evidence_dependency.completion_answer == "fail-closed" and
    .evidence_dependency.recommendation_answer == "fail-closed" and
    .evidence_dependency.rerun_route.status == "actual-rerun-required"
  ))
' index/packages.json >/dev/null

./scripts/verify-legacy-v1.sh
./scripts/core-definitive-v2-audit.sh
./scripts/test-core-definitive-v2-boundary.sh
./scripts/depth-parity-audit.sh
./scripts/authority-review-audit.sh
./scripts/definitive-eval-audit.sh
./scripts/forward-eval-replay-audit.sh
./scripts/independent-forward-eval-audit.sh
case "${ATLAS_ADMISSION_MODE:-local-live}" in
  local-live) ATLAS_DISTRIBUTION_EVIDENCE_MODE=live ./scripts/distribution-boundary-audit.sh ;;
  public-attestation) ATLAS_DISTRIBUTION_EVIDENCE_MODE=tracked ./scripts/distribution-boundary-audit.sh ;;
esac
python3 ./scripts/test-distribution-boundary-evidence.py
python3 ./scripts/test-subject-source-checkpoint-boundary.py
case "${ATLAS_ADMISSION_MODE:-local-live}" in
  local-live)
    python3 ./scripts/verify-subject-source-checkpoint.py --root . --mode live --source-root ../argocd-reference-atlas
    python3 ./scripts/verify-subject-source-checkpoint.py --root . --contract contracts/rabbitmq-source-checkpoint.v1.json --report evidence/subject-checkpoints/rabbitmq-source-checkpoint-audit.json --mode live --source-root ../rabbitmq-reference-atlas
    ./scripts/repo-admission-audit.sh
    ;;
  public-attestation)
    python3 ./scripts/verify-subject-source-checkpoint.py --root . --mode tracked
    python3 ./scripts/verify-subject-source-checkpoint.py --root . --contract contracts/rabbitmq-source-checkpoint.v1.json --report evidence/subject-checkpoints/rabbitmq-source-checkpoint-audit.json --mode tracked
    ./scripts/repo-admission-public-ci-audit.sh
    ;;
  *)
    echo "不正なRepository admission監査modeです: ${ATLAS_ADMISSION_MODE}" >&2
    exit 1
    ;;
esac
./scripts/fixture-subject-evidence-dependency-audit.sh
./scripts/evidence-dependency-audit.sh
GOCACHE="$repo_root/.cache/go-build" go run ./cmd/non-regression-gate --root "$repo_root"
./scripts/neutral-language-audit.sh
./scripts/verify-evidence.sh
test "$(jq -r .status evidence/repository-completion-certificate.json)" = "local-complete"
jq -e '
  .completion_semantics.subject_release == "bounded-complete" and
  .completion_semantics.subject_definitive == "not-asserted" and
  .completion_semantics.core_v2_definitive_gate == "main-final" and
  .completion_semantics.coverage_policy == "coverage-gap-must-remain-visible" and
  .gates.non_regression_baseline == "pass" and
  .gates.neutral_language == "pass" and
  .gates.depth_parity == "pass" and
  .gates.authority_review == "pass"
  and .gates.definitive_eval == "pass-contract-only-not-completion"
  and .gates.forward_eval_replay == "pass-bounded-not-independent"
  and .gates.independent_forward_eval == "pass-isolated-fixture-not-subject-completion"
  and .gates.distribution_boundary == "pass-real-cli-fixture-scope-gaps-retained"
  and .gates.evidence_dependency == "pass-fail-closed"
  and .gates.repository_admission == "pass-no-completion-effect"
  and .gates.subject_source_checkpoint == "pass-bounded-checkpoint-gap-retained"
  and .gates.core_definitive_v2 == "pass-contract-locked-gap-retained"
  and .gates.dco_range == "pass-new-commit-range"
  and .repository_admission.status == "pass"
  and .repository_admission.fleet_write == "blocked-existing-repositories-denied"
  and .repository_admission.workspace_write == "allowed"
  and .repository_admission.push == "allowed"
  and .repository_admission.push_checkpoint_status == "source-authority-checkpoints-verified"
  and .repository_admission.repo_validate == "ok"
  and .repository_admission.completion_effect == "none"
  and .repository_admission.distribution_gap_effect == "none"
  and .repository_admission_public_ci.push_authority_status == "source-authority-checkpoints-verified"
  and (.repository_admission_public_ci.push_authority_requirements | sort) == (["platform-cryptographic-signature","platform-dco","platform-ci","control-plane-cryptographic-signature","control-plane-dco","control-plane-ci"] | sort)
  and .repository_admission_public_ci.source_authority_checkpoints.platform == {"ci_run_id":33326031701,"commit":"340e5caf08f5e12530fa63fc1ef06e3f29bbf453","cryptographic_signature":"verified","dco":"present","main_ci":"success"}
  and .repository_admission_public_ci.source_authority_checkpoints.control_plane == {"ci_run_id":33326036927,"commit":"0a95fec141255dd50203f01207dc9ca721fc4d0c","cryptographic_signature":"verified","dco":"present","main_ci":"success"}
  and .distribution_boundary.status == "pass"
  and .distribution_boundary.scope == "signed-fixture-artifact-real-cli-distribution-boundary"
  and .distribution_boundary.source_commit == "937f6031cd147ee11024d44351ceaaf16e0066ef"
  and .distribution_boundary.adapters == ["codex","claude-code","cursor","generic-agent-skills"]
  and .distribution_boundary.adapter_passed == 4
  and .distribution_boundary.actual_cli_processes == true
  and .distribution_boundary.offline_tamper_rejected == true
  and .distribution_boundary.cleanup_passed == true
  and .distribution_boundary.github_release_fetch == "not-run"
  and .distribution_boundary.vendor_agent_runtime == "not-run"
  and .distribution_boundary.real_subject_package_distribution == "not-run"
  and .distribution_boundary.fixture_key_scope == "fixture-e2e-only-not-production-release"
  and .distribution_boundary.subject_definitive == "not-asserted"
  and .distribution_boundary.distribution_complete == false
  and .distribution_boundary.completion_effect == "none"
  and .evidence_dependency.binding == "signed-package-index"
  and .evidence_dependency.contract_state == "main-final"
  and .evidence_dependency.core_commit == "072d7ca77981f51754e824d70c6d4ecd55ea67e5"
  and .evidence_dependency.package_index_schema == 13
  and .evidence_dependency.package_index_sequence == 15
  and .evidence_dependency.profiles_total == 9
  and .evidence_dependency.current_gate_passed == 1
  and .evidence_dependency.missing_graph_fail_closed == 6
  and .evidence_dependency.stale_fail_closed == 2
  and .evidence_dependency.subject_candidates_total == 7
  and .evidence_dependency.source_release_unbound == 4
  and .evidence_dependency.depth_reference_missing == 4
  and .evidence_dependency.completion_answer == "fail-closed-when-not-current"
  and .evidence_dependency.recommendation_answer == "fail-closed-when-not-current"
  and .evidence_dependency.independent_forward_eval.fixture_routing == "pass-isolated-fixture"
  and .evidence_dependency.independent_forward_eval.scope == "repository-isolated-fixture-only"
  and .evidence_dependency.independent_forward_eval.completion_effect == "none"
  and .evidence_dependency.independent_forward_eval.distribution_effect == "none"
  and .evidence_dependency.independent_forward_eval.frontend_behavior == "not-run"
  and .evidence_dependency.independent_forward_eval.frontend_routing_gaps == 2
  and .evidence_dependency.independent_forward_eval.frontend_routing_gap_ids == ["skill.operate.foundations-mechanics", "skill.troubleshoot.foundations-mechanics"]
  and .evidence_dependency.independent_forward_eval.frontend_partial_coverage_cells == 112
  and .evidence_dependency.independent_forward_eval.argocd == "not-run"
  and .evidence_dependency.independent_forward_eval.argocd_routing_gaps == 1
  and .evidence_dependency.independent_forward_eval.argocd_routing_gap_ids == ["skill.build.failure-recovery"]
  and .evidence_dependency.independent_forward_eval.argocd_partial_coverage_cells == 48
  and .evidence_dependency.independent_forward_eval.argocd_evidence_dependency == "stale-fail-closed"
  and .evidence_dependency.independent_forward_eval.rabbitmq == "not-run"
  and .evidence_dependency.independent_forward_eval.rabbitmq_source_forward_eval == "fail-6-of-10"
  and .evidence_dependency.independent_forward_eval.rabbitmq_routing_gaps == 92
  and (.evidence_dependency.independent_forward_eval.rabbitmq_routing_gap_ids | length) == 92
  and .evidence_dependency.independent_forward_eval.rabbitmq_evidence_dependency == "stale-fail-closed"
' evidence/repository-completion-certificate.json >/dev/null
test -z "$(git status --porcelain)"

echo "公開監査済み: admission=${ATLAS_ADMISSION_MODE:-local-live}、DCO、bounded Completion、Depth Parity、Authority Review、Definitive Eval、Evidence Dependency、legacy v1履歴、tracked files、archives"
