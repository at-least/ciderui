package site

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/glyph"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

type FieldType struct{ value thtml.InputType }

var (
	FieldTypeText  = FieldType{value: thtml.InputTypeText}
	FieldTypeEmail = FieldType{thtml.InputTypeEmail}
	FieldTypeTel   = FieldType{thtml.InputTypeTel}
)

// Field is apple.com's text field on the page's own <input>, Input: its name (required), value, autocomplete,
// disabled, required, pattern, inputmode, ARIA, htmx and the page's classes are the page's; its type, id (its Name),
// placeholder, aria-describedby and aria-invalid are the field's, its class first.
type Field struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Type  FieldType
	Input thtml.Input `thtml:"owns=Type,ID,Placeholder,ARIA.Describedby,ARIA.Invalid"`
	Label string
	// Error: the message under the field, wired to its input; implies Invalid.
	Error string
	// Invalid: the red edge with no message to show (a value too short to
	// judge).
	Invalid bool
	// Help: a line under the field that says what to write, wired to its
	// input.
	Help string
	// Prefix: a currency or a country code ($, +1).
	Prefix string
}

func (f Field) HTML() []thtml.Flow {
	need.Field("site.Field.Input", "a Name", f.Input.Name)
	need.Field("site.Field", "a Label", f.Label)
	input := f.Input
	need.Unset("site.Field", "Input", "Type", input.Type)
	need.Unset("site.Field", "Input", "ID", input.ID)
	need.Unset("site.Field", "Input", "Placeholder", input.Placeholder)
	need.Unset("site.Field", "Input", "ARIA.Describedby", input.ARIA.Describedby)
	need.Unset("site.Field", "Input", "ARIA.Invalid", input.ARIA.Invalid)
	id := thtml.ID(input.Name)
	errorID, helpID, prefixID := id+"-error", id+"-help", id+"-prefix"
	if f.Prefix != "" {
		input.ARIA.Describedby = append(input.ARIA.Describedby, prefixID)
	}
	if f.Help != "" {
		input.ARIA.Describedby = append(input.ARIA.Describedby, helpID)
	}
	if f.Error != "" {
		input.ARIA.Describedby = append(input.ARIA.Describedby, errorID)
	}
	if f.Error != "" || f.Invalid {
		input.ARIA.Invalid = thtml.True
	}
	// placeholder " ": the label reads :placeholder-shown to tell the field empty
	input.Class, input.ID, input.Type, input.Placeholder = attr.Classes(input.Class, "cui-field-input"), id, f.Type.value, " "
	field := []thtml.Flow{
		input,
		thtml.Label{Class: []thtml.Class{"cui-field-label"}, For: id, Children: []thtml.Phrasing{thtml.Text(f.Label)}},
	}
	if f.Prefix != "" {
		field = append(field, thtml.Span{Class: []thtml.Class{"cui-field-prefix"}, ID: prefixID, Children: []thtml.Phrasing{thtml.Text(f.Prefix)}})
	}
	nodes := []thtml.Flow{thtml.Div{Class: []thtml.Class{"cui-field"}, Children: field}}
	if f.Help != "" {
		nodes = append(nodes, thtml.P{Class: []thtml.Class{"cui-field-help"}, ID: helpID, Children: []thtml.Phrasing{thtml.Text(f.Help)}})
	}
	if f.Error != "" {
		nodes = append(nodes, thtml.P{Class: []thtml.Class{"cui-field-error"}, ID: errorID, Children: []thtml.Phrasing{glyph.Alert, thtml.Text(f.Error)}})
	}
	return nodes
}

func (f Field) Render(w io.Writer) error { return thtml.RenderAll(w, f.HTML()) }
