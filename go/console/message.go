package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

// ConsoleMessage is a form's result line, the page's own <p>, Element: its id and words (none, for a script to write)
// are the page's; its role, status so what is written is announced, and its data-state are the part's.
type ConsoleMessage struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Element thtml.P `thtml:"owns=Role"`
	// Error: the line says what went wrong.
	Error bool
}

func (m ConsoleMessage) HTML() []thtml.Flow {
	p := m.Element
	need.Unset("console.ConsoleMessage", "Element", "Role", p.Role)
	state := ""
	if m.Error {
		state = "error"
	}
	p.Class, p.Role, p.Dataset = attr.Classes(p.Class, "cui-console-message"), thtml.RoleStatus, attr.Dataset("console.ConsoleMessage", p.Dataset, thtml.Dataset{"state": state})
	return []thtml.Flow{p}
}

func (m ConsoleMessage) Render(w io.Writer) error { return thtml.RenderAll(w, m.HTML()) }
