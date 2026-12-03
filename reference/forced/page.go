package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/probe"
)

func buildPage(css, unchecked, checked string) []byte {
	body := `<div style="padding: 24px">` + "\n" +
		`<div id="opt" style="display: flex; gap: 16px; width: 700px">` +
		strings.TrimSpace(unchecked) + strings.TrimSpace(checked) +
		`</div>` + "\n" + `</div>`
	return []byte(`<!doctype html><html lang="en"><head><meta charset="utf-8"><style>` + css + `</style></head><body>` + body + "</body></html>\n")
}

// @invariant: page.html, the kit's parts that draw a state or a color in a color of
// their own, on the kit's CSS compiled as a site compiles it (kit.Compile): an
// option unchecked and checked (the control: its state drawn by an edge).
func writePage() error {
	css, err := kit.Compile(kit.Sheet{
		CSS:     "@import \"index.css\";\n@import \"components/site/option/option.css\";",
		Sources: []string{"components"},
	})
	if err != nil {
		return err
	}
	readOptionExample := func(id string) (string, error) {
		raw, readErr := os.ReadFile(filepath.Join(kit.Root, "components/site/option/examples", id+".html"))
		return string(raw), readErr
	}
	unchecked, err := readOptionExample("option")
	if err != nil {
		return err
	}
	checked, err := readOptionExample("checked")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(probe.Dir("forced"), "page.html"), buildPage(css, unchecked, checked), 0o644)
}
