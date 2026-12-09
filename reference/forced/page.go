package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/pinned"
)

func buildPage(css, unchecked, checked string) []byte {
	body := `<div style="padding: 24px">` + "\n" +
		`<div id="opt" style="display: flex; gap: 16px; width: 700px">` +
		strings.TrimSpace(unchecked) + strings.TrimSpace(checked) +
		`</div>` + "\n" + `</div>`
	return []byte(`<!doctype html><html lang="en"><head><meta charset="utf-8"><style>` + css + `</style></head><body>` + body + "</body></html>\n")
}

func writePage(tools *pinned.Cache) error {
	css, err := kit.Compile(tools, kit.Sheet{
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
	return os.WriteFile(filepath.Join(kit.ReferenceDir("forced"), "page.html"), buildPage(css, unchecked, checked), 0o644)
}
