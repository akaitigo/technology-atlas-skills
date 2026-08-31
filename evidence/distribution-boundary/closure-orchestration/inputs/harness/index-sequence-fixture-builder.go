package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/akaitigo/technology-atlas-skills/internal/skills"
)

func main() {
	source := flag.String("source", "", "source Package Index")
	output := flag.String("output", "", "output downgraded Package Index")
	sequence := flag.Int("sequence", 0, "downgraded sequence")
	flag.Parse()
	if *source == "" || *output == "" || *sequence < 1 {
		fmt.Fprintln(os.Stderr, "--source、--output、正の--sequenceが必要です")
		os.Exit(2)
	}
	data, err := os.ReadFile(*source)
	if err != nil {
		fatal(err)
	}
	var index skills.PackageIndex
	if err := json.Unmarshal(data, &index); err != nil {
		fatal(err)
	}
	if *sequence >= index.Sequence {
		fatal(fmt.Errorf("fixture sequenceはsourceより小さくなければなりません: source=%d requested=%d", index.Sequence, *sequence))
	}
	index.Sequence = *sequence
	indexData, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		fatal(err)
	}
	indexData = append(indexData, '\n')
	seed := sha256.Sum256([]byte("technology-atlas-skills deterministic fixture key v1; never trust for production"))
	privateKey := ed25519.NewKeyFromSeed(seed[:])
	signature := skills.DetachedSignature{
		KeyID: "fixture-release-key-v1", Algorithm: "ed25519",
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(privateKey, indexData)),
	}
	signatureData, err := json.MarshalIndent(signature, "", "  ")
	if err != nil {
		fatal(err)
	}
	signatureData = append(signatureData, '\n')
	if err := os.WriteFile(*output, indexData, 0o644); err != nil {
		fatal(err)
	}
	if err := os.WriteFile(*output+".sig", signatureData, 0o644); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "fixture生成失敗:", err)
	os.Exit(1)
}
