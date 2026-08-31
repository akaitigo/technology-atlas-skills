.PHONY: build test fixture e2e subject-validate core-audit core-definitive-v2-audit core-definitive-v2-negative-audit dco-range-audit fixture-subject-evidence-dependency-audit depth-parity-audit authority-review-audit definitive-eval-audit forward-eval-replay-audit independent-forward-eval-audit distribution-boundary-audit distribution-boundary-public-ci-audit distribution-boundary-negative-audit public-release-fetch-readiness-audit public-release-fetch-readiness-negative-audit conflict-preservation-audit conflict-preservation-negative-audit adapter-lifecycle-parity-audit adapter-lifecycle-parity-negative-audit uninstall-cleanup-isolation-audit uninstall-cleanup-isolation-negative-audit adapter-discovery-conflict-gap-audit adapter-discovery-conflict-gap-negative-audit cursor-discovery-remediation-readiness-audit cursor-discovery-remediation-readiness-negative-audit generic-explicit-root-boundary-audit generic-explicit-root-boundary-negative-audit installer-root-safety-boundary-audit installer-root-safety-boundary-negative-audit offline-cache-miss-boundary-audit offline-cache-miss-boundary-negative-audit index-sequence-anti-rollback-audit index-sequence-anti-rollback-negative-audit distribution-closure-orchestration-audit distribution-closure-orchestration-negative-audit subject-source-checkpoint-audit subject-source-checkpoint-public-ci-audit subject-source-checkpoint-negative-audit repo-admission-audit repo-admission-public-ci-audit repo-admission-public-ci-negative-audit evidence-dependency-audit skill-validate legacy-v1-audit non-regression-gate language-audit certificate publication-candidate-tree-audit publication-candidate-tree-negative-audit publication-post-commit-replay-negative-audit publication-audit verify verify-public-ci clean

build:
	mkdir -p bin
	GOCACHE="$(CURDIR)/.cache/go-build" go build -trimpath -o bin/atlas ./cmd/atlas

test:
	GOCACHE="$(CURDIR)/.cache/go-build" ./scripts/go-test-packages.sh

fixture: build
	./scripts/release-fixture.sh

e2e: fixture
	./scripts/e2e.sh

core-audit:
	./scripts/core-audit.sh

core-definitive-v2-audit: build
	./scripts/core-definitive-v2-audit.sh

core-definitive-v2-negative-audit:
	./scripts/test-core-definitive-v2-boundary.sh

dco-range-audit:
	./scripts/test-dco-range-audit.sh

fixture-subject-evidence-dependency-audit: e2e core-audit
	./scripts/fixture-subject-evidence-dependency-audit.sh

depth-parity-audit:
	./scripts/depth-parity-audit.sh

authority-review-audit:
	./scripts/authority-review-audit.sh

definitive-eval-audit:
	./scripts/definitive-eval-audit.sh

forward-eval-replay-audit:
	./scripts/forward-eval-replay-audit.sh

independent-forward-eval-audit:
	./scripts/independent-forward-eval-audit.sh

distribution-boundary-audit:
	ATLAS_DISTRIBUTION_EVIDENCE_MODE=live ./scripts/distribution-boundary-audit.sh

distribution-boundary-public-ci-audit:
	ATLAS_DISTRIBUTION_EVIDENCE_MODE=tracked ./scripts/distribution-boundary-audit.sh

distribution-boundary-negative-audit:
	python3 ./scripts/test-distribution-boundary-evidence.py

public-release-fetch-readiness-audit:
	./scripts/public-release-fetch-readiness-audit.sh

public-release-fetch-readiness-negative-audit:
	python3 ./scripts/test-public-release-fetch-readiness.py

conflict-preservation-audit:
	./scripts/conflict-preservation-audit.sh

conflict-preservation-negative-audit:
	python3 ./scripts/test-conflict-preservation-evidence.py

adapter-lifecycle-parity-audit:
	./scripts/adapter-lifecycle-parity-audit.sh

adapter-lifecycle-parity-negative-audit:
	python3 ./scripts/test-adapter-lifecycle-parity.py

uninstall-cleanup-isolation-audit:
	./scripts/uninstall-cleanup-isolation-audit.sh

uninstall-cleanup-isolation-negative-audit:
	python3 ./scripts/test-uninstall-cleanup-isolation.py

adapter-discovery-conflict-gap-audit:
	./scripts/adapter-discovery-conflict-gap-audit.sh

adapter-discovery-conflict-gap-negative-audit:
	python3 ./scripts/test-adapter-discovery-conflict-gap.py

cursor-discovery-remediation-readiness-audit:
	./scripts/cursor-discovery-remediation-readiness-audit.sh

cursor-discovery-remediation-readiness-negative-audit:
	python3 ./scripts/test-cursor-discovery-remediation-readiness.py

generic-explicit-root-boundary-audit:
	./scripts/generic-explicit-root-boundary-audit.sh

generic-explicit-root-boundary-negative-audit:
	python3 ./scripts/test-generic-explicit-root-boundary.py

installer-root-safety-boundary-audit:
	./scripts/installer-root-safety-boundary-audit.sh

installer-root-safety-boundary-negative-audit:
	python3 ./scripts/test-installer-root-safety-boundary.py

offline-cache-miss-boundary-audit:
	./scripts/offline-cache-miss-boundary-audit.sh

offline-cache-miss-boundary-negative-audit:
	python3 ./scripts/test-offline-cache-miss-boundary.py

index-sequence-anti-rollback-audit:
	./scripts/index-sequence-anti-rollback-audit.sh

index-sequence-anti-rollback-negative-audit:
	python3 ./scripts/test-index-sequence-anti-rollback.py

distribution-closure-orchestration-audit:
	./scripts/distribution-closure-orchestration-audit.sh

distribution-closure-orchestration-negative-audit:
	python3 ./scripts/test-distribution-closure-orchestration.py

subject-source-checkpoint-audit:
	python3 ./scripts/verify-subject-source-checkpoint.py --root "$(CURDIR)" --mode live --source-root "$(CURDIR)/../argocd-reference-atlas"
	python3 ./scripts/verify-subject-source-checkpoint.py --root "$(CURDIR)" --contract contracts/rabbitmq-source-checkpoint.v1.json --report evidence/subject-checkpoints/rabbitmq-source-checkpoint-audit.json --mode live --source-root "$(CURDIR)/../rabbitmq-reference-atlas"

subject-source-checkpoint-public-ci-audit:
	python3 ./scripts/verify-subject-source-checkpoint.py --root "$(CURDIR)" --mode tracked
	python3 ./scripts/verify-subject-source-checkpoint.py --root "$(CURDIR)" --contract contracts/rabbitmq-source-checkpoint.v1.json --report evidence/subject-checkpoints/rabbitmq-source-checkpoint-audit.json --mode tracked

subject-source-checkpoint-negative-audit:
	python3 ./scripts/test-subject-source-checkpoint-boundary.py

repo-admission-audit:
	./scripts/repo-admission-audit.sh

repo-admission-public-ci-audit:
	./scripts/repo-admission-public-ci-audit.sh

repo-admission-public-ci-negative-audit:
	./scripts/test-public-ci-attestation-boundary.sh

evidence-dependency-audit:
	./scripts/evidence-dependency-audit.sh

skill-validate:
	./scripts/validate-skills.sh

legacy-v1-audit:
	./scripts/verify-legacy-v1.sh

non-regression-gate:
	GOCACHE="$(CURDIR)/.cache/go-build" go run ./cmd/non-regression-gate --root "$(CURDIR)"

language-audit:
	./scripts/neutral-language-audit.sh
	./scripts/test-neutral-language-audit.sh

certificate:
	./scripts/repository-certificate.sh

subject-validate: build
	./scripts/validate-subject-generation.sh

publication-audit:
	./scripts/publication-audit.sh

publication-candidate-tree-audit:
	./scripts/publication-candidate-tree-audit.sh

publication-candidate-tree-negative-audit:
	python3 ./scripts/test-publication-candidate-tree.py

publication-post-commit-replay-negative-audit:
	python3 ./scripts/test-publication-post-commit-replay.py

verify: test e2e subject-validate skill-validate core-audit core-definitive-v2-audit core-definitive-v2-negative-audit dco-range-audit fixture-subject-evidence-dependency-audit depth-parity-audit authority-review-audit definitive-eval-audit forward-eval-replay-audit independent-forward-eval-audit distribution-boundary-audit distribution-boundary-negative-audit public-release-fetch-readiness-audit public-release-fetch-readiness-negative-audit conflict-preservation-audit conflict-preservation-negative-audit adapter-lifecycle-parity-audit adapter-lifecycle-parity-negative-audit uninstall-cleanup-isolation-audit uninstall-cleanup-isolation-negative-audit adapter-discovery-conflict-gap-audit adapter-discovery-conflict-gap-negative-audit cursor-discovery-remediation-readiness-audit cursor-discovery-remediation-readiness-negative-audit generic-explicit-root-boundary-audit generic-explicit-root-boundary-negative-audit installer-root-safety-boundary-audit installer-root-safety-boundary-negative-audit offline-cache-miss-boundary-audit offline-cache-miss-boundary-negative-audit index-sequence-anti-rollback-audit index-sequence-anti-rollback-negative-audit distribution-closure-orchestration-audit distribution-closure-orchestration-negative-audit subject-source-checkpoint-audit subject-source-checkpoint-negative-audit repo-admission-audit repo-admission-public-ci-negative-audit evidence-dependency-audit legacy-v1-audit non-regression-gate language-audit publication-candidate-tree-audit publication-candidate-tree-negative-audit publication-audit
	./scripts/verify-evidence.sh

verify-public-ci: test e2e subject-validate skill-validate core-audit core-definitive-v2-audit core-definitive-v2-negative-audit dco-range-audit fixture-subject-evidence-dependency-audit depth-parity-audit authority-review-audit definitive-eval-audit forward-eval-replay-audit independent-forward-eval-audit distribution-boundary-public-ci-audit distribution-boundary-negative-audit public-release-fetch-readiness-audit public-release-fetch-readiness-negative-audit conflict-preservation-audit conflict-preservation-negative-audit adapter-lifecycle-parity-audit adapter-lifecycle-parity-negative-audit uninstall-cleanup-isolation-audit uninstall-cleanup-isolation-negative-audit adapter-discovery-conflict-gap-audit adapter-discovery-conflict-gap-negative-audit cursor-discovery-remediation-readiness-audit cursor-discovery-remediation-readiness-negative-audit generic-explicit-root-boundary-audit generic-explicit-root-boundary-negative-audit installer-root-safety-boundary-audit installer-root-safety-boundary-negative-audit offline-cache-miss-boundary-audit offline-cache-miss-boundary-negative-audit index-sequence-anti-rollback-audit index-sequence-anti-rollback-negative-audit distribution-closure-orchestration-audit distribution-closure-orchestration-negative-audit subject-source-checkpoint-public-ci-audit subject-source-checkpoint-negative-audit repo-admission-public-ci-audit repo-admission-public-ci-negative-audit evidence-dependency-audit legacy-v1-audit non-regression-gate language-audit publication-candidate-tree-audit publication-candidate-tree-negative-audit publication-audit
	./scripts/verify-evidence.sh

clean:
	go clean
	rm -rf bin .tmp
