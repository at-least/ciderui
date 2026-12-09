package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/at-least/ciderui/go/lucide"
	"github.com/newlix/thtml"
)

// ConsoleCheckbox is a checkbox and its words, on the page's own <input>, Input, which keeps its name, value, state
// and the page's classes; its type is the part's, its class first.
type ConsoleCheckbox struct {
	thtml.PhrasingPart `exhaustruct:"optional"`

	Label string
	Input thtml.Input `thtml:"owns=Type"`
}

func (c ConsoleCheckbox) HTML() []thtml.Phrasing {
	need.Field("console.ConsoleCheckbox", "a Label", c.Label)
	input := c.Input
	need.Unset("console.ConsoleCheckbox", "Input", "Type", input.Type)
	input.Class, input.Type = attr.Classes(input.Class, "cui-console-checkbox-input"), thtml.InputTypeCheckbox
	return []thtml.Phrasing{thtml.Label{Class: class("cui-console-checkbox"), Children: []thtml.Phrasing{
		input,
		thtml.Span{Class: class("cui-console-checkbox-box"), ARIA: thtml.ARIA{Hidden: thtml.True}, Children: []thtml.Phrasing{lucide.Check, lucide.Minus}},
		thtml.Text(c.Label),
	}}}
}

func (c ConsoleCheckbox) Render(w io.Writer) error { return thtml.RenderAll(w, c.HTML()) }
