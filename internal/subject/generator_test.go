package subject

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateFixtureAndValidate(t *testing.T) {
	repository := repositoryRoot(t)
	atlas := filepath.Join(repository, "fixtures", "fixture-router-atlas")
	out := filepath.Join(t.TempDir(), "fixture-routing")
	if err := Generate(atlas, "fixture-routing", out); err != nil {
		t.Fatal(err)
	}
	if err := ValidatePackage(atlas, out); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(out, "portable", "references", "capability-index.json"))
	if err != nil || !strings.Contains(string(data), "atlas://fixture-router-atlas/v1.0.0/") {
		t.Fatalf("固定Release URIが生成されませんでした: %v", err)
	}
	contractData, err := os.ReadFile(filepath.Join(out, "portable", "references", "definitive-eval-contract.json"))
	if err != nil {
		t.Fatal(err)
	}
	var contract definitiveEvalContract
	if err := json.Unmarshal(contractData, &contract); err != nil || len(contract.OutcomeIDs) != 8 || len(contract.SurfaceIDs) != 14 || len(contract.MatrixCells) != 112 {
		t.Fatalf("8 Outcome x 14 Surface契約が生成されませんでした: %+v %v", contract, err)
	}
	for _, cell := range contract.MatrixCells {
		if cell.Status != "unassessed" || cell.CompletionEffect != "none" || len(cell.RequiredBindings) != 4 {
			t.Fatalf("未実証cellが完成扱いされています: %+v", cell)
		}
	}
	if contract.ReproducibleReplay["status"] != "not-run" || contract.ReproducibleReplay["independent_agent_forward_eval"] != "not-run" || contract.ReproducibleReplay["completion_effect"] != "none" || contract.ReproducibleReplay["distribution_effect"] != "none" {
		t.Fatalf("bounded replayと独立Forward Evalの境界がありません: %+v", contract.ReproducibleReplay)
	}
	dependencyData, err := os.ReadFile(filepath.Join(out, "portable", "references", "evidence-dependency-contract.json"))
	if err != nil {
		t.Fatal(err)
	}
	var dependency evidenceDependencyContract
	if err := json.Unmarshal(dependencyData, &dependency); err != nil || dependency.ContractState != "main-final" || dependency.CoreCommit != "072d7ca77981f51754e824d70c6d4ecd55ea67e5" || len(dependency.TriggerInputKinds) != 4 {
		t.Fatalf("Evidence Dependency共通契約が生成されませんでした: %+v %v", dependency, err)
	}
}

func TestValidatePackageRejectsMissingEvidenceDependencyContract(t *testing.T) {
	repository := repositoryRoot(t)
	atlas := filepath.Join(repository, "fixtures", "fixture-router-atlas")
	out := filepath.Join(t.TempDir(), "fixture-routing")
	if err := Generate(atlas, "fixture-routing", out); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(out, "portable", "references", "evidence-dependency-contract.json")); err != nil {
		t.Fatal(err)
	}
	if err := ValidatePackage(atlas, out); err == nil {
		t.Fatal("Evidence Dependency共通契約を削除したPackageが受理されました")
	}
}

func TestValidatePackageRejectsMissingDefinitiveEvalContract(t *testing.T) {
	repository := repositoryRoot(t)
	atlas := filepath.Join(repository, "fixtures", "fixture-router-atlas")
	out := filepath.Join(t.TempDir(), "fixture-routing")
	if err := Generate(atlas, "fixture-routing", out); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(out, "portable", "references", "definitive-eval-contract.json")); err != nil {
		t.Fatal(err)
	}
	if err := ValidatePackage(atlas, out); err == nil {
		t.Fatal("Definitive Eval共通契約を削除したPackageが受理されました")
	}
}

func TestGenerateNeverOverwrites(t *testing.T) {
	repository := repositoryRoot(t)
	out := filepath.Join(t.TempDir(), "existing")
	if err := os.Mkdir(out, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(out, "user-owned.txt")
	if err := os.WriteFile(marker, []byte("preserve"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Generate(filepath.Join(repository, "fixtures", "fixture-router-atlas"), "fixture-routing", out)
	if err == nil || !strings.Contains(err.Error(), "上書きしません") {
		t.Fatalf("既存出力先が拒否されませんでした: %v", err)
	}
	data, _ := os.ReadFile(marker)
	if string(data) != "preserve" {
		t.Fatal("既存Fileが変更されました")
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	current, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(current, "go.mod")); err == nil {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			t.Fatal("Repository rootが見つかりません")
		}
		current = parent
	}
}
