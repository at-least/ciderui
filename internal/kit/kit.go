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

// Repo is a checkout of this repository, by the directory that holds its go.mod.
type Repo struct {
	Root string
}

// FindRepo walks up from dir, not from the compile path, so a binary runs in a copy or on another machine.
func FindRepo(dir string) (Repo, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return Repo{}, fmt.Errorf("kit: %w", err)
	}
	for {
		mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && strings.HasPrefix(string(mod), "module github.com/at-least/ciderui\n") {
			return Repo{Root: dir}, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return Repo{}, fmt.Errorf("kit: no github.com/at-least/ciderui go.mod above %s", dir)
		}
		dir = parent
	}
}

type Surface struct {
	Name, Open, Close string
}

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
func (r Repo) Parts() ([]Part, error) {
	var parts []Part
	for _, set := range Sets {
		entries, err := os.ReadDir(filepath.Join(r.Root, "components", set.Name))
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

// entry is a file of its own: `@import` resolves from where it sits
func tailwind(tools *pinned.Cache, entry string) (string, error) {
	dir, err := os.MkdirTemp("", "ciderui-out-")
	if err != nil {
		return "", fmt.Errorf("kit: %w", err)
	}
	defer os.RemoveAll(dir)
	out := filepath.Join(dir, "out.css")
	tailwind, err := tools.FetchTailwind()
	if err != nil {
		return "", fmt.Errorf("kit: %s: %w", entry, err)
	}
	if err = tailwind.Run(entry, out); err != nil {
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

func tailwindSource(tools *pinned.Cache, entry string) (string, error) {
	dir, err := os.MkdirTemp("", "ciderui-entry-")
	if err != nil {
		return "", fmt.Errorf("kit: %w", err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "entry.css")
	if err := os.WriteFile(path, []byte(entry), 0o644); err != nil {
		return "", fmt.Errorf("kit: %w", err)
	}
	return tailwind(tools, path)
}

func (r Repo) Compile(tools *pinned.Cache, sheet Sheet) (string, error) {
	entry, err := tailwindEntry(r.Root, sheet)
	if err != nil {
		return "", err
	}
	return tailwindSource(tools, entry)
}

func (r Repo) CompileOwnSheet(tools *pinned.Cache, classes string) (string, error) {
	return tailwindSource(tools, pinned.UtilitiesEntry(filepath.Join(r.Root, "utilities.css"), fmt.Sprintf("inline(%q)", classes)))
}

func (r Repo) Shipped(set string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(r.Root, "dist", set+".css"))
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

func (r Repo) compileDist(tools *pinned.Cache, set string) (string, error) {
	all, err := r.Parts()
	if err != nil {
		return "", err
	}
	utilitySheets, imports, sources := distInputs(set, all)
	var classes []string
	for _, sheet := range utilitySheets {
		raw, err := os.ReadFile(filepath.Join(r.Root, sheet))
		if err != nil {
			return "", fmt.Errorf("kit: %w", err)
		}
		classes = append(classes, extractUtilities(raw)...)
	}
	return r.Compile(tools, distSheet(imports, classes, sources))
}

// WriteAll compiles dist/'s sheets and the Zola theme's, then writes them
func (r Repo) WriteAll(tools *pinned.Cache) error {
	return writeAll(r.Root, Sets,
		func(set string) (string, error) { return r.compileDist(tools, set) },
		func() (string, error) { return tailwind(tools, filepath.Join(r.Root, "zola/css/ciderui-zola.css")) })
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
	written := make([]string, len(built))
	moved := 0
	defer func() {
		for _, name := range written[moved:] {
			os.Remove(name)
		}
	}()
	for i, sheet := range built {
		if written[i], err = sheet.writeTemp(); err != nil {
			return err
		}
	}
	moved, err = replaceSheets(root, built, written)
	return err
}

// replaceSheets renames each written file onto its sheet, in order, and says how many it moved. Several renames
// cannot be one: a failure after the first names the sheets already replaced
func replaceSheets(root string, built []builtSheet, written []string) (int, error) {
	var replaced []string
	for i, sheet := range built {
		rel, err := filepath.Rel(root, sheet.path)
		if err != nil {
			return i, fmt.Errorf("kit: %w", err)
		}
		rel = filepath.ToSlash(rel)
		if err := os.Rename(written[i], sheet.path); err != nil {
			if len(replaced) == 0 {
				return i, fmt.Errorf("kit: %s: %w", rel, err)
			}
			return i, fmt.Errorf("kit: %s: %w; already replaced: %s", rel, err, strings.Join(replaced, ", "))
		}
		replaced = append(replaced, rel)
	}
	return len(built), nil
}

type builtSheet struct {
	path string
	css  string
}

// writeTemp writes the sheet beside its path, under a hidden temporary name and with the mode of the sheet it will
// replace, and returns that name.
func (s builtSheet) writeTemp() (string, error) {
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

func (r Repo) ReferenceDir(site string) string { return filepath.Join(r.Root, "reference", site) }

func (r Repo) ResultsDir(site string) string { return filepath.Join(r.ReferenceDir(site), "results") }

func (r Repo) ExampleFiles(part Part) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(r.Root, part.Dir, "examples"))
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

func (r Repo) ExampleHTML(part Part, file string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(r.Root, part.Dir, "examples", file))
	if err != nil {
		return "", fmt.Errorf("kit: %w", err)
	}
	return string(raw), nil
}

func (r Repo) FramedExampleHTML(part Part, file string) (string, error) {
	html, err := r.ExampleHTML(part, file)
	if err != nil {
		return "", err
	}
	return framed(part, html), nil
}

func framed(part Part, html string) string { return part.Frame.Open + html + part.Frame.Close }
