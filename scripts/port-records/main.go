// Command port-records writes the records the look tables and the sweeps read, ported from the Go records while those
// last (stage 5, after which the TypeScript records are the records): reference/apple.com/records/<page>.ts, each
// apple.com probe a look or a sweep reads (record(<page>, "<probe>", …), <page> imported from there) from
// reference/apple.com/results, whole and at every width it was read at. A reader is a components/**/*.look.ts or a
// test/**/*.ts but the harness's own (test/harness/, whose unit tests read pages of their own).
package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/reference"
	apple "github.com/at-least/ciderui/reference/apple.com/results"
)

var (
	recordCall = regexp.MustCompile(`record\(\s*(\w+),\s*"([^"]+)"`)
	// what a look imports, and from where: a page of the ported records, or a record read live in TypeScript
	// (reference/press/), which is its own
	importLine = regexp.MustCompile(`import \{([^}]*)\} from "([^"]*)"`)
	applePath  = regexp.MustCompile(`/reference/apple\.com/records/[\w-]+\.ts$`)
	livePath   = regexp.MustCompile(`/reference/[\w-]+/records\.ts$`)
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "port-records:", err)
		os.Exit(1)
	}
}

func run() error {
	repo, err := kit.FindRepo(".")
	if err != nil {
		return err
	}
	read := newReads()
	for _, dir := range []string{"components", "test"} {
		if err = read.walk(filepath.Join(repo.Root, dir)); err != nil {
			return err
		}
	}
	texts, err := ported("record", apple.Pages, func(page reference.Page) string { return page.Name }, read.apple, pageTS)
	if err != nil {
		return err
	}
	if err := write(repo.Root, filepath.Join(repo.Root, "reference", "apple.com", "records"), texts); err != nil {
		return err
	}
	return nil
}

// the records are TypeScript the gate's prettier holds
func prettier(root, path string) error {
	command := exec.Command("npx", "prettier", "--log-level=warn", "--write", path)
	command.Dir, command.Stdout, command.Stderr = root, os.Stdout, os.Stderr
	return command.Run()
}

// each page read, by the name a look imports it under, as its record's text: pages holds them by their records' name
func ported[P any](call string, pages map[string]P, nameOf func(P) string, read map[string]map[string]bool, text func(id string, page P, probes map[string]bool) (string, error)) (map[string]string, error) {
	byIdent := map[string]P{}
	for name, page := range pages {
		byIdent[ident(name)] = page
	}
	texts := map[string]string{}
	for _, id := range slices.Sorted(maps.Keys(read)) {
		page, ok := byIdent[id]
		if !ok {
			return nil, fmt.Errorf("%s(%s, …): the Go records hold no page of that name", call, id)
		}
		got, err := text(id, page, read[id])
		if err != nil {
			return nil, err
		}
		texts[nameOf(page)] = got
	}
	return texts, nil
}

// every page is written out before the directory is replaced, so a probe no record holds leaves it as it was
func write(root, dir string, texts map[string]string) error {
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if len(texts) == 0 {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, text := range texts {
		if err := os.WriteFile(filepath.Join(dir, name+".ts"), []byte(text), 0o644); err != nil {
			return err
		}
	}
	return prettier(root, dir)
}

// what the looks read: each page's probes by the name a look imports it under
type reads struct {
	apple map[string]map[string]bool
}

func newReads() reads {
	return reads{apple: map[string]map[string]bool{}}
}

// walk reads every TypeScript file under root: a look table, a sweep, a unit test; not the harness's own, test/harness/
// of the repository whose components/ or test/ root is
func (r reads) walk(root string) error {
	harness := filepath.Join(filepath.Dir(root), "test", "harness")
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.IsDir() && path == harness {
			return filepath.SkipDir
		}
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".ts") {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return r.add(path, string(raw))
	})
}

func (r reads) add(path, look string) error {
	imported := map[*regexp.Regexp]map[string]bool{applePath: {}, livePath: {}}
	for _, match := range importLine.FindAllStringSubmatch(look, -1) {
		for name := range strings.SplitSeq(match[1], ",") {
			for _, from := range []*regexp.Regexp{applePath, livePath} {
				if from.MatchString(match[2]) {
					imported[from][strings.TrimSpace(name)] = true
					break
				}
			}
		}
	}
	for _, match := range recordCall.FindAllStringSubmatch(look, -1) {
		if imported[livePath][match[1]] {
			continue
		}
		if !imported[applePath][match[1]] {
			return fmt.Errorf("%s: record(%s, …): import %s by its own name from reference/apple.com/records/<page>.ts, or from a live probe's reference/<probe>/records.ts", path, match[1], match[1])
		}
		addProbe(r.apple, match[1], match[2])
	}
	return nil
}

func addProbe(read map[string]map[string]bool, page, probe string) {
	if read[page] == nil {
		read[page] = map[string]bool{}
	}
	read[page][probe] = true
}

// a page's name as a TypeScript identifier: buy-tw is buyTw
func ident(name string) string {
	parts := strings.Split(name, "-")
	for i := 1; i < len(parts); i++ {
		parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
	}
	return strings.Join(parts, "")
}

// a JSON string is a JavaScript string (strconv.Quote's \a and \v are not JavaScript's), its < and > as they are
func q(s string) string {
	var b strings.Builder
	encoder := json.NewEncoder(&b)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(s); err != nil {
		panic(err)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func num(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func styles(b *strings.Builder, indent string, list []reference.Style) {
	b.WriteString("{\n")
	for _, style := range list {
		// a picture (an icon's shapes) is no text a check compares
		if style.Image != nil {
			continue
		}
		fmt.Fprintf(b, "%s  %s: %s,\n", indent, q(style.Name), q(style.Text))
	}
	b.WriteString(indent + "}")
}

func pageTS(id string, page reference.Page, probes map[string]bool) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "// Ported by go run ./scripts/port-records from reference/apple.com/results/%s.go: the probes a look table or a sweep reads.\n", page.Name)
	b.WriteString("import type { ApplePage } from \"../../../test/harness/record.ts\";\n\n")
	fmt.Fprintf(&b, "export const %s = {\n", id)
	fmt.Fprintf(&b, "  file: %s,\n  name: %s,\n  url: %s,\n  browser: %s,\n  date: %s,\n  probes: {\n",
		q("reference/apple.com/records/"+page.Name+".ts"), q(page.Name), q(page.URL), q(page.Browser), q(page.Date))
	for _, name := range slices.Sorted(maps.Keys(probes)) {
		found := false
		fmt.Fprintf(&b, "    %s: {\n", q(name))
		for _, width := range page.Widths {
			for _, probe := range width.Probes {
				if probe.Name != name || probe.Missing {
					continue
				}
				found = true
				fmt.Fprintf(&b, "      %d: {\n        styles: ", width.Width)
				styles(&b, "        ", probe.Styles)
				b.WriteString(",\n        states: {\n")
				for _, state := range probe.States {
					fmt.Fprintf(&b, "          %s: ", q(state.Name))
					styles(&b, "          ", state.Styles)
					b.WriteString(",\n")
				}
				b.WriteString("        },\n")
				if box := probe.Box; box != nil {
					fmt.Fprintf(&b, "        box: { width: %s, height: %s", num(box.Width), num(box.Height))
					if box.At != nil {
						fmt.Fprintf(&b, ", top: %s, left: %s", num(box.At.Top), num(box.At.Left))
					}
					b.WriteString(" },\n")
				}
				b.WriteString("      },\n")
			}
		}
		if !found {
			return "", fmt.Errorf("record(%s, %q): reference/apple.com/results/%s.go has no such probe", id, name, page.Name)
		}
		b.WriteString("    },\n")
	}
	b.WriteString("  },\n} as const satisfies ApplePage;\n")
	return b.String(), nil
}
