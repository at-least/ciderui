package site

import (
	"io"
	"slices"
	"strconv"

	"github.com/at-least/ciderui/go/internal/need"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

// OptionGroup is apple.com's buy-page choice, one form field's radios drawn as
// tiles. It writes no element of its own: its options are the page's to place.
type OptionGroup struct {
	// Name: the radios' form field.
	Name string
	// Value: the checked option's Value, one of the Options'; "" checks none,
	// the choice a required group leaves to the reader.
	Value   string
	Options []Option
	// Attrs: nodes appended to each <input> (disabled, required).
	Attrs g.Node
}

type Option struct {
	Value  string
	Title  string
	Detail string
}

func (o OptionGroup) Render(w io.Writer) error {
	need.Field("site.OptionGroup", "a Name", o.Name)
	need.Some("site.OptionGroup", "Options", o.Options)
	var values []string
	var options g.Group
	for i, option := range o.Options {
		path := need.At("site.OptionGroup.Options", i)
		need.Field(path, "a Value", option.Value)
		need.Field(path, "a Title", option.Title)
		if slices.Contains(values, option.Value) {
			panic("site.OptionGroup has two options " + strconv.Quote(option.Value) + ": each needs a Value of its own")
		}
		values = append(values, option.Value)
		id := o.Name + "-" + option.Value
		options = append(options, h.Div(h.Class("cui-option"),
			h.Input(h.Class("cui-option-input"), h.Type("radio"), h.ID(id), h.Name(o.Name), h.Value(option.Value), g.If(option.Value == o.Value, h.Checked()), o.Attrs),
			h.Label(h.Class("cui-option-label"), h.For(id),
				h.Span(h.Class("cui-option-title"),
					g.Text(option.Title),
					g.If(option.Detail != "", h.Span(h.Class("cui-option-detail"), g.Text(option.Detail))),
				),
			),
		))
	}
	if o.Value != "" && !slices.Contains(values, o.Value) {
		panic("site.OptionGroup.Value " + strconv.Quote(o.Value) + " matches no option's Value")
	}
	return options.Render(w)
}
