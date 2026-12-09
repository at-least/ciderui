package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/glyph"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/at-least/ciderui/go/lucide"
	"github.com/newlix/thtml"
)

// ConsoleDisclosure is the HIG's disclosure control.
type ConsoleDisclosure struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Summary  string
	Children []thtml.Flow
}

func (d ConsoleDisclosure) HTML() []thtml.Flow {
	need.Field("console.ConsoleDisclosure", "a Summary", d.Summary)
	children := []thtml.DetailsChild{thtml.Summary{Class: class("cui-console-disclosure-summary"), Children: []thtml.SummaryChild{
		glyph.Class(lucide.ChevronRight, "cui-console-disclosure-chevron"), thtml.Text(d.Summary),
	}}}
	for _, child := range d.Children {
		children = append(children, child)
	}
	return []thtml.Flow{thtml.Details{Class: class("cui-console-disclosure"), Children: children}}
}

func (d ConsoleDisclosure) Render(w io.Writer) error { return thtml.RenderAll(w, d.HTML()) }
