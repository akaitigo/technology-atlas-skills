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

jq -e '.core_commit == "072d7ca77981f51754e824d70c6d4ecd55ea67e5" and (.cases | length) == 12 and ([.cases[].status] | all(. == "required")) and ([.cases[].id] | index("argocd-graph-omits-current-router-input-and-stays-stale")) != null and ([.cases[].id] | index("rabbitmq-graph-omits-current-router-input-and-stays-stale")) != null' "$suite" >/dev/null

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

test -s "$distribution_graph"
printf '%s\n' "Evidence Dependency監査合格: Core main固定、Fixture current=1、Distribution transaction graph current、Argocd/RabbitMQ stale=2、missing=6、全回答fail-closed、実再実行Route、機械可読Evalを保持"
