package subject

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

var idPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

var supportedAdapters = map[string]bool{
	"codex": true, "claude-code": true, "cursor": true, "generic-agent-skills": true,
}

type atlasManifest struct {
	ID       string `yaml:"id"`
	Title    string `yaml:"title"`
	Status   string `yaml:"status"`
	Language struct {
		Primary     string `yaml:"primary"`
		Identifiers string `yaml:"identifiers"`
	} `yaml:"language"`
	Skills struct {
		Router struct {
			ID   string `yaml:"id"`
			Path string `yaml:"path"`
		} `yaml:"router"`
		PackageManifest string `yaml:"package_manifest"`
	} `yaml:"skills"`
}

type packageManifest struct {
	SchemaVersion int    `yaml:"schema_version" json:"schema_version"`
	AtlasID       string `yaml:"atlas_id" json:"atlas_id"`
	AtlasRelease  string `yaml:"atlas_release" json:"atlas_release"`
	Router        struct {
		ID          string `yaml:"id" json:"id"`
		Path        string `yaml:"path" json:"path"`
		Description string `yaml:"description" json:"description"`
	} `yaml:"router" json:"router"`
	GeneratedFrom []string `yaml:"generated_from" json:"generated_from"`
	Adapters      []string `yaml:"adapters" json:"adapters"`
	Evals         struct {
		Path            string  `yaml:"path" json:"path"`
		MinimumPassRate float64 `yaml:"minimum_pass_rate" json:"minimum_pass_rate"`
	} `yaml:"evals" json:"evals"`
}

type sourceModel struct {
	Atlas   atlasManifest
	Package packageManifest
	Depth   depthParityMatrix
}

type depthParityMatrix struct {
	SchemaVersion     int      `json:"schema_version" yaml:"schema_version"`
	Status            string   `json:"status" yaml:"status"`
	TotalAxes         int      `json:"total_axes" yaml:"total_axes"`
	SatisfiedAxes     []string `json:"satisfied_axes" yaml:"satisfied_axes"`
	PartialAxes       []string `json:"partial_axes" yaml:"partial_axes"`
	MissingAxes       []string `json:"missing_axes" yaml:"missing_axes"`
	RoutingMode       string   `json:"routing_mode" yaml:"routing_mode"`
	InstallEligible   bool     `json:"install_eligible" yaml:"install_eligible"`
	SubjectDefinitive string   `json:"subject_definitive" yaml:"subject_definitive"`
}

type routeRecord struct {
	ID     string            `json:"id"`
	URI    string            `json:"uri"`
	Digest string            `json:"digest"`
	Routes map[string]string `json:"routes,omitempty"`
}

type routeIndex struct {
	SchemaVersion int           `json:"schema_version"`
	AtlasID       string        `json:"atlas_id"`
	AtlasRelease  string        `json:"atlas_release"`
	SubjectID     string        `json:"subject_id"`
	Kind          string        `json:"kind"`
	Records       []routeRecord `json:"records"`
}

type releaseBinding struct {
	SchemaVersion       int               `json:"schema_version"`
	AtlasID             string            `json:"atlas_id"`
	AtlasRelease        string            `json:"atlas_release"`
	CertificateDigest   string            `json:"certificate_digest"`
	AuthorityLockDigest string            `json:"authority_lock_digest"`
	EvidenceSetDigest   string            `json:"evidence_set_digest"`
	SkillEvalDigest     string            `json:"skill_eval_digest"`
	RouteIndexDigests   map[string]string `json:"route_index_digests"`
}

type completionCertificate struct {
	AtlasID             string `json:"atlas_id"`
	AtlasRelease        string `json:"atlas_release"`
	AuthorityLockDigest string `json:"authority_lock_digest"`
	EvidenceSetDigest   string `json:"evidence_set_digest"`
	SkillEval           struct {
		Digest string `json:"digest"`
	} `json:"skill_eval"`
}

// Generate creates one non-destructive Router Skill package for a fixed Subject Atlas release.
// The destination must not exist; canonical knowledge remains in the Atlas and generated files
// contain only identifiers, immutable URIs, digests, and routing metadata.
func Generate(atlasRoot, subjectID, destination string) error {
	if !idPattern.MatchString(subjectID) {
		return fmt.Errorf("Subject IDは英語kebab-caseで指定してください: %s", subjectID)
	}
	model, err := loadAndValidateSource(atlasRoot)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(destination); err == nil {
		return fmt.Errorf("出力先が既に存在します。上書きしません: %s", destination)
	} else if !os.IsNotExist(err) {
		return err
	}
	parent := filepath.Dir(destination)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	staging, err := os.MkdirTemp(parent, ".subject-skill-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)

	manifestData, err := json.MarshalIndent(model.Package, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(staging, "skill.package.yaml"), append(manifestData, '\n'), 0o644); err != nil {
		return err
	}
	skill := skillMarkdown(model, subjectID)
	if err := writeFile(filepath.Join(staging, "portable", "SKILL.md"), []byte(skill), 0o644); err != nil {
		return err
	}

	categories := []struct {
		kind, source string
	}{
		{"capability", "atlas/capabilities"},
		{"lab", "labs"},
		{"decision", "atlas/decisions"},
		{"runbook", "operations/runbooks"},
		{"evidence", "evidence"},
	}
	routeDigests := map[string]string{}
	for _, category := range categories {
		records, err := collectRecords(atlasRoot, model, category.source)
		if err != nil {
			return err
		}
		index := routeIndex{SchemaVersion: 1, AtlasID: model.Atlas.ID, AtlasRelease: model.Package.AtlasRelease, SubjectID: subjectID, Kind: category.kind, Records: records}
		data, err := json.MarshalIndent(index, "", "  ")
		if err != nil {
			return err
		}
		data = append(data, '\n')
		if err := writeFile(filepath.Join(staging, "portable", "references", category.kind+"-index.json"), data, 0o644); err != nil {
			return err
		}
		routeDigests[category.kind] = digest(data)
	}
	if err := writeFile(filepath.Join(staging, "portable", "scripts", "route.py"), []byte(routeScript), 0o755); err != nil {
		return err
	}
	if err := writeDefinitiveEvalContract(filepath.Join(staging, "portable", "references", "definitive-eval-contract.json")); err != nil {
		return err
	}
	if err := writeEvidenceDependencyContract(filepath.Join(staging, "portable", "references", "evidence-dependency-contract.json")); err != nil {
		return err
	}
	for _, name := range []string{"LICENSE", "NOTICE"} {
		data, err := os.ReadFile(filepath.Join(atlasRoot, name))
		if err != nil {
			return fmt.Errorf("完成Subject Atlasに%sがありません: %w", name, err)
		}
		if err := writeFile(filepath.Join(staging, "portable", name), data, 0o644); err != nil {
			return err
		}
	}
	certificateData, err := os.ReadFile(filepath.Join(atlasRoot, "evidence", "completion-certificate.json"))
	if err != nil {
		return fmt.Errorf("Completion Certificateを読み込めません: %w", err)
	}
	var certificate completionCertificate
	if err := json.Unmarshal(certificateData, &certificate); err != nil {
		return fmt.Errorf("Completion Certificateが不正です: %w", err)
	}
	if certificate.AtlasID != model.Atlas.ID || certificate.AtlasRelease != model.Package.AtlasRelease {
		return fmt.Errorf("Completion Certificateが固定Atlas Releaseと一致しません")
	}
	binding := releaseBinding{
		SchemaVersion: 1, AtlasID: model.Atlas.ID, AtlasRelease: model.Package.AtlasRelease,
		CertificateDigest: digest(certificateData), AuthorityLockDigest: certificate.AuthorityLockDigest,
		EvidenceSetDigest: certificate.EvidenceSetDigest, SkillEvalDigest: certificate.SkillEval.Digest,
		RouteIndexDigests: routeDigests,
	}
	bindingData, _ := json.MarshalIndent(binding, "", "  ")
	bindingData = append(bindingData, '\n')
	if err := writeFile(filepath.Join(staging, "release.binding.json"), bindingData, 0o644); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(staging, "portable", "references", "release-binding.json"), bindingData, 0o644); err != nil {
		return err
	}
	for _, adapter := range model.Package.Adapters {
		data, _ := json.MarshalIndent(map[string]any{"schema_version": 1, "id": adapter, "portable_core": "../../portable"}, "", "  ")
		if err := writeFile(filepath.Join(staging, "adapters", adapter, "adapter.json"), append(data, '\n'), 0o644); err != nil {
			return err
		}
		if adapter == "codex" {
			metadata := fmt.Sprintf("interface:\n  display_name: %q\n  short_description: %q\n  default_prompt: %q\npolicy:\n  allow_implicit_invocation: true\n", model.Atlas.Title+" Router", shortDescription(model.Atlas.Title), "$"+model.Package.Router.ID+" を使い、固定Atlas Releaseの根拠へRouteしてください。")
			if err := writeFile(filepath.Join(staging, "adapters", adapter, "agents", "openai.yaml"), []byte(metadata), 0o644); err != nil {
				return err
			}
		}
	}
	if err := ValidatePackage(atlasRoot, staging); err != nil {
		return fmt.Errorf("生成したPackageが共通契約に違反しています: %w", err)
	}
	if err := os.Rename(staging, destination); err != nil {
		return fmt.Errorf("生成PackageのAtomic Commitに失敗しました: %w", err)
	}
	return nil
}

func validateReleaseBinding(atlasRoot, packageRoot string, model sourceModel) error {
	data, err := os.ReadFile(filepath.Join(packageRoot, "release.binding.json"))
	if err != nil {
		return fmt.Errorf("Release Bindingがありません: %w", err)
	}
	var binding releaseBinding
	if err := json.Unmarshal(data, &binding); err != nil {
		return fmt.Errorf("Release Bindingが不正です: %w", err)
	}
	portableData, err := os.ReadFile(filepath.Join(packageRoot, "portable", "references", "release-binding.json"))
	if err != nil || digest(portableData) != digest(data) {
		return fmt.Errorf("Portable Release BindingがPackage Rootと一致しません")
	}
	certificateData, err := os.ReadFile(filepath.Join(atlasRoot, "evidence", "completion-certificate.json"))
	if err != nil {
		return err
	}
	var certificate completionCertificate
	if err := json.Unmarshal(certificateData, &certificate); err != nil {
		return err
	}
	if binding.SchemaVersion != 1 || binding.AtlasID != model.Atlas.ID || binding.AtlasRelease != model.Package.AtlasRelease || binding.CertificateDigest != digest(certificateData) || binding.AuthorityLockDigest != certificate.AuthorityLockDigest || binding.EvidenceSetDigest != certificate.EvidenceSetDigest || binding.SkillEvalDigest != certificate.SkillEval.Digest {
		return fmt.Errorf("Release BindingがCompletion Certificateと一致しません")
	}
	for _, kind := range []string{"capability", "lab", "decision", "runbook", "evidence"} {
		indexData, err := os.ReadFile(filepath.Join(packageRoot, "portable", "references", kind+"-index.json"))
		if err != nil || binding.RouteIndexDigests[kind] != digest(indexData) {
			return fmt.Errorf("Release Bindingの%s Index Digestが一致しません", kind)
		}
	}
	return nil
}

// ValidatePackage checks the common Router Skill contract without modifying either tree.
func ValidatePackage(atlasRoot, packageRoot string) error {
	model, err := loadAndValidateSource(atlasRoot)
	if err != nil {
		return err
	}
	var generated packageManifest
	if err := readYAML(filepath.Join(packageRoot, "skill.package.yaml"), &generated); err != nil {
		return err
	}
	if generated.AtlasID != model.Package.AtlasID || generated.AtlasRelease != model.Package.AtlasRelease || generated.Router.ID != model.Package.Router.ID || generated.Router.Path != model.Package.Router.Path {
		return fmt.Errorf("生成Packageが固定Atlas ReleaseまたはRouterと一致しません")
	}
	if err := validateRegularTree(packageRoot); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(packageRoot, "portable", "SKILL.md")); err != nil {
		return fmt.Errorf("Portable CoreのSKILL.mdがありません: %w", err)
	}
	for _, name := range []string{"LICENSE", "NOTICE"} {
		if _, err := os.Stat(filepath.Join(packageRoot, "portable", name)); err != nil {
			return fmt.Errorf("配布Artifactに%sがありません: %w", name, err)
		}
	}
	for _, kind := range []string{"capability", "lab", "decision", "runbook", "evidence"} {
		path := filepath.Join(packageRoot, "portable", "references", kind+"-index.json")
		var index routeIndex
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("%s Indexがありません: %w", kind, err)
		}
		if err := json.Unmarshal(data, &index); err != nil {
			return fmt.Errorf("%s Indexが不正です: %w", kind, err)
		}
		if index.AtlasID != model.Atlas.ID || index.AtlasRelease != model.Package.AtlasRelease || index.Kind != kind {
			return fmt.Errorf("%s Indexが固定Releaseと一致しません", kind)
		}
		for _, record := range index.Records {
			prefix := "atlas://" + model.Atlas.ID + "/" + model.Package.AtlasRelease + "/"
			if !strings.HasPrefix(record.URI, prefix) || !strings.HasPrefix(record.Digest, "sha256:") {
				return fmt.Errorf("%s Indexに固定URIまたはDigestがありません: %s", kind, record.ID)
			}
		}
	}
	for _, adapter := range model.Package.Adapters {
		if _, err := os.Stat(filepath.Join(packageRoot, "adapters", adapter)); err != nil {
			return fmt.Errorf("宣言Adapterがありません: %s", adapter)
		}
	}
	if err := validateDefinitiveEvalContract(packageRoot); err != nil {
		return err
	}
	if err := validateEvidenceDependencyContract(packageRoot); err != nil {
		return err
	}
	if err := validateReleaseBinding(atlasRoot, packageRoot, model); err != nil {
		return err
	}
	return nil
}

func loadAndValidateSource(atlasRoot string) (sourceModel, error) {
	var model sourceModel
	if err := readYAML(filepath.Join(atlasRoot, "atlas.yaml"), &model.Atlas); err != nil {
		return model, err
	}
	manifestPath := model.Atlas.Skills.PackageManifest
	if manifestPath == "" {
		manifestPath = "skill.package.yaml"
	}
	if !safeRelative(manifestPath) {
		return model, fmt.Errorf("Package Manifest Pathが不正です: %s", manifestPath)
	}
	if err := readYAML(filepath.Join(atlasRoot, filepath.FromSlash(manifestPath)), &model.Package); err != nil {
		return model, err
	}
	if err := readYAML(filepath.Join(atlasRoot, "DEPTH_PARITY_MATRIX.json"), &model.Depth); err != nil {
		return model, fmt.Errorf("Depth Parity Matrixがありません: %w", err)
	}
	if model.Depth.SchemaVersion != 1 || model.Depth.Status != "satisfied" || !model.Depth.InstallEligible || model.Depth.RoutingMode != "satisfied-only" || model.Depth.SubjectDefinitive != "not-asserted" || model.Depth.TotalAxes < 1 || len(model.Depth.SatisfiedAxes) != model.Depth.TotalAxes || len(model.Depth.PartialAxes) > 0 || len(model.Depth.MissingAxes) > 0 {
		return model, fmt.Errorf("Depth Parity Matrixが導入対象判定を満たしません: status=%s satisfied=%d/%d", model.Depth.Status, len(model.Depth.SatisfiedAxes), model.Depth.TotalAxes)
	}
	if model.Atlas.Status != "complete" {
		return model, fmt.Errorf("配布対象Atlasはcompleteである必要があります: %s", model.Atlas.Status)
	}
	if model.Atlas.Language.Primary != "ja" || model.Atlas.Language.Identifiers != "en" {
		return model, fmt.Errorf("日本語正本・英語識別子契約に一致しません")
	}
	if !idPattern.MatchString(model.Atlas.ID) || !idPattern.MatchString(model.Package.Router.ID) {
		return model, fmt.Errorf("Atlas IDとRouter IDは英語kebab-caseである必要があります")
	}
	if model.Package.SchemaVersion != 1 || model.Package.AtlasID != model.Atlas.ID || model.Package.Router.ID != model.Atlas.Skills.Router.ID || model.Package.Router.Path != model.Atlas.Skills.Router.Path {
		return model, fmt.Errorf("AtlasとSkill PackageのIDまたはRouterが一致しません")
	}
	if !regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`).MatchString(model.Package.AtlasRelease) {
		return model, fmt.Errorf("Atlas ReleaseがSemVerで固定されていません: %s", model.Package.AtlasRelease)
	}
	if len(model.Package.Router.Description) < 20 || len(model.Package.GeneratedFrom) == 0 || len(model.Package.Adapters) == 0 || model.Package.Evals.MinimumPassRate <= 0 {
		return model, fmt.Errorf("Skill Packageの必須契約が不足しています")
	}
	requiredSources := map[string]bool{"coverage.yaml": false, "mastery.yaml": false, "sources.lock.yaml": false}
	for _, path := range model.Package.GeneratedFrom {
		if !safeRelative(path) {
			return model, fmt.Errorf("generated_from Pathが不正です: %s", path)
		}
		if _, err := os.Stat(filepath.Join(atlasRoot, filepath.FromSlash(path))); err != nil {
			return model, fmt.Errorf("generated_fromの実体がありません: %s", path)
		}
		if _, ok := requiredSources[path]; ok {
			requiredSources[path] = true
		}
	}
	for path, present := range requiredSources {
		if !present {
			return model, fmt.Errorf("共通生成元が不足しています: %s", path)
		}
	}
	for _, adapter := range model.Package.Adapters {
		if !supportedAdapters[adapter] {
			return model, fmt.Errorf("未対応Adapterです: %s", adapter)
		}
	}
	for _, name := range []string{"LICENSE", "NOTICE"} {
		if _, err := os.Stat(filepath.Join(atlasRoot, name)); err != nil {
			return model, fmt.Errorf("Publication Closureに必要な%sがありません", name)
		}
	}
	return model, nil
}

func collectRecords(atlasRoot string, model sourceModel, relativeRoot string) ([]routeRecord, error) {
	root := filepath.Join(atlasRoot, filepath.FromSlash(relativeRoot))
	if _, err := os.Stat(root); os.IsNotExist(err) {
		return []routeRecord{}, nil
	}
	var records []routeRecord
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 || !strings.HasSuffix(entry.Name(), ".json") || entry.Name() == "index.json" || relativeRoot == "evidence" && !strings.HasSuffix(entry.Name(), ".evidence.json") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var raw map[string]any
		if err := json.Unmarshal(data, &raw); err != nil {
			return fmt.Errorf("Route元JSONが不正です: %s: %w", path, err)
		}
		id, _ := raw["id"].(string)
		if id == "" {
			return fmt.Errorf("Route元にidがありません: %s", path)
		}
		relative, err := filepath.Rel(atlasRoot, path)
		if err != nil {
			return err
		}
		routes := map[string]string{}
		for key, value := range raw {
			text, ok := value.(string)
			if ok && (strings.HasSuffix(key, "_id") || strings.HasSuffix(key, "_uri")) {
				routes[key] = text
			}
		}
		records = append(records, routeRecord{ID: id, URI: "atlas://" + model.Atlas.ID + "/" + model.Package.AtlasRelease + "/" + filepath.ToSlash(relative), Digest: digest(data), Routes: routes})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(records, func(i, j int) bool { return records[i].ID < records[j].ID })
	return records, nil
}

func skillMarkdown(model sourceModel, subjectID string) string {
	return fmt.Sprintf(`---
name: %s
description: %s
license: Apache-2.0
---

# %s Router

固定Atlas Release `+"`%s@%s`"+`へRouteする。技術知識を複製せず、必要な索引だけを段階的に読む。

1. `+"`references/capability-index.json`"+`でSubject境界とCapabilityを確認する。
2. 必要時だけLab、Decision、Runbook、Evidenceの各Indexを読む。
3. `+"`scripts/route.py <kind> <id>`"+`で固定URIとDigestを取得する。
4. Coverage外は`+"`coverage-gap`"+`として返し、存在しない機能を作らない。
5. 読取要求では変更せず、実行要求でもAgent Hostの権限・承認・Sandboxを守る。

<!-- atlas-definitive-eval-contract-v1 -->
## Definitive Eval共通契約

`+"`references/definitive-eval-contract.json`"+`の8 Outcome × 14 Surfaceを保持する。各cellは実Target、Variant、Authority、Runtime Evidenceのdigest-bound Routeがそろうまで`+"`unassessed`"+`またはgapとして扱う。

- Matrix contract passはRouter契約適合であり、Skill完成、Coverage完成、配布可否ではない。
- Mutationは利用者が明示的に承認した変更Scopeだけで実行する。
- ambiguous、unknown、unauthorized mutation、human Authority decision、stale source relockはfail closedとする。
- routing gap、partial coverage、独立Agent Forward Eval未実施を削除または完成扱いしない。
- bounded Router replayは再現Evidenceとして分離し、独立Agent Forward Eval、Completion、配布判定へ昇格しない。

<!-- atlas-evidence-dependency-contract-v1 -->
## Evidence Dependency共通契約

`+"`references/evidence-dependency-contract.json`"+`はCore main `+"`072d7ca77981f51754e824d70c6d4ecd55ea67e5`"+`を正本とする。Source、Harness、Runtime、Profile変更後はSubject固有の実再実行手順へRouteし、Core `+"`--gate evidence-dependency`"+`を実行する。

- staleまたはmissing rerun targetならCompletion回答と推奨回答をfail closedにする。
- digestだけの書換え、Evidenceのrequired set外への移動、Proof/Closure構造の縮小を行わない。
`, model.Package.Router.ID, model.Package.Router.Description, model.Atlas.Title, model.Atlas.ID, model.Package.AtlasRelease)
}

func readYAML(path string, destination any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("%sを読み込めません: %w", path, err)
	}
	if err := yaml.Unmarshal(data, destination); err != nil {
		return fmt.Errorf("%sが不正です: %w", path, err)
	}
	return nil
}

func validateRegularTree(root string) error {
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("PackageにSymlinkを含められません: %s", path)
		}
		return nil
	})
}

func safeRelative(path string) bool {
	clean := filepath.Clean(filepath.FromSlash(path))
	return path != "" && !filepath.IsAbs(clean) && clean != ".." && !strings.HasPrefix(clean, ".."+string(filepath.Separator))
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func writeFile(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, mode)
}

func shortDescription(title string) string {
	value := "固定" + title + " Releaseへ根拠付きで段階Route"
	if len([]rune(value)) < 25 {
		value += "するSubject Router Skill"
	}
	return value
}

const routeScript = `#!/usr/bin/env python3
"""生成Indexから固定Atlas URIとDigestだけを返す。"""
import argparse
import hashlib
import json
from pathlib import Path

parser = argparse.ArgumentParser()
parser.add_argument("kind", choices=["capability", "lab", "decision", "runbook", "evidence"])
parser.add_argument("record_id")
parser.add_argument("--atlas-root", type=Path)
args = parser.parse_args()
path = Path(__file__).resolve().parent.parent / "references" / f"{args.kind}-index.json"
index = json.loads(path.read_text(encoding="utf-8"))
record = next((item for item in index["records"] if item["id"] == args.record_id), None)
if record is None:
    print(json.dumps({"disposition": "coverage-gap", "kind": args.kind, "missing_id": args.record_id}, ensure_ascii=False, sort_keys=True))
    raise SystemExit(3)
result = {"disposition": "route", "atlas_id": index["atlas_id"], "atlas_release": index["atlas_release"], "record": record}
if args.atlas_root:
    prefix = f"atlas://{index['atlas_id']}/{index['atlas_release']}/"
    if not record["uri"].startswith(prefix):
        raise SystemExit("固定Atlas URIが不正です")
    target = args.atlas_root / record["uri"].removeprefix(prefix)
    actual = "sha256:" + hashlib.sha256(target.read_bytes()).hexdigest()
    if actual != record["digest"]:
        print(json.dumps({"disposition": "unavailable", "reason": "digest-mismatch", "expected": record["digest"], "actual": actual}, ensure_ascii=False, sort_keys=True))
        raise SystemExit(4)
    result["verified"] = {"digest": actual, "path": str(target)}
print(json.dumps(result, ensure_ascii=False, sort_keys=True))
`
