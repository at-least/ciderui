// Package kit is the repository's layout and its Tailwind builds: the parts, the
// stylesheets the tests and dist/ compile, and a site's own utilities' sheet.
package kit

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/at-least/ciderui/internal/pinned"
)

// Root walks up from the working directory rather than compile path so binaries run in copies or other machines.
var Root = func() string {
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	for {
		mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && strings.HasPrefix(string(mod), "module github.com/at-least/ciderui\n") {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			panic("kit: no github.com/at-least/ciderui go.mod above " + dir)
		}
		dir = parent
	}
}()

type Surface struct {
	Name, Open, Close string
}

// A Set is one of the kit's sets, the parts under components/<name>. Surfaces are its
// scheme and card grounds, every one: axe audits each example on each. Frame is what an
// example is set in when no surface is asked for.
type Set struct {
	Name     string
	Frame    Surface
	Surfaces []Surface
}

var Sets = []Set{
	{
		Name: "site",
		Surfaces: []Surface{
			{"page", `<div class="cui-light">`, `</div>`},
			{"dark", `<div class="cui-dark">`, `</div>`},
		},
	},
	{
		Name:  "console",
		Frame: Surface{Open: `<div class="cui-console-page">`, Close: `</div>`},
		Surfaces: []Surface{
			{"page", `<div class="cui-console-page">`, `</div>`},
			{"dark", `<div class="cui-console-page cui-dark">`, `</div>`},
			{"card", `<div class="cui-console-page"><div class="cui-console-card">`, `</div></div>`},
			{"card dark", `<div class="cui-console-page cui-dark"><div class="cui-console-card">`, `</div></div>`},
		},
	},
}

type Part struct {
	Set      string
	Name     string
	Dir      string
	Frame    Surface
	Surfaces []Surface
}

// Parts returns components sorted by name, pinning CSS import order for equal-specificity rules.
func Parts() ([]Part, error) { return partsIn(Root) }

func partsIn(root string) ([]Part, error) {
	var parts []Part
	for _, set := range Sets {
		entries, err := os.ReadDir(filepath.Join(root, "components", set.Name))
		if err != nil {
			return nil, fmt.Errorf("kit: parts: %w", err)
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			parts = append(parts, Part{Set: set.Name, Name: entry.Name(), Dir: "components/" + set.Name + "/" + entry.Name(), Frame: set.Frame, Surfaces: set.Surfaces})
		}
	}
	slices.SortStableFunc(parts, func(left, right Part) int { return strings.Compare(left.Name, right.Name) })
	return parts, nil
}

// entry, a file of its own: `@import` resolves from where it sits. Minified,
// as a site ships it.
func tailwind(entry string) (string, error) {
	tools := pinned.Tools
	if tools == nil {
		return "", errors.New("kit: the pinned tools are not built: a main, or a test binary's TestMain, builds pinned.Tools")
	}
	dir, err := os.MkdirTemp("", "ciderui-out-")
	if err != nil {
		return "", fmt.Errorf("kit: %w", err)
	}
	defer os.RemoveAll(dir)
	out := filepath.Join(dir, "out.css")
	if err = tools.RunTailwind(entry, out); err != nil {
		return "", fmt.Errorf("kit: %s: %w", entry, err)
	}
	css, err := os.ReadFile(out)
	if err != nil {
		return "", fmt.Errorf("kit: %w", err)
	}
	return string(css), nil
}

type Sheet struct {
	CSS     string
	Classes string
	Sources []string
}

var importPath = regexp.MustCompile(`@import "([^"]+)"`)

func tailwindEntry(root string, sheet Sheet) (string, error) {
	classes, err := json.Marshal(sheet.Classes)
	if err != nil {
		return "", fmt.Errorf("kit: %w", err)
	}
	var entry strings.Builder
	// the standalone binary's own Tailwind: dist/ byte-identical to the npm
	// CLI's build from node_modules/tailwindcss/index.css
	entry.WriteString(`@import "tailwindcss" source(none);` + "\n")
	fmt.Fprintf(&entry, "@source inline(%s);\n", classes)
	for _, src := range sheet.Sources {
		fmt.Fprintf(&entry, "@source %q;\n", filepath.Join(root, src))
	}
	entry.WriteString(importPath.ReplaceAllStringFunc(sheet.CSS, func(match string) string {
		return fmt.Sprintf("@import %q", filepath.Join(root, importPath.FindStringSubmatch(match)[1]))
	}))
	entry.WriteString("\n")
	return entry.String(), nil
}

func tailwindSource(entry string) (string, error) {
	dir, err := os.MkdirTemp("", "ciderui-entry-")
	if err != nil {
		return "", fmt.Errorf("kit: %w", err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "entry.css")
	if err := os.WriteFile(path, []byte(entry), 0o644); err != nil {
		return "", fmt.Errorf("kit: %w", err)
	}
	return tailwind(path)
}

func Compile(sheet Sheet) (string, error) {
	entry, err := tailwindEntry(Root, sheet)
	if err != nil {
		return "", err
	}
	return tailwindSource(entry)
}

func CompileOwnSheet(classes string) (string, error) {
	return tailwindSource(pinned.UtilitiesEntry(filepath.Join(Root, "utilities.css"), fmt.Sprintf("inline(%q)", classes)))
}

func Shipped(set string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(Root, "dist", set+".css"))
	if err != nil {
		return "", fmt.Errorf("kit: %w", err)
	}
	return string(raw), nil
}

var utilityName = regexp.MustCompile(`(?m)^@utility (cui-[\w-]+)`)

func distInputs(set string, parts []Part) (utilitySheets, imports, sources []string) {
	utilitySheets = []string{"type.css"}
	imports = []string{"fonts.css", "index.css"}
	for _, part := range parts {
		if part.Set != set {
			continue
		}
		sheet := part.Dir + "/" + part.Name + ".css"
		utilitySheets = append(utilitySheets, sheet)
		imports = append(imports, sheet)
		sources = append(sources, part.Dir+"/examples")
	}
	imports = append(imports, set+".css")
	return utilitySheets, imports, sources
}

func extractUtilities(css []byte) []string {
	var names []string
	for _, match := range utilityName.FindAllSubmatch(css, -1) {
		names = append(names, string(match[1]))
	}
	return names
}

func distSheet(imports, classes, sources []string) Sheet {
	css := make([]string, 0, len(imports))
	for _, sheet := range imports {
		css = append(css, fmt.Sprintf("@import %q;", sheet))
	}
	return Sheet{
		CSS:     strings.Join(css, "\n"),
		Classes: strings.Join(classes, " "),
		Sources: sources,
	}
}

func compileDist(set string) (string, error) {
	all, err := Parts()
	if err != nil {
		return "", err
	}
	utilitySheets, imports, sources := distInputs(set, all)
	var classes []string
	for _, sheet := range utilitySheets {
		raw, err := os.ReadFile(filepath.Join(Root, sheet))
		if err != nil {
			return "", fmt.Errorf("kit: %w", err)
		}
		classes = append(classes, extractUtilities(raw)...)
	}
	return Compile(distSheet(imports, classes, sources))
}

func compileZolaTheme() (string, error) {
	return tailwind(filepath.Join(Root, "zola/css/ciderui-zola.css"))
}

func WriteAll() error {
	return writeAll(Root, Sets, compileDist, compileZolaTheme)
}

func writeAll(root string, sets []Set, buildDist func(string) (string, error), buildZola func() (string, error)) error {
	distDir, zolaDir := filepath.Join(root, "dist"), filepath.Join(root, "zola/static")
	var built []builtSheet
	for _, set := range sets {
		css, err := buildDist(set.Name)
		if err != nil {
			return err
		}
		built = append(built, builtSheet{path: filepath.Join(distDir, set.Name+".css"), css: css})
	}
	zolaCSS, err := buildZola()
	if err != nil {
		return err
	}
	built = append(built, builtSheet{path: filepath.Join(zolaDir, "ciderui-zola.css"), css: zolaCSS})
	for _, dir := range []string{distDir, zolaDir} {
		if mkdirErr := os.MkdirAll(dir, 0o755); mkdirErr != nil {
			return fmt.Errorf("kit: %w", mkdirErr)
		}
	}
	// each sheet is written beside its file and takes the file's name once every one is written: a
	// write that fails midway leaves each file as it was. A name not yet placed goes with the return
	written := make([]string, len(built))
	defer func() {
		for _, name := range written {
			os.Remove(name)
		}
	}()
	for i, sheet := range built {
		if written[i], err = sheet.write(); err != nil {
			return err
		}
	}
	for i, sheet := range built {
		if err := os.Rename(written[i], sheet.path); err != nil {
			return fmt.Errorf("kit: %w", err)
		}
		written[i] = ""
	}
	return nil
}

// A builtSheet is a compiled stylesheet on its way to the file path names.
type builtSheet struct {
	path string
	css  string
}

// write writes the sheet to a name of its own beside its file and returns the name. The file, where there is
// one, gives the permissions the new one takes; a directory in its place is refused here, before any sheet
// is placed
func (s builtSheet) write() (string, error) {
	mode := fs.FileMode(0o644)
	if info, err := os.Stat(s.path); err == nil {
		if info.IsDir() {
			return "", fmt.Errorf("kit: %s is a directory", s.path)
		}
		mode = info.Mode().Perm()
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("kit: %w", err)
	}
	file, err := os.CreateTemp(filepath.Dir(s.path), "."+filepath.Base(s.path)+"-*")
	if err != nil {
		return "", fmt.Errorf("kit: %w", err)
	}
	name := file.Name()
	if _, err = file.WriteString(s.css); err != nil {
		file.Close()
		os.Remove(name)
		return "", fmt.Errorf("kit: write %s: %w", s.path, err)
	}
	if err = file.Chmod(mode); err != nil {
		file.Close()
		os.Remove(name)
		return "", fmt.Errorf("kit: %w", err)
	}
	if err = file.Close(); err != nil {
		os.Remove(name)
		return "", fmt.Errorf("kit: %w", err)
	}
	return name, nil
}

// ReferenceDir is the directory of a reference site's pages and results: reference/<site>.
func ReferenceDir(site string) string { return filepath.Join(Root, "reference", site) }

// ResultsDir is where a reference site's records are written: reference/<site>/results.
func ResultsDir(site string) string { return filepath.Join(ReferenceDir(site), "results") }

func ExampleFiles(part Part) ([]string, error) { return exampleFilesIn(Root, part) }

func exampleFilesIn(root string, part Part) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, part.Dir, "examples"))
	if err != nil {
		return nil, fmt.Errorf("kit: %w", err)
	}
	var files []string
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".html") {
			files = append(files, entry.Name())
		}
	}
	return files, nil
}

func ExampleHTML(part Part, file string) (string, error) { return exampleHTMLIn(Root, part, file) }

func exampleHTMLIn(root string, part Part, file string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(root, part.Dir, "examples", file))
	if err != nil {
		return "", fmt.Errorf("kit: %w", err)
	}
	return string(raw), nil
}

func FramedExampleHTML(part Part, file string) (string, error) {
	html, err := ExampleHTML(part, file)
	if err != nil {
		return "", err
	}
	return framed(part, html), nil
}

func framed(part Part, html string) string { return part.Frame.Open + html + part.Frame.Close }
