package site

import (
	"io"

	"github.com/newlix/thtml"
)

// Ribbon is apple.com's line above a page, its words in the ribbon's one paragraph.
type Ribbon struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Children []thtml.Phrasing
}

func (r Ribbon) HTML() []thtml.Flow {
	return []thtml.Flow{thtml.Div{Class: []thtml.Class{"cui-ribbon"}, Children: []thtml.Flow{
		thtml.Div{Class: []thtml.Class{"cui-ribbon-content"}, Children: []thtml.Flow{thtml.P{Children: r.Children}}},
	}}}
}

func (r Ribbon) Render(w io.Writer) error { return thtml.RenderAll(w, r.HTML()) }
