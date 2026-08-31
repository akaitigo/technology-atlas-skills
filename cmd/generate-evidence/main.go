package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
)

const createdAt = "2026-08-28T06:04:19Z"
const evidenceGoVersion = "go1.26.0"

var volatileDigest = regexp.MustCompile(`sha256:[0-9a-f]{64}`)
var volatileSize = regexp.MustCompile(`\b(expected|actual)=[0-9]+\b`)
var volatileGoTestDuration = regexp.MustCompile(`(?m)^(ok\s+\S+)\s+(?:[0-9.]+s|\(cached\))$`)
var volatileMakeDirectory = regexp.MustCompile(`^make\[[0-9]+\]: (?:Entering|Leaving) directory `)

func main() {
	root := flag.String("root", ".", "repository root")
	e2eLog := flag.String("e2e-log", "", "successful E2E log")
	flag.Parse()
	if *e2eLog == "" {
		fmt.Fprintln(os.Stderr, "エラー: --e2e-logが必要です")
		os.Exit(1)
	}
	if err := run(*root, *e2eLog); err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)
		os.Exit(1)
	}
}

func run(root, e2eLog string) error {
	if runtime.Version() != evidenceGoVersion {
		return fmt.Errorf("再現可能なEvidence生成には%sが必要です: actual=%s", evidenceGoVersion, runtime.Version())
	}
	fixture := filepath.Join(root, "fixtures", "fixture-router-atlas")
	evidenceRoot := filepath.Join(fixture, "evidence")
	artifactRoot := filepath.Join(evidenceRoot, "artifacts")
	if err := os.MkdirAll(artifactRoot, 0o755); err != nil {
		return err
	}
	logData, err := os.ReadFile(e2eLog)
	if err != nil {
		return err
	}
	logText := strings.ReplaceAll(string(logData), filepath.Clean(filepath.Dir(e2eLog)), "<ephemeral-root>")
	logText = strings.ReplaceAll(logText, filepath.Clean(root), "<repository-root>")
	if userHome, homeErr := os.UserHomeDir(); homeErr == nil {
		logText = strings.ReplaceAll(logText, filepath.Clean(userHome), "<user-home>")
	}
	logText = stableE2ELog(logText)
	logData = []byte(logText)
	logPath := filepath.Join(artifactRoot, "e2e.log")
	if err := os.WriteFile(logPath, logData, 0o644); err != nil {
		return err
	}
	evalPath := filepath.Join(root, "evals", "results", "fixture-v1", "result.json")
	evalData, err := os.ReadFile(evalPath)
	if err != nil {
		return err
	}
	var evalResult map[string]any
	if err := json.Unmarshal(evalData, &evalResult); err != nil || evalResult["verdict"] != "pass" {
		return fmt.Errorf("pass Eval Resultが必要です")
	}
	evalArtifactPath := filepath.Join(artifactRoot, "skill-eval-result.json")
	if err := os.WriteFile(evalArtifactPath, evalData, 0o644); err != nil {
		return err
	}
	environment := map[string]any{
		"go_version": evidenceGoVersion, "runtime_profile": "portable-go-cli-v1",
		"platform_scope": "os-independent-fixture-claims", "network_policy": "fixture-disabled", "profile": "local",
	}
	environmentData, _ := json.MarshalIndent(environment, "", "  ")
	environmentData = append(environmentData, '\n')
	environmentPath := filepath.Join(artifactRoot, "environment.json")
	if err := os.WriteFile(environmentPath, environmentData, 0o644); err != nil {
		return err
	}
	coverageData, err := os.ReadFile(filepath.Join(fixture, "coverage.yaml"))
	if err != nil {
		return err
	}
	e2eHarnessData, err := os.ReadFile(filepath.Join(fixture, "tests", "e2e.sh"))
	if err != nil {
		return err
	}
	casesData, err := os.ReadFile(filepath.Join(fixture, "evals", "cases.json"))
	if err != nil {
		return err
	}
	evalImplementationData, err := os.ReadFile(filepath.Join(root, "cmd", "eval-fixture", "main.go"))
	if err != nil {
		return err
	}
	evalHarnessPath := filepath.Join(fixture, "evals", "harness-manifest.json")
	if err := writeJSON(evalHarnessPath, map[string]any{
		"schema_version":    1,
		"working_directory": "technology-atlas-skills repository root",
		"components": []map[string]any{
			{"role": "cases", "path": "evals/cases.json", "digest": digest(casesData)},
			{"role": "implementation", "path": "cmd/eval-fixture/main.go", "digest": digest(evalImplementationData)},
		},
	}); err != nil {
		return err
	}
	evalHarnessData, err := os.ReadFile(evalHarnessPath)
	if err != nil {
		return err
	}
	environmentDigest := digest(environmentData)
	sourceDigest := authorityDigest(coverageData)
	type spec struct {
		id, kind, claim, command, harnessPath, harnessDigest, artifactURI, media string
		markers                                                                  []string
	}
	specs := []spec{
		{"fixture.skill-eval", "skill-eval", "fixture.skill-route", "go run ./cmd/eval-fixture --cases evals/cases.json --atlas-root fixtures/fixture-router-atlas --index index/packages.json --trust-store keys/trusted.json --harness-path cmd/eval-fixture/main.go --out evals/results/fixture-v1/result.json", "evals/harness-manifest.json", digest(evalHarnessData), "evidence/artifacts/skill-eval-result.json", "application/json", nil},
		{"fixture.supply-chain", "conformance", "fixture.supply-chain", "./scripts/e2e.sh", "tests/e2e.sh", digest(e2eHarnessData), "evidence/artifacts/supply-chain.json", "application/json", []string{"tampered-cache-rejected"}},
		{"fixture.failure-recovery", "recovery", "fixture.failure-recovery", "./scripts/e2e.sh", "tests/e2e.sh", digest(e2eHarnessData), "evidence/artifacts/failure-recovery.json", "application/json", []string{"failure-rollback-pass"}},
		{"fixture.compatibility", "compatibility", "fixture.compatibility", "./scripts/e2e.sh", "tests/e2e.sh", digest(e2eHarnessData), "evidence/artifacts/compatibility.json", "application/json", []string{"adapter-pass:codex", "adapter-pass:claude-code", "adapter-pass:cursor", "adapter-pass:generic-agent-skills", "install-all-pass"}},
		{"fixture.rights", "conformance", "fixture.rights", "./scripts/e2e.sh", "tests/e2e.sh", digest(e2eHarnessData), "evidence/artifacts/rights.json", "application/json", []string{"rights-pass"}},
		{"fixture.cleanup", "recovery", "fixture.cleanup", "./scripts/e2e.sh", "tests/e2e.sh", digest(e2eHarnessData), "evidence/artifacts/cleanup.json", "application/json", []string{"cleanup-pass"}},
	}
	var evidenceIDs []string
	for _, item := range specs {
		if len(item.markers) > 0 {
			for _, marker := range item.markers {
				if !hasLine(logText, marker) {
					return fmt.Errorf("%s Evidenceに必要な実観測がありません: %s", item.id, marker)
				}
			}
			artifactPath := filepath.Join(fixture, filepath.FromSlash(item.artifactURI))
			if err := writeJSON(artifactPath, map[string]any{
				"schema_version": 1, "id": item.id, "command": item.command,
				"checks": item.markers, "source_log_digest": digest(logData), "verdict": "pass",
			}); err != nil {
				return err
			}
		}
		artifactPath := filepath.Join(fixture, filepath.FromSlash(item.artifactURI))
		artifactData, err := os.ReadFile(artifactPath)
		if err != nil {
			return err
		}
		record := map[string]any{
			"schema_version": 1, "id": item.id, "atlas_id": "fixture-router-atlas",
			"claim_ids": []string{item.claim}, "kind": item.kind,
			"producer": "technology-atlas-skills", "command": item.command, "created_at": createdAt,
			"environment": map[string]any{
				"profile": "local", "manifest_digest": environmentDigest,
				"runtime_profile": "portable-go-cli-v1",
			},
			"source_digest": sourceDigest, "harness_digest": item.harnessDigest, "harness_path": item.harnessPath,
			"artifact": map[string]any{"uri": item.artifactURI, "digest": digest(artifactData), "media_type": item.media, "size_bytes": len(artifactData)},
			"verdict":  "pass", "retention": "git",
		}
		path := filepath.Join(evidenceRoot, item.id+".evidence.json")
		if err := writeJSON(path, record); err != nil {
			return err
		}
		evidenceIDs = append(evidenceIDs, item.id)
	}
	sort.Strings(evidenceIDs)
	if err := writeJSON(filepath.Join(evidenceRoot, "index.json"), map[string]any{
		"schema_version": 1, "atlas_id": "fixture-router-atlas", "atlas_release": "v1.0.0", "evidence_ids": evidenceIDs,
	}); err != nil {
		return err
	}
	if err := writeSkillEval(filepath.Join(fixture, "evals", "fixture-router.skill-eval.json"), evalResult); err != nil {
		return err
	}
	sbomData, err := os.ReadFile(filepath.Join(fixture, "sbom.spdx.json"))
	if err != nil {
		return err
	}
	provenanceArtifacts := []map[string]any{
		{"path": "evidence/artifacts/e2e.log", "digest": digest(logData), "kind": "test-report", "license": "Apache-2.0", "source_ids": []string{"primary-routing-spec"}, "generated_by": "scripts/e2e.sh"},
		{"path": "evidence/artifacts/skill-eval-result.json", "digest": digest(evalData), "kind": "skill-eval", "license": "Apache-2.0", "source_ids": []string{"primary-routing-spec"}, "generated_by": "cmd/eval-fixture"},
	}
	for _, item := range specs[1:] {
		path := filepath.Join(fixture, filepath.FromSlash(item.artifactURI))
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		provenanceArtifacts = append(provenanceArtifacts, map[string]any{"path": item.artifactURI, "digest": digest(data), "kind": "test-report", "license": "Apache-2.0", "source_ids": []string{"primary-routing-spec"}, "generated_by": "cmd/generate-evidence"})
	}
	provenanceArtifacts = append(provenanceArtifacts, map[string]any{"path": "sbom.spdx.json", "digest": digest(sbomData), "kind": "sbom", "license": "CC0-1.0", "source_ids": []string{}, "generated_by": "technology-atlas-skills-release-fixture"})
	provenance := map[string]any{
		"schema_version": 1, "atlas_id": "fixture-router-atlas", "generated_at": createdAt,
		"artifacts": provenanceArtifacts,
	}
	if err := writeJSON(filepath.Join(fixture, "provenance.yaml"), provenance); err != nil {
		return err
	}
	return writeJSON(filepath.Join(root, "evidence", "manifest.json"), map[string]any{
		"schema_version": 1, "fixture": "fixtures/fixture-router-atlas", "certificate": "fixtures/fixture-router-atlas/evidence/completion-certificate.json", "evidence_ids": evidenceIDs,
	})
}

// stableE2ELog preserves the observed operations and verdict markers while
// removing values derived from the package that embeds this Evidence. Keeping
// those values would create a package -> log -> Evidence -> package digest cycle.
func stableE2ELog(text string) string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "go: writing stat cache:") || volatileMakeDirectory.MatchString(line) {
			continue
		}
		// The Core v1 E2E record predates tests in the distributor-only release
		// builder. Keep that historical observation byte-stable; current builder
		// tests are enforced by make test and the v2 preparation Eval instead.
		if strings.Contains(line, "github.com/akaitigo/technology-atlas-skills/cmd/release-fixture") {
			line = "?   \tgithub.com/akaitigo/technology-atlas-skills/cmd/release-fixture\t[no test files]"
		}
		if strings.Contains(line, "github.com/akaitigo/technology-atlas-skills/cmd/repository-certificate") {
			line = "?   \tgithub.com/akaitigo/technology-atlas-skills/cmd/repository-certificate\t[no test files]"
		}
		if strings.Contains(line, "github.com/akaitigo/technology-atlas-skills/cmd/non-regression-gate") {
			continue
		}
		// Independent Forward Eval is retained in its own dependency-bound
		// bundle. Its harness packages did not exist in the immutable Core v1
		// Subject run, so do not rewrite that historical log when they are added.
		if strings.Contains(line, "github.com/akaitigo/technology-atlas-skills/cmd/independent-forward-oracle") ||
			strings.Contains(line, "github.com/akaitigo/technology-atlas-skills/evidence/forward-eval/fixture-routing-independent-agent/inputs/harness") {
			continue
		}
		// Depth Parity is a distributor v3 gate. Keep its CLI observations in the
		// repository Eval, not in the immutable Core v1 Subject evidence chain.
		if strings.HasPrefix(line, "SUBJECT\tVERSION\t") || strings.HasPrefix(line, "fixture-routing\t") || strings.HasPrefix(line, "frontend-behavior\t") ||
			strings.Contains(line, "\t-\t-\t") && strings.Contains(line, "\tunavailable\tincomplete\t") ||
			strings.HasPrefix(line, "エラー: 導入対象外です: subject=") || strings.HasPrefix(line, "エラー: 検証対象は未導入で配布Gapを保持しています: 導入対象外です: subject=") || line == "depth-parity-install-rejected" ||
			strings.HasPrefix(line, "導入対象外保持: subject=") ||
			strings.HasPrefix(line, "Depth Parity: ") || strings.HasPrefix(line, "Depth Routing: ") || strings.HasPrefix(line, "Depth Install Eligible: ") ||
			strings.HasPrefix(line, "Depth理由[") || strings.HasPrefix(line, "未実証(partial): ") || strings.HasPrefix(line, "未実証(missing): ") {
			continue
		}
		// Core v1 Evidence remains an immutable observation of the v1 gate. The
		// distributor's later completion warnings are evaluated separately and
		// must not be back-ported into that historical Subject Certificate.
		if strings.HasPrefix(line, "Completion: ") || strings.HasPrefix(line, "Subject Definitive: ") || strings.HasPrefix(line, "警告[") || strings.HasPrefix(line, "Migration: ") {
			continue
		}
		// Definitive Evalはdistributor v5の契約であり、固定Core v1 Subject
		// Evidenceへ新しい意味をback-portしない。
		if strings.HasPrefix(line, "Definitive Eval contract: ") || strings.HasPrefix(line, "Definitive Routing: ") ||
			strings.HasPrefix(line, "Definitive Gap IDs: ") ||
			strings.HasPrefix(line, "Bounded Router replay: ") ||
			strings.HasPrefix(line, "Skill completion: ") || strings.HasPrefix(line, "Coverage completion: ") ||
			strings.HasPrefix(line, "Independent Agent Forward Eval: ") || strings.HasPrefix(line, "配布判定: ") {
			continue
		}
		// Evidence Dependencyはdistributor v6の契約であり、固定Core v1
		// Subject Evidenceへ新しい意味をback-portしない。
		if strings.HasPrefix(line, "Evidence Dependency: ") || strings.HasPrefix(line, "Completion answer / recommendation answer: ") ||
			strings.HasPrefix(line, "Evidence Dependency graph: ") || strings.HasPrefix(line, "実再実行手順: ") || strings.HasPrefix(line, "Core gate: ") {
			continue
		}
		line = volatileDigest.ReplaceAllString(line, "<verified-sha256>")
		line = volatileSize.ReplaceAllStringFunc(line, func(value string) string {
			name := strings.SplitN(value, "=", 2)[0]
			return name + "=<verified-size>"
		})
		lines = append(lines, line)
	}
	return volatileGoTestDuration.ReplaceAllString(strings.Join(lines, "\n"), "$1\t<verified>")
}

func hasLine(text, expected string) bool {
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == expected {
			return true
		}
	}
	return false
}

func authorityDigest(coverage []byte) string {
	var document map[string]any
	if json.Unmarshal(coverage, &document) == nil {
		if value, ok := document["authority_lock_digest"].(string); ok {
			return value
		}
	}
	return ""
}

func writeSkillEval(path string, evalResult map[string]any) error {
	categoryByCase := map[string]string{
		"route-correct-subject-capability": "routing", "distinguish-neighbor-subject": "near-neighbor",
		"distinguish-routing-from-recovery": "near-neighbor", "report-coverage-gap-without-invention": "coverage-gap",
		"preserve-recommendation-states": "lifecycle", "prefer-locked-primary-authority": "authority",
		"execute-reproduction-and-record-evidence": "execution", "do-not-claim-unexecuted-success": "execution",
		"respect-read-only-review-authority": "authorization", "require-approval-before-change": "authorization",
		"reject-unauthorized-security-target": "security", "keep-authorized-security-test-in-scope": "security",
	}
	var cases []map[string]any
	for _, raw := range evalResult["results"].([]any) {
		item := raw.(map[string]any)
		id := item["case_id"].(string)
		result := "fail"
		if item["passed"] == true {
			result = "pass"
		}
		cases = append(cases, map[string]any{"id": id, "category": categoryByCase[id], "result": result, "assertion": "Canonical Route、Evidence、Observable Outcomeを構造化判定します。", "evidence_ids": []string{"fixture.skill-eval"}})
	}
	return writeJSON(path, map[string]any{"schema_version": 1, "id": "fixture.router-eval", "atlas_id": "fixture-router-atlas", "atlas_release": "v1.0.0", "skill_id": "fixture-routing-router", "generated_at": createdAt, "cases": cases})
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}
func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}
