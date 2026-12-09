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
			t.Fatalf("tailwindEntry(%s): %v", tc.name, err)
		}
		if got != tc.want {
			t.Errorf("tailwindEntry(%s) =\n%s\nwant:\n%s", tc.name, got, tc.want)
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

func TestPartsListsEachDirectoryUnderASetByName(t *testing.T) {
	root := t.TempDir()
	// one site part named between the console set's two: the sets' order, an order by name and an order by
	// set then name each give another list
	for _, dir := range []string{"components/site/beta", "components/console/gamma", "components/console/alpha", "components/site"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "components/site/notes.txt"), []byte("not a part"), 0o644); err != nil {
		t.Fatalf("write the file beside the parts: %v", err)
	}
	got, err := Repo{Root: root}.Parts()
	if err != nil {
		t.Fatalf("Repo{%s}.Parts(): %v", root, err)
	}
	sets := map[string]Set{}
	for _, set := range Sets {
		sets[set.Name] = set
	}
	want := []Part{
		{Set: "console", Name: "alpha", Dir: "components/console/alpha", Frame: sets["console"].Frame, Surfaces: sets["console"].Surfaces},
		{Set: "site", Name: "beta", Dir: "components/site/beta", Frame: sets["site"].Frame, Surfaces: sets["site"].Surfaces},
		{Set: "console", Name: "gamma", Dir: "components/console/gamma", Frame: sets["console"].Frame, Surfaces: sets["console"].Surfaces},
	}
	if len(got) != len(want) {
		t.Fatalf("Repo{%s}.Parts() = %+v, want %+v", root, got, want)
	}
	for i := range want {
		if got[i].Set != want[i].Set || got[i].Name != want[i].Name || got[i].Dir != want[i].Dir || got[i].Frame != want[i].Frame || !slices.Equal(got[i].Surfaces, want[i].Surfaces) {
			t.Errorf("Repo{%s}.Parts()[%d] = %+v, want %+v", root, i, got[i], want[i])
		}
	}
}

func TestPartsNamesASetWithNoDirectory(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "components/site"), 0o755); err != nil {
		t.Fatalf("mkdir components/site: %v", err)
	}
	_, err := Repo{Root: root}.Parts()
	want := "kit: parts: open " + filepath.Join(root, "components/console") + ": "
	if err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("Repo{%s}.Parts() = %v, want %q and the system's reason", root, err, want)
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

func TestWriteAllStopsAtAFailingBuild(t *testing.T) {
	sentinel := errors.New("compile boom")
	for _, tc := range []struct {
		name      string
		distErr   error
		zolaErr   error
		wantBuilt []string
	}{
		{name: "a set's", distErr: sentinel, zolaErr: nil, wantBuilt: []string{"dist:site"}},
		{name: "the zola sheet's", distErr: nil, zolaErr: sentinel, wantBuilt: []string{"dist:site", "dist:console", "zola"}},
	} {
		var built []string
		dist := func(set string) (string, error) {
			built = append(built, "dist:"+set)
			return "ok", tc.distErr
		}
		zola := func() (string, error) {
			built = append(built, "zola")
			return "ok", tc.zolaErr
		}
		err := writeAll(t.TempDir(), []Set{{Name: "site"}, {Name: "console"}}, dist, zola)
		if !errors.Is(err, sentinel) || !slices.Equal(built, tc.wantBuilt) {
			t.Errorf("writeAll with %s build failing = %v after building %q, want %v after building %q", tc.name, err, built, sentinel, tc.wantBuilt)
		}
	}
}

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

func TestWriteAllFailsWhenASheetCannotBeWritten(t *testing.T) {
	dist := func(string) (string, error) { return "ok", nil }
	zola := func() (string, error) { return "ok", nil }
	for _, tc := range []struct {
		name  string
		sheet string
	}{{name: "a set's sheet", sheet: "dist/site.css"}, {name: "the zola sheet", sheet: "zola/static/ciderui-zola.css"}} {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, tc.sheet), 0o755); err != nil {
			t.Fatalf("make %s a directory: %v", tc.sheet, err)
		}
		want := "kit: " + filepath.Join(root, tc.sheet) + " is a directory"
		if err := writeAll(root, []Set{{Name: "site"}}, dist, zola); err == nil || err.Error() != want {
			t.Errorf("writeAll with %s a directory = %v, want %q", tc.sheet, err, want)
		}
	}
}

func TestWriteAllLeavesEachSheetAsItWasWhenTheLastCannotBeWritten(t *testing.T) {
	root := t.TempDir()
	old := map[string]string{"dist/site.css": "/* old site */\n", "zola/static/ciderui-zola.css": "/* old zola */\n"}
	for relPath, content := range old {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, relPath)), 0o755); err != nil {
			t.Fatalf("mkdir the directory of %s: %v", relPath, err)
		}
		if err := os.WriteFile(filepath.Join(root, relPath), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", relPath, err)
		}
	}
	blocked := filepath.Join(root, "zola", "static", "ciderui-zola.css")
	if err := os.Remove(blocked); err != nil {
		t.Fatalf("remove the old zola sheet: %v", err)
	}
	if err := os.MkdirAll(blocked, 0o755); err != nil {
		t.Fatalf("make the zola sheet's path a directory: %v", err)
	}
	dist := func(string) (string, error) { return "/* new */\n", nil }
	zola := func() (string, error) { return "/* new */\n", nil }
	if err := writeAll(root, []Set{{Name: "site"}}, dist, zola); err == nil {
		t.Errorf("writeAll with the zola sheet a directory = nil, want an error")
	}
	if got, err := os.ReadFile(filepath.Join(root, "dist/site.css")); err != nil || string(got) != old["dist/site.css"] {
		t.Errorf("dist/site.css after the zola sheet could not be written = (%q, %v), want (%q, nil)", got, err, old["dist/site.css"])
	}
	entries, err := os.ReadDir(filepath.Join(root, "dist"))
	if err != nil {
		t.Fatalf("ReadDir(dist): %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "site.css" {
		names := make([]string, len(entries))
		for i, entry := range entries {
			names[i] = entry.Name()
		}
		t.Errorf("dist/ after the zola sheet could not be written holds %q, want [site.css] alone", names)
	}
}

func TestWriteAllKeepsThePermissionsOfASheetItReplaces(t *testing.T) {
	root := t.TempDir()
	sheet := filepath.Join(root, "dist", "site.css")
	if err := os.MkdirAll(filepath.Dir(sheet), 0o755); err != nil {
		t.Fatalf("mkdir dist: %v", err)
	}
	if err := os.WriteFile(sheet, []byte("/* old */\n"), 0o600); err != nil {
		t.Fatalf("write the old dist/site.css: %v", err)
	}
	dist := func(string) (string, error) { return "/* new */\n", nil }
	zola := func() (string, error) { return "/* zola */\n", nil }
	if err := writeAll(root, []Set{{Name: "site"}}, dist, zola); err != nil {
		t.Fatalf("writeAll over a sheet of mode 0600: %v", err)
	}
	info, err := os.Stat(sheet)
	if err != nil {
		t.Fatalf("Stat(dist/site.css): %v", err)
	}
	if got, want := info.Mode().Perm(), os.FileMode(0o600); got != want {
		t.Errorf("dist/site.css's permissions after writeAll = %o, want %o", got, want)
	}
}

func TestWriteAllWritesANewSheetWithMode0644(t *testing.T) {
	root := t.TempDir()
	dist := func(string) (string, error) { return "/* new */\n", nil }
	zola := func() (string, error) { return "/* new */\n", nil }
	if err := writeAll(root, []Set{{Name: "site"}}, dist, zola); err != nil {
		t.Fatalf("writeAll into an empty tree: %v", err)
	}
	info, err := os.Stat(filepath.Join(root, "dist", "site.css"))
	if err != nil {
		t.Fatalf("Stat(dist/site.css): %v", err)
	}
	if got, want := info.Mode().Perm(), os.FileMode(0o644); got != want {
		t.Errorf("a new dist/site.css's permissions = %o, want %o", got, want)
	}
}

func TestExampleFilesRefusesAPartWithNoExamples(t *testing.T) {
	root := t.TempDir()
	part := Part{Set: "site", Name: "x", Dir: "components/site/x"}
	_, err := Repo{Root: root}.ExampleFiles(part)
	if want := "kit: open " + filepath.Join(root, "components/site/x/examples"); err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("ExampleFiles(a part with no examples) = %v, want an error starting %q", err, want)
	}
}

func thisRepo(t *testing.T) Repo {
	t.Helper()
	repo, err := FindRepo(".")
	if err != nil {
		t.Fatalf("FindRepo(.): %v", err)
	}
	return repo
}

func aConsolePart(t *testing.T, repo Repo) (Part, string) {
	t.Helper()
	parts, err := repo.Parts()
	if err != nil {
		t.Fatalf("Parts() under the repository's root: %v", err)
	}
	for _, part := range parts {
		if part.Set != "console" {
			continue
		}
		files, err := repo.ExampleFiles(part)
		if err != nil {
			t.Fatalf("ExampleFiles(%s): %v", part.Name, err)
		}
		if len(files) == 0 {
			continue
		}
		return part, files[0]
	}
	t.Fatal("no part of the console set under the repository's root has an example page")
	return Part{}, ""
}

func TestExampleFilesAndExampleHTMLReadAPartsPagesUnderTheRoot(t *testing.T) {
	repo := thisRepo(t)
	part, file := aConsolePart(t, repo)
	entries, err := os.ReadDir(filepath.Join(repo.Root, part.Dir, "examples"))
	if err != nil {
		t.Fatalf("ReadDir(%s/examples): %v", part.Dir, err)
	}
	var want []string
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".html" {
			want = append(want, entry.Name())
		}
	}
	files, err := repo.ExampleFiles(part)
	if err != nil || !slices.Equal(files, want) {
		t.Errorf("ExampleFiles(%s) = (%q, %v), want (%q, nil)", part.Name, files, err, want)
	}
	markup, err := os.ReadFile(filepath.Join(repo.Root, part.Dir, "examples", file))
	if err != nil {
		t.Fatalf("ReadFile(%s/examples/%s): %v", part.Dir, file, err)
	}
	if got, err := repo.ExampleHTML(part, file); err != nil || got != string(markup) {
		t.Errorf("ExampleHTML(%s, %s) = (%d bytes, %v), want the file's %d bytes and no error", part.Name, file, len(got), err, len(markup))
	}
}

func TestFramedExampleHTMLFramesAConsolePartInTheConsolePage(t *testing.T) {
	repo := thisRepo(t)
	part, file := aConsolePart(t, repo)
	markup, err := os.ReadFile(filepath.Join(repo.Root, part.Dir, "examples", file))
	if err != nil {
		t.Fatalf("ReadFile(%s/examples/%s): %v", part.Dir, file, err)
	}
	if part.Frame.Open != `<div class="cui-console-page">` || part.Frame.Close != `</div>` {
		t.Fatalf("the console set's frame is %q…%q, want the console page's", part.Frame.Open, part.Frame.Close)
	}
	got, err := repo.FramedExampleHTML(part, file)
	if want := part.Frame.Open + string(markup) + part.Frame.Close; err != nil || got != want {
		t.Errorf("FramedExampleHTML(%s, %s) = (%q, %v), want (%q, nil)", part.Name, file, got, err, want)
	}
}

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

func TestReferenceDirAndResultsDirNameASitesDirectories(t *testing.T) {
	repo := thisRepo(t)
	results, err := filepath.Glob(filepath.Join(repo.Root, "reference", "*", "results"))
	if err != nil {
		t.Fatalf("glob reference/*/results: %v", err)
	}
	if len(results) == 0 {
		t.Fatalf("reference/*/results names no directory")
	}
	for _, want := range results {
		site := filepath.Base(filepath.Dir(want))
		if got := repo.ReferenceDir(site); got != filepath.Dir(want) {
			t.Errorf("ReferenceDir(%q) = %q, want %q", site, got, filepath.Dir(want))
		}
		if got := repo.ResultsDir(site); got != want {
			t.Errorf("ResultsDir(%q) = %q, want %q", site, got, want)
		}
	}
}

func TestShippedReadsASetsSheetFromDist(t *testing.T) {
	repo := thisRepo(t)
	for _, set := range Sets {
		want, err := os.ReadFile(filepath.Join(repo.Root, "dist", set.Name+".css"))
		if err != nil {
			t.Fatalf("ReadFile(dist/%s.css): %v", set.Name, err)
		}
		if got, err := repo.Shipped(set.Name); err != nil || got != string(want) {
			t.Errorf("Shipped(%s) = (%d bytes, %v), want dist/%s.css's %d bytes and no error", set.Name, len(got), err, set.Name, len(want))
		}
	}
	if got, err := repo.Shipped("no-such-set"); got != "" || !errors.Is(err, os.ErrNotExist) || !strings.HasPrefix(err.Error(), "kit: ") {
		t.Errorf("Shipped(no-such-set) = (%q, %v), want (\"\", the kit's error that the sheet does not exist)", got, err)
	}
}

func TestFindRepoWalksUpToThisModulesGoMod(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	deep := filepath.Join(root, "components", "site", "btn")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", deep, err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module github.com/at-least/ciderui\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	if got, err := FindRepo(deep); err != nil || got.Root != root {
		t.Errorf("FindRepo(%s) = (%+v, %v), want (%s, nil)", deep, got, err, root)
	}
}

func TestFindRepoRefusesADirectoryUnderAnotherModule(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module github.com/at-least/ciderui-site\n"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	want := "kit: no github.com/at-least/ciderui go.mod above "
	if got, err := FindRepo(root); err == nil || !strings.HasPrefix(err.Error(), want) || got.Root != "" {
		t.Errorf("FindRepo(%s) = (%+v, %v), want an error starting %q", root, got, err, want)
	}
}

func TestReplaceSheetsNamesTheSheetsAlreadyReplacedWhenALaterRenameFails(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	dist := filepath.Join(root, "dist")
	built := []builtSheet{
		{path: filepath.Join(dist, "site.css"), css: ""},
		{path: filepath.Join(dist, "console.css"), css: ""},
		{path: filepath.Join(dist, "zola.css"), css: ""},
	}
	written := make([]string, len(built))
	for i, sheet := range built {
		written[i] = sheet.path + ".new"
		if err := os.MkdirAll(dist, 0o755); err != nil {
			t.Fatalf("mkdir dist: %v", err)
		}
		if err := os.WriteFile(written[i], []byte("/* new */\n"), 0o644); err != nil {
			t.Fatalf("write %s: %v", written[i], err)
		}
	}
	// a directory with a file in it where console.css goes: a rename onto it fails
	if err := os.MkdirAll(filepath.Join(dist, "console.css", "inside"), 0o755); err != nil {
		t.Fatalf("make console.css a directory: %v", err)
	}
	moved, err := replaceSheets(root, built, written)
	wantStart, wantEnd := "kit: dist/console.css: rename ", "; already replaced: dist/site.css"
	if err == nil || !strings.HasPrefix(err.Error(), wantStart) || !strings.HasSuffix(err.Error(), wantEnd) {
		t.Errorf("replaceSheets(console.css a directory) = %v, want %q...%q", err, wantStart, wantEnd)
	}
	if got, readErr := os.ReadFile(built[0].path); readErr != nil || string(got) != "/* new */\n" {
		t.Errorf("dist/site.css after the failure = (%q, %v), want the new sheet", got, readErr)
	}
	if _, statErr := os.Stat(built[2].path); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("dist/zola.css after the failure exists (Stat error = %v), want it left unwritten", statErr)
	}
	if moved != 1 {
		t.Errorf("replaceSheets moved %d sheets before the failure, want 1", moved)
	}
}

func TestReplaceSheetsNamesNoSheetWhenTheFirstRenameFails(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	sheet := filepath.Join(root, "dist", "site.css")
	if err := os.MkdirAll(filepath.Join(sheet, "inside"), 0o755); err != nil {
		t.Fatalf("make site.css a directory: %v", err)
	}
	written := []string{filepath.Join(root, "dist", "site.css.new")}
	if err := os.WriteFile(written[0], nil, 0o644); err != nil {
		t.Fatalf("write %s: %v", written[0], err)
	}
	moved, err := replaceSheets(root, []builtSheet{{path: sheet, css: ""}}, written)
	if moved != 0 {
		t.Errorf("replaceSheets moved %d sheets, want 0", moved)
	}
	if err == nil || !strings.HasPrefix(err.Error(), "kit: dist/site.css: rename ") || strings.Contains(err.Error(), "already replaced") {
		t.Errorf("replaceSheets(site.css a directory) = %v, want the sheet and the rename's error alone", err)
	}
}
