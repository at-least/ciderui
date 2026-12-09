package site

import (
	"io"
	"strconv"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

// OptionGroup is apple.com's buy-page choice, one form field's radios drawn as
// tiles. It writes no element of its own: its options are the page's to place.
type OptionGroup struct {
	thtml.FlowPart `exhaustruct:"optional"`

	// Input: each radio's <input> as the page writes it, its name (required), disabled and required, the page's;
	// its type, id (its name and the option's place), value and checked state are the group's, its class first.
	Input thtml.Input `thtml:"owns=Type,ID,Value,Checked"`
	// Value: the checked option's Value; "" checks none, the choice a required
	// group leaves to the reader, and so does a stored choice no option has.
	Value   string
	Options []Option
}

type Option struct {
	Value  string
	Title  string
	Detail string
}

func (o OptionGroup) HTML() []thtml.Flow {
	need.Field("site.OptionGroup.Input", "a Name", o.Input.Name)
	need.Unset("site.OptionGroup", "Input", "Type", o.Input.Type)
	need.Unset("site.OptionGroup", "Input", "ID", o.Input.ID)
	need.Unset("site.OptionGroup", "Input", "Value", o.Input.Value)
	need.Unset("site.OptionGroup", "Input", "Checked", o.Input.Checked)
	options := make([]thtml.Flow, len(o.Options))
	for i, option := range o.Options {
		radio := o.Input
		radio.Class, radio.Type, radio.ID, radio.Value, radio.Checked = attr.Classes(radio.Class, "cui-option-input"), thtml.InputTypeRadio, thtml.ID(radio.Name+"-"+strconv.Itoa(i)), new(option.Value), o.Value != "" && option.Value == o.Value
		title := []thtml.Phrasing{thtml.Text(option.Title)}
		if option.Detail != "" {
			title = append(title, thtml.Span{Class: []thtml.Class{"cui-option-detail"}, Children: []thtml.Phrasing{thtml.Text(option.Detail)}})
		}
		options[i] = thtml.Div{Class: []thtml.Class{"cui-option"}, Children: []thtml.Flow{
			radio,
			thtml.Label{Class: []thtml.Class{"cui-option-label"}, For: radio.ID, Children: []thtml.Phrasing{
				thtml.Span{Class: []thtml.Class{"cui-option-title"}, Children: title},
			}},
		}}
	}
	return options
}

func (o OptionGroup) Render(w io.Writer) error { return thtml.RenderAll(w, o.HTML()) }
