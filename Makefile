.PHONY: build test fixture e2e subject-validate core-audit core-definitive-v2-audit core-definitive-v2-negative-audit dco-range-audit fixture-subject-evidence-dependency-audit depth-parity-audit authority-review-audit definitive-eval-audit forward-eval-replay-audit independent-forward-eval-audit distribution-boundary-audit distribution-boundary-public-ci-audit distribution-boundary-negative-audit subject-source-checkpoint-audit subject-source-checkpoint-public-ci-audit subject-source-checkpoint-negative-audit repo-admission-audit repo-admission-public-ci-audit repo-admission-public-ci-negative-audit evidence-dependency-audit skill-validate legacy-v1-audit non-regression-gate language-audit certificate publication-audit verify verify-public-ci clean

build:
	mkdir -p bin
	GOCACHE="$(CURDIR)/.cache/go-build" go build -trimpath -o bin/atlas ./cmd/atlas

test:
	GOCACHE="$(CURDIR)/.cache/go-build" go test ./...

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

verify: test e2e subject-validate skill-validate core-audit core-definitive-v2-audit core-definitive-v2-negative-audit dco-range-audit fixture-subject-evidence-dependency-audit depth-parity-audit authority-review-audit definitive-eval-audit forward-eval-replay-audit independent-forward-eval-audit distribution-boundary-audit distribution-boundary-negative-audit subject-source-checkpoint-audit subject-source-checkpoint-negative-audit repo-admission-audit repo-admission-public-ci-negative-audit evidence-dependency-audit legacy-v1-audit non-regression-gate language-audit
	./scripts/verify-evidence.sh

verify-public-ci: test e2e subject-validate skill-validate core-audit core-definitive-v2-audit core-definitive-v2-negative-audit dco-range-audit fixture-subject-evidence-dependency-audit depth-parity-audit authority-review-audit definitive-eval-audit forward-eval-replay-audit independent-forward-eval-audit distribution-boundary-public-ci-audit distribution-boundary-negative-audit subject-source-checkpoint-public-ci-audit subject-source-checkpoint-negative-audit repo-admission-public-ci-audit repo-admission-public-ci-negative-audit evidence-dependency-audit legacy-v1-audit non-regression-gate language-audit
	./scripts/verify-evidence.sh

clean:
	go clean
	rm -rf bin .tmp
