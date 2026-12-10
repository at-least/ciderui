package main

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadCallsPortsOnlyThePagesImportedFromTheRecords(t *testing.T) {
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
	read, err := readCalls(filepath.Dir(filepath.Dir(dir)))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]map[string]bool{"home": {"tile.dark-button": true, "button": true}, "store": {"button": true}}
	if !maps.EqualFunc(read, want, maps.Equal) {
		t.Errorf("readCalls = %v, want %v", read, want)
	}
}

func TestIdentIsThePagesNameInCamelCase(t *testing.T) {
	for name, want := range map[string]string{"home": "home", "buy-tw": "buyTw", "bag-flyout-dark": "bagFlyoutDark"} {
		if got := ident(name); got != want {
			t.Errorf("ident(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestReadCallsRefusesAPageImportedFromNoRecord(t *testing.T) {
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
	_, err := readCalls(filepath.Dir(filepath.Dir(dir)))
	if err == nil || !strings.Contains(err.Error(), "record(h, …): import h by its own name") {
		t.Errorf("readCalls = %v, want a refusal naming h", err)
	}
}
