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
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/internal/document"
	markup "github.com/at-least/ciderui/internal/example"
	"github.com/newlix/thtml"
	"golang.org/x/net/html"
)

// Render returns node's HTML with ' and &quot; matching example files, panicking when ciderui.CheckMarkup refuses it.
func Render(node thtml.Node) string {
	var buf strings.Builder
	if err := node.Render(&buf); err != nil {
		panic(err)
	}
	written := strings.NewReplacer("&#39;", "'", "&#34;", "&quot;").Replace(buf.String())
	document.PanicIfRefused("example.Render", written)
	return written
}

// Check fails when node does not render as the example at path, relative to the calling test's directory. The
// examples are the Swift kit's writing (decisions 78, 79), so the two are compared as the parser reads them, Normalized.
func Check(tb testing.TB, node thtml.Node, path string) {
	tb.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	if message := difference(path, Normalized(Render(node)), Normalized(markup.Trimmed(string(raw)))); message != "" {
		tb.Errorf("%s", message)
	}
}

// Normalized writes html again as the HTML parser reads it, so thtml's and TypedHTML's spellings of one markup are
// equal: a start tag's attributes in name order, a boolean attribute whose value is empty or its name bare (`hidden`
// for `hidden="hidden"`), an <svg>'s xmlns dropped (the parser puts it in that namespace either way), a self-closed
// element as its start and end tags, character references decoded.
func Normalized(text string) string {
	var out strings.Builder
	tokens := html.NewTokenizer(strings.NewReader(text))
	for {
		kind := tokens.Next()
		read := tokens.Token()
		switch kind {
		case html.ErrorToken:
			return out.String()
		case html.StartTagToken, html.SelfClosingTagToken:
			attrs := slices.DeleteFunc(read.Attr, func(a html.Attribute) bool { return read.Data == "svg" && a.Key == "xmlns" })
			slices.SortFunc(attrs, func(a, b html.Attribute) int { return strings.Compare(a.Key, b.Key) })
			out.WriteString("<" + read.Data)
			for _, attr := range attrs {
				if booleanAttributes[attr.Key] && (attr.Val == "" || attr.Val == attr.Key) {
					out.WriteString(" " + attr.Key)
				} else {
					out.WriteString(" " + attr.Key + "=" + strconv.Quote(attr.Val))
				}
			}
			out.WriteString(">")
			if kind == html.SelfClosingTagToken && !voidElements[read.Data] {
				out.WriteString("</" + read.Data + ">")
			}
		case html.EndTagToken:
			out.WriteString("</" + read.Data + ">")
		case html.TextToken:
			out.WriteString(read.Data)
		case html.CommentToken, html.DoctypeToken:
			out.WriteString(read.String())
		}
	}
}

// the boolean attributes the examples write (common-microsyntaxes.html: the empty string or the name)
var booleanAttributes = map[string]bool{"autofocus": true, "checked": true, "disabled": true, "formnovalidate": true, "hidden": true, "inert": true, "multiple": true, "novalidate": true, "open": true, "readonly": true, "required": true, "selected": true}

// syntax.html's void elements
var voidElements = map[string]bool{"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true, "input": true, "link": true, "meta": true, "source": true, "track": true, "wbr": true}

func difference(path, got, want string) string {
	if got == want {
		return ""
	}
	at := 0
	for at < min(len(got), len(want)) && got[at] == want[at] {
		at++
	}
	return fmt.Sprintf("%s\n got: %s\nwant: %s\nfirst differs at byte %d:\n got: %q\nwant: %q", path, got, want, at, around(got, at), around(want, at))
}

const differenceContext = 40

func around(text string, at int) string {
	return text[max(0, at-differenceContext):min(len(text), at+differenceContext)]
}

const PageClass = "page-class"

type ClassRow struct {
	Root string
	Node thtml.Node
}

// PagesClass verifies every exported struct in dir that decorates the caller's element (one Decorators names) writes
// the element's own PageClass after its Root classes.
func PagesClass(tb testing.TB, dir string, rows []ClassRow) {
	tb.Helper()
	var held []string
	for _, row := range rows {
		_, name, _ := strings.Cut(fmt.Sprintf("%T", row.Node), ".")
		name, _, _ = strings.Cut(name, "[") // a generic part's type arguments
		held = append(held, name)
		want := `class="` + strings.TrimSpace(row.Root+" "+PageClass) + `"` // a Root of "": the page's element the part writes no class on
		if got := Render(row.Node); !strings.Contains(got, want) {
			tb.Errorf("%s: got %s, want %s", name, got, want)
		}
	}
	for _, name := range Decorators(dir) {
		if !slices.Contains(held, name) {
			tb.Errorf("%s decorates the caller's element and has no ClassRow", name)
		}
	}
}

// Decorators is the exported structs in dir's Go files, tests left out, with a field holding a page's element: a
// thtml element (thtml.A, thtml.SVG) or the struct's type parameter (Btn[E thtml.A | thtml.Button]), not a slot of
// nodes (thtml.Phrasing) or a value (thtml.URL).
func Decorators(dir string) []string {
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
				if slices.ContainsFunc(structType.Fields.List, func(field *ast.Field) bool { return holdsElement(spec, field) }) {
					names = append(names, spec.Name.Name)
				}
			}
			return true
		})
	}
	return names
}

// notElements are thtml's exported types a field may hold that are no element of the page's.
var notElements = []string{"Flow", "Phrasing", "Metadata", "Node", "Class", "URL", "ID", "Dataset", "Attr", "ARIA", "Hx", "CSS", "JS", "Text", "Raw", "FlowPart", "PhrasingPart"}

func holdsElement(spec *ast.TypeSpec, field *ast.Field) bool {
	switch t := field.Type.(type) {
	case *ast.SelectorExpr:
		pkg, ok := t.X.(*ast.Ident)
		return ok && pkg.Name == "thtml" && len(field.Names) > 0 && field.Names[0].IsExported() && !slices.Contains(notElements, t.Sel.Name)
	case *ast.Ident:
		return spec.TypeParams != nil && slices.ContainsFunc(spec.TypeParams.List, func(param *ast.Field) bool {
			return slices.ContainsFunc(param.Names, func(name *ast.Ident) bool { return name.Name == t.Name })
		})
	}
	return false
}
