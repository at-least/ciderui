// Package ciderui embeds the kit's stylesheets and fonts, so a site's one Go
// dependency on this module, at a commit, pins both its markup (the packages
// under go/) and its CSS: [Assets] serves them. A site with utilities of its own
// builds a second stylesheet with `go tool ciderui css`.
package ciderui

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
)

// @trap: the root's stylesheets by name, not *.css: a pattern would embed a stray
// file there too.
//
//go:embed theme.css utilities.css fonts
var kit embed.FS

func css(path string) string {
	b, err := kit.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// WriteCSS writes under dir what a site's own utilities' stylesheet imports:
// utilities.css and the kit's file it imports.
func WriteCSS(dir string) error {
	// @trap: wrapped alone: MkdirAll's error names the component that failed,
	// not the directory asked for, and a file's write error names itself
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("write %s: %w", dir, err)
	}
	for _, path := range []string{"utilities.css", "theme.css"} {
		if err := os.WriteFile(filepath.Join(dir, path), []byte(css(path)), 0o644); err != nil {
			return err
		}
	}
	return nil
}
