package console_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
)

// @invariant: no console type takes a page's class (decision 69): one that grows a Class back fails here for
// its missing row, and its row then holds it to writing the page's class after its own
func TestEachPartWritesThePagesClass(t *testing.T) {
	example.PagesClass(t, ".", nil)
}

// @invariant: a page's attributes go on the button alone (decisions 68, 69): another type that
// grows an Attrs back fails here, where its own test would only miss it
func TestOnlyTheButtonTakesAttrs(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var with []string
	set := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(set, name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			spec, ok := node.(*ast.TypeSpec)
			if !ok {
				return true
			}
			structType, ok := spec.Type.(*ast.StructType)
			if !ok {
				return true
			}
			for _, field := range structType.Fields.List {
				if slices.ContainsFunc(field.Names, func(ident *ast.Ident) bool { return ident.Name == "Attrs" }) {
					with = append(with, spec.Name.Name)
				}
			}
			return true
		})
	}
	slices.Sort(with)
	if want := []string{"ConsoleBtn"}; !slices.Equal(with, want) {
		t.Errorf("types with an Attrs field: %v, want %v", with, want)
	}
}
