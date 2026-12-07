package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/at-least/ciderui/internal/kit"
)

// writes the pages run serves into out: ciderui compiled as
// internal/harness compiles it (every component's sheet), its fonts beside it, and
// a page per console part from its example, each loaded in a frame of a set width
// by index.html (run reads the frames).
func writeSite(out string) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	parts, err := kit.Parts()
	if err != nil {
		return err
	}
	var sheets []string
	for _, part := range parts {
		sheets = append(sheets, fmt.Sprintf("@import \"%s/%s.css\";", part.Dir, part.Name))
	}
	css, err := kit.Compile(kit.Sheet{CSS: "@import \"fonts.css\";\n@import \"index.css\";\n" + strings.Join(sheets, "\n"), Sources: []string{"components"}})
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "style.css"), []byte(css), 0o644); err != nil {
		return err
	}
	if err := copyDir(filepath.Join(kit.Root, "fonts"), filepath.Join(out, "fonts")); err != nil {
		return err
	}
	type pageExample struct{ file, component, example string }
	readExample := func(spec pageExample) (string, error) {
		for _, part := range parts {
			if part.Name == spec.component {
				raw, readErr := os.ReadFile(filepath.Join(kit.Root, part.Dir, "examples", spec.example+".html"))
				return string(raw), readErr
			}
		}
		return "", fmt.Errorf("no part %s", spec.component)
	}
	page := func(body string) []byte {
		return []byte(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><link rel="stylesheet" href="style.css"></head><body>` + body + "</body></html>\n")
	}
	for _, spec := range []pageExample{
		{file: "tabs.html", component: "console-tabs", example: "many"},
		{file: "content.html", component: "console-content", example: "content"},
	} {
		body, readErr := readExample(spec)
		if readErr != nil {
			return readErr
		}
		if writeErr := os.WriteFile(filepath.Join(out, spec.file), page(body), 0o644); writeErr != nil {
			return writeErr
		}
	}
	var iframes strings.Builder
	for _, f := range frames {
		fmt.Fprintf(&iframes, `<iframe id="%s" src="%s.html" width="%d" height="%d"></iframe>`, f.id(), f.page, f.width, f.height)
	}
	return os.WriteFile(filepath.Join(out, "index.html"), []byte(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><style>body { margin: 0; background: white; } iframe { display: block; border: 0; }</style></head><body>`+iframes.String()+"</body></html>\n"), 0o644)
}

// a frame of index.html: the page named, at a width. The tabs' row first, then
// the page column's, the order index.html sets them in
type frame struct {
	page          string
	width, height int
}

func (f frame) id() string { return fmt.Sprintf("%s-%d", f.page, f.width) }

// frameOf is the frame the table holds for the page at the width; false where it holds none.
func frameOf(table []frame, page string, width int) (frame, bool) {
	for _, f := range table {
		if f.page == page && f.width == width {
			return f, true
		}
	}
	return frame{page: "", width: 0, height: 0}, false
}

var frames = []frame{
	{page: "tabs", width: 320, height: 60},
	{page: "content", width: 900, height: 200},
	{page: "content", width: 1200, height: 200},
	{page: "content", width: 1920, height: 200},
}

// src's tree into dst, a file there already overwritten, as Node's cpSync
// copies it
func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
