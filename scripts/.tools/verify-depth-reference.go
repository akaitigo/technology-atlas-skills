package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"

	"gopkg.in/yaml.v3"
)

type referenceSet struct {
	References []reference `json:"references"`
}

type reference struct {
	Subject       string   `json:"subject"`
	Status        string   `json:"status"`
	TotalAxes     int      `json:"total_axes"`
	SatisfiedAxes []string `json:"satisfied_axes"`
	PartialAxes   []string `json:"partial_axes"`
	MissingAxes   []string `json:"missing_axes"`
}

type depthSnapshot struct {
	Status string `yaml:"status"`
	Axes   []struct {
		ID     string `yaml:"id"`
		Status string `yaml:"status"`
	} `yaml:"axes"`
}

func main() {
	lockPath := flag.String("lock", "", "Depth reference lock JSON")
	snapshotPath := flag.String("snapshot", "", "Depth snapshot JSON or YAML")
	subject := flag.String("subject", "", "Subject identifier")
	flag.Parse()
	if *lockPath == "" || *snapshotPath == "" || *subject == "" {
		fail("--lock、--snapshot、--subjectは必須です")
	}
	lockData, err := os.ReadFile(*lockPath)
	if err != nil {
		fail("lockを読めません: %v", err)
	}
	var lock referenceSet
	if err := json.Unmarshal(lockData, &lock); err != nil {
		fail("lock JSONが不正です: %v", err)
	}
	var expected *reference
	for position := range lock.References {
		if lock.References[position].Subject == *subject {
			expected = &lock.References[position]
			break
		}
	}
	if expected == nil {
		fail("Subjectがlockにありません: %s", *subject)
	}
	snapshotData, err := os.ReadFile(*snapshotPath)
	if err != nil {
		fail("snapshotを読めません: %v", err)
	}
	var snapshot depthSnapshot
	if err := yaml.Unmarshal(snapshotData, &snapshot); err != nil {
		fail("snapshot JSON/YAMLが不正です: %v", err)
	}
	actual := map[string][]string{"satisfied": {}, "partial": {}, "missing": {}}
	seen := map[string]bool{}
	for _, axis := range snapshot.Axes {
		if axis.ID == "" || seen[axis.ID] {
			fail("Depth axis IDが空または重複しています: %s", axis.ID)
		}
		seen[axis.ID] = true
		if _, ok := actual[axis.Status]; !ok {
			fail("Depth axis statusが不正です: %s=%s", axis.ID, axis.Status)
		}
		actual[axis.Status] = append(actual[axis.Status], axis.ID)
	}
	if snapshot.Status != expected.Status || len(snapshot.Axes) != expected.TotalAxes || !sameSet(actual["satisfied"], expected.SatisfiedAxes) || !sameSet(actual["partial"], expected.PartialAxes) || !sameSet(actual["missing"], expected.MissingAxes) {
		fail("Depth referenceのstatusまたは軸集合がlockと一致しません: %s", *subject)
	}
	fmt.Printf("Depth reference検証済み: subject=%s axes=%d status=%s\n", *subject, len(snapshot.Axes), snapshot.Status)
}

func sameSet(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	left = append([]string(nil), left...)
	right = append([]string(nil), right...)
	sort.Strings(left)
	sort.Strings(right)
	for position := range left {
		if left[position] != right[position] {
			return false
		}
	}
	return true
}

func fail(format string, values ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", values...)
	os.Exit(1)
}
