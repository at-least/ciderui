package ciderui

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/records"
)

// every part with a record in Chromium has one in Safari, whose keys are all Chromium's: a part
// added without its Safari record, and a Safari value left behind by a check that is gone, stop at the
// commit, not at the next Safari round (decision 66). The directories are read, not a list of parts
func TestEveryPartsSafariRecordFollowsItsChromiumRecord(t *testing.T) {
	chromium, err := filepath.Glob("components/*/*/golden.json")
	if err != nil {
		t.Fatal(err)
	}
	safari, err := filepath.Glob("components/*/*/golden.safari.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(chromium) == 0 {
		t.Fatal("components/*/*/golden.json names no file")
	}
	dirs := []string{}
	for _, path := range append(chromium, safari...) {
		dirs = append(dirs, filepath.ToSlash(filepath.Dir(path)))
	}
	slices.Sort(dirs)
	for _, dir := range slices.Compact(dirs) {
		mend := records.SafariRecord + " ./" + dir
		chromiumKeys, chromiumErr := recordKeys(filepath.Join(dir, "golden.json"))
		safariKeys, safariErr := recordKeys(filepath.Join(dir, "golden.safari.json"))
		switch {
		case errors.Is(safariErr, os.ErrNotExist):
			t.Errorf("%s has golden.json and no golden.safari.json: record it with %s", dir, mend)
			continue
		case errors.Is(chromiumErr, os.ErrNotExist):
			t.Errorf("%s has golden.safari.json and no golden.json: record Chromium's first, then %s", dir, mend)
			continue
		case chromiumErr != nil || safariErr != nil:
			t.Errorf("%s: %v", dir, errors.Join(chromiumErr, safariErr))
			continue
		}
		for _, key := range safariKeys {
			if !slices.Contains(chromiumKeys, key) {
				t.Errorf("%s/golden.safari.json holds %q, which golden.json does not: record it again with %s", dir, key, mend)
			}
		}
	}
}

func recordKeys(path string) ([]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	values := map[string]string{}
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys, nil
}

// a probe's record says when it was read and in which browser at which version, so a later reader
// tells two runs of one probe apart with no rerun: the console's three said only "safari", and
// MEASURED.md lists two Safari runs
func TestEveryProbesRecordNamesItsDateAndBrowserVersion(t *testing.T) {
	paths, err := filepath.Glob("reference/*/results/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("reference/*/results/*.json names no file")
	}
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var record struct {
			Browser string `json:"browser"`
			Label   any    `json:"label"`
			Date    string `json:"date"`
			Read    string `json:"read"`
		}
		if err := json.Unmarshal(raw, &record); err != nil {
			t.Errorf("%s: %v", path, err)
			continue
		}
		if record.Date == "" && record.Read == "" {
			t.Errorf("%s has no date: run its probe again", path)
		}
		label, _ := record.Label.(string) // forced's label is an object of its settings, its version in browser
		if !strings.ContainsAny(record.Browser+label, "0123456789") {
			t.Errorf("%s names its browser %q with no version: run its probe again", path, record.Browser)
		}
	}
}
