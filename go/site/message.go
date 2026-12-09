package site

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

// Message is a form's result, the page's own <p> for a line or <div> for blocks (a list, a card), Element: its id and
// content (none, for a script to write) are the page's; its role, status so what is written is announced, and its
// data-state are the part's.
type Message[E thtml.P | thtml.Div] struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Element E `thtml:"owns=Role"`
	// Error: the result says what went wrong.
	Error bool
}

func (m Message[E]) HTML() []thtml.Flow {
	state := ""
	if m.Error {
		state = "error"
	}
	data := thtml.Dataset{"state": state}
	if block, ok := any(m.Element).(thtml.Div); ok {
		need.Unset("site.Message", "Element", "Role", block.Role)
		block.Class, block.Role, block.Dataset = attr.Classes(block.Class, "cui-message"), thtml.RoleStatus, attr.Dataset("site.Message", block.Dataset, data)
		return []thtml.Flow{block}
	}
	line, _ := any(m.Element).(thtml.P)
	need.Unset("site.Message", "Element", "Role", line.Role)
	line.Class, line.Role, line.Dataset = attr.Classes(line.Class, "cui-message"), thtml.RoleStatus, attr.Dataset("site.Message", line.Dataset, data)
	return []thtml.Flow{line}
}

func (m Message[E]) Render(w io.Writer) error { return thtml.RenderAll(w, m.HTML()) }
