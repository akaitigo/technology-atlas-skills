#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$repo_root"

test_root="$(mktemp -d)"
trap 'rm -rf "$test_root"' EXIT
e2e_log="$test_root/e2e.log"

run_logged() {
  "$@" >>"$e2e_log" 2>&1
}

run_logged make build
run_logged ./scripts/release-fixture.sh

depth_root="$test_root/depth"
run_logged ./bin/atlas skills list --target codex --index index/packages.json --trust-store keys/trusted.json --skill-root "$depth_root/skills" --state-root "$depth_root/state" --cache-dir "$depth_root/cache"
grep -q $'frontend-behavior\t-\t-\tcodex\tunavailable\tincomplete\tnot-asserted\tv2-main-final\t1/18\tincomplete\tfalse' "$e2e_log"
grep -q $'false\t80/0\tread-only-proposal-only' "$e2e_log"
grep -q $'112/112-contract-only\t110/2\t112\tskill.operate.foundations-mechanics,skill.troubleshoot.foundations-mechanics\tpass-bounded-replay\tnot-run\tnot-asserted/not-asserted' "$e2e_log"
grep -q 'akaitigo/frontend-behavior-atlas@8a9e34a89a55cc53702032783c06ede7246a286f' "$e2e_log"
for candidate in argocd flutter frontend-behavior kotlin postgresql rabbitmq zero-trust; do
  grep -q $candidate$'\t-\t-' "$e2e_log"
done
grep -q $'argocd\t-\t-\tcodex\tunavailable\tincomplete\tnot-asserted\tv2-main-final\t1/18\tincomplete\tfalse' "$e2e_log"
grep -q $'112/112-contract-only\t111/1\t48\tskill.build.failure-recovery\tnot-run\tnot-run\tnot-asserted/not-asserted\tstale-fail-closed\tfail-closed/fail-closed' "$e2e_log"
grep -q 'akaitigo/argocd-reference-atlas@9a92d451641c72671322690cbc6548afbab16a0d' "$e2e_log"
grep -q $'0/112-contract-only\t0/112\t0\t-\tnot-run\tnot-run\tnot-asserted/not-asserted\tmissing-graph-fail-closed\tfail-closed/fail-closed' "$e2e_log"
if ./bin/atlas skills install --yes --target codex --index index/packages.json --trust-store keys/trusted.json --skill-root "$depth_root/skills" --state-root "$depth_root/state" --cache-dir "$depth_root/cache" frontend-behavior >>"$e2e_log" 2>&1; then
  echo "incomplete Depth Subjectが導入されました" >&2
  exit 1
fi
grep -q 'Depth Parity=1/18' "$e2e_log"
grep -q 'authority_review=80/0' "$e2e_log"
grep -q 'definitive_eval=112/112-contract-only' "$e2e_log"
grep -q 'evidence_dependency=missing-graph-fail-closed' "$e2e_log"
grep -q 'answers=fail-closed/fail-closed' "$e2e_log"
grep -q 'routing=110/2' "$e2e_log"
grep -q 'partial=112' "$e2e_log"
grep -q 'gap_ids=skill.operate.foundations-mechanics,skill.troubleshoot.foundations-mechanics' "$e2e_log"
grep -q 'forward_eval=not-run' "$e2e_log"
grep -q 'completion=not-asserted/not-asserted' "$e2e_log"
grep -q 'core_definitive_gate=v2-main-final' "$e2e_log"
test ! -e "$depth_root/skills"
if ./bin/atlas skills install --yes --target codex --index index/packages.json --trust-store keys/trusted.json --skill-root "$depth_root/skills" --state-root "$depth_root/state" --cache-dir "$depth_root/cache" flutter >>"$e2e_log" 2>&1; then
  echo "未束縛Subjectが導入されました" >&2
  exit 1
fi
grep -q 'source_status=release-unbound-fail-closed' "$e2e_log"
grep -q 'reference_status=missing-fail-closed' "$e2e_log"
grep -q 'Depth Parity=0/18' "$e2e_log"
if ./bin/atlas skills verify --target codex --index index/packages.json --trust-store keys/trusted.json --skill-root "$depth_root/skills" --state-root "$depth_root/state" --cache-dir "$depth_root/cache" flutter >>"$e2e_log" 2>&1; then
  echo "未導入Subjectのverifyがfail closedになりませんでした" >&2
  exit 1
fi
grep -q '検証対象は未導入で配布Gapを保持しています' "$e2e_log"
test ! -e "$depth_root/skills"
if ./bin/atlas skills install --yes --target codex --index index/packages.json --trust-store keys/trusted.json --skill-root "$depth_root/skills" --state-root "$depth_root/state" --cache-dir "$depth_root/cache" argocd >>"$e2e_log" 2>&1; then
  echo "Argocd固定checkpointが導入されました" >&2
  exit 1
fi
grep -q 'source_status=fixed-digest-bound' "$e2e_log"
grep -q 'reference_status=bound' "$e2e_log"
grep -q 'Depth Parity=1/18' "$e2e_log"
grep -q 'routing=111/1' "$e2e_log"
grep -q 'partial=48' "$e2e_log"
grep -q 'gap_ids=skill.build.failure-recovery' "$e2e_log"
grep -q 'evidence_dependency=stale-fail-closed' "$e2e_log"
test ! -e "$depth_root/skills"
if ./bin/atlas skills install --yes --target codex --index index/packages.json --trust-store keys/trusted.json --skill-root "$depth_root/skills" --state-root "$depth_root/state" --cache-dir "$depth_root/cache" rabbitmq >>"$e2e_log" 2>&1; then
  echo "RabbitMQ固定checkpointが導入されました" >&2
  exit 1
fi
grep -q 'source_status=fixed-digest-bound' "$e2e_log"
grep -q 'reference_status=bound' "$e2e_log"
grep -q 'Depth Parity=1/18' "$e2e_log"
grep -q 'definitive_eval=20/112-contract-only' "$e2e_log"
grep -q 'routing=20/92' "$e2e_log"
grep -q 'gap_ids=matrix.understand.orientation-scope' "$e2e_log"
grep -q 'forward_eval=not-run' "$e2e_log"
grep -q 'evidence_dependency=stale-fail-closed' "$e2e_log"
test ! -e "$depth_root/skills"
echo "depth-parity-install-rejected" >>"$e2e_log"

for adapter in codex claude-code cursor generic-agent-skills; do
  skill_root="$test_root/$adapter/skills"
  state_root="$test_root/$adapter/state"
  cache_root="$test_root/$adapter/cache"
  common=(--target "$adapter" --index index/packages.json --trust-store keys/trusted.json --skill-root "$skill_root" --state-root "$state_root" --cache-dir "$cache_root")
  run_logged ./bin/atlas skills install --yes "${common[@]}" fixture-routing
  jq -e '.matrix_cells == 112 and .contract_passed == 0 and .routing_gaps == 112 and .independent_forward_eval == "pass-isolated-fixture" and .independent_forward_proof.scope == "repository-isolated-fixture-only" and .independent_forward_proof.actual_change == true and .independent_forward_proof.external_oracle == true and .independent_forward_proof.failure_retained == true and .independent_forward_proof.completion_effect == "none" and .skill_completion == "not-asserted" and .coverage_completion == "not-asserted"' "$skill_root/fixture-routing-router/references/definitive-eval.json" >/dev/null
  jq -e '.reproducible_replay.status == "not-run" and .reproducible_replay.independent_agent_forward_eval == "not-run" and .reproducible_replay.completion_effect == "none" and .reproducible_replay.distribution_effect == "none"' "$skill_root/fixture-routing-router/references/definitive-eval.json" >/dev/null
  jq -e '.contract_state == "main-final" and .core_commit == "072d7ca77981f51754e824d70c6d4ecd55ea67e5" and .status == "current-gate-passed" and .graph.path == "fixtures/fixture-router-atlas/evidence/dependency-graph.json" and (.graph.digest | test("^sha256:[0-9a-f]{64}$")) and .completion_answer == "fail-closed" and .recommendation_answer == "fail-closed" and .rerun_route.status == "actual-rerun-required"' "$skill_root/fixture-routing-router/references/evidence-dependency.json" >/dev/null
  jq -e '.status == "actual-rerun-required" and .subject == "fixture-routing" and .atlas_id == "fixture-router-atlas" and .procedure == "references/evidence-dependency-rerun.json" and .authorization == "host-and-user-approval-required" and .commands[-1] == "atlas audit <subject-atlas-directory> --gate evidence-dependency"' "$skill_root/fixture-routing-router/references/evidence-dependency-rerun.json" >/dev/null
  jq -e '.contract_state == "main-final" and .core_commit == "072d7ca77981f51754e824d70c6d4ecd55ea67e5" and .definitive_gate_version == 2 and .bounded_completion_class == "bounded-complete" and .promotion_policy == "fail-closed-unless-core-definitive-gate-passes"' "$skill_root/fixture-routing-router/references/core-definitive-v2.json" >/dev/null
  grep -q 'atlas-core-definitive-v2-main-final' "$skill_root/fixture-routing-router/SKILL.md"
  grep -q 'contract passをSkill完成、Coverage完成、配布可否として扱いません' "$skill_root/fixture-routing-router/SKILL.md"
  run_logged ./bin/atlas skills verify "${common[@]}" fixture-routing
  run_logged ./bin/atlas skills rollback --yes "${common[@]}" fixture-routing v0.9.0
  run_logged ./bin/atlas skills verify "${common[@]}" fixture-routing
  run_logged ./bin/atlas skills update --yes "${common[@]}"
  run_logged ./bin/atlas skills rollback --yes --offline "${common[@]}" fixture-routing v0.9.0
  run_logged python3 "$skill_root/fixture-routing-router/scripts/route.py" capability request-routing --atlas-root fixtures/fixture-router-atlas
  run_logged ./bin/atlas skills uninstall --yes "${common[@]}" fixture-routing
  test ! -e "$skill_root/fixture-routing-router"
  test -z "$(find "$cache_root" -type f -print -quit)"
  echo "adapter-pass:$adapter" >>"$e2e_log"
done

all_root="$test_root/all"
run_logged ./bin/atlas skills install --all --yes --target generic-agent-skills --index index/packages.json --trust-store keys/trusted.json --skill-root "$all_root/skills" --state-root "$all_root/state" --cache-dir "$all_root/cache"
for candidate in argocd flutter frontend-behavior kotlin postgresql rabbitmq zero-trust; do
  grep -q "導入対象外保持: subject=$candidate" "$e2e_log"
done
grep -q 'routing=110/2' "$e2e_log"
grep -q 'gap_ids=skill.operate.foundations-mechanics,skill.troubleshoot.foundations-mechanics' "$e2e_log"
grep -q 'bounded_replay=pass-bounded-replay' "$e2e_log"
grep -q 'forward_eval=not-run' "$e2e_log"
run_logged ./bin/atlas skills uninstall --yes --target generic-agent-skills --index index/packages.json --trust-store keys/trusted.json --skill-root "$all_root/skills" --state-root "$all_root/state" --cache-dir "$all_root/cache" fixture-routing
echo "install-all-pass" >>"$e2e_log"

conflict_root="$test_root/conflict"
mkdir -p "$conflict_root/skills/fixture-routing-router"
printf '%s\n' 'user-owned-skill' >"$conflict_root/skills/fixture-routing-router/user.txt"
if ./bin/atlas skills install --yes --target codex --index index/packages.json --trust-store keys/trusted.json --skill-root "$conflict_root/skills" --state-root "$conflict_root/state" --cache-dir "$conflict_root/cache" fixture-routing >>"$e2e_log" 2>&1; then
  echo "既存Skill Conflictが拒否されませんでした" >&2
  exit 1
fi
grep -q 'user-owned-skill' "$conflict_root/skills/fixture-routing-router/user.txt"
echo "conflict-preserved" >>"$e2e_log"

approval_root="$test_root/approval"
set +e
printf 'n\n' | ./bin/atlas skills install --target codex --index index/packages.json --trust-store keys/trusted.json --skill-root "$approval_root/skills" --state-root "$approval_root/state" --cache-dir "$approval_root/cache" fixture-routing >>"$e2e_log" 2>&1
approval_status=$?
set -e
test "$approval_status" -eq 2
test ! -e "$approval_root/skills/fixture-routing-router"
echo "approval-denial-preserved" >>"$e2e_log"

tamper_root="$test_root/tamper"
tamper_common=(--target codex --index index/packages.json --trust-store keys/trusted.json --skill-root "$tamper_root/skills" --state-root "$tamper_root/state" --cache-dir "$tamper_root/cache")
run_logged ./bin/atlas skills install --yes "${tamper_common[@]}" fixture-routing
cache_file="$(find "$tamper_root/cache" -type f -name '*.tgz' -print -quit)"
printf '%s\n' 'tampered-artifact' >"$cache_file"
if ./bin/atlas skills rollback --yes --offline "${tamper_common[@]}" fixture-routing v1.0.0 >>"$e2e_log" 2>&1; then
  echo "改ざんCacheが拒否されませんでした" >&2
  exit 1
fi
if ./bin/atlas skills verify "${tamper_common[@]}" fixture-routing >>"$e2e_log" 2>&1; then
  echo "改ざんCacheをverifyが拒否しませんでした" >&2
  exit 1
fi
run_logged ./bin/atlas skills install --yes "${tamper_common[@]}" fixture-routing
run_logged ./bin/atlas skills verify "${tamper_common[@]}" fixture-routing
run_logged ./bin/atlas skills uninstall --yes "${tamper_common[@]}" fixture-routing
echo "tampered-cache-rejected" >>"$e2e_log"

run_logged env GOCACHE="$repo_root/.cache/go-build" ./scripts/go-test-packages.sh
echo "failure-rollback-pass" >>"$e2e_log"
echo "cleanup-pass" >>"$e2e_log"
test -s LICENSE
test -s NOTICE
test -s sbom.spdx.json
jq -e '.artifacts | all(.license != null and .redistribution != "review-required")' third_party/manifest.yaml >/dev/null
echo "rights-pass" >>"$e2e_log"

GOCACHE="$repo_root/.cache/go-build" go run ./cmd/generate-evidence --root "$repo_root" --e2e-log "$e2e_log"
run_logged python3 packages/fixture-routing/v1.0.0/portable/scripts/route.py capability request-routing --atlas-root fixtures/fixture-router-atlas
GOCACHE="$repo_root/.cache/go-build" go run ./cmd/generate-evidence --root "$repo_root" --e2e-log "$e2e_log"
echo "E2E完了: 4 adapters, offline, conflict, approval, tamper, rollback, cleanup"
