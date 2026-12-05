package kit

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCompileEntry(t *testing.T) {
	tests := []struct {
		name  string
		root  string
		sheet Sheet
		want  string
	}{
		{
			name: "imports sources and classes",
			root: "/repo",
			sheet: Sheet{
				CSS:     "@import \"fonts.css\";\n@import \"parts/site/btn/btn.css\";\n.extra { color: red; }",
				Classes: "cui-h1 bg-secondary",
				Sources: []string{"parts/site/btn/examples", "parts/site/card/examples"},
			},
			want: `@import "tailwindcss" source(none);` + "\n" +
				`@source inline("cui-h1 bg-secondary");` + "\n" +
				`@source "/repo/parts/site/btn/examples";` + "\n" +
				`@source "/repo/parts/site/card/examples";` + "\n" +
				`@import "/repo/fonts.css";` + "\n" +
				`@import "/repo/parts/site/btn/btn.css";` + "\n" +
				".extra { color: red; }\n",
		},
		{
			name: "empty sources and quoted classes",
			root: "/work/tree",
			sheet: Sheet{
				CSS:     `@import "index.css";`,
				Classes: `a "b"`,
				Sources: nil,
			},
			want: `@import "tailwindcss" source(none);` + "\n" +
				`@source inline("a \"b\"");` + "\n" +
				`@import "/work/tree/index.css";` + "\n",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := compileEntry(tc.root, tc.sheet)
			if err != nil {
				t.Fatalf("compileEntry() unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("compileEntry() =\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

func TestDistInputs(t *testing.T) {
	parts := []Part{
		{Set: "site", Name: "alpha", Dir: "parts/site/alpha"},
		{Set: "console", Name: "bar", Dir: "parts/console/bar"},
		{Set: "site", Name: "card", Dir: "parts/site/card"},
	}

	t.Run("filters to set in order", func(t *testing.T) {
		gotSheets, gotImports, gotSources := distInputs("site", parts)
		wantSheets := []string{
			"type.css",
			"parts/site/alpha/alpha.css",
			"parts/site/card/card.css",
		}
		wantImports := []string{
			"fonts.css",
			"index.css",
			"parts/site/alpha/alpha.css",
			"parts/site/card/card.css",
			"site.css",
		}
		wantSources := []string{
			"parts/site/alpha/examples",
			"parts/site/card/examples",
		}
		if !slices.Equal(gotSheets, wantSheets) {
			t.Errorf("utilitySheets = %v, want %v", gotSheets, wantSheets)
		}
		if !slices.Equal(gotImports, wantImports) {
			t.Errorf("imports = %v, want %v", gotImports, wantImports)
		}
		if !slices.Equal(gotSources, wantSources) {
			t.Errorf("sources = %v, want %v", gotSources, wantSources)
		}
	})

	t.Run("no matching parts", func(t *testing.T) {
		gotSheets, gotImports, gotSources := distInputs("other", parts)
		wantSheets := []string{"type.css"}
		wantImports := []string{"fonts.css", "index.css", "other.css"}
		if !slices.Equal(gotSheets, wantSheets) {
			t.Errorf("utilitySheets = %v, want %v", gotSheets, wantSheets)
		}
		if !slices.Equal(gotImports, wantImports) {
			t.Errorf("imports = %v, want %v", gotImports, wantImports)
		}
		if len(gotSources) != 0 {
			t.Errorf("sources = %v, want empty", gotSources)
		}
	})
}

// @invariant: Parts takes a directory under components/<set>/ as a part, never a file beside the directories
func TestPartsSkipFiles(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"components/site/nav", "components/console/alert", "components/site"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatalf("MkdirAll(%s): %v", dir, err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "components/site/notes.txt"), []byte("not a part"), 0o644); err != nil {
		t.Fatalf("write the file beside the parts: %v", err)
	}
	got, err := partsIn(root)
	if err != nil {
		t.Fatalf("partsIn(%s) error = %v, want nil", root, err)
	}
	want := []Part{
		{Set: "console", Name: "alert", Dir: "components/console/alert", Surfaces: setSurfaces("console")},
		{Set: "site", Name: "nav", Dir: "components/site/nav", Surfaces: setSurfaces("site")},
	}
	if len(got) != len(want) {
		t.Fatalf("partsIn(%s) = %v, want %v", root, got, want)
	}
	for i := range want {
		if got[i].Set != want[i].Set || got[i].Name != want[i].Name || got[i].Dir != want[i].Dir || !slices.Equal(got[i].Surfaces, want[i].Surfaces) {
			t.Errorf("partsIn(%s)[%d] = %+v, want %+v", root, i, got[i], want[i])
		}
	}
}

func setSurfaces(name string) []Surface {
	for _, set := range Sets {
		if set.Name == name {
			return set.Surfaces
		}
	}
	return nil
}

func TestExtractUtilities(t *testing.T) {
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
	got := extractUtilities(css)
	want := []string{"cui-title-1", "cui-console_card-2"}
	if !slices.Equal(got, want) {
		t.Errorf("extractUtilities() = %v, want %v", got, want)
	}

	if gotEmpty := extractUtilities([]byte(".plain { color: black; }\n")); len(gotEmpty) != 0 {
		t.Errorf("extractUtilities(plain) = %v, want empty", gotEmpty)
	}
}

func TestDistSheet(t *testing.T) {
	imports := []string{"fonts.css", "index.css", "site.css"}
	classes := []string{"cui-body", "cui-caption"}
	sources := []string{"parts/site/alpha/examples"}

	got := distSheet(imports, classes, sources)
	wantCSS := "@import \"fonts.css\";\n@import \"index.css\";\n@import \"site.css\";"
	wantClasses := "cui-body cui-caption"
	if got.CSS != wantCSS {
		t.Errorf("CSS = %q, want %q", got.CSS, wantCSS)
	}
	if got.Classes != wantClasses {
		t.Errorf("Classes = %q, want %q", got.Classes, wantClasses)
	}
	if !slices.Equal(got.Sources, sources) {
		t.Errorf("Sources = %v, want %v", got.Sources, sources)
	}
}

func TestWriteAll(t *testing.T) {
	t.Run("writesDistSetsAndZolaSheet", func(t *testing.T) {
		root := t.TempDir()
		var called []string
		buildDist := func(set string) (string, error) {
			called = append(called, "dist:"+set)
			return "/* " + set + " */\n", nil
		}
		buildZola := func() (string, error) {
			called = append(called, "zola")
			return "/* zola */\n", nil
		}
		if err := writeAll(root, []Set{{Name: "site"}, {Name: "console"}}, buildDist, buildZola); err != nil {
			t.Fatalf("writeAll() unexpected error: %v", err)
		}
		wantOrder := []string{"dist:site", "dist:console", "zola"}
		if !slices.Equal(called, wantOrder) {
			t.Errorf("writeAll() call order = %v, want %v", called, wantOrder)
		}
		wantFiles := map[string]string{
			"dist/site.css":                "/* site */\n",
			"dist/console.css":             "/* console */\n",
			"zola/static/ciderui-zola.css": "/* zola */\n",
		}
		for relPath, wantContent := range wantFiles {
			gotBytes, err := os.ReadFile(filepath.Join(root, relPath))
			if err != nil {
				t.Fatalf("ReadFile(%s): %v", relPath, err)
			}
			if got := string(gotBytes); got != wantContent {
				t.Errorf("%s = %q, want %q", relPath, got, wantContent)
			}
		}
	})

	t.Run("propagatesBuildErrors", func(t *testing.T) {
		sentinel := errors.New("compile boom")
		err := writeAll(t.TempDir(), []Set{{Name: "site"}}, func(string) (string, error) {
			return "", sentinel
		}, func() (string, error) {
			t.Error("buildZola called after buildDist failed")
			return "", nil
		})
		if !errors.Is(err, sentinel) {
			t.Errorf("writeAll(dist error) = %v, want %v", err, sentinel)
		}

		zolaErr := writeAll(t.TempDir(), []Set{{Name: "site"}}, func(string) (string, error) {
			return "ok", nil
		}, func() (string, error) {
			return "", sentinel
		})
		if !errors.Is(zolaErr, sentinel) {
			t.Errorf("writeAll(zola error) = %v, want %v", zolaErr, sentinel)
		}
	})
}
