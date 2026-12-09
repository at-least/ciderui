package site_test

import (
	"fmt"
	"io"

	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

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

func text(s string) []thtml.Phrasing { return []thtml.Phrasing{thtml.Text(s)} }

// group renders nodes one after another, as a page writes parts side by side.
type group []thtml.Flow

func (g group) Render(w io.Writer) error { return thtml.RenderAll(w, g) }

// builtApart is a value built away from the literal that uses it, which thtml's analyzer cannot follow: the case a
// part's render-time check is for
func builtApart[T any](value T) T { return value }
