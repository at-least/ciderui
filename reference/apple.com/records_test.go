package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/reference"
	"github.com/at-least/ciderui/reference/apple.com/results"
)

// a record is written before the registry that names it, so a registry that failed to write leaves a file on
// disk that no map holds
func TestEveryRecordIsRegistered(t *testing.T) {
	repo, err := kit.FindRepo(".")
	if err != nil {
		t.Fatalf("kit.FindRepo(.): %v", err)
	}
	dir := repo.ResultsDir("apple.com")
	got, err := unregistered(dir, results.Pages)
	if err != nil {
		t.Fatalf("unregistered(%s, results.Pages): %v", dir, err)
	}
	if len(got) > 0 {
		t.Errorf("unregistered(%s, results.Pages) = %q, want none", dir, got)
	}
}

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
