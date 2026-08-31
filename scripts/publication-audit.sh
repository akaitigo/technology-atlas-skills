#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$repo_root"
publication_audit_digest="sha256:$(openssl dgst -sha256 scripts/publication-audit.sh | awk '{print $NF}')"
makefile_digest="sha256:$(openssl dgst -sha256 Makefile | awk '{print $NF}')"
publication_content_audit_digest="sha256:$(openssl dgst -sha256 scripts/publication-content-audit.sh | awk '{print $NF}')"
publication_candidate_schema_digest="sha256:$(openssl dgst -sha256 schemas/publication-candidate-tree.v1.schema.json | awk '{print $NF}')"
publication_candidate_contract_digest="sha256:$(openssl dgst -sha256 contracts/publication-candidate-tree.v1.json | awk '{print $NF}')"
publication_candidate_materializer_digest="sha256:$(openssl dgst -sha256 scripts/materialize-publication-candidate-tree.py | awk '{print $NF}')"
publication_candidate_verifier_digest="sha256:$(openssl dgst -sha256 scripts/verify-publication-candidate-tree.py | awk '{print $NF}')"
publication_candidate_audit_digest="sha256:$(openssl dgst -sha256 scripts/publication-candidate-tree-audit.sh | awk '{print $NF}')"
publication_candidate_negative_digest="sha256:$(openssl dgst -sha256 scripts/test-publication-candidate-tree.py | awk '{print $NF}')"
publication_replay_schema_digest="sha256:$(openssl dgst -sha256 schemas/publication-post-commit-replay.v1.schema.json | awk '{print $NF}')"
publication_replay_contract_digest="sha256:$(openssl dgst -sha256 contracts/publication-post-commit-replay.v1.json | awk '{print $NF}')"
publication_replay_verifier_digest="sha256:$(openssl dgst -sha256 scripts/verify-publication-post-commit-replay.py | awk '{print $NF}')"
publication_replay_audit_digest="sha256:$(openssl dgst -sha256 scripts/publication-post-commit-replay-audit.sh | awk '{print $NF}')"
publication_replay_negative_digest="sha256:$(openssl dgst -sha256 scripts/test-publication-post-commit-replay.py | awk '{print $NF}')"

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
./scripts/public-release-fetch-readiness-audit.sh
python3 ./scripts/test-public-release-fetch-readiness.py
./scripts/conflict-preservation-audit.sh
python3 ./scripts/test-conflict-preservation-evidence.py
./scripts/adapter-lifecycle-parity-audit.sh
python3 ./scripts/test-adapter-lifecycle-parity.py
./scripts/uninstall-cleanup-isolation-audit.sh
python3 ./scripts/test-uninstall-cleanup-isolation.py
./scripts/adapter-discovery-conflict-gap-audit.sh
python3 ./scripts/test-adapter-discovery-conflict-gap.py
./scripts/cursor-discovery-remediation-readiness-audit.sh
python3 ./scripts/test-cursor-discovery-remediation-readiness.py
./scripts/generic-explicit-root-boundary-audit.sh
python3 ./scripts/test-generic-explicit-root-boundary.py
./scripts/installer-root-safety-boundary-audit.sh
python3 ./scripts/test-installer-root-safety-boundary.py
./scripts/offline-cache-miss-boundary-audit.sh
python3 ./scripts/test-offline-cache-miss-boundary.py
./scripts/distribution-closure-orchestration-audit.sh
python3 ./scripts/test-distribution-closure-orchestration.py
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
jq -e \
  --arg makefile_digest "$makefile_digest" \
  --arg publication_audit_digest "$publication_audit_digest" \
  --arg publication_content_audit_digest "$publication_content_audit_digest" \
  --arg publication_candidate_schema_digest "$publication_candidate_schema_digest" \
  --arg publication_candidate_contract_digest "$publication_candidate_contract_digest" \
  --arg publication_candidate_materializer_digest "$publication_candidate_materializer_digest" \
  --arg publication_candidate_verifier_digest "$publication_candidate_verifier_digest" \
  --arg publication_candidate_audit_digest "$publication_candidate_audit_digest" \
  --arg publication_candidate_negative_digest "$publication_candidate_negative_digest" \
  --arg publication_replay_schema_digest "$publication_replay_schema_digest" \
  --arg publication_replay_contract_digest "$publication_replay_contract_digest" \
  --arg publication_replay_verifier_digest "$publication_replay_verifier_digest" \
  --arg publication_replay_audit_digest "$publication_replay_audit_digest" \
  --arg publication_replay_negative_digest "$publication_replay_negative_digest" '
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
  and .gates.public_release_fetch_readiness == "pass-boundary-only-live-not-run"
  and .gates.conflict_preservation == "pass-transaction-safety-only-no-distribution-effect"
  and .gates.adapter_lifecycle_parity == "pass-static-contract-only-no-distribution-effect"
  and .gates.uninstall_cleanup_isolation == "pass-targeted-filesystem-safety-no-distribution-effect"
  and .gates.adapter_discovery_conflict_gap == "pass-known-gap-retained-no-distribution-effect"
  and .gates.generic_explicit_root_boundary == "pass-targeted-cli-safety-no-distribution-effect"
  and .gates.installer_root_safety_boundary == "pass-filesystem-root-reject-known-overlap-gaps-no-distribution-effect"
  and .gates.offline_cache_miss_boundary == "pass-targeted-cli-safety-no-distribution-effect"
  and .gates.cursor_discovery_remediation_readiness == "pass-readiness-heavy-rerun-not-run"
  and .gates.distribution_closure_orchestration == "pass-orchestration-only-gaps-retained"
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
  and .public_release_fetch_readiness.status == "pass-boundary-only-live-not-run"
  and .public_release_fetch_readiness.observation.network_accessed == false
  and .public_release_fetch_readiness.observation.external_write_performed == false
  and .public_release_fetch_readiness.observation.github_release_fetch == "not-run"
  and .public_release_fetch_readiness.observation.owner_managed_live_command == "required-not-run"
  and .public_release_fetch_readiness.authorization_effect == "none"
  and .public_release_fetch_readiness.distribution_effect == "none"
  and .public_release_fetch_readiness.completion_effect == "none"
  and .public_release_fetch_readiness.distribution_complete == false
  and .public_release_fetch_readiness.subject_definitive == "not-asserted"
  and .public_release_fetch_readiness.input_boundary.owner_decision_inputs == ["immutable-release-tag","exact-target-commit","published-release-id","production-trust-store","real-subject","evidence-output"]
  and .public_release_fetch_readiness.input_boundary.release_bindings == ["signed-package-index","detached-index-signature","real-subject-package-artifacts"]
  and .public_release_fetch_readiness.input_boundary.runtime_requirements == ["repository-external-isolated-install-roots"]
  and .artifact_digests.public_release_readiness_schema == "sha256:c6d6957f0db0aaea662ad82e34f76094fca0a8af1247036f5c1ff84d72d151c8"
  and .artifact_digests.public_release_readiness_contract == "sha256:c8fc580608492ecc5f2f658607230d9a1d4436124922db30ccfa60d6fd664211"
  and .artifact_digests.public_release_readiness_decision == "sha256:71ab6ef29c9d9a1c531ce6ef1da9b540f459b339ddf8d12aa52bf55b8aadfc1f"
  and .artifact_digests.real_subject_preflight_schema == "sha256:595ac67ad06eb38e75d18d9307543634fd5346cf80ff24ad93a94edac034e9f1"
  and .artifact_digests.real_subject_preflight_contract == "sha256:2e583d6b7afde87713216aabb895bb6d8c8e0ffea282eac4d7fa2c9293cdc71a"
  and .artifact_digests.vendor_runtime_preflight_schema == "sha256:ac8ea92e3fdbe83aec77b51ad32fda18ca01e6e723d06d82574a1de14fec5524"
  and .artifact_digests.vendor_runtime_preflight_contract == "sha256:d16fb4d1c28e1b098d9051c616cdf38f3f5baef09aba20b4c801ab3535503351"
  and .artifact_digests.publication_candidate_schema == $publication_candidate_schema_digest
  and .artifact_digests.publication_candidate_contract == $publication_candidate_contract_digest
  and .artifact_digests.publication_candidate_materializer == $publication_candidate_materializer_digest
  and .artifact_digests.publication_candidate_verifier == $publication_candidate_verifier_digest
  and .artifact_digests.publication_content_audit == $publication_content_audit_digest
  and .artifact_digests.publication_candidate_audit == $publication_candidate_audit_digest
  and .artifact_digests.publication_candidate_negative == $publication_candidate_negative_digest
  and .artifact_digests.publication_replay_schema == $publication_replay_schema_digest
  and .artifact_digests.publication_replay_contract == $publication_replay_contract_digest
  and .artifact_digests.publication_replay_verifier == $publication_replay_verifier_digest
  and .artifact_digests.publication_replay_audit == $publication_replay_audit_digest
  and .artifact_digests.publication_replay_negative == $publication_replay_negative_digest
  and .artifact_digests.core_lock == "sha256:7ff55ab818347000fdbeded4adebde6ef4ff3510cdb7e359b631b46ebf18a456"
  and .artifact_digests.core_definitive_lock == "sha256:44e3af3dee83fb9e9d1aedabedcfddf31b8d974440991e04bf40918bdf8efc8e"
  and .artifact_digests.evidence_dependency_references == "sha256:995de7b05b436304aa72d5cabd0b0f2a39ee57bc71fc5a11472182c2fcc1c949"
  and .artifact_digests.makefile == $makefile_digest
  and .artifact_digests.publication_audit == $publication_audit_digest
  and .conflict_preservation.status == "pass-transaction-safety-only"
  and .conflict_preservation.adapters == ["codex","claude-code","cursor","generic-agent-skills"]
  and .conflict_preservation.adapter_passed == 4
  and .conflict_preservation.actual_cli_processes == true
  and .conflict_preservation.network_accessed == false
  and .conflict_preservation.yes_conflict_override == "forbidden-and-rejected"
  and .conflict_preservation.public_release_fetch == "not-run"
  and .conflict_preservation.real_subject_package_distribution == "not-run"
  and .conflict_preservation.vendor_agent_runtime == "not-run"
  and .conflict_preservation.subject_definitive == "not-asserted"
  and .conflict_preservation.authorization_effect == "none"
  and .conflict_preservation.distribution_effect == "none"
  and .conflict_preservation.completion_effect == "none"
  and .conflict_preservation.distribution_complete == false
  and .adapter_lifecycle_parity.scope == "static-distribution-contract-only"
  and [.adapter_lifecycle_parity.adapters[].id] == ["codex","claude-code","cursor","generic-agent-skills"]
  and .adapter_lifecycle_parity.required_cli_operations == ["list","install-subject","install-all","install-target-selection","update","verify","rollback","uninstall"]
  and .adapter_lifecycle_parity.claim_boundary.public_release_fetch == "not-run"
  and .adapter_lifecycle_parity.claim_boundary.real_subject_package_distribution == "not-run"
  and .adapter_lifecycle_parity.claim_boundary.vendor_agent_runtime == "not-run"
  and .adapter_lifecycle_parity.claim_boundary.subject_definitive == "not-asserted"
  and .adapter_lifecycle_parity.claim_boundary.authorization_effect == "none"
  and .adapter_lifecycle_parity.claim_boundary.distribution_effect == "none"
  and .adapter_lifecycle_parity.claim_boundary.completion_effect == "none"
  and .adapter_lifecycle_parity.claim_boundary.distribution_complete == false
  and .uninstall_cleanup_isolation.scope == "targeted-filesystem-safety-contract-and-real-cli-probe"
  and .uninstall_cleanup_isolation.adapters == ["codex","claude-code","cursor","generic-agent-skills"]
  and (.uninstall_cleanup_isolation.required_removed_resources | length) == 5
  and (.uninstall_cleanup_isolation.required_preserved_resources | length) == 6
  and .uninstall_cleanup_isolation.claim_boundary.behavior_scope == "repository-external-real-cli-probe"
  and .uninstall_cleanup_isolation.claim_boundary.public_release_fetch == "not-run"
  and .uninstall_cleanup_isolation.claim_boundary.real_subject_package_distribution == "not-run"
  and .uninstall_cleanup_isolation.claim_boundary.vendor_agent_runtime == "not-run"
  and .uninstall_cleanup_isolation.claim_boundary.subject_definitive == "not-asserted"
  and .uninstall_cleanup_isolation.claim_boundary.authorization_effect == "none"
  and .uninstall_cleanup_isolation.claim_boundary.distribution_effect == "none"
  and .uninstall_cleanup_isolation.claim_boundary.completion_effect == "none"
  and .uninstall_cleanup_isolation.claim_boundary.distribution_complete == false
  and .adapter_discovery_conflict_gap.status == "incomplete-known-gap-reproduced"
  and .adapter_discovery_conflict_gap.adapters == ["codex","claude-code","cursor","generic-agent-skills"]
  and .adapter_discovery_conflict_gap.missing_required_project_conflict_paths == [".claude/skills/{skill_id}",".codex/skills/{skill_id}"]
  and .adapter_discovery_conflict_gap.claim_boundary.adapter_compatibility_complete == false
  and .adapter_discovery_conflict_gap.claim_boundary.public_release_fetch == "not-run"
  and .adapter_discovery_conflict_gap.claim_boundary.real_subject_package_distribution == "not-run"
  and .adapter_discovery_conflict_gap.claim_boundary.vendor_agent_runtime == "not-run"
  and .adapter_discovery_conflict_gap.claim_boundary.authorization_effect == "none"
  and .adapter_discovery_conflict_gap.claim_boundary.distribution_effect == "none"
  and .adapter_discovery_conflict_gap.claim_boundary.completion_effect == "none"
  and .adapter_discovery_conflict_gap.claim_boundary.distribution_complete == false
  and .generic_explicit_root_boundary.status == "current-safety-only"
  and .generic_explicit_root_boundary.target == "generic-agent-skills"
  and .generic_explicit_root_boundary.adapter_denominator == ["codex","claude-code","cursor","generic-agent-skills"]
  and .generic_explicit_root_boundary.required_commands == ["list","install-subject","install-all","update","verify","rollback","uninstall"]
  and (.generic_explicit_root_boundary.required_non_mutation | length) == 4
  and .generic_explicit_root_boundary.claim_boundary.generic_explicit_root_enforced == true
  and .generic_explicit_root_boundary.claim_boundary.vendor_agent_runtime == "not-run"
  and .generic_explicit_root_boundary.claim_boundary.public_release_fetch == "not-run"
  and .generic_explicit_root_boundary.claim_boundary.real_subject_package_distribution == "not-run"
  and .generic_explicit_root_boundary.claim_boundary.authorization_effect == "none"
  and .generic_explicit_root_boundary.claim_boundary.distribution_effect == "none"
  and .generic_explicit_root_boundary.claim_boundary.completion_effect == "none"
  and .generic_explicit_root_boundary.claim_boundary.distribution_complete == false
  and .installer_root_safety_boundary.status == "filesystem-root-rejected-overlap-gaps-reproduced-incomplete"
  and .installer_root_safety_boundary.protected_root == "filesystem-root"
  and .installer_root_safety_boundary.required_options == ["skill-root","state-root","cache-dir"]
  and (.installer_root_safety_boundary.required_non_mutation | length) == 4
  and .installer_root_safety_boundary.required_gap_observations == ["exact-shared-root-accepted","symlink-alias-root-accepted"]
  and (.installer_root_safety_boundary.closure_requirements | length) == 5
  and .installer_root_safety_boundary.claim_boundary.filesystem_root_rejected == true
  and .installer_root_safety_boundary.claim_boundary.symlink_resolution == "known-gap-reproduced-incomplete"
  and .installer_root_safety_boundary.claim_boundary.path_overlap_detection == "known-gap-reproduced-incomplete"
  and .installer_root_safety_boundary.claim_boundary.source_fix_applied == false
  and .installer_root_safety_boundary.claim_boundary.fixed_offline_evidence_refreshed == false
  and .installer_root_safety_boundary.claim_boundary.vendor_agent_runtime == "not-run"
  and .installer_root_safety_boundary.claim_boundary.public_release_fetch == "not-run"
  and .installer_root_safety_boundary.claim_boundary.real_subject_package_distribution == "not-run"
  and .installer_root_safety_boundary.claim_boundary.authorization_effect == "none"
  and .installer_root_safety_boundary.claim_boundary.distribution_effect == "none"
  and .installer_root_safety_boundary.claim_boundary.completion_effect == "none"
  and .installer_root_safety_boundary.claim_boundary.distribution_complete == false
  and .offline_cache_miss_boundary.status == "current-safety-only"
  and .offline_cache_miss_boundary.adapter_denominator == ["codex","claude-code","cursor","generic-agent-skills"]
  and (.offline_cache_miss_boundary.required_non_mutation | length) == 3
  and .offline_cache_miss_boundary.claim_boundary.offline_cache_miss_rejected == true
  and .offline_cache_miss_boundary.claim_boundary.source_fallback == "forbidden-not-attempted"
  and .offline_cache_miss_boundary.claim_boundary.network_accessed == false
  and .offline_cache_miss_boundary.claim_boundary.vendor_agent_runtime == "not-run"
  and .offline_cache_miss_boundary.claim_boundary.public_release_fetch == "not-run"
  and .offline_cache_miss_boundary.claim_boundary.real_subject_package_distribution == "not-run"
  and .offline_cache_miss_boundary.claim_boundary.authorization_effect == "none"
  and .offline_cache_miss_boundary.claim_boundary.distribution_effect == "none"
  and .offline_cache_miss_boundary.claim_boundary.completion_effect == "none"
  and .offline_cache_miss_boundary.claim_boundary.distribution_complete == false
  and .cursor_discovery_remediation_readiness.status == "heavy-rerun-required-before-gap-closure"
  and .cursor_discovery_remediation_readiness.pending_project_conflict_paths == [".claude/skills/{skill_id}",".codex/skills/{skill_id}"]
  and .cursor_discovery_remediation_readiness.heavy_rerun.status == "prohibited-current-session-not-run"
  and .cursor_discovery_remediation_readiness.claim_boundary.source_fix_applied == false
  and .cursor_discovery_remediation_readiness.claim_boundary.fixed_offline_evidence_refreshed == false
  and .cursor_discovery_remediation_readiness.claim_boundary.adapter_compatibility_complete == false
  and .cursor_discovery_remediation_readiness.claim_boundary.production_trust_store == "not-provided"
  and .cursor_discovery_remediation_readiness.claim_boundary.completion_effect == "none"
  and .cursor_discovery_remediation_readiness.claim_boundary.distribution_complete == false
  and .index_sequence_anti_rollback.status == "targeted-real-cli-current"
  and .index_sequence_anti_rollback.current_sequence == 15
  and .index_sequence_anti_rollback.rejected_sequence == 14
  and (.index_sequence_anti_rollback.required_order | length) == 3
  and (.index_sequence_anti_rollback.required_non_mutation | length) == 4
  and .index_sequence_anti_rollback.fixture_key_scope == "fixture-e2e-only-not-production-trust"
  and .index_sequence_anti_rollback.claim_boundary.actual_cli_process == true
  and .index_sequence_anti_rollback.claim_boundary.production_trust_store == "not-provided"
  and .index_sequence_anti_rollback.claim_boundary.authorization_effect == "none"
  and .index_sequence_anti_rollback.claim_boundary.distribution_effect == "none"
  and .index_sequence_anti_rollback.claim_boundary.completion_effect == "none"
  and .index_sequence_anti_rollback.claim_boundary.distribution_complete == false
  and .distribution_closure_orchestration.status == "pass-orchestration-only-gaps-retained"
  and .distribution_closure_orchestration.supporting_tranches == 10
  and .distribution_closure_orchestration.adapter_discovery_conflict_coverage == "known-gap-reproduced-incomplete"
  and .distribution_closure_orchestration.generic_explicit_root_boundary == "targeted-cli-safety-current"
  and .distribution_closure_orchestration.installer_root_safety_boundary == "filesystem-root-rejected-overlap-gaps-reproduced-incomplete"
  and .distribution_closure_orchestration.offline_cache_miss_boundary == "targeted-cli-safety-current"
  and .distribution_closure_orchestration.cursor_discovery_remediation_readiness == "heavy-rerun-required-before-gap-closure"
  and .distribution_closure_orchestration.repository_admission_mode_separation == "local-live-required-public-attestation-bounded"
  and .distribution_closure_orchestration.index_sequence_anti_rollback == "targeted-real-cli-current"
  and .distribution_closure_orchestration.supporting_tranche_manifest_digest == "sha256:1b6307464f6b353e8b892d14778c5c8c7c8951059c4db0f4eb95ed8b9218f127"
  and .distribution_closure_orchestration.closure_row_manifest_digest == "sha256:60b53d3d3d723393d603fc17204682cf93bd9f30742109a979e510693ab2d349"
  and .distribution_closure_orchestration.core_root_inputs == "tracked-locks-bound-live-core-rerun-separate"
  and .distribution_closure_orchestration.core_root_input_manifest_digest == "sha256:0a20591f93d16a6f10d18ec872b6d1ae6deb04cdd3946b013b1b9025c01b5565"
  and .distribution_closure_orchestration.uninstall_cleanup_isolation == "targeted-filesystem-safety-current"
  and .distribution_closure_orchestration.required_e2e_output_sets == 3
  and .distribution_closure_orchestration.required_e2e_output_files == 26
  and .distribution_closure_orchestration.required_e2e_output_manifest_digest == "sha256:3705cad1b56d30eae8b70f9027def259e5267b0f1456148da3708fc9b45151ba"
  and .distribution_closure_orchestration.public_release_fetch == "live-inputs-not-provided"
  and .distribution_closure_orchestration.real_subject_package_lifecycle == "not-run"
  and .distribution_closure_orchestration.vendor_agent_runtime == "not-run"
  and .distribution_closure_orchestration.distribution_gap_zero == false
  and .distribution_closure_orchestration.subject_definitive == "not-asserted"
  and .distribution_closure_orchestration.authorization_effect == "none"
  and .distribution_closure_orchestration.distribution_effect == "none"
  and .distribution_closure_orchestration.completion_effect == "none"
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
