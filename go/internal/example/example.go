// Package example holds a component's output to its example
// (components/<set>/<name>/examples/<id>.html), the markup the kit's tests
// measure, so the two cannot part.
package example

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/internal/document"
	markup "github.com/at-least/ciderui/internal/example"
	g "maragu.dev/gomponents"
)

var root = func() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("no caller")
	}
	return filepath.Join(filepath.Dir(file), "../../..")
}()

// Render returns node's HTML with ' and &quot; matching example files, panicking when ciderui.CheckMarkup refuses it.
func Render(node g.Node) string {
	var buf strings.Builder
	if err := node.Render(&buf); err != nil {
		panic(err)
	}
	html := strings.NewReplacer("&#39;", "'", "&#34;", "&quot;").Replace(buf.String())
	document.Check("example.Render", html)
	return html
}

// Check fails when node does not render as the example at path, under components/. Check
// writes nothing itself: a caller whose test re-writes its examples passes the command that
// does, and a mismatch ends with it.
func Check(tb testing.TB, node g.Node, path string, hint ...string) {
	tb.Helper()
	raw, err := os.ReadFile(filepath.Join(root, "components", path))
	if err != nil {
		panic(err)
	}
	if got, want := Render(node), markup.Trimmed(string(raw)); got != want {
		way := ""
		if len(hint) > 0 {
			way = "\n" + hint[0]
		}
		at := 0
		for at < min(len(got), len(want)) && got[at] == want[at] {
			at++
		}
		tb.Errorf("%s\n got: %s\nwant: %s\nfirst differs at byte %d:\n got: %q\nwant: %q%s", path, got, want, at, around(got, at), around(want, at), way)
	}
}

const differenceContext = 40

func around(text string, at int) string {
	return text[max(0, at-differenceContext):min(len(text), at+differenceContext)]
}

type Break[T g.Node] struct {
	Want   string
	Change func(*T)
}

// Panics takes a factory so each Break's Change cannot mutate a shared slice across cases.
func Panics[T g.Node](tb testing.TB, valid func() T, breaks []Break[T]) {
	tb.Helper()
	if got, panicked := panicOf(valid()); panicked {
		tb.Errorf("the valid part panicked with %q", got)
	}
	for i, item := range breaks {
		node := valid()
		item.Change(&node)
		got, panicked := panicOf(node)
		if !panicked {
			tb.Errorf("break %d: did not panic, want %q", i, item.Want)
		} else if got != item.Want {
			tb.Errorf("break %d: panicked with %q, want %q", i, got, item.Want)
		}
	}
}

func panicOf(node g.Node) (message string, panicked bool) {
	defer func() {
		if recovered := recover(); recovered != nil {
			message, panicked = fmt.Sprint(recovered), true
		}
	}()
	Render(node)
	return "", false
}

const PageClass = "page-class"

type ClassRow struct {
	Root string
	Node g.Node
}

// PagesClass verifies every exported struct with a Class field in dir appends PageClass after its Root classes.
func PagesClass(tb testing.TB, dir string, rows []ClassRow) {
	tb.Helper()
	var held []string
	for _, row := range rows {
		_, name, _ := strings.Cut(fmt.Sprintf("%T", row.Node), ".")
		held = append(held, name)
		want := `class="` + row.Root + " " + PageClass + `"`
		if got := Render(row.Node); !strings.Contains(got, want) {
			tb.Errorf("%s: got %s, want %s", name, got, want)
		}
	}
	for _, name := range structsWithClass(dir) {
		if !slices.Contains(held, name) {
			tb.Errorf("%s has a Class and no ClassRow", name)
		}
	}
}

func structsWithClass(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		panic(err)
	}
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			panic(err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			spec, ok := node.(*ast.TypeSpec)
			if !ok || !spec.Name.IsExported() {
				return true
			}
			if structType, ok := spec.Type.(*ast.StructType); ok {
				for _, field := range structType.Fields.List {
					if slices.ContainsFunc(field.Names, func(ident *ast.Ident) bool { return ident.Name == "Class" }) {
						names = append(names, spec.Name.Name)
					}
				}
			}
			return true
		})
	}
	return names
}
