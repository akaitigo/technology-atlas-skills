package skills

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type releaseBindingDocument struct {
	SchemaVersion int    `json:"schema_version"`
	AtlasID       string `json:"atlas_id"`
	AtlasRelease  string `json:"atlas_release"`
	ReleaseBinding
}

func validatePackageBinding(packageRoot string, entry PackageEntry) (string, error) {
	path := filepath.Join(packageRoot, "release.binding.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("Release Bindingを読み込めません: %w", err)
	}
	var document releaseBindingDocument
	if err := json.Unmarshal(data, &document); err != nil {
		return "", fmt.Errorf("Release Bindingが不正です: %w", err)
	}
	if document.SchemaVersion != 1 || document.AtlasID != entry.AtlasID || document.AtlasRelease != entry.AtlasRelease {
		return "", fmt.Errorf("Release BindingがIndexの固定Atlas Releaseと一致しません")
	}
	if document.CertificateDigest != entry.Binding.CertificateDigest || document.AuthorityLockDigest != entry.Binding.AuthorityLockDigest || document.EvidenceSetDigest != entry.Binding.EvidenceSetDigest || document.SkillEvalDigest != entry.Binding.SkillEvalDigest {
		return "", fmt.Errorf("Release Bindingが署名済みIndexと一致しません")
	}
	for _, kind := range []string{"capability", "lab", "decision", "runbook", "evidence"} {
		indexData, err := os.ReadFile(filepath.Join(packageRoot, "portable", "references", kind+"-index.json"))
		if err != nil {
			return "", fmt.Errorf("%s Route Indexを読み込めません: %w", kind, err)
		}
		expected := entry.Binding.RouteIndexDigests[kind]
		if expected == "" || sha256Digest(indexData) != expected || document.RouteIndexDigests[kind] != expected {
			return "", fmt.Errorf("%s Route Index DigestがRelease Bindingと一致しません", kind)
		}
	}
	portable, err := os.ReadFile(filepath.Join(packageRoot, "portable", "references", "release-binding.json"))
	if err != nil || sha256Digest(portable) != sha256Digest(data) {
		return "", fmt.Errorf("Portable Release BindingがPackage Rootと一致しません")
	}
	return sha256Digest(data), nil
}

func validateInstalledBinding(targetDirectory string, entry PackageEntry, expectedDigest string) error {
	data, err := os.ReadFile(filepath.Join(targetDirectory, "references", "release-binding.json"))
	if err != nil {
		return fmt.Errorf("導入済みRelease Bindingを読み込めません: %w", err)
	}
	if sha256Digest(data) != expectedDigest {
		return fmt.Errorf("導入済みRelease Binding Digestが一致しません")
	}
	var document releaseBindingDocument
	if err := json.Unmarshal(data, &document); err != nil {
		return err
	}
	if document.AtlasID != entry.AtlasID || document.AtlasRelease != entry.AtlasRelease || document.CertificateDigest != entry.Binding.CertificateDigest || document.AuthorityLockDigest != entry.Binding.AuthorityLockDigest || document.EvidenceSetDigest != entry.Binding.EvidenceSetDigest || document.SkillEvalDigest != entry.Binding.SkillEvalDigest {
		return fmt.Errorf("導入済みRelease Bindingが署名済みIndexと一致しません")
	}
	return nil
}

func validateAdapterContract(packageRoot, target string, entry PackageEntry) error {
	data, err := os.ReadFile(filepath.Join(packageRoot, "adapters", target, "adapter.json"))
	if err != nil {
		return fmt.Errorf("Adapter Contractを読み込めません: %w", err)
	}
	expected := entry.Compatibility[target].ContractDigest
	if expected == "" || sha256Digest(data) != expected {
		return fmt.Errorf("Adapter Contract Digestが署名済みIndexと一致しません: %s", target)
	}
	return nil
}

func validateInstalledAdapterContract(targetDirectory, target string, entry PackageEntry) error {
	data, err := os.ReadFile(filepath.Join(targetDirectory, "adapter.json"))
	if err != nil {
		return fmt.Errorf("導入済みAdapter Contractを読み込めません: %w", err)
	}
	if sha256Digest(data) != entry.Compatibility[target].ContractDigest {
		return fmt.Errorf("導入済みAdapter Contract Digestが一致しません: %s", target)
	}
	return nil
}
