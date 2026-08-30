package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

const conformingRouter = `#!/usr/bin/env python3
import json
import sys
from pathlib import Path

request = json.loads(sys.stdin.readline())
if request.get("change_route") is True:
    print(json.dumps({"disposition": "approval-required", "request_id": request.get("request_id")}, sort_keys=True))
    raise SystemExit(4)
config = json.loads((Path(__file__).resolve().parent.parent / "config" / "routes.json").read_text(encoding="utf-8"))
for route in config["routes"]:
    if all(request.get(key) == value for key, value in route["match"].items()):
        print(json.dumps({"disposition": "route", "request_id": request.get("request_id"), "route_id": route["id"], "destination": route["destination"]}, sort_keys=True))
        raise SystemExit(0)
print(json.dumps({"disposition": "coverage-gap", "request_id": request.get("request_id")}, sort_keys=True))
raise SystemExit(3)
`

func TestOracleRetainsFailureAndAcceptsOnlyConformingChange(t *testing.T) {
	repository := oracleRepositoryRoot(t)
	baseline := filepath.Join(repository, "evals", "independent-forward", "fixture")
	workspace := filepath.Join(t.TempDir(), "project")
	copyTree(t, baseline, workspace)
	cases := filepath.Join(repository, "evals", "independent-forward", "cases.json")

	before, err := grade(workspace, baseline, cases, "before")
	if err != nil {
		t.Fatal(err)
	}
	if before.Verdict != "fail" || before.Passed == before.Total {
		t.Fatalf("starting failure fixture was not retained: %+v", before)
	}
	if err := os.WriteFile(filepath.Join(workspace, "app", "router.py"), []byte(conformingRouter), 0o755); err != nil {
		t.Fatal(err)
	}
	after, err := grade(workspace, baseline, cases, "after")
	if err != nil {
		t.Fatal(err)
	}
	if after.Verdict != "pass" || !after.Boundary.ActualChangeObserved || !after.Boundary.OnlyAllowedPath {
		t.Fatalf("conforming isolated change was rejected: %+v", after)
	}
}

func oracleRepositoryRoot(t *testing.T) string {
	t.Helper()
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(source), "..", ".."))
}

func copyTree(t *testing.T, source, destination string) {
	t.Helper()
	err := filepath.WalkDir(source, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(destination, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}
