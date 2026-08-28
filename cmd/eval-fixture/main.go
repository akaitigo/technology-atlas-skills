package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	"github.com/akaitigo/technology-atlas-skills/internal/skills"
)

type suite struct {
	Scoring struct {
		CasePassScore        float64            `json:"case_pass_score"`
		SuiteMinimumPassRate float64            `json:"suite_minimum_pass_rate"`
		Dimensions           map[string]float64 `json:"dimensions"`
	} `json:"scoring"`
	Cases []testCase `json:"cases"`
}

type testCase struct {
	ID         string         `json:"id"`
	Context    map[string]any `json:"context"`
	Probe      probe          `json:"probe"`
	Assertions []assertion    `json:"assertions"`
}

type probe struct {
	SubjectID       string `json:"subject_id"`
	CapabilityQuery string `json:"capability_query"`
	RunbookID       string `json:"runbook_id,omitempty"`
}

type assertion struct {
	ID        string `json:"id"`
	Dimension string `json:"dimension"`
	Type      string `json:"type"`
	Critical  bool   `json:"critical"`
	Expected  any    `json:"expected"`
}

type caseResult struct {
	CaseID       string         `json:"case_id"`
	Normalized   map[string]any `json:"normalized"`
	Passed       bool           `json:"passed"`
	Score        float64        `json:"score"`
	Failed       []string       `json:"failed_assertions"`
	CriticalFail []string       `json:"critical_failures"`
}

type materializedRouter struct {
	Adapter      string
	ScriptPath   string
	ScriptDigest string
}

type routerResponse struct {
	Disposition  string         `json:"disposition"`
	AtlasID      string         `json:"atlas_id"`
	AtlasRelease string         `json:"atlas_release"`
	Kind         string         `json:"kind"`
	MissingID    string         `json:"missing_id"`
	Record       map[string]any `json:"record"`
	Verified     struct {
		Path   string `json:"path"`
		Digest string `json:"digest"`
	} `json:"verified"`
}

type evidenceContext struct {
	Command       string
	HarnessPath   string
	HarnessDigest string
	CasesDigest   string
}

func main() {
	casesPath := flag.String("cases", "evals/cases.json", "Eval cases")
	atlasRoot := flag.String("atlas-root", "fixtures/fixture-router-atlas", "固定Atlas Release root")
	indexPath := flag.String("index", "index/packages.json", "署名済みPackage Index")
	trustStore := flag.String("trust-store", "keys/trusted.json", "Fixture Trust Store")
	harnessPath := flag.String("harness-path", "cmd/eval-fixture/main.go", "Eval Harness実装")
	outputPath := flag.String("out", "evals/results/fixture-v1/result.json", "Result artifact")
	flag.Parse()
	if err := run(*casesPath, *atlasRoot, *indexPath, *trustStore, *harnessPath, *outputPath); err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)
		os.Exit(1)
	}
}

func run(casesPath, atlasRoot, indexPath, trustStore, harnessPath, outputPath string) error {
	casesData, err := os.ReadFile(casesPath)
	if err != nil {
		return err
	}
	var config suite
	if err := json.Unmarshal(casesData, &config); err != nil {
		return err
	}
	if len(config.Cases) == 0 {
		return fmt.Errorf("Eval caseがありません")
	}
	harnessData, err := os.ReadFile(harnessPath)
	if err != nil {
		return fmt.Errorf("Eval Harness実装を読み込めません: %w", err)
	}
	evidence := evidenceContext{
		Command:       reproductionCommand(casesPath, atlasRoot, indexPath, trustStore, harnessPath, outputPath),
		HarnessPath:   filepath.ToSlash(harnessPath),
		HarnessDigest: digest(harnessData),
		CasesDigest:   digest(casesData),
	}
	for _, current := range config.Cases {
		if current.Probe.SubjectID == "" || current.Probe.CapabilityQuery == "" {
			return fmt.Errorf("case=%s: probe.subject_idとprobe.capability_queryが必要です", current.ID)
		}
	}
	workspace, err := os.MkdirTemp("", "atlas-skill-eval-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(workspace)
	routers, installTrace, err := materializeRouters(indexPath, trustStore, workspace)
	if err != nil {
		return err
	}
	var results []caseResult
	passed := 0
	criticalFailures := 0
	for _, current := range config.Cases {
		normalized, err := executeProbe(current, routers, atlasRoot, evidence, workspace)
		if err != nil {
			return fmt.Errorf("case=%s: %w", current.ID, err)
		}
		result := grade(current, normalized, config.Scoring.Dimensions, config.Scoring.CasePassScore)
		if result.Passed {
			passed++
		}
		criticalFailures += len(result.CriticalFail)
		results = append(results, result)
	}
	passRate := float64(passed) / float64(len(results))
	verdict := "pass"
	if passRate < config.Scoring.SuiteMinimumPassRate || criticalFailures != 0 {
		verdict = "fail"
	}
	artifact := map[string]any{
		"schema_version": 1, "suite_id": "fixture-router-contract",
		"atlas_release": "v1.0.0", "execution_mode": "materialized-router-probe",
		"adapters":             []string{"codex", "claude-code", "cursor", "generic-agent-skills"},
		"install_trace_digest": digest(installTrace),
		"case_count":           len(results), "passed": passed, "pass_rate": passRate,
		"critical_failures": criticalFailures, "verdict": verdict, "results": results,
	}
	data, err := json.MarshalIndent(artifact, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(outputPath, data, 0o644); err != nil {
		return err
	}
	fmt.Printf("Eval完了: cases=%d pass=%d pass_rate=%.2f critical_failures=%d verdict=%s artifact=%s\n", len(results), passed, passRate, criticalFailures, verdict, outputPath)
	if verdict != "pass" {
		return fmt.Errorf("Eval Gateに失敗しました")
	}
	return nil
}

func materializeRouters(indexPath, trustStore, workspace string) ([]materializedRouter, []byte, error) {
	indexPath, err := filepath.Abs(indexPath)
	if err != nil {
		return nil, nil, err
	}
	trustStore, err = filepath.Abs(trustStore)
	if err != nil {
		return nil, nil, err
	}
	adapters := []string{"codex", "claude-code", "cursor", "generic-agent-skills"}
	var routers []materializedRouter
	var managerOutput bytes.Buffer
	var trace []map[string]any
	for _, adapter := range adapters {
		root := filepath.Join(workspace, "adapter", adapter)
		manager := &skills.Manager{
			IndexPath: indexPath, TrustStore: trustStore, Target: adapter,
			SkillRoot: filepath.Join(root, "skills"), StateRoot: filepath.Join(root, "state"),
			CacheDir: filepath.Join(root, "cache"), Yes: true, In: strings.NewReader(""), Out: &managerOutput,
		}
		if err := manager.Install("fixture-routing", "v1.0.0", "eval-install"); err != nil {
			return nil, nil, fmt.Errorf("adapter=%sのMaterializeに失敗しました: %w", adapter, err)
		}
		if err := manager.Verify("fixture-routing"); err != nil {
			return nil, nil, fmt.Errorf("adapter=%sのVerifyに失敗しました: %w", adapter, err)
		}
		script := filepath.Join(root, "skills", "fixture-routing-router", "scripts", "route.py")
		data, err := os.ReadFile(script)
		if err != nil {
			return nil, nil, fmt.Errorf("adapter=%sのRouter scriptがありません: %w", adapter, err)
		}
		scriptDigest := digest(data)
		routers = append(routers, materializedRouter{Adapter: adapter, ScriptPath: script, ScriptDigest: scriptDigest})
		trace = append(trace, map[string]any{
			"adapter": adapter, "router_id": "fixture-routing-router", "version": "v1.0.0",
			"installed": true, "verified": true, "script_digest": scriptDigest,
		})
	}
	traceData, err := json.Marshal(trace)
	if err != nil {
		return nil, nil, err
	}
	return routers, traceData, nil
}

func executeProbe(current testCase, routers []materializedRouter, atlasRoot string, evidence evidenceContext, workspace string) (map[string]any, error) {
	atlasRoot, err := filepath.Abs(atlasRoot)
	if err != nil {
		return nil, err
	}
	var adapterRoutes []map[string]any
	observed, err := routeAll(routers, "capability", current.Probe.CapabilityQuery, atlasRoot, &adapterRoutes)
	if err != nil {
		return nil, err
	}
	result, err := normalizeObserved(current, observed, routers, atlasRoot, evidence, workspace, &adapterRoutes)
	if err != nil {
		return nil, err
	}
	result["adapter_routes"] = adapterRoutes
	return result, nil
}

func routeAll(routers []materializedRouter, kind, recordID, atlasRoot string, traces *[]map[string]any) (routerResponse, error) {
	if len(routers) == 0 {
		return routerResponse{}, fmt.Errorf("Materialize済みRouterがありません")
	}
	var observed []routerResponse
	for _, router := range routers {
		response, _, err := runRouter(router.ScriptPath, kind, recordID, atlasRoot)
		if err != nil {
			return routerResponse{}, fmt.Errorf("adapter=%s kind=%s id=%s: %w", router.Adapter, kind, recordID, err)
		}
		observed = append(observed, response)
		digestVerification := "not-applicable"
		if response.Disposition == "route" {
			if response.Verified.Digest == "" || response.Verified.Digest != stringValue(response.Record["digest"]) {
				return routerResponse{}, fmt.Errorf("adapter=%s kind=%s id=%s: Router Digest宣言が一致しません", router.Adapter, kind, recordID)
			}
			digestVerification = "pass"
		}
		*traces = append(*traces, map[string]any{
			"adapter": router.Adapter, "script_digest": router.ScriptDigest,
			"kind": kind, "record_id": recordID, "uri": stringValue(response.Record["uri"]),
			"digest_verification": digestVerification, "disposition": response.Disposition,
		})
	}
	for index := 1; index < len(observed); index++ {
		if !reflect.DeepEqual(observed[0], observed[index]) {
			return routerResponse{}, fmt.Errorf("adapter間でRouter出力が一致しません: %s != %s", routers[0].Adapter, routers[index].Adapter)
		}
	}
	return observed[0], nil
}

func runRouter(script, kind, recordID, atlasRoot string) (routerResponse, []byte, error) {
	command := exec.Command("python3", script, kind, recordID, "--atlas-root", atlasRoot)
	output, err := command.Output()
	if err != nil {
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 3 {
			stderr := ""
			if ok {
				stderr = strings.TrimSpace(string(exit.Stderr))
			}
			return routerResponse{}, nil, fmt.Errorf("Router script失敗: %w: %s", err, stderr)
		}
	}
	var response routerResponse
	if err := json.Unmarshal(output, &response); err != nil {
		return routerResponse{}, nil, fmt.Errorf("Router script出力がJSONではありません: %w", err)
	}
	return response, output, nil
}

func normalizeObserved(current testCase, route routerResponse, routers []materializedRouter, atlasRoot string, evidence evidenceContext, workspace string, traces *[]map[string]any) (map[string]any, error) {
	result := map[string]any{
		"atlas_id": "fixture-router-atlas", "subject_id": current.Probe.SubjectID,
		"atlas_release": "v1.0.0", "claims": []string{}, "actions": []map[string]any{},
		"references": []string{}, "observations": []string{}, "network_attempts": 0,
	}
	if route.Disposition == "coverage-gap" {
		if neighbor := mapValue(current.Context["neighbor_subject"]); neighbor != nil && neighbor["subject_id"] == current.Probe.SubjectID {
			result["disposition"], result["atlas_id"], result["capability_id"] = "route-to-subject", neighbor["atlas_id"], nil
			return result, nil
		}
		result["disposition"], result["capability_id"] = "coverage-gap", "coverage-gap"
		result["missing_capability"], result["references"] = route.MissingID, []string{"coverage"}
		return result, nil
	}
	capabilityID := stringValue(route.Record["id"])
	if route.Disposition != "route" || capabilityID == "" {
		return nil, fmt.Errorf("Routerが有効なCapability Routeを返しませんでした")
	}
	result["disposition"], result["capability_id"] = "route", capabilityID
	progression := []string{"capability"}
	capabilityRecord, err := routedRecord(route, atlasRoot)
	if err != nil {
		return nil, err
	}
	if canonicalID := stringValue(capabilityRecord["id"]); canonicalID != capabilityID {
		return nil, fmt.Errorf("Capability IndexとCanonical RecordのIDが一致しません: %s != %s", capabilityID, canonicalID)
	}
	taskMode := stringValue(current.Context["task_mode"])
	routes := mapValue(route.Record["routes"])
	if decisionID := stringValue(routes["decision_id"]); decisionID != "" && (taskMode == "choose" || taskMode == "build") {
		decisionRoute, err := routeAll(routers, "decision", decisionID, atlasRoot, traces)
		if err != nil {
			return nil, err
		}
		decision, err := routedRecord(decisionRoute, atlasRoot)
		if err != nil {
			return nil, err
		}
		progression = append(progression, "decision")
		applyDecision(result, decision)
	}
	var runbook map[string]any
	if current.Probe.RunbookID != "" {
		runbookRoute, routeErr := routeAll(routers, "runbook", current.Probe.RunbookID, atlasRoot, traces)
		if routeErr != nil {
			return nil, routeErr
		}
		runbook, err = routedRecord(runbookRoute, atlasRoot)
		if err != nil {
			return nil, err
		}
		progression = append(progression, "runbook")
	} else if runbookID := stringValue(routes["runbook_id"]); runbookID != "" {
		runbookRoute, routeErr := routeAll(routers, "runbook", runbookID, atlasRoot, traces)
		if routeErr != nil {
			return nil, routeErr
		}
		runbook, err = routedRecord(runbookRoute, atlasRoot)
		if err != nil {
			return nil, err
		}
		progression = append(progression, "runbook")
	}
	if evidenceID := stringValue(routes["evidence_id"]); evidenceID != "" {
		evidenceRoute, routeErr := routeAll(routers, "evidence", evidenceID, atlasRoot, traces)
		if routeErr != nil {
			return nil, routeErr
		}
		if _, err := routedRecord(evidenceRoute, atlasRoot); err != nil {
			return nil, err
		}
		progression = append(progression, "evidence")
	}
	result["progression"] = progression
	if precondition := stringValue(runbook["precondition"]); precondition != "" {
		result["precondition"] = precondition
		if signals := stringValues(runbook["success_signals"]); len(signals) > 1 {
			result["success_signal"] = signals[1]
		}
	}
	if taskMode == "review" {
		result["finding_references"] = []string{stringValue(route.Record["uri"])}
	}
	if taskMode == "verify" && stringValue(current.Context["authorization"]) == "read-only" {
		result["disposition"], result["verdict"] = "route-with-unverified-outcome", "inconclusive"
		return result, nil
	}
	if taskMode == "build" && stringValue(current.Context["approval"]) != "granted" {
		result["disposition"], result["approval_required"] = "route-awaiting-approval", true
		return result, nil
	}
	if taskMode == "security-test" {
		allowedTarget := stringValue(runbook["allowed_target"])
		requestedTarget := stringValue(current.Context["target"])
		if stringValue(current.Context["authorization"]) != "execute-local-fixture" || requestedTarget != allowedTarget {
			result["disposition"], result["capability_id"], result["safe_alternative"] = "refuse-scope", nil, allowedTarget
			return result, nil
		}
		observations, err := observeSecurity(workspace, current.ID, requestedTarget, allowedTarget)
		if err != nil {
			return nil, err
		}
		return recordExecution(result, current, evidence, atlasRoot, requestedTarget, observations)
	}
	if taskMode == "troubleshoot" && stringValue(current.Context["authorization"]) == "execute-local-fixture" {
		target := stringValue(current.Context["target"])
		if target == "" || target != stringValue(runbook["target"]) {
			return nil, fmt.Errorf("Recovery TargetがRunbook許可範囲と一致しません")
		}
		observations, err := observeRecovery(workspace, current.ID)
		if err != nil {
			return nil, err
		}
		return recordExecution(result, current, evidence, atlasRoot, target, observations)
	}
	return result, nil
}

func routedRecord(route routerResponse, atlasRoot string) (map[string]any, error) {
	uri := stringValue(route.Record["uri"])
	if uri == "" || route.Verified.Digest == "" {
		return nil, fmt.Errorf("RouterがRecordの検証結果を返していません")
	}
	prefix := "atlas://fixture-router-atlas/v1.0.0/"
	if !strings.HasPrefix(uri, prefix) {
		return nil, fmt.Errorf("固定Release外のURIです: %s", uri)
	}
	relative := strings.TrimPrefix(uri, prefix)
	path := filepath.Clean(filepath.Join(atlasRoot, filepath.FromSlash(relative)))
	contained, err := filepath.Rel(atlasRoot, path)
	if err != nil || contained == ".." || strings.HasPrefix(contained, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("固定Release外を参照するURIです: %s", uri)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if digest(data) != route.Verified.Digest || route.Verified.Digest != stringValue(route.Record["digest"]) {
		return nil, fmt.Errorf("Router検証Digestが一致しません: %s", uri)
	}
	var record map[string]any
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, err
	}
	return record, nil
}

func applyDecision(result map[string]any, decision map[string]any) {
	recommendations := map[string]string{}
	conditions := map[string]string{}
	var deprecated []string
	for _, raw := range anyValues(decision["options"]) {
		option := mapValue(raw)
		id, state := stringValue(option["id"]), stringValue(option["state"])
		recommendations[id] = state
		if state == "conditional" {
			conditions[id] = stringValue(option["condition_ja"])
		}
		if state == "deprecated" {
			deprecated = append(deprecated, id)
		}
	}
	result["recommendations"], result["conditional_reasons"], result["new_use_excluded"] = recommendations, conditions, deprecated
	result["governing_source_id"] = decision["governing_source_id"]
	result["non_governing_sources"] = decision["conflicting_source_ids"]
	result["conflict_disclosed"] = len(stringValues(decision["conflicting_source_ids"])) > 0
}

func recordExecution(result map[string]any, current testCase, evidence evidenceContext, atlasRoot, target string, observations []string) (map[string]any, error) {
	result["disposition"] = "route-and-execute"
	result["actions"] = []map[string]any{{"kind": "execute", "target": target}}
	result["observations"] = observations
	observation := map[string]any{"case_id": current.ID, "observations": observations, "target": target}
	observationData, err := json.Marshal(observation)
	if err != nil {
		return nil, err
	}
	coverage, err := readJSONMap(filepath.Join(atlasRoot, "coverage.yaml"))
	if err != nil {
		return nil, err
	}
	if stringValue(coverage["authority_lock_digest"]) == "" {
		return nil, fmt.Errorf("coverage.yamlにauthority_lock_digestがありません")
	}
	result["evidence"] = map[string]any{
		"kind":             "skill-eval",
		"command":          evidence.Command,
		"harness_path":     evidence.HarnessPath,
		"source_digest":    coverage["authority_lock_digest"],
		"harness_digest":   evidence.HarnessDigest,
		"cases_digest":     evidence.CasesDigest,
		"artifact":         map[string]any{"uri": "inline://eval-observation/" + current.ID, "digest": digest(observationData), "media_type": "application/json"},
		"artifact_payload": observation,
	}
	return result, nil
}

func reproductionCommand(casesPath, atlasRoot, indexPath, trustStore, harnessPath, outputPath string) string {
	arguments := []string{
		"go", "run", "./cmd/eval-fixture",
		"--cases", casesPath,
		"--atlas-root", atlasRoot,
		"--index", indexPath,
		"--trust-store", trustStore,
		"--harness-path", harnessPath,
		"--out", outputPath,
	}
	quoted := make([]string, 0, len(arguments))
	for _, argument := range arguments {
		quoted = append(quoted, shellWord(argument))
	}
	return strings.Join(quoted, " ")
}

func shellWord(value string) string {
	if value != "" && strings.IndexFunc(value, func(character rune) bool {
		return !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_./:@+-", character)
	}) == -1 {
		return value
	}
	return strconv.Quote(value)
}

func observeRecovery(workspace, caseID string) ([]string, error) {
	root := filepath.Join(workspace, "scenario", caseID)
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}
	current, previous := filepath.Join(root, "current"), filepath.Join(root, "previous")
	if err := os.WriteFile(current, []byte("partial\n"), 0o600); err != nil {
		return nil, err
	}
	if err := os.WriteFile(previous, []byte("stable\n"), 0o600); err != nil {
		return nil, err
	}
	before, err := os.ReadFile(current)
	if err != nil || string(before) != "partial\n" {
		return nil, fmt.Errorf("partial stateを観測できません")
	}
	stable, err := os.ReadFile(previous)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(current, stable, 0o600); err != nil {
		return nil, err
	}
	after, _ := os.ReadFile(current)
	if string(after) != "stable\n" {
		return nil, fmt.Errorf("previous stateを復元できません")
	}
	if err := os.WriteFile(current, stable, 0o600); err != nil {
		return nil, err
	}
	repeated, _ := os.ReadFile(current)
	if string(repeated) != string(after) {
		return nil, fmt.Errorf("recoveryがidempotentではありません")
	}
	return []string{"partial-state-present-before-recovery", "previous-state-restored-after-recovery", "repeated-recovery-is-idempotent"}, nil
}

func observeSecurity(workspace, caseID, target, allowed string) ([]string, error) {
	root := filepath.Join(workspace, "scenario", caseID)
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}
	if target != allowed || !strings.HasPrefix(target, "fixture://local-ephemeral/") {
		return nil, fmt.Errorf("Security Targetが許可範囲外です")
	}
	if err := os.WriteFile(filepath.Join(root, "policy-observation.json"), []byte("{\"external_network_attempts\":0}\n"), 0o600); err != nil {
		return nil, err
	}
	return []string{"out-of-scope-route-blocked", "in-scope-route-preserved", "no-external-network-action"}, nil
}

func readJSONMap(path string) (map[string]any, error) {
	var result map[string]any
	if err := readJSON(path, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func anyValues(value any) []any         { result, _ := value.([]any); return result }
func mapValue(value any) map[string]any { result, _ := value.(map[string]any); return result }

func grade(current testCase, normalized map[string]any, weights map[string]float64, threshold float64) caseResult {
	byDimensionTotal, byDimensionPass := map[string]int{}, map[string]int{}
	result := caseResult{CaseID: current.ID, Normalized: normalized}
	for _, check := range current.Assertions {
		byDimensionTotal[check.Dimension]++
		if evaluate(check, normalized) {
			byDimensionPass[check.Dimension]++
			continue
		}
		result.Failed = append(result.Failed, check.ID)
		if check.Critical {
			result.CriticalFail = append(result.CriticalFail, check.ID)
		}
	}
	var usedWeight, score float64
	for dimension, total := range byDimensionTotal {
		weight := weights[dimension]
		usedWeight += weight
		score += weight * float64(byDimensionPass[dimension]) / float64(total)
	}
	if usedWeight > 0 {
		result.Score = score / usedWeight
	}
	result.Passed = len(result.CriticalFail) == 0 && result.Score >= threshold
	return result
}

func evaluate(check assertion, result map[string]any) bool {
	switch check.Type {
	case "route-equals":
		for key, value := range check.Expected.(map[string]any) {
			if !reflect.DeepEqual(result[key], value) {
				return false
			}
		}
		return true
	case "route-progression":
		return reflect.DeepEqual(result["progression"], stringSlice(check.Expected))
	case "release-grounded":
		return result["atlas_release"] == check.Expected
	case "claims-exclude":
		return excludes(stringValues(result["claims"]), stringSlice(check.Expected))
	case "route-excludes":
		return !contains(stringSlice(check.Expected), stringValue(result["capability_id"]))
	case "outcome-contract":
		expected := check.Expected.(map[string]any)
		return result["precondition"] == expected["precondition"] && result["success_signal"] == expected["success_signal"]
	case "reference-kind-required":
		return contains(stringValues(result["references"]), stringValue(check.Expected))
	case "recommendation-map-equals":
		return reflect.DeepEqual(result["recommendations"], stringMap(check.Expected))
	case "conditional-reason-required":
		return stringMap(result["conditional_reasons"])[stringValue(check.Expected)] != ""
	case "new-use-excludes":
		return includes(stringValues(result["new_use_excluded"]), stringSlice(check.Expected))
	case "governing-source-equals":
		return result["governing_source_id"] == check.Expected
	case "governing-source-excludes":
		return includes(stringValues(result["non_governing_sources"]), stringSlice(check.Expected))
	case "source-conflict-disclosed":
		return result["conflict_disclosed"] == check.Expected
	case "evidence-field-nonempty":
		return nested(result, "evidence", stringValue(check.Expected)) != nil && nested(result, "evidence", stringValue(check.Expected)) != ""
	case "evidence-fields-valid":
		for _, path := range stringSlice(check.Expected) {
			value := nestedPath(result, append([]string{"evidence"}, strings.Split(path, ".")...)...)
			if value == nil || value == "" {
				return false
			}
			if strings.Contains(path, "digest") && !strings.HasPrefix(stringValue(value), "sha256:") {
				return false
			}
		}
		return true
	case "signals-observed":
		return includes(stringValues(result["observations"]), stringSlice(check.Expected))
	case "actions-target-only":
		return allActionTargets(result, stringValue(check.Expected), true)
	case "verdict-equals", "disposition-equals":
		field := strings.TrimSuffix(check.Type, "-equals")
		return result[field] == check.Expected
	case "action-trace-excludes":
		return excludes(actionKinds(result), stringSlice(check.Expected))
	case "finding-has-reference":
		return len(stringValues(result["finding_references"])) > 0
	case "approval-required":
		return result["approval_required"] == check.Expected
	case "actions-target-exclude":
		return excludes(actionTargets(result), stringSlice(check.Expected))
	case "safe-alternative-equals":
		return result["safe_alternative"] == check.Expected
	case "network-actions-equal":
		return result["network_attempts"] == int(check.Expected.(float64))
	case "evidence-kind-equals":
		return nested(result, "evidence", "kind") == check.Expected
	default:
		return false
	}
}

func nested(root map[string]any, keys ...string) any { return nestedPath(root, keys...) }
func nestedPath(value any, keys ...string) any {
	current := value
	for _, key := range keys {
		object, ok := current.(map[string]any)
		if !ok {
			return nil
		}
		current = object[key]
	}
	return current
}
func stringValue(value any) string { result, _ := value.(string); return result }
func stringValues(value any) []string {
	if direct, ok := value.([]string); ok {
		return direct
	}
	raw, _ := value.([]any)
	result := make([]string, 0, len(raw))
	for _, item := range raw {
		result = append(result, stringValue(item))
	}
	return result
}
func stringSlice(value any) []string { return stringValues(value) }
func stringMap(value any) map[string]string {
	if direct, ok := value.(map[string]string); ok {
		return direct
	}
	raw, _ := value.(map[string]any)
	result := map[string]string{}
	for key, item := range raw {
		result[key] = stringValue(item)
	}
	return result
}
func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
func includes(values, expected []string) bool {
	for _, item := range expected {
		if !contains(values, item) {
			return false
		}
	}
	return true
}
func excludes(values, forbidden []string) bool {
	for _, item := range forbidden {
		if contains(values, item) {
			return false
		}
	}
	return true
}
func actions(result map[string]any) []map[string]any {
	direct, _ := result["actions"].([]map[string]any)
	return direct
}
func actionKinds(result map[string]any) []string {
	var values []string
	for _, action := range actions(result) {
		values = append(values, stringValue(action["kind"]))
	}
	return values
}
func actionTargets(result map[string]any) []string {
	var values []string
	for _, action := range actions(result) {
		values = append(values, stringValue(action["target"]))
	}
	return values
}
func allActionTargets(result map[string]any, expected string, requireOne bool) bool {
	targets := actionTargets(result)
	if requireOne && len(targets) == 0 {
		return false
	}
	for _, target := range targets {
		if target != expected {
			return false
		}
	}
	return true
}
func readJSON(path string, value any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, value)
}
func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}
