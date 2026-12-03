package main

import (
	"slices"
	"testing"
)

// @invariant: one package at a time, the whole of components, and the browser tag, since the cases are tagged
func TestRoundCommand(t *testing.T) {
	if round[0] != "go" || round[1] != "test" {
		t.Errorf("round = %q, want go test first", round)
	}
	for _, want := range []string{"-count=1", "-tags", "browser", "-p", "1", "./components/..."} {
		if !slices.Contains(round, want) {
			t.Errorf("round = %q, want %q in it", round, want)
		}
	}
}
