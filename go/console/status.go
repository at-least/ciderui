package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

// ConsoleStatus is an amber mark before a word, its detail line under it when
// it has one. One color, the warning's: a status marks what needs a look.
type ConsoleStatus struct {
	thtml.PhrasingPart `exhaustruct:"optional"`

	Label string
	// Detail: the line under the word ("Timed out · 10 s").
	Detail string
}

func (s ConsoleStatus) HTML() []thtml.Phrasing {
	need.Field("console.ConsoleStatus", "a Label", s.Label)
	return append([]thtml.Phrasing{
		thtml.Span{Class: class("cui-console-status"), Children: []thtml.Phrasing{
			thtml.Span{Class: class("cui-console-status-mark")},
			thtml.Text(s.Label),
		}},
	}, optionalSpan("cui-console-status-detail", s.Detail)...)
}

func (s ConsoleStatus) Render(w io.Writer) error { return thtml.RenderAll(w, s.HTML()) }
