package main

import "testing"

func TestValidateObservedAtRequiresCanonicalUTC(t *testing.T) {
	valid := "2026-08-31T01:02:03Z"
	if actual, err := validateObservedAt(valid); err != nil || actual != valid {
		t.Fatalf("canonical UTC timestamp rejected: %q %v", actual, err)
	}
	for _, invalid := range []string{"", "2026-08-31T01:02:03+09:00", "2026-08-31T01:02:03.123Z", "2026-08-31 01:02:03Z"} {
		if _, err := validateObservedAt(invalid); err == nil {
			t.Fatalf("non-canonical timestamp accepted: %q", invalid)
		}
	}
}
