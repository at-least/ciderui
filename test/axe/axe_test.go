// Package axe audits every example on the host: jsdom (the pinned tree) parses
// the page and axe-core (the pinned package) runs the rules a DOM answers —
// the button's and link's names, the aria's values. The two rules layout
// answers, color-contrast and link-in-text-block, run in the browser
// (test/surfaces), jsdom having no layout. Decision 64: the gate reads this
// tree alone.
package axe

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/check"
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/pinned"
)

// @invariant: audit every example once on the host because DOM rules (names, aria) do not depend on surface CSS.
func TestExamples(t *testing.T) {
	node, err := pinned.Node()
	if err != nil {
		t.Fatal(err)
	}
	tree, err := pinned.JSDom()
	if err != nil {
		t.Fatal(err)
	}
	axeDir, err := pinned.Axe()
	if err != nil {
		t.Fatal(err)
	}
	parts, err := kit.Parts()
	if err != nil {
		t.Fatal(err)
	}

	type jobCase struct{ Name, HTML string }
	var job []jobCase
	for _, part := range parts {
		files, filesErr := kit.ExampleFiles(part)
		if filesErr != nil {
			t.Fatal(filesErr)
		}
		for _, file := range files {
			example, readErr := os.ReadFile(filepath.Join(kit.Root, part.Dir, "examples", file))
			if readErr != nil {
				t.Fatal(readErr)
			}
			job = append(job, jobCase{Name: part.Name + "/" + file, HTML: document(string(example))})
		}
	}
	dir := t.TempDir()
	jobFile := filepath.Join(dir, "job.json")
	b, err := json.Marshal(job)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(jobFile, b, 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out.json")

	var logged bytes.Buffer
	cmd := exec.Command(node, filepath.Join(kit.Root, "test", "axe", "audit.mjs"), tree, filepath.Join(axeDir, "axe.min.js"), jobFile, out)
	cmd.Stdout, cmd.Stderr = &logged, &logged
	if err = cmd.Run(); err != nil {
		t.Fatalf("the host axe audit failed:\n%s", logged.String())
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var found []struct {
		Name  string   `json:"name"`
		Found []string `json:"found"`
	}
	if err := json.Unmarshal(raw, &found); err != nil {
		t.Fatal(err)
	}
	if len(found) != len(job) {
		t.Fatalf("the audit answered %d pages of %d", len(found), len(job))
	}
	for _, c := range found {
		check.Equal(t, c.Name, strings.Join(c.Found, " | "), "")
	}
}

func document(body string) string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>audit</title></head><body>` + body + `</body></html>`
}
