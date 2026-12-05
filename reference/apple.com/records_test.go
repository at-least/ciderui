package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/probe"
	"github.com/at-least/ciderui/internal/reference"
	"github.com/at-least/ciderui/reference/apple.com/results"
)

// @invariant: each results/<name>.go is a key of results.Pages: a record is written before the registry that
// names it, so a registry that failed to write leaves a file on disk that no map holds
func TestEveryRecordIsRegistered(t *testing.T) {
	dir := filepath.Join(probe.Dir("apple.com"), "results")
	got, err := unregistered(dir, results.Pages)
	if err != nil {
		t.Fatalf("unregistered(%s, results.Pages): %v", dir, err)
	}
	if len(got) > 0 {
		t.Errorf("unregistered(%s, results.Pages) = %q, want none", dir, got)
	}
}

// @invariant: a record on disk that the registry does not name is reported; pages.go, a test file and no Go file
// are no record
func TestUnregisteredNamesARecordTheRegistryDoesNot(t *testing.T) {
	stray := t.TempDir()
	for _, name := range []string{"stray.go", "pages.go", "home_test.go", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(stray, name), nil, 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	got, err := unregistered(stray, results.Pages)
	if err != nil {
		t.Fatalf("unregistered(a directory holding stray.go, pages.go, home_test.go and notes.txt, results.Pages): %v", err)
	}
	if want := []string{"stray"}; !slices.Equal(got, want) {
		t.Errorf("unregistered(a directory holding stray.go, pages.go, home_test.go and notes.txt, results.Pages) = %q, want %q", got, want)
	}
}

// @invariant: the records in dir that pages, the registry written after them,
// does not name
func unregistered(dir string, pages map[string]reference.Page) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		name, ok := strings.CutSuffix(entry.Name(), ".go")
		if !ok || name == "pages" || strings.HasSuffix(name, "_test") {
			continue
		}
		if _, named := pages[name]; !named {
			names = append(names, name)
		}
	}
	return names, nil
}
