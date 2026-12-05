package console_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
)

func TestEachPartWritesThePagesClass(t *testing.T) {
	const page = example.PageClass
	example.PagesClass(t, ".", []example.ClassRow{
		{Root: "cui-console-btn", Node: console.ConsoleBtn{Href: "", Label: "x", Submit: false, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false, Attrs: nil, Class: page}},
	})
}

// @invariant: a page's attributes go on two parts alone, the button and the section (decision 68): a third type
// that grows an Attrs back fails here, where its own test would only miss it
func TestOnlyTheButtonAndTheSectionTakeAttrs(t *testing.T) {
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
	if want := []string{"ConsoleBtn", "ConsoleSection"}; !slices.Equal(with, want) {
		t.Errorf("types with an Attrs field: %v, want %v", with, want)
	}
}
