package site

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

// Message is a form's result line, the page's own <p>, Element: its id and words (none, for a script to write) are
// the page's; its role, status so what is written is announced, and its data-state are the part's.
type Message struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Element thtml.P `thtml:"owns=Role"`
	// Error: the line says what went wrong.
	Error bool
}

func (m Message) HTML() []thtml.Flow {
	p := m.Element
	need.Unset("site.Message", "Element", "Role", p.Role)
	state := ""
	if m.Error {
		state = "error"
	}
	p.Class, p.Role, p.Dataset = attr.Classes(p.Class, "cui-message"), thtml.RoleStatus, attr.Dataset("site.Message", p.Dataset, thtml.Dataset{"state": state})
	return []thtml.Flow{p}
}

func (m Message) Render(w io.Writer) error { return thtml.RenderAll(w, m.HTML()) }
