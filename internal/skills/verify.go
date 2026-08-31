package skills

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var sha256Pattern = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)

func loadTrustStore(path string) (TrustStore, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return TrustStore{}, fmt.Errorf("Trust Storeを読み込めません: %w", err)
	}
	var store TrustStore
	if err := json.Unmarshal(data, &store); err != nil {
		return TrustStore{}, fmt.Errorf("Trust Storeが不正です: %w", err)
	}
	if store.SchemaVersion != 1 || len(store.Keys) == 0 {
		return TrustStore{}, fmt.Errorf("Trust Storeのschema_versionまたはkeysが不正です")
	}
	return store, nil
}

func trustedPublicKey(store TrustStore, id string) (ed25519.PublicKey, error) {
	for _, key := range store.Keys {
		if key.ID != id {
			continue
		}
		if key.Algorithm != "ed25519" {
			return nil, fmt.Errorf("未対応の署名Algorithmです: %s", key.Algorithm)
		}
		notBefore, beforeErr := time.Parse(time.RFC3339, key.NotBefore)
		notAfter, afterErr := time.Parse(time.RFC3339, key.NotAfter)
		now := time.Now().UTC()
		if key.Revoked || key.Purpose == "" || beforeErr != nil || afterErr != nil || now.Before(notBefore) || !now.Before(notAfter) {
			return nil, fmt.Errorf("署名鍵%sは失効、期限外、または用途不明です", id)
		}
		raw, err := base64.StdEncoding.DecodeString(key.PublicKey)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("公開鍵%sが不正です", id)
		}
		return ed25519.PublicKey(raw), nil
	}
	return nil, fmt.Errorf("署名鍵がTrust Storeにありません: %s", id)
}

func verifySignature(store TrustStore, keyID, encodedSignature string, message []byte) error {
	publicKey, err := trustedPublicKey(store, keyID)
	if err != nil {
		return err
	}
	signature, err := base64.StdEncoding.DecodeString(encodedSignature)
	if err != nil || len(signature) != ed25519.SignatureSize {
		return fmt.Errorf("署名形式が不正です")
	}
	if !ed25519.Verify(publicKey, message, signature) {
		return fmt.Errorf("署名検証に失敗しました: key_id=%s", keyID)
	}
	return nil
}

func sha256Digest(data []byte) string {
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func LoadVerifiedIndex(path, trustStorePath string) (PackageIndex, error) {
	store, err := loadTrustStore(trustStorePath)
	if err != nil {
		return PackageIndex{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return PackageIndex{}, fmt.Errorf("Package Indexを読み込めません: %w", err)
	}
	sigData, err := os.ReadFile(path + ".sig")
	if err != nil {
		return PackageIndex{}, fmt.Errorf("Package Index署名を読み込めません: %w", err)
	}
	var signature DetachedSignature
	if err := json.Unmarshal(sigData, &signature); err != nil {
		return PackageIndex{}, fmt.Errorf("Package Index署名が不正です: %w", err)
	}
	if signature.Algorithm != "ed25519" {
		return PackageIndex{}, fmt.Errorf("Package Index署名Algorithmが不正です")
	}
	if err := verifySignature(store, signature.KeyID, signature.Signature, data); err != nil {
		return PackageIndex{}, fmt.Errorf("Package Indexの%w", err)
	}
	var index PackageIndex
	if err := json.Unmarshal(data, &index); err != nil {
		return PackageIndex{}, fmt.Errorf("Package Indexが不正です: %w", err)
	}
	if index.SchemaVersion < 1 || index.SchemaVersion > 13 || index.Sequence < 1 {
		return PackageIndex{}, fmt.Errorf("未対応のPackage Index schema_versionです: %d", index.SchemaVersion)
	}
	expiresAt, err := time.Parse(time.RFC3339, index.ExpiresAt)
	if err != nil || !time.Now().UTC().Before(expiresAt) {
		return PackageIndex{}, fmt.Errorf("Package Indexが期限切れまたはexpires_at不正です: %s", index.ExpiresAt)
	}
	seen := map[string]bool{}
	routers := map[string]string{}
	if index.SchemaVersion >= 11 && (index.SubjectDenominator == nil || index.SubjectDenominator.Path != "contracts/subject-distribution-denominator.v1.json" || !sha256Pattern.MatchString(index.SubjectDenominator.Digest)) {
		return PackageIndex{}, fmt.Errorf("Subject denominator bindingがありません")
	}
	for position := range index.Subjects {
		entry := &index.Subjects[position]
		if index.SchemaVersion < 3 {
			return PackageIndex{}, fmt.Errorf("schema_version %dにsubjectsは宣言できません", index.SchemaVersion)
		}
		if err := validateID(entry.Subject); err != nil || validateID(entry.AtlasID) != nil || entry.Source == "" || entry.DepthParity.Validate() != nil {
			return PackageIndex{}, fmt.Errorf("Subject候補%sのDepth Parityまたは識別子が不正です", entry.Subject)
		}
		if index.SchemaVersion >= 11 {
			if err := validateID(entry.RouterID); err != nil {
				return PackageIndex{}, fmt.Errorf("Subject候補%sのrouter_idが不正です", entry.Subject)
			}
			switch entry.SourceStatus {
			case "fixed-digest-bound":
				separator := strings.LastIndex(entry.Source, "@")
				if entry.DepthParity.ReferenceStatus != "bound" || separator < 1 || !commitPattern.MatchString(entry.Source[separator+1:]) {
					return PackageIndex{}, fmt.Errorf("Subject候補%sのSource commit bindingが不正です", entry.Subject)
				}
			case "release-unbound-fail-closed":
				if entry.DepthParity.ReferenceStatus != "missing-fail-closed" || strings.Contains(entry.Source, "@") {
					return PackageIndex{}, fmt.Errorf("Subject候補%sの未束縛Source境界が不正です", entry.Subject)
				}
			default:
				return PackageIndex{}, fmt.Errorf("Subject候補%sのsource_statusが不正です", entry.Subject)
			}
			if owner, ok := routers[entry.RouterID]; ok && owner != entry.Subject {
				return PackageIndex{}, fmt.Errorf("Router IDが複数Subject候補へ割り当てられています: %s", entry.RouterID)
			}
			routers[entry.RouterID] = entry.Subject
		}
		if entry.DepthParity.InstallEligible {
			return PackageIndex{}, fmt.Errorf("Artifactを持たないSubject候補は導入対象にできません: %s", entry.Subject)
		}
		if entry.AuthorityReview != nil {
			if index.SchemaVersion < 4 {
				return PackageIndex{}, fmt.Errorf("schema_version %dにAuthority Reviewは宣言できません", index.SchemaVersion)
			}
			if err := entry.AuthorityReview.Validate(); err != nil {
				return PackageIndex{}, fmt.Errorf("Subject候補%sのAuthority Reviewが不正です: %w", entry.Subject, err)
			}
		}
		if index.SchemaVersion < 5 {
			if entry.DefinitiveEval != nil {
				return PackageIndex{}, fmt.Errorf("schema_version %dにDefinitive Evalは宣言できません", index.SchemaVersion)
			}
		} else if entry.DefinitiveEval == nil || entry.DefinitiveEval.Validate() != nil {
			return PackageIndex{}, fmt.Errorf("Subject候補%sのDefinitive Evalが不正です", entry.Subject)
		}
		if index.SchemaVersion >= 7 && entry.DefinitiveEval.ReproducibleReplay == nil {
			return PackageIndex{}, fmt.Errorf("Subject候補%sのbounded replay Profileがありません", entry.Subject)
		}
		if index.SchemaVersion < 6 {
			if entry.EvidenceDependency != nil {
				return PackageIndex{}, fmt.Errorf("schema_version %dにEvidence Dependencyは宣言できません", index.SchemaVersion)
			}
		} else if entry.EvidenceDependency == nil || entry.EvidenceDependency.Validate(entry.Subject, entry.AtlasID) != nil {
			return PackageIndex{}, fmt.Errorf("Subject候補%sのEvidence Dependencyが不正です", entry.Subject)
		}
		if index.SchemaVersion >= 10 && (entry.CoreDefinitive == nil || entry.CoreDefinitive.Validate() != nil) {
			return PackageIndex{}, fmt.Errorf("Subject候補%sのCore Definitive v2契約が不正です", entry.Subject)
		}
		for _, adapter := range entry.Adapters {
			if !supportedAdapters[adapter] {
				return PackageIndex{}, fmt.Errorf("Subject候補%sのAdapterが不正です: %s", entry.Subject, adapter)
			}
		}
	}
	for position := range index.Packages {
		entry := &index.Packages[position]
		if index.SchemaVersion == 1 {
			entry.Completion = legacyIndexCompletion()
			entry.DepthParity = legacyUnknownDepthParity()
			for adapter, compatibility := range entry.Compatibility {
				compatibility.DefinitiveHandling = definitiveHandlingWarn
				entry.Compatibility[adapter] = compatibility
			}
		} else if err := entry.Completion.Validate(true); err != nil {
			return PackageIndex{}, fmt.Errorf("Package %s@%sのCompletion意味論が不正です: %w", entry.Subject, entry.Version, err)
		}
		if index.SchemaVersion == 2 {
			entry.DepthParity = legacyUnknownDepthParity()
		}
		if index.SchemaVersion >= 3 {
			if err := entry.DepthParity.Validate(); err != nil {
				return PackageIndex{}, fmt.Errorf("Package %s@%sのDepth Parityが不正です: %w", entry.Subject, entry.Version, err)
			}
		}
		if entry.AuthorityReview != nil {
			if index.SchemaVersion < 4 {
				return PackageIndex{}, fmt.Errorf("schema_version %dにAuthority Reviewは宣言できません", index.SchemaVersion)
			}
			if err := entry.AuthorityReview.Validate(); err != nil {
				return PackageIndex{}, fmt.Errorf("Package %s@%sのAuthority Reviewが不正です: %w", entry.Subject, entry.Version, err)
			}
		}
		if index.SchemaVersion < 5 {
			if entry.DefinitiveEval != nil {
				return PackageIndex{}, fmt.Errorf("schema_version %dにDefinitive Evalは宣言できません", index.SchemaVersion)
			}
		} else if entry.DefinitiveEval == nil || entry.DefinitiveEval.Validate() != nil {
			return PackageIndex{}, fmt.Errorf("Package %s@%sのDefinitive Evalが不正です", entry.Subject, entry.Version)
		}
		if index.SchemaVersion >= 7 && entry.DefinitiveEval.ReproducibleReplay == nil {
			return PackageIndex{}, fmt.Errorf("Package %s@%sのbounded replay Profileがありません", entry.Subject, entry.Version)
		}
		if index.SchemaVersion < 6 {
			if entry.EvidenceDependency != nil {
				return PackageIndex{}, fmt.Errorf("schema_version %dにEvidence Dependencyは宣言できません", index.SchemaVersion)
			}
		} else if entry.EvidenceDependency == nil || entry.EvidenceDependency.Validate(entry.Subject, entry.AtlasID) != nil {
			return PackageIndex{}, fmt.Errorf("Package %s@%sのEvidence Dependencyが不正です", entry.Subject, entry.Version)
		}
		if index.SchemaVersion >= 10 && (entry.CoreDefinitive == nil || entry.CoreDefinitive.Validate() != nil) {
			return PackageIndex{}, fmt.Errorf("Package %s@%sのCore Definitive v2契約が不正です", entry.Subject, entry.Version)
		}
		key := entry.Subject + "@" + entry.Version
		if seen[key] {
			return PackageIndex{}, fmt.Errorf("Package Indexに重複があります: %s", key)
		}
		seen[key] = true
		if err := validateID(entry.Subject); err != nil {
			return PackageIndex{}, fmt.Errorf("subjectが不正です: %w", err)
		}
		if err := validateID(entry.AtlasID); err != nil || !semverPattern.MatchString(entry.AtlasRelease) || !semverPattern.MatchString(entry.Version) || entry.Source == "" {
			return PackageIndex{}, fmt.Errorf("Package %sのAtlas/Version/Sourceが不正です", key)
		}
		if err := validateID(entry.RouterID); err != nil {
			return PackageIndex{}, fmt.Errorf("router_idが不正です: %w", err)
		}
		if owner, ok := routers[entry.RouterID]; ok && owner != entry.Subject {
			return PackageIndex{}, fmt.Errorf("Router IDが複数Subjectへ割り当てられています: %s", entry.RouterID)
		}
		routers[entry.RouterID] = entry.Subject
		seenAdapters := map[string]bool{}
		for _, adapter := range entry.Adapters {
			if seenAdapters[adapter] || !supportedAdapters[adapter] {
				return PackageIndex{}, fmt.Errorf("Package %sのAdapterが重複または不正です: %s", key, adapter)
			}
			seenAdapters[adapter] = true
			compatibility, ok := entry.Compatibility[adapter]
			if !ok || compatibility.Runtime == "" || !sha256Pattern.MatchString(compatibility.EvidenceDigest) || !sha256Pattern.MatchString(compatibility.ContractDigest) || compatibility.EvidenceDigest != entry.Binding.SkillEvalDigest || compatibility.SupportLevel != "native" && compatibility.SupportLevel != "conditional" || compatibility.DefinitiveHandling != definitiveHandlingWarn || index.SchemaVersion >= 6 && compatibility.EvidenceDependencyHandling != "fail-closed-and-route-actual-rerun" || index.SchemaVersion >= 7 && compatibility.BoundedReplayHandling != "separate-from-independent-forward-eval-and-completion" || index.SchemaVersion >= 8 && compatibility.IndependentForwardHandling != "scope-and-evidence-without-completion-promotion" {
				return PackageIndex{}, fmt.Errorf("Package %sの%s Compatibility Evidenceが不正です", key, adapter)
			}
		}
		if entry.Artifact.Digest == "" || entry.Artifact.Signature == "" || entry.Artifact.KeyID == "" {
			return PackageIndex{}, fmt.Errorf("Package %sのSupply Chain情報が不足しています", key)
		}
		for label, value := range map[string]string{
			"certificate": entry.Binding.CertificateDigest, "authority": entry.Binding.AuthorityLockDigest,
			"evidence": entry.Binding.EvidenceSetDigest, "skill-eval": entry.Binding.SkillEvalDigest,
		} {
			if !sha256Pattern.MatchString(value) {
				return PackageIndex{}, fmt.Errorf("Package %sの%s Binding Digestが不正です", key, label)
			}
		}
		for _, kind := range []string{"capability", "lab", "decision", "runbook", "evidence"} {
			if !sha256Pattern.MatchString(entry.Binding.RouteIndexDigests[kind]) {
				return PackageIndex{}, fmt.Errorf("Package %sの%s Route Index Digestが不正です", key, kind)
			}
		}
	}
	return index, nil
}

func verifyArtifact(path string, entry PackageEntry, trustStorePath string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("Artifactを読み込めません: %w", err)
	}
	if entry.Artifact.SizeBytes > 0 && int64(len(data)) != entry.Artifact.SizeBytes {
		return nil, fmt.Errorf("Artifact sizeが一致しません: expected=%d actual=%d", entry.Artifact.SizeBytes, len(data))
	}
	digest := sha256Digest(data)
	if digest != entry.Artifact.Digest {
		return nil, fmt.Errorf("Artifact Digestが一致しません: expected=%s actual=%s", entry.Artifact.Digest, digest)
	}
	store, err := loadTrustStore(trustStorePath)
	if err != nil {
		return nil, err
	}
	if err := verifySignature(store, entry.Artifact.KeyID, entry.Artifact.Signature, []byte(digest)); err != nil {
		return nil, fmt.Errorf("Artifactの%w", err)
	}
	return data, nil
}

func resolveSibling(base, candidate string) (string, error) {
	if filepath.IsAbs(candidate) {
		return filepath.Clean(candidate), nil
	}
	clean := filepath.Clean(candidate)
	if clean == "." || clean == ".." || len(clean) >= 3 && clean[:3] == "../" {
		return "", fmt.Errorf("Index外を参照するArtifact Pathです: %s", candidate)
	}
	return filepath.Join(filepath.Dir(base), clean), nil
}
