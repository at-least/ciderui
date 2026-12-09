package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

// ConsoleSection is one of a page's sections: its header, its title an <h2> under the page's <h1>, then its blocks,
// which it spaces (rule 6).
type ConsoleSection struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Title string
	// Detail: the line under the title, what the section is for.
	Detail   string
	Children []thtml.Flow
}

func (s ConsoleSection) HTML() []thtml.Flow {
	need.Field("console.ConsoleSection", "a Title", s.Title)
	return []thtml.Flow{thtml.Section{Class: class("cui-console-section"), Children: append([]thtml.Flow{
		header([]thtml.Flow{thtml.H2{Class: class(ConsoleTypeH4Emph), Children: text(s.Title)}}, s.Detail),
	}, s.Children...)}}
}

func (s ConsoleSection) Render(w io.Writer) error { return thtml.RenderAll(w, s.HTML()) }
