package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/glyph"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/at-least/ciderui/go/lucide"
	"github.com/newlix/thtml"
)

// ConsoleField is a control under its label, and an error under it, on the page's own <input>, <textarea> or
// <select>, Control: its id (required: the label's for), name, value, placeholder, disabled, ARIA, htmx and the page's
// classes are the page's; its aria-describedby and aria-invalid, which wire the error, are the field's, and its class
// goes first. A <select> is boxed, its chevron drawn after it.
type ConsoleField[C thtml.Input | thtml.Textarea | thtml.Select] struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Label   string
	Error   string
	Control C `thtml:"owns=ARIA.Describedby,ARIA.Invalid"`
}

func (f ConsoleField[C]) HTML() []thtml.Flow {
	need.Field("console.ConsoleField", "a Label", f.Label)
	var id thtml.ID
	var owned thtml.ARIA
	var control func(thtml.ARIA) thtml.Flow
	switch c := any(f.Control).(type) {
	case thtml.Input:
		id, owned = c.ID, c.ARIA
		control = func(aria thtml.ARIA) thtml.Flow {
			c.Class, c.ARIA = attr.Classes(c.Class, "cui-console-field-input"), aria
			return c
		}
	case thtml.Textarea:
		id, owned = c.ID, c.ARIA
		control = func(aria thtml.ARIA) thtml.Flow {
			c.Class, c.ARIA = attr.Classes(c.Class, "cui-console-field-input"), aria
			return c
		}
	case thtml.Select:
		id, owned = c.ID, c.ARIA
		control = func(aria thtml.ARIA) thtml.Flow {
			c.ARIA = aria
			return boxedSelect(c)
		}
	}
	need.Field("console.ConsoleField.Control", "an ID", id)
	need.Unset("console.ConsoleField", "Control", "ARIA.Describedby", owned.Describedby)
	need.Unset("console.ConsoleField", "Control", "ARIA.Invalid", owned.Invalid)
	errorID := id + "-error"
	aria := owned
	if f.Error != "" {
		aria.Invalid, aria.Describedby = thtml.True, []thtml.ID{errorID}
	}
	content := []thtml.Flow{
		thtml.Label{Class: class("cui-console-field-label"), For: id, Children: text(f.Label)},
		control(aria),
	}
	if f.Error != "" {
		content = append(content, thtml.P{Class: class("cui-console-field-error"), ID: errorID, Children: text(f.Error)})
	}
	return []thtml.Flow{thtml.Div{Class: class("cui-console-field"), Children: content}}
}

func (f ConsoleField[C]) Render(w io.Writer) error { return thtml.RenderAll(w, f.HTML()) }

// boxedSelect is the page's own <select>, its name, options and classes kept, the field's class first, in the box
// that draws its chevron
func boxedSelect(s thtml.Select) thtml.Span {
	s.Class = attr.Classes(s.Class, "cui-console-field-input")
	return thtml.Span{Class: class("cui-console-select"), Children: []thtml.Phrasing{
		s,
		glyph.Class(lucide.ChevronsUpDown, "cui-console-select-chevron"),
	}}
}
