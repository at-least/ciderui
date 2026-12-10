// Command port-records writes reference/apple.com/records/<page>.ts: each apple.com probe a look table reads from those
// records (record(<page>, "<probe>", …) in components/*/*/*.look.ts, <page> imported from them), ported from the Go
// records under
// reference/apple.com/results, whole and at every width it was read at. It goes with the Go records (stage 5), after
// which the TypeScript records are the records.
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
	portedPath = regexp.MustCompile(`/reference/apple\.com/records/[\w-]+\.ts$`)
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
	read, err := readCalls(filepath.Join(repo.Root, "components"))
	if err != nil {
		return err
	}
	byIdent := map[string]reference.Page{}
	for name, page := range apple.Pages {
		byIdent[ident(name)] = page
	}
	// every page is written out before the directory is replaced, so a probe no record holds leaves it as it was
	texts := map[string]string{}
	for _, id := range slices.Sorted(maps.Keys(read)) {
		page, ok := byIdent[id]
		if !ok {
			return fmt.Errorf("record(%s, …): reference/apple.com/results holds no page of that name", id)
		}
		text, err := pageTS(id, page, read[id])
		if err != nil {
			return err
		}
		texts[page.Name] = text
	}
	dir := filepath.Join(repo.Root, "reference", "apple.com", "records")
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, text := range texts {
		if err := os.WriteFile(filepath.Join(dir, name+".ts"), []byte(text), 0o644); err != nil {
			return err
		}
	}
	// the records are TypeScript the gate's prettier holds
	prettier := exec.Command("npx", "prettier", "--log-level=warn", "--write", dir)
	prettier.Dir, prettier.Stdout, prettier.Stderr = repo.Root, os.Stdout, os.Stderr
	return prettier.Run()
}

func readCalls(root string) (map[string]map[string]bool, error) {
	read := map[string]map[string]bool{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".look.ts") {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		ported, live := map[string]bool{}, map[string]bool{}
		for _, match := range importLine.FindAllStringSubmatch(string(raw), -1) {
			for name := range strings.SplitSeq(match[1], ",") {
				name = strings.TrimSpace(name)
				switch {
				case portedPath.MatchString(match[2]):
					ported[name] = true
				case livePath.MatchString(match[2]):
					live[name] = true
				}
			}
		}
		for _, match := range recordCall.FindAllStringSubmatch(string(raw), -1) {
			if live[match[1]] {
				continue
			}
			if !ported[match[1]] {
				return fmt.Errorf("%s: record(%s, …): import %s by its own name from reference/apple.com/records/<page>.ts, or from a live probe's reference/<probe>/records.ts", path, match[1], match[1])
			}
			if read[match[1]] == nil {
				read[match[1]] = map[string]bool{}
			}
			read[match[1]][match[2]] = true
		}
		return nil
	})
	return read, err
}

// a page's name as a TypeScript identifier: buy-tw is buyTw
func ident(name string) string {
	parts := strings.Split(name, "-")
	for i := 1; i < len(parts); i++ {
		parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
	}
	return strings.Join(parts, "")
}

// a JSON string is a JavaScript string; strconv.Quote's \a and \v are not JavaScript's
func q(s string) string {
	quoted, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(quoted)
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
	fmt.Fprintf(&b, "// Ported by go run ./scripts/port-records from reference/apple.com/results/%s.go: the probes a look table reads.\n", page.Name)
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
