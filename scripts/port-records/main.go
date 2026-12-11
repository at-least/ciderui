// Command port-records writes the records the look tables and the sweeps read, ported from the Go records while those
// last (stage 5, after which the TypeScript records are the records): reference/apple.com/records/<page>.ts, each
// apple.com probe a look or a sweep reads (record(<page>, "<probe>", …), <page> imported from there) from
// reference/apple.com/results, whole and at every width it was read at; reference/asc/records/<page>.ts, each App Store
// Connect probe (asc(<page>, "<probe>")) from reference/asc/results; reference/asc/records/tokens.ts, each toolkit token
// a reader names in a string literal, or every token whose name a literal ending in "-" starts (a sweep walking the
// palette), in the record's order, where it imports tokens from there; and reference/tracking/table.ts, the tracking
// table. A reader is a components/**/*.look.ts or a test/**/*.ts but the harness's own (test/harness/, whose unit tests
// read pages of their own).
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
	asc "github.com/at-least/ciderui/reference/asc/results"
	"github.com/at-least/ciderui/reference/tracking/table"
)

var (
	recordCall = regexp.MustCompile(`record\(\s*(\w+),\s*"([^"]+)"`)
	ascCall    = regexp.MustCompile(`asc\(\s*(\w+),\s*"([^"]+)"`)
	literal    = regexp.MustCompile(`"([A-Za-z][\w-]*)"`)
	// what a look imports, and from where: a page of the ported records, the toolkit's tokens, or a record read live
	// in TypeScript (reference/press/), which is its own
	importLine = regexp.MustCompile(`import \{([^}]*)\} from "([^"]*)"`)
	applePath  = regexp.MustCompile(`/reference/apple\.com/records/[\w-]+\.ts$`)
	tokensPath = regexp.MustCompile(`/reference/asc/records/tokens\.ts$`)
	ascPath    = regexp.MustCompile(`/reference/asc/records/[\w-]+\.ts$`)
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
	appleTexts, err := ported("record", apple.Pages, func(page reference.Page) string { return page.Name }, read.apple, pageTS)
	if err != nil {
		return err
	}
	ascTexts, err := ported("asc", asc.Pages, func(page reference.SignedInPage) string { return page.Name }, read.asc, ascTS)
	if err != nil {
		return err
	}
	if text, ok := tokensTS(read.tokens); ok {
		ascTexts["tokens"] = text
	}
	for dir, texts := range map[string]map[string]string{"apple.com": appleTexts, "asc": ascTexts} {
		if err := write(repo.Root, filepath.Join(repo.Root, "reference", dir, "records"), texts); err != nil {
			return err
		}
	}
	return writeTracking(repo.Root, filepath.Join(repo.Root, "reference", "tracking", "table.ts"))
}

// the tracking table as TypeScript, which the sweeps read beside the Go table reference/tracking derives: written
// whole on every run, as it is one table, not probes a reader picks, until reference/tracking's derive writes it
func writeTracking(root, path string) error {
	if err := os.WriteFile(path, []byte(trackingTS()), 0o644); err != nil {
		return err
	}
	return prettier(root, path)
}

func trackingTS() string {
	var b strings.Builder
	b.WriteString("// Ported by go run ./scripts/port-records from reference/tracking/table/table.go: the letter-spacing at each of\n")
	b.WriteString("// apple.com's sizes, ascending, in em (reference/tracking/MEASURED.md).\n")
	b.WriteString("export const tracking: readonly { readonly size: number; readonly em: number }[] = [\n")
	for _, row := range table.CUITracking {
		fmt.Fprintf(&b, "  { size: %d, em: %s },\n", row.Size, num(row.Em))
	}
	b.WriteString("];\n")
	return b.String()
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

// what the looks read: each page's probes by the name a look imports it under, and the tokens they name
type reads struct {
	apple, asc map[string]map[string]bool
	tokens     map[string]bool
}

func newReads() reads {
	return reads{apple: map[string]map[string]bool{}, asc: map[string]map[string]bool{}, tokens: map[string]bool{}}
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
	imported := map[*regexp.Regexp]map[string]bool{applePath: {}, tokensPath: {}, ascPath: {}, livePath: {}}
	for _, match := range importLine.FindAllStringSubmatch(look, -1) {
		for name := range strings.SplitSeq(match[1], ",") {
			for _, from := range []*regexp.Regexp{applePath, tokensPath, ascPath, livePath} {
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
	for _, match := range ascCall.FindAllStringSubmatch(look, -1) {
		if !imported[ascPath][match[1]] {
			return fmt.Errorf("%s: asc(%s, …): import %s by its own name from reference/asc/records/<page>.ts", path, match[1], match[1])
		}
		addProbe(r.asc, match[1], match[2])
	}
	if len(imported[tokensPath]) > 0 {
		for _, match := range literal.FindAllStringSubmatch(look, -1) {
			r.tokens[match[1]] = true
		}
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

func ascTS(id string, page reference.SignedInPage, probes map[string]bool) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "// Ported by go run ./scripts/port-records from reference/asc/results/%s.go: the probes a look table or a sweep reads.\n", page.Name)
	b.WriteString("import type { AscPage } from \"../../../test/harness/record.ts\";\n\n")
	fmt.Fprintf(&b, "export const %s = {\n", id)
	fmt.Fprintf(&b, "  file: %s,\n  name: %s,\n  path: %s,\n  browser: %s,\n  date: %s,\n  width: %s,\n  probes: {\n",
		q("reference/asc/records/"+page.Name+".ts"), q(page.Name), q(page.Path), q(page.Browser), q(page.Date), num(page.Window.Width))
	for _, name := range slices.Sorted(maps.Keys(probes)) {
		i := slices.IndexFunc(page.Probes, func(probe reference.SignedInProbe) bool { return probe.Name == name })
		if i < 0 {
			return "", fmt.Errorf("asc(%s, %q): reference/asc/results/%s.go has no such probe", id, name, page.Name)
		}
		probe := page.Probes[i]
		fmt.Fprintf(&b, "    %s: {\n      styles: ", q(name))
		styles(&b, "      ", probe.Styles)
		b.WriteString(",\n")
		if box := probe.Box; box != nil {
			fmt.Fprintf(&b, "      box: { width: %s, height: %s },\n", num(box.Width), num(box.Height))
		}
		b.WriteString("    },\n")
	}
	b.WriteString("  },\n} as const satisfies AscPage;\n")
	return b.String(), nil
}

// the toolkit's tokens of those named (a reader's string literals, a token's name its own without --tb-), or whose name
// a literal ending in "-" starts, in the record's order: a sweep finding a palette's nearest step reads them so
func tokensTS(literals map[string]bool) (string, bool) {
	var prefixes []string
	for literal := range literals {
		if strings.HasSuffix(literal, "-") {
			prefixes = append(prefixes, literal)
		}
	}
	var read []reference.Token
	for _, token := range asc.Tokens.Tokens {
		name := strings.TrimPrefix(token.Name, "--tb-")
		if literals[name] || slices.ContainsFunc(prefixes, func(prefix string) bool { return strings.HasPrefix(name, prefix) }) {
			read = append(read, reference.Token{Name: name, Value: token.Value})
		}
	}
	if len(read) == 0 {
		return "", false
	}
	var b strings.Builder
	b.WriteString("// Ported by go run ./scripts/port-records from reference/asc/results/tokens.go: the tokens a look table or a sweep names.\n")
	b.WriteString("import type { AscTokens } from \"../../../test/harness/record.ts\";\n\n")
	fmt.Fprintf(&b, "export const tokens = {\n  file: %s,\n  browser: %s,\n  date: %s,\n  tokens: {\n",
		q("reference/asc/records/tokens.ts"), q(asc.Tokens.Browser), q(asc.Tokens.Date))
	for _, token := range read {
		fmt.Fprintf(&b, "    %s: %s,\n", q(token.Name), q(token.Value))
	}
	b.WriteString("  },\n} as const satisfies AscTokens;\n")
	return b.String(), true
}
