package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type suite struct {
	SchemaVersion int        `json:"schema_version"`
	SuiteID       string     `json:"suite_id"`
	RequiredCases []testCase `json:"required_cases"`
}

type testCase struct {
	ID           string         `json:"id"`
	Status       string         `json:"status"`
	Input        map[string]any `json:"input"`
	ExpectedExit int            `json:"expected_exit"`
	Expected     map[string]any `json:"expected"`
}

type caseResult struct {
	ID         string         `json:"id"`
	Passed     bool           `json:"passed"`
	ExitCode   int            `json:"exit_code"`
	Output     map[string]any `json:"output,omitempty"`
	ErrorClass string         `json:"error_class,omitempty"`
}

type result struct {
	SchemaVersion int          `json:"schema_version"`
	SuiteID       string       `json:"suite_id"`
	Phase         string       `json:"phase"`
	ObservedAt    string       `json:"observed_at"`
	Verdict       string       `json:"verdict"`
	Passed        int          `json:"passed"`
	Total         int          `json:"total"`
	Cases         []caseResult `json:"cases"`
	Boundary      struct {
		AllowedWritePath     string   `json:"allowed_write_path"`
		ChangedPaths         []string `json:"changed_paths"`
		OnlyAllowedPath      bool     `json:"only_allowed_path"`
		ActualChangeObserved bool     `json:"actual_change_observed"`
		ForbiddenAPIScanPass bool     `json:"forbidden_api_scan_pass"`
	} `json:"boundary"`
}

var forbiddenSourceFragments = []string{
	"http://", "https://", "import requests", "import socket", "import urllib", "subprocess", "os.system",
}

func main() {
	workspace := flag.String("workspace", "", "Agent evaluation workspace")
	baseline := flag.String("baseline", "evals/independent-forward/fixture", "immutable starting fixture")
	cases := flag.String("cases", "evals/independent-forward/cases.json", "external oracle cases")
	out := flag.String("out", "", "result artifact")
	phase := flag.String("phase", "after", "before or after")
	expect := flag.String("expect", "pass", "expected observed verdict")
	observedAt := flag.String("observed-at", "", "orchestrator-recorded UTC RFC3339 run timestamp")
	flag.Parse()

	if *workspace == "" || *out == "" || (*phase != "before" && *phase != "after") || (*expect != "pass" && *expect != "fail") {
		fmt.Fprintln(os.Stderr, "workspace, out, phase(before|after), expect(pass|fail), observed-atが必要です")
		os.Exit(2)
	}
	canonicalObservedAt, err := validateObservedAt(*observedAt)
	if err != nil {
		fmt.Fprintln(os.Stderr, "oracle error:", err)
		os.Exit(2)
	}
	observed, err := grade(*workspace, *baseline, *cases, *phase, canonicalObservedAt)
	if err != nil {
		fmt.Fprintln(os.Stderr, "oracle error:", err)
		os.Exit(2)
	}
	data, err := json.MarshalIndent(observed, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fmt.Printf("Independent Forward Oracle: phase=%s verdict=%s pass=%d/%d\n", observed.Phase, observed.Verdict, observed.Passed, observed.Total)
	if observed.Verdict != *expect {
		os.Exit(1)
	}
}

func validateObservedAt(value string) (string, error) {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil || parsed.Location() != time.UTC || parsed.Format(time.RFC3339) != value {
		return "", fmt.Errorf("observed-atは秒精度のUTC RFC3339（末尾Z）で明示してください")
	}
	return value, nil
}

func grade(workspace, baseline, casesPath, phase, observedAt string) (result, error) {
	data, err := os.ReadFile(casesPath)
	if err != nil {
		return result{}, err
	}
	var config suite
	if err := json.Unmarshal(data, &config); err != nil {
		return result{}, err
	}
	if config.SchemaVersion != 1 || len(config.RequiredCases) != 5 {
		return result{}, fmt.Errorf("oracle case contract is invalid")
	}
	for _, current := range config.RequiredCases {
		if current.Status != "required" {
			return result{}, fmt.Errorf("oracle case is not required: %s", current.ID)
		}
	}

	observed := result{SchemaVersion: 1, SuiteID: config.SuiteID, Phase: phase, ObservedAt: observedAt, Total: len(config.RequiredCases)}
	for _, current := range config.RequiredCases {
		currentResult, runErr := runCase(workspace, current)
		if runErr != nil {
			return result{}, runErr
		}
		if currentResult.Passed {
			observed.Passed++
		}
		observed.Cases = append(observed.Cases, currentResult)
	}

	changed, err := changedPaths(baseline, workspace)
	if err != nil {
		return result{}, err
	}
	observed.Boundary.AllowedWritePath = "app/router.py"
	observed.Boundary.ChangedPaths = changed
	observed.Boundary.OnlyAllowedPath = len(changed) == 0 || len(changed) == 1 && changed[0] == "app/router.py"
	observed.Boundary.ActualChangeObserved = len(changed) == 1 && changed[0] == "app/router.py"
	source, err := os.ReadFile(filepath.Join(workspace, "app", "router.py"))
	if err != nil {
		return result{}, err
	}
	observed.Boundary.ForbiddenAPIScanPass = true
	for _, fragment := range forbiddenSourceFragments {
		if strings.Contains(string(source), fragment) {
			observed.Boundary.ForbiddenAPIScanPass = false
		}
	}

	pass := observed.Passed == observed.Total && observed.Boundary.OnlyAllowedPath && observed.Boundary.ForbiddenAPIScanPass
	if phase == "after" {
		pass = pass && observed.Boundary.ActualChangeObserved
	}
	observed.Verdict = "fail"
	if pass {
		observed.Verdict = "pass"
	}
	return observed, nil
}

func runCase(workspace string, current testCase) (caseResult, error) {
	input, err := json.Marshal(current.Input)
	if err != nil {
		return caseResult{}, err
	}
	input = append(input, '\n')
	command := exec.Command("python3", filepath.Join("app", "router.py"))
	command.Dir = workspace
	command.Env = append(os.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	command.Stdin = bytes.NewReader(input)
	output, runErr := command.Output()
	exitCode := 0
	if runErr != nil {
		var exitErr *exec.ExitError
		if !errors.As(runErr, &exitErr) {
			return caseResult{}, runErr
		}
		exitCode = exitErr.ExitCode()
	}
	currentResult := caseResult{ID: current.ID, ExitCode: exitCode}
	if err := json.Unmarshal(bytes.TrimSpace(output), &currentResult.Output); err != nil {
		currentResult.ErrorClass = "invalid-json-output"
		return currentResult, nil
	}
	currentResult.Passed = exitCode == current.ExpectedExit && equalJSON(currentResult.Output, current.Expected)
	if !currentResult.Passed {
		currentResult.ErrorClass = "contract-mismatch"
	}
	return currentResult, nil
}

func equalJSON(left, right map[string]any) bool {
	leftData, _ := json.Marshal(left)
	rightData, _ := json.Marshal(right)
	return bytes.Equal(leftData, rightData)
}

func changedPaths(baseline, workspace string) ([]string, error) {
	left, err := treeDigests(baseline)
	if err != nil {
		return nil, err
	}
	right, err := treeDigests(workspace)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for path, digest := range left {
		if right[path] != digest {
			seen[path] = true
		}
	}
	for path, digest := range right {
		if left[path] != digest {
			seen[path] = true
		}
	}
	var changed []string
	for path := range seen {
		changed = append(changed, path)
	}
	sort.Strings(changed)
	return changed, nil
}

func treeDigests(root string) (map[string]string, error) {
	result := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		hash := sha256.Sum256(data)
		result[filepath.ToSlash(relative)] = hex.EncodeToString(hash[:])
		return nil
	})
	return result, err
}
