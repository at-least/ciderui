package main

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWalkPortsOnlyThePagesImportedFromTheRecords(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "components", "site", "btn")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	look := `import { home, store } from "../../../reference/apple.com/records/home.ts";
import { storePress } from "../../../reference/press/records.ts";
look(import.meta.dirname, [
  { target: ".a", want: record(home, "tile.dark-button", colors) },
  { target: ".b", want: record(storePress, "button", colors, { state: "press" }) },
  { target: ".d", want: record(store, "button", colors) },
  { target: ".c", want: record(
    home,
    "button",
    colors,
  ) },
]);
`
	if err := os.WriteFile(filepath.Join(dir, "btn.look.ts"), []byte(look), 0o644); err != nil {
		t.Fatal(err)
	}
	read := newReads()
	if err := read.walk(filepath.Dir(filepath.Dir(dir))); err != nil {
		t.Fatal(err)
	}
	want := map[string]map[string]bool{"home": {"tile.dark-button": true, "button": true}, "store": {"button": true}}
	if !maps.EqualFunc(read.apple, want, maps.Equal) {
		t.Errorf("walk's apple = %v, want %v", read.apple, want)
	}
}

func TestIdentIsThePagesNameInCamelCase(t *testing.T) {
	for name, want := range map[string]string{"home": "home", "buy-tw": "buyTw", "bag-flyout-dark": "bagFlyoutDark"} {
		if got := ident(name); got != want {
			t.Errorf("ident(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestWalkRefusesAPageImportedFromNoRecord(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "components", "site", "btn")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	look := `import { home as h } from "../../../reference/apple.com/records/home.ts";
look(import.meta.dirname, [{ target: ".a", want: record(h, "button", colors) }]);
`
	if err := os.WriteFile(filepath.Join(dir, "btn.look.ts"), []byte(look), 0o644); err != nil {
		t.Fatal(err)
	}
	err := newReads().walk(filepath.Dir(filepath.Dir(dir)))
	if err == nil || !strings.Contains(err.Error(), "record(h, …): import h by its own name") {
		t.Errorf("walk = %v, want a refusal naming h", err)
	}
}

func TestQWritesAJavaScriptStringWithItsAngleBracketsAsTheyAre(t *testing.T) {
	if got, want := q("/apps/<app>/\"x\""), `"/apps/<app>/\"x\""`; got != want {
		t.Errorf("q = %s, want %s", got, want)
	}
}

func TestWriteRemovesTheRecordsNoLookReads(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "records")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "old.ts"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := write(t.TempDir(), dir, map[string]string{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("records no look reads stayed: %v", err)
	}
}

func TestWalkReadsASweepAndNotTheHarnesssOwnTests(t *testing.T) {
	root := t.TempDir()
	sweep := `import { home } from "../../reference/apple.com/records/home.ts";
const a = record(home, "button", ["color"]);
`
	fixture := `const page = {};
const a = record(page, "button", ["color"]);
`
	for path, text := range map[string]string{"test/tokens/tokens.test.ts": sweep, "test/harness/harness.test.ts": fixture} {
		if err := os.MkdirAll(filepath.Join(root, filepath.Dir(path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	read := newReads()
	if err := read.walk(filepath.Join(root, "test")); err != nil {
		t.Fatal(err)
	}
	if want := map[string]map[string]bool{"home": {"button": true}}; !maps.EqualFunc(read.apple, want, maps.Equal) {
		t.Errorf("walk's apple = %v, want %v", read.apple, want)
	}
}
