package console_test

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

// not the reader example.Check compares with: it trims each line
func readRaw(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("../../components", path))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// returns "" when node rendered without a panic, so each Test judges the value
func panicOf(node thtml.Node) (message string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			message = fmt.Sprint(recovered)
		}
	}()
	example.Render(node)
	return ""
}

// classes is a page's class attribute as the example writes it, one class an item
func classes(attribute string) []thtml.Class {
	var list []thtml.Class
	for _, name := range strings.Fields(attribute) {
		list = append(list, thtml.Class(name))
	}
	return list
}

// div is the page's wrapper an example draws a part in
func div(class string, children ...thtml.Flow) thtml.Div {
	return thtml.Div{Class: classes(class), Children: children}
}

func p(words string) thtml.P {
	return thtml.P{Children: []thtml.Phrasing{thtml.Text(words)}}
}

// flows are an example's markup when it is several elements with no wrapper
type flows []thtml.Flow

func (f flows) Render(w io.Writer) error { return thtml.RenderAll(w, f) }

// builtApart is a value built away from the literal that uses it, which thtml's analyzer cannot follow: the case a
// part's render-time check is for
func builtApart[T any](value T) T { return value }
