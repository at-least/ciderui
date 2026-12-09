package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/newlix/thtml"
)

// ConsoleStatus is a colored mark before a word, its detail line under it when
// it has one: a key's quota, success, warning or error by how much is left.
type ConsoleStatus struct {
	thtml.PhrasingPart `exhaustruct:"optional"`

	// Label: the word, from the page's data; "" writes the mark alone.
	Label string
	// Detail: the line under the word ("Timed out · 10 s").
	Detail string
	// Color: the mark's, any but ConsoleColorNeutral.
	Color ConsoleColor
}

func (s ConsoleStatus) HTML() []thtml.Phrasing {
	if s.Color == ConsoleColorNeutral {
		panic("console.ConsoleStatus needs a Color: ConsoleColorInfo, ConsoleColorSuccess, ConsoleColorWarning or ConsoleColorError")
	}
	status := []thtml.Phrasing{thtml.Span{Class: class("cui-console-status-mark")}}
	if s.Label != "" {
		status = append(status, thtml.Text(s.Label))
	}
	return append([]thtml.Phrasing{
		thtml.Span{Class: class("cui-console-status"), Dataset: attr.Data("color", s.Color.value), Children: status},
	}, optionalSpan("cui-console-status-detail", s.Detail)...)
}

func (s ConsoleStatus) Render(w io.Writer) error { return thtml.RenderAll(w, s.HTML()) }
