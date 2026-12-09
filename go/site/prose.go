package site

import (
	"io"

	"github.com/newlix/thtml"
)

// Prose styles the text a site does not write element by element (markdown's HTML, an album's introduction) by its
// elements, with no class inside (decision 48): Children is often one thtml.Raw, listed as the analyzer asks.
type Prose struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Children []thtml.Flow
}

func (p Prose) HTML() []thtml.Flow {
	return []thtml.Flow{thtml.Div{Class: []thtml.Class{"cui-prose"}, Children: p.Children}}
}

func (p Prose) Render(w io.Writer) error { return thtml.RenderAll(w, p.HTML()) }
