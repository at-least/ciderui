package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

// ConsoleMessage is a form's result, the page's own <p> for a line or <div> for blocks (a list, a card), Element: its
// id and content (none, for a script to write) are the page's; its role, status so what is written is announced, and
// its data-state are the part's.
type ConsoleMessage[E thtml.P | thtml.Div] struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Element E `thtml:"owns=Role"`
	// Error: the result says what went wrong.
	Error bool
}

func (m ConsoleMessage[E]) HTML() []thtml.Flow {
	state := ""
	if m.Error {
		state = "error"
	}
	data := thtml.Dataset{"state": state}
	if block, ok := any(m.Element).(thtml.Div); ok {
		need.Unset("console.ConsoleMessage", "Element", "Role", block.Role)
		block.Class, block.Role, block.Dataset = attr.Classes(block.Class, "cui-console-message"), thtml.RoleStatus, attr.Dataset("console.ConsoleMessage", block.Dataset, data)
		return []thtml.Flow{block}
	}
	line, _ := any(m.Element).(thtml.P)
	need.Unset("console.ConsoleMessage", "Element", "Role", line.Role)
	line.Class, line.Role, line.Dataset = attr.Classes(line.Class, "cui-console-message"), thtml.RoleStatus, attr.Dataset("console.ConsoleMessage", line.Dataset, data)
	return []thtml.Flow{line}
}

func (m ConsoleMessage[E]) Render(w io.Writer) error { return thtml.RenderAll(w, m.HTML()) }
