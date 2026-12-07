package kit

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestTailwindEntryWritesTailwindTheClassesTheSourcesAndTheSheet(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		root  string
		sheet Sheet
		want  string
	}{
		{
			name: "sources, classes and imports",
			root: "/repo",
			sheet: Sheet{
				CSS:     "@import \"fonts.css\";\n@import \"parts/site/btn/btn.css\";\n.extra { color: red; }",
				Classes: "cui-h1 bg-secondary",
				Sources: []string{"parts/site/btn/examples", "parts/site/card/examples"},
			},
			want: "@import \"tailwindcss\" source(none);\n" +
				"@source inline(\"cui-h1 bg-secondary\");\n" +
				"@source \"/repo/parts/site/btn/examples\";\n" +
				"@source \"/repo/parts/site/card/examples\";\n" +
				"@import \"/repo/fonts.css\";\n" +
				"@import \"/repo/parts/site/btn/btn.css\";\n" +
				".extra { color: red; }\n",
		},
		{
			name:  "no source and a class with quotes",
			root:  "/work/tree",
			sheet: Sheet{CSS: `@import "index.css";`, Classes: `a "b"`},
			want:  "@import \"tailwindcss\" source(none);\n@source inline(\"a \\\"b\\\"\");\n@import \"/work/tree/index.css\";\n",
		},
	} {
		got, err := tailwindEntry(tc.root, tc.sheet)
		if err != nil {
			t.Fatalf("compileEntry(%s): %v", tc.name, err)
		}
		if got != tc.want {
			t.Errorf("compileEntry(%s) =\n%s\nwant:\n%s", tc.name, got, tc.want)
		}
	}
}

func TestDistInputsListsASetsPartsSheetsImportsAndSources(t *testing.T) {
	t.Parallel()
	parts := []Part{
		{Set: "site", Name: "alpha", Dir: "parts/site/alpha"},
		{Set: "console", Name: "bar", Dir: "parts/console/bar"},
		{Set: "site", Name: "card", Dir: "parts/site/card"},
	}
	for _, tc := range []struct {
		name        string
		set         string
		wantSheets  []string
		wantImports []string
		wantSources []string
	}{
		{
			name:       "site",
			set:        "site",
			wantSheets: []string{"type.css", "parts/site/alpha/alpha.css", "parts/site/card/card.css"},
			wantImports: []string{
				"fonts.css",
				"index.css",
				"parts/site/alpha/alpha.css",
				"parts/site/card/card.css",
				"site.css",
			},
			wantSources: []string{"parts/site/alpha/examples", "parts/site/card/examples"},
		},
		{
			name:        "a set with no part",
			set:         "other",
			wantSheets:  []string{"type.css"},
			wantImports: []string{"fonts.css", "index.css", "other.css"},
		},
	} {
		sheets, imports, sources := distInputs(tc.set, parts)
		if !slices.Equal(sheets, tc.wantSheets) || !slices.Equal(imports, tc.wantImports) || !slices.Equal(sources, tc.wantSources) {
			t.Errorf("distInputs(%s) = (%q, %q, %q), want (%q, %q, %q)", tc.name, sheets, imports, sources, tc.wantSheets, tc.wantImports, tc.wantSources)
		}
	}
}

// Parts takes a directory under components/<set>/ as a part, never a file beside the directories
func TestPartsInListsEachDirectoryUnderASetByName(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"components/site/nav", "components/console/alert", "components/site"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "components/site/notes.txt"), []byte("not a part"), 0o644); err != nil {
		t.Fatalf("write the file beside the parts: %v", err)
	}
	got, err := partsIn(root)
	if err != nil {
		t.Fatalf("partsIn(%s): %v", root, err)
	}
	sets := map[string]Set{}
	for _, set := range Sets {
		sets[set.Name] = set
	}
	want := []Part{
		{Set: "console", Name: "alert", Dir: "components/console/alert", Frame: sets["console"].Frame, Surfaces: sets["console"].Surfaces},
		{Set: "site", Name: "nav", Dir: "components/site/nav", Frame: sets["site"].Frame, Surfaces: sets["site"].Surfaces},
	}
	if len(got) != len(want) {
		t.Fatalf("partsIn(%s) = %+v, want %+v", root, got, want)
	}
	for i := range want {
		if got[i].Set != want[i].Set || got[i].Name != want[i].Name || got[i].Dir != want[i].Dir || got[i].Frame != want[i].Frame || !slices.Equal(got[i].Surfaces, want[i].Surfaces) {
			t.Errorf("partsIn(%s)[%d] = %+v, want %+v", root, i, got[i], want[i])
		}
	}
}

func TestPartsInNamesASetWithNoDirectory(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "components/site"), 0o755); err != nil {
		t.Fatalf("mkdir components/site: %v", err)
	}
	_, err := partsIn(root)
	want := "kit: parts: open " + filepath.Join(root, "components/console") + ": "
	if err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("partsIn(%s) = %v, want %q and the system's reason", root, err, want)
	}
}

func TestExtractUtilitiesNamesEachCuiUtility(t *testing.T) {
	t.Parallel()
	css := []byte(`
@utility cui-title-1 {
  font-size: 28px;
}
  @utility cui-indented {
    color: red;
  }
@utility other-name {
  color: blue;
}
/* @utility cui-commented {} */
@utility cui-console_card-2 {
  display: block;
}
`)
	want := []string{"cui-title-1", "cui-console_card-2"}
	if got := extractUtilities(css); !slices.Equal(got, want) {
		t.Errorf("extractUtilities(five utilities) = %q, want %q", got, want)
	}
}

func TestDistSheetImportsEachSheetAndJoinsTheClasses(t *testing.T) {
	t.Parallel()
	sources := []string{"parts/site/alpha/examples"}
	got := distSheet([]string{"fonts.css", "index.css", "site.css"}, []string{"cui-body", "cui-caption"}, sources)
	wantCSS, wantClasses := "@import \"fonts.css\";\n@import \"index.css\";\n@import \"site.css\";", "cui-body cui-caption"
	if got.CSS != wantCSS || got.Classes != wantClasses || !slices.Equal(got.Sources, sources) {
		t.Errorf("distSheet(three sheets, two classes) = %+v, want CSS %q, Classes %q and the sources", got, wantCSS, wantClasses)
	}
}

func TestWriteAllWritesEachSetsSheetThenTheZolaSheet(t *testing.T) {
	root := t.TempDir()
	var called []string
	dist := func(set string) (string, error) {
		called = append(called, "dist:"+set)
		return "/* " + set + " */\n", nil
	}
	zola := func() (string, error) {
		called = append(called, "zola")
		return "/* zola */\n", nil
	}
	if err := writeAll(root, []Set{{Name: "site"}, {Name: "console"}}, dist, zola); err != nil {
		t.Fatalf("writeAll(site, console): %v", err)
	}
	if want := []string{"dist:site", "dist:console", "zola"}; !slices.Equal(called, want) {
		t.Errorf("writeAll built %q, want %q", called, want)
	}
	for relPath, want := range map[string]string{
		"dist/site.css":                "/* site */\n",
		"dist/console.css":             "/* console */\n",
		"zola/static/ciderui-zola.css": "/* zola */\n",
	} {
		got, err := os.ReadFile(filepath.Join(root, relPath))
		if err != nil {
			t.Fatalf("read %s: %v", relPath, err)
		}
		if string(got) != want {
			t.Errorf("writeAll wrote %q to %s, want %q", got, relPath, want)
		}
	}
}

// a build that fails ends the run with its error, the builds after it not run
func TestWriteAllStopsAtAFailingBuild(t *testing.T) {
	sentinel := errors.New("compile boom")
	for _, tc := range []struct {
		name string
		dist func(string) (string, error)
		zola func() (string, error)
	}{
		{
			name: "a set's",
			dist: func(string) (string, error) { return "", sentinel },
			zola: func() (string, error) {
				t.Error("writeAll built the zola sheet after a set's build failed")
				return "", nil
			},
		},
		{
			name: "the zola sheet's",
			dist: func(string) (string, error) { return "ok", nil },
			zola: func() (string, error) { return "", sentinel },
		},
	} {
		err := writeAll(t.TempDir(), []Set{{Name: "site"}}, tc.dist, tc.zola)
		if !errors.Is(err, sentinel) {
			t.Errorf("writeAll with %s build failing = %v, want %v", tc.name, err, sentinel)
		}
	}
}

// every sheet is built before one is written: a build that fails leaves dist/ as it was
func TestWriteAllWritesNoSheetWhenALaterBuildFails(t *testing.T) {
	sentinel := errors.New("compile boom")
	dist := func(set string) (string, error) {
		if set == "console" {
			return "", sentinel
		}
		return "/* " + set + " */\n", nil
	}
	zola := func() (string, error) { return "/* zola */\n", nil }
	root := t.TempDir()
	if err := writeAll(root, []Set{{Name: "site"}, {Name: "console"}}, dist, zola); !errors.Is(err, sentinel) {
		t.Fatalf("writeAll with the console build failing = %v, want %v", err, sentinel)
	}
	for _, sheet := range []string{"dist/site.css", "zola/static/ciderui-zola.css"} {
		if _, err := os.Stat(filepath.Join(root, sheet)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("after the console build failed, %s reads back with %v, want %v", sheet, err, os.ErrNotExist)
		}
	}
}

// a sheet the build cannot write fails the run, named by its path
func TestWriteAllFailsWhenASheetCannotBeWritten(t *testing.T) {
	dist := func(string) (string, error) { return "ok", nil }
	zola := func() (string, error) { return "ok", nil }
	for _, tc := range []struct {
		name  string
		block func(root string) error
	}{
		{name: "a set's sheet", block: func(root string) error { return os.MkdirAll(filepath.Join(root, "dist", "site.css"), 0o755) }},
		{name: "the zola sheet", block: func(root string) error {
			return os.MkdirAll(filepath.Join(root, "zola", "static", "ciderui-zola.css"), 0o755)
		}},
	} {
		root := t.TempDir()
		if err := tc.block(root); err != nil {
			t.Fatalf("make %s a directory: %v", tc.name, err)
		}
		if err := writeAll(root, []Set{{Name: "site"}}, dist, zola); err == nil {
			t.Errorf("writeAll with %s a directory = nil, want an error naming it", tc.name)
		}
	}
}

// a part with three files in its examples, one not a page
func writeExamples(t *testing.T, root string) Part {
	t.Helper()
	part := Part{Set: "site", Name: "x", Dir: "components/site/x"}
	dir := filepath.Join(root, part.Dir, "examples")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	for _, file := range []string{"second.html", "first.html", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte("<p>"+file+"</p>"), 0o644); err != nil {
			t.Fatalf("write %s: %v", file, err)
		}
	}
	return part
}

// a part's examples are its .html files, by name
func TestExampleFilesInListsAPartsPagesByName(t *testing.T) {
	root := t.TempDir()
	part := writeExamples(t, root)
	got, err := exampleFilesIn(root, part)
	want := []string{"first.html", "second.html"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("exampleFilesIn(%s) = (%q, %v), want (%q, nil)", part.Dir, got, err, want)
	}
}

func TestExampleHTMLInReadsAnExamplesMarkup(t *testing.T) {
	root := t.TempDir()
	part := writeExamples(t, root)
	got, err := exampleHTMLIn(root, part, "first.html")
	want := "<p>first.html</p>"
	if err != nil || got != want {
		t.Errorf("exampleHTMLIn(%s, first.html) = (%q, %v), want (%q, nil)", part.Dir, got, err, want)
	}
}

// a console example with no surface asked for is set in the console page, a site one in nothing
func TestFramedSetsAnExampleInItsSetsFrame(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		set  string
		want string
	}{
		{set: "site", want: "<p>example</p>"},
		{set: "console", want: `<div class="cui-console-page"><p>example</p></div>`},
	} {
		var part Part
		for _, set := range Sets {
			if set.Name == tc.set {
				part = Part{Set: set.Name, Frame: set.Frame}
			}
		}
		if got := framed(part, "<p>example</p>"); got != tc.want {
			t.Errorf("framed(a %s part, <p>example</p>) = %q, want %q", tc.set, got, tc.want)
		}
	}
}

// a reference site's directory is reference/<site> under the root and its records' directory under
// it, for every site the repository holds records for
func TestReferenceDirAndResultsDirNameASitesDirectories(t *testing.T) {
	results, err := filepath.Glob(filepath.Join(Root, "reference", "*", "results"))
	if err != nil {
		t.Fatalf("glob reference/*/results: %v", err)
	}
	if len(results) == 0 {
		t.Fatalf("reference/*/results names no directory")
	}
	for _, want := range results {
		site := filepath.Base(filepath.Dir(want))
		if got := ReferenceDir(site); got != filepath.Dir(want) {
			t.Errorf("ReferenceDir(%q) = %q, want %q", site, got, filepath.Dir(want))
		}
		if got := ResultsDir(site); got != want {
			t.Errorf("ResultsDir(%q) = %q, want %q", site, got, want)
		}
	}
}
