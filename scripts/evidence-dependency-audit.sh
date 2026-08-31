#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd "$(dirname "$0")/.." && pwd)
lock="$repo_root/contracts/evidence-dependency-references.json"
index="$repo_root/index/packages.json"
suite="$repo_root/evals/evidence-dependency/cases.json"
core_root="$repo_root/../reference-atlas-core"
commit=$(jq -r '.core_commit' "$lock")

python3 "$repo_root/scripts/verify-subject-source-checkpoint.py" --root "$repo_root" --mode tracked >/dev/null
python3 "$repo_root/scripts/verify-subject-source-checkpoint.py" --root "$repo_root" --contract contracts/rabbitmq-source-checkpoint.v1.json --report evidence/subject-checkpoints/rabbitmq-source-checkpoint-audit.json --mode tracked >/dev/null

jq -e '
  .schema_version == 1 and .contract_state == "main-final" and
  .core_commit == "072d7ca77981f51754e824d70c6d4ecd55ea67e5" and
  .input_kinds == ["source","harness","runtime","profile"] and
  .required_structures == ["scenario-proof-index","scenario-closure-plan"] and
  (.policy | to_entries | all(.value == true)) and
  .fail_closed_outputs == ["completion-answer","recommendation-answer"]
' "$lock" >/dev/null

jq -e '
  .schema_version == 13 and .sequence == 15 and
  ([.packages[], .subjects[]] | length) == 9 and
  ([.packages[], .subjects[]] | map(select(.evidence_dependency.status == "current-gate-passed")) | length) == 1 and
  ([.packages[], .subjects[]] | map(select(.evidence_dependency.status == "missing-graph-fail-closed")) | length) == 6 and
  ([.packages[], .subjects[]] | map(select(.evidence_dependency.status == "stale-fail-closed")) | length) == 2 and
  ([.packages[], .subjects[]] | all(
    .evidence_dependency.schema_version == 1 and
    .evidence_dependency.contract_state == "main-final" and
    .evidence_dependency.core_commit == "072d7ca77981f51754e824d70c6d4ecd55ea67e5" and
    (.evidence_dependency.status == "missing-graph-fail-closed" or .evidence_dependency.status == "stale-fail-closed" or .evidence_dependency.status == "current-gate-passed") and
    .evidence_dependency.completion_answer == "fail-closed" and
    .evidence_dependency.recommendation_answer == "fail-closed" and
    .evidence_dependency.rerun_route.status == "actual-rerun-required" and
    .evidence_dependency.rerun_route.procedure == "references/evidence-dependency-rerun.json" and
    .evidence_dependency.rerun_route.authorization == "host-and-user-approval-required" and
    .evidence_dependency.rerun_route.commands[-1] == "atlas audit <subject-atlas-directory> --gate evidence-dependency"
  ))
' "$index" >/dev/null

jq -e '
  (.subjects[] | select(.subject == "argocd") |
    .source == "akaitigo/argocd-reference-atlas@9a92d451641c72671322690cbc6548afbab16a0d" and
    .evidence_dependency.status == "stale-fail-closed" and
    (.evidence_dependency.graph == null) and
    .evidence_dependency.completion_answer == "fail-closed" and
    .evidence_dependency.recommendation_answer == "fail-closed" and
    (.evidence_dependency.rerun_route.commands | index("make skill-definitive-eval")) != null and
    .definitive_eval.independent_forward_eval == "not-run")
' "$index" >/dev/null

jq -e '
  (.subjects[] | select(.subject == "rabbitmq") |
    .source == "akaitigo/rabbitmq-reference-atlas@9c7a9a3a504e68c15554276565e5913a028bd99a" and
    .evidence_dependency.status == "stale-fail-closed" and
    (.evidence_dependency.graph == null) and
    .evidence_dependency.completion_answer == "fail-closed" and
    .evidence_dependency.recommendation_answer == "fail-closed" and
    (.evidence_dependency.rerun_route.commands | index("make definitive-skill-eval")) != null and
    .definitive_eval.independent_forward_eval == "not-run" and
    .definitive_eval.routing_gaps == 92)
' "$index" >/dev/null

fixture_graph="$repo_root/fixtures/fixture-router-atlas/evidence/dependency-graph.json"
distribution_graph="$repo_root/evidence/distribution-boundary/signed-offline-lifecycle/evidence/dependency-graph.json"
release_readiness_graph="$repo_root/evidence/distribution-boundary/public-release-fetch-readiness/evidence/dependency-graph.json"
conflict_graph="$repo_root/evidence/distribution-boundary/conflict-preservation/evidence/dependency-graph.json"
closure_graph="$repo_root/evidence/distribution-boundary/closure-orchestration/evidence/dependency-graph.json"
fixture_graph_digest="sha256:$(shasum -a 256 "$fixture_graph" | awk '{print $1}')"
jq -e --arg digest "$fixture_graph_digest" '
  (.packages[] | select(.version == "v1.0.0") |
    .evidence_dependency.status == "current-gate-passed" and
    .evidence_dependency.graph.path == "fixtures/fixture-router-atlas/evidence/dependency-graph.json" and
    .evidence_dependency.graph.digest == $digest and
    .evidence_dependency.completion_answer == "fail-closed" and
    .evidence_dependency.recommendation_answer == "fail-closed") and
  (.packages[] | select(.version == "v0.9.0") |
    .evidence_dependency.status == "missing-graph-fail-closed" and
    (.evidence_dependency.graph == null)) and
  (.subjects[] | select(.subject == "frontend-behavior") |
    .evidence_dependency.status == "missing-graph-fail-closed" and
    .definitive_eval.independent_forward_eval == "not-run")
' "$index" >/dev/null

jq -e '
  (.subjects[] | select(.subject == "frontend-behavior") |
    (.evidence_dependency.rerun_route.commands | index("./scripts/forward-eval-replay-audit.sh")) != null and
    .definitive_eval.reproducible_replay.status == "pass-bounded-replay" and
    .definitive_eval.reproducible_replay.independent_agent_forward_eval == "not-run" and
    .definitive_eval.reproducible_replay.completion_effect == "none" and
    .definitive_eval.reproducible_replay.distribution_effect == "none"
  )
' "$index" >/dev/null

jq -e '.packages | all(.compatibility | to_entries | all(.value.evidence_dependency_handling == "fail-closed-and-route-actual-rerun"))' "$index" >/dev/null
jq -e '.packages | all((.evidence_dependency.rerun_route.commands | index("./scripts/independent-forward-eval-audit.sh")) != null)' "$index" >/dev/null

jq -e '.core_commit == "072d7ca77981f51754e824d70c6d4ecd55ea67e5" and (.cases | length) == 15 and ([.cases[].status] | all(. == "required")) and ([.cases[].id] | index("argocd-graph-omits-current-router-input-and-stays-stale")) != null and ([.cases[].id] | index("rabbitmq-graph-omits-current-router-input-and-stays-stale")) != null and ([.cases[].id] | index("public-release-fetch-preflight-graph-does-not-close-live-gap")) != null and ([.cases[].id] | index("conflict-preservation-graph-binds-real-cli-without-distribution-promotion")) != null and ([.cases[].id] | index("distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps")) != null' "$suite" >/dev/null
jq -e '([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("adapter-discovery-known-gap-visible")) != null and ([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("adapter-compatibility-complete-false")) != null' "$suite" >/dev/null
jq -e '([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("generic-explicit-root-real-cli-safety-current")) != null and ([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("generic-explicit-root-has-no-distribution-or-completion-effect")) != null' "$suite" >/dev/null
jq -e '([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("installer-root-safety-real-cli-current")) != null and ([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("installer-root-symlink-and-overlap-known-gaps-reproduced")) != null and ([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("installer-root-source-fix-and-fixed-rerun-false")) != null' "$suite" >/dev/null
jq -e '([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("offline-cache-miss-real-cli-safety-current")) != null and ([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("offline-cache-source-fallback-forbidden")) != null' "$suite" >/dev/null
jq -e '([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("cursor-remediation-binds-source-and-fixed-offline-graph")) != null and ([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("cursor-source-change-requires-heavy-rerun")) != null' "$suite" >/dev/null
jq -e '([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("local-live-admission-required")) != null and ([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("public-attestation-signed-digest-only")) != null and ([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("private-checkout-not-requested")) != null and ([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("public-attestation-effects-none")) != null' "$suite" >/dev/null
jq -e '([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("signed-index-sequence-rollback-rejected")) != null and ([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("anti-rollback-fixture-scope-retained")) != null and ([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("anti-rollback-effects-none")) != null' "$suite" >/dev/null
jq -e '([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("six-owner-inputs-pending")) != null and ([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("release-bindings-required")) != null and ([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("isolated-runtime-root-required")) != null' "$suite" >/dev/null
jq -e '([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("required-e2e-output-layout-bound")) != null and ([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("real-subject-preflight-contract-bound")) != null and ([.cases[] | select(.id == "distribution-closure-orchestration-binds-supporting-evidence-and-retains-gaps") | .assertions[]] | index("vendor-runtime-preflight-contract-bound")) != null' "$suite" >/dev/null

jq -e '
  (.closure_rows[2] | .id == "real-subject-package-lifecycle" and .status == "not-run" and .preflight_contract == "contracts/real-subject-package-lifecycle-preflight.v1.json") and
  (.closure_rows[3] | .id == "vendor-agent-runtime" and .status == "not-run" and .preflight_contract == "contracts/vendor-agent-runtime-preflight.v1.json") and
  (.required_e2e_outputs | length) == 3 and
  (.required_e2e_outputs[] | select(.id == "public-release-fetch") | .status == "live-inputs-not-provided" and .output_root_binding == "evidence-output" and .required_files == ["public-release-fetch/evidence/reports/live-summary.json","public-release-fetch/evidence/reports/release-metadata.json","public-release-fetch/evidence/reports/release-assets.json","public-release-fetch/evidence/reports/index-signature-verification.json","public-release-fetch/evidence/reports/subject-artifact-verification.json","public-release-fetch/evidence/reports/managed-cleanup-probe.json","public-release-fetch/evidence/dependency-graph.json","public-release-fetch/evidence/scenarios/public-release-fetch-live.proof.json"]) and
  (.required_e2e_outputs[] | select(.id == "real-subject-package-lifecycle") | .status == "not-run" and .output_root_binding == "evidence-output" and .required_files == ["real-subject-package-lifecycle/evidence/reports/live-summary.json","real-subject-package-lifecycle/evidence/reports/adapter-codex-lifecycle.json","real-subject-package-lifecycle/evidence/reports/adapter-claude-code-lifecycle.json","real-subject-package-lifecycle/evidence/reports/adapter-cursor-lifecycle.json","real-subject-package-lifecycle/evidence/reports/adapter-generic-agent-skills-lifecycle.json","real-subject-package-lifecycle/evidence/reports/offline-cache-tamper-rejection.json","real-subject-package-lifecycle/evidence/reports/rollback-retains-last-verified-tree.json","real-subject-package-lifecycle/evidence/reports/uninstall-cleanup-isolation.json","real-subject-package-lifecycle/evidence/dependency-graph.json","real-subject-package-lifecycle/evidence/scenarios/real-subject-package-lifecycle.proof.json"]) and
  (.required_e2e_outputs[] | select(.id == "vendor-agent-runtime") | .status == "not-run" and .output_root_binding == "evidence-output" and .required_files == ["vendor-agent-runtime/evidence/reports/live-summary.json","vendor-agent-runtime/evidence/reports/codex-runtime-observation.json","vendor-agent-runtime/evidence/reports/claude-code-runtime-observation.json","vendor-agent-runtime/evidence/reports/cursor-runtime-observation.json","vendor-agent-runtime/evidence/reports/generic-agent-skills-runtime-observation.json","vendor-agent-runtime/evidence/reports/authority-boundary.json","vendor-agent-runtime/evidence/dependency-graph.json","vendor-agent-runtime/evidence/scenarios/vendor-agent-runtime.proof.json"])
' "$repo_root/contracts/distribution-closure-plan.v1.json" >/dev/null

jq -e '
  .schema_version == 1 and
  .id == "four-adapter-real-subject-package-lifecycle-preflight-001" and
  .scope == "real-subject-package-distribution-preflight-only" and
  .closure_row == "real-subject-package-lifecycle" and
  .status == "not-run" and
  .required_preconditions == ["public-release-fetch-live-evidence-current","real-subject-id-from-owner-approved-release-input","real-subject-source-checkpoint-current","real-subject-evidence-dependency-current-gate-passed","repository-external-isolated-install-roots","repository-external-evidence-output"] and
  (.adapters | length) == 4 and
  (.adapters == [{"id":"codex","root_kind":"repository-external-isolated-install-root","explicit_root":false},{"id":"claude-code","root_kind":"repository-external-isolated-install-root","explicit_root":false},{"id":"cursor","root_kind":"repository-external-isolated-install-root","explicit_root":false},{"id":"generic-agent-skills","root_kind":"repository-external-isolated-install-root","explicit_root":true}]) and
  .required_operation_sequence == ["install","verify","update","offline-cache-tamper-rejection","rollback","uninstall-cleanup"] and
  .required_output_files == ["real-subject-package-lifecycle/evidence/reports/live-summary.json","real-subject-package-lifecycle/evidence/reports/adapter-codex-lifecycle.json","real-subject-package-lifecycle/evidence/reports/adapter-claude-code-lifecycle.json","real-subject-package-lifecycle/evidence/reports/adapter-cursor-lifecycle.json","real-subject-package-lifecycle/evidence/reports/adapter-generic-agent-skills-lifecycle.json","real-subject-package-lifecycle/evidence/reports/offline-cache-tamper-rejection.json","real-subject-package-lifecycle/evidence/reports/rollback-retains-last-verified-tree.json","real-subject-package-lifecycle/evidence/reports/uninstall-cleanup-isolation.json","real-subject-package-lifecycle/evidence/dependency-graph.json","real-subject-package-lifecycle/evidence/scenarios/real-subject-package-lifecycle.proof.json"] and
  .required_evidence_assertions == ["signed-index-and-subject-artifact-digests-match-before-mutation","four-adapter-install-roots-remain-repository-external","offline-cache-tamper-rejected-before-managed-tree-change","rollback-retains-last-verified-tree-on-failure","uninstall-cleanup-removes-managed-subject-only"] and
  .forbidden_substitutions == ["fixture-subject-package","fixture-signing-key-as-production-trust","tracked-archive-as-real-subject-package","local-cache-as-real-download","synthetic-receipt","bounded-fixture-cli-lifecycle-as-real-subject-distribution"] and
  .claim_boundary == {"public_release_fetch":"upstream-precondition-required-not-replaced","real_subject_package_distribution":"not-run","vendor_agent_runtime":"not-run","subject_definitive":"not-asserted","authorization_effect":"none","distribution_effect":"none","completion_effect":"none","distribution_complete":false}
' "$repo_root/contracts/real-subject-package-lifecycle-preflight.v1.json" >/dev/null

jq -e '
  .schema_version == 1 and
  .id == "four-adapter-vendor-agent-runtime-preflight-001" and
  .scope == "vendor-agent-runtime-preflight-only" and
  .closure_row == "vendor-agent-runtime" and
  .status == "not-run" and
  .required_preconditions == ["public-release-fetch-live-evidence-current","real-subject-package-lifecycle-live-evidence-current","repository-external-isolated-install-roots","repository-external-evidence-output","owner-managed-vendor-runtimes-available","authority-boundary-contract-current"] and
  (.adapters | length) == 4 and
  (.adapters == [{"id":"codex","root_kind":"repository-external-isolated-install-root","explicit_root":false},{"id":"claude-code","root_kind":"repository-external-isolated-install-root","explicit_root":false},{"id":"cursor","root_kind":"repository-external-isolated-install-root","explicit_root":false},{"id":"generic-agent-skills","root_kind":"repository-external-isolated-install-root","explicit_root":true}]) and
  .required_output_files == ["vendor-agent-runtime/evidence/reports/live-summary.json","vendor-agent-runtime/evidence/reports/codex-runtime-observation.json","vendor-agent-runtime/evidence/reports/claude-code-runtime-observation.json","vendor-agent-runtime/evidence/reports/cursor-runtime-observation.json","vendor-agent-runtime/evidence/reports/generic-agent-skills-runtime-observation.json","vendor-agent-runtime/evidence/reports/authority-boundary.json","vendor-agent-runtime/evidence/dependency-graph.json","vendor-agent-runtime/evidence/scenarios/vendor-agent-runtime.proof.json"] and
  .required_evidence_assertions == ["four-adapter-runtime-observations-use-real-vendor-processes","repository-external-install-roots-remain-isolated","authority-boundary-report-retains-machine-proposal-only","human-decision-count-remains-zero","runtime-evidence-output-remains-repository-external"] and
  .forbidden_substitutions == ["fixture-vendor-runtime","local-stub-runtime-as-vendor-runtime","tracked-runtime-transcript-as-live-observation","cached-runtime-observation-as-live-evidence","synthetic-authority-boundary-receipt","bounded-fixture-runtime-probe-as-vendor-runtime"] and
  .claim_boundary == {"public_release_fetch":"upstream-precondition-required-not-replaced","real_subject_package_distribution":"upstream-precondition-required-not-replaced","vendor_agent_runtime":"not-run","subject_definitive":"not-asserted","authorization_effect":"none","distribution_effect":"none","completion_effect":"none","distribution_complete":false}
' "$repo_root/contracts/vendor-agent-runtime-preflight.v1.json" >/dev/null

if git -C "$core_root" cat-file -e "$commit^{commit}" 2>/dev/null; then
  while IFS=$'\t' read -r item_path expected_digest expected_size; do
    actual_digest="sha256:$(git -C "$core_root" show "$commit:$item_path" | shasum -a 256 | awk '{print $1}')"
    actual_size=$(git -C "$core_root" show "$commit:$item_path" | wc -c | tr -d ' ')
    test "$actual_digest" = "$expected_digest"
    test "$actual_size" = "$expected_size"
  done < <(jq -r '.references[] | [.path,.digest,(.size_bytes|tostring)] | @tsv' "$lock")

  snapshot_root=$(mktemp -d)
  trap 'rm -rf "$snapshot_root"' EXIT
  git -C "$core_root" archive "$commit" | tar -x -C "$snapshot_root"
  (cd "$snapshot_root" && GOCACHE="$repo_root/.cache/core-go-build" go run ./cmd/atlas audit "$repo_root/fixtures/fixture-router-atlas" --gate evidence-dependency)
fi

python3 "$repo_root/scripts/verify-distribution-boundary-evidence.py" --root "$repo_root" --bundle "$repo_root/evidence/distribution-boundary/signed-offline-lifecycle" --mode tracked
python3 "$repo_root/scripts/verify-public-release-fetch-readiness.py" --root "$repo_root" --bundle "$repo_root/evidence/distribution-boundary/public-release-fetch-readiness"
python3 "$repo_root/scripts/verify-conflict-preservation-evidence.py" --root "$repo_root" --bundle "$repo_root/evidence/distribution-boundary/conflict-preservation"
python3 "$repo_root/scripts/verify-distribution-closure-orchestration.py" --root "$repo_root" --bundle "$repo_root/evidence/distribution-boundary/closure-orchestration"
python3 "$repo_root/scripts/verify-offline-cache-miss-boundary.py" --root "$repo_root"
python3 "$repo_root/scripts/verify-cursor-discovery-remediation-readiness.py" --root "$repo_root"

test -s "$distribution_graph"
test -s "$release_readiness_graph"
test -s "$conflict_graph"
test -s "$closure_graph"
printf '%s\n' "Evidence Dependency監査合格: Core main固定、Distribution transaction/readiness/conflict/orchestration graph current、live/real/vendor gap保持、Argocd/RabbitMQ stale=2、missing=6、全回答fail-closed、実再実行Route、機械可読Evalを保持"
