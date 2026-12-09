package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/newlix/thtml"
)

type ConsoleColor struct{ value string }

var (
	ConsoleColorNeutral = ConsoleColor{value: ""}
	ConsoleColorInfo    = ConsoleColor{"info"}
	ConsoleColorSuccess = ConsoleColor{"success"}
	ConsoleColorWarning = ConsoleColor{"warning"}
	ConsoleColorError   = ConsoleColor{"error"}
)

// ConsoleBadge: a colored mark before a word is [ConsoleStatus], not a badge
// (decision 27).
type ConsoleBadge struct {
	thtml.PhrasingPart `exhaustruct:"optional"`

	Label string
	Color ConsoleColor
}

func (b ConsoleBadge) HTML() []thtml.Phrasing {
	if b.Label == "" {
		return nil // a record's tag with no name: no badge, as an empty pill would say nothing
	}
	return []thtml.Phrasing{thtml.Span{Class: class("cui-console-badge"), Dataset: attr.Data("color", b.Color.value), Children: text(b.Label)}}
}

func (b ConsoleBadge) Render(w io.Writer) error { return thtml.RenderAll(w, b.HTML()) }
