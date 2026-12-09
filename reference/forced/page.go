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

// writePage builds the page, writes it as page.html (MEASURED.md names the file), and gives it to be served
func writePage(repo kit.Repo, tools *pinned.Cache) ([]byte, error) {
	css, err := repo.Compile(tools, kit.Sheet{
		CSS:     "@import \"index.css\";\n@import \"components/site/option/option.css\";",
		Sources: []string{"components"},
	})
	if err != nil {
		return nil, err
	}
	readOptionExample := func(id string) (string, error) {
		raw, readErr := os.ReadFile(filepath.Join(repo.Root, "components/site/option/examples", id+".html"))
		return string(raw), readErr
	}
	unchecked, err := readOptionExample("option")
	if err != nil {
		return nil, err
	}
	checked, err := readOptionExample("checked")
	if err != nil {
		return nil, err
	}
	page := buildPage(css, unchecked, checked)
	if err := os.WriteFile(filepath.Join(repo.ReferenceDir("forced"), "page.html"), page, 0o644); err != nil {
		return nil, err
	}
	return page, nil
}
