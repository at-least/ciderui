package console

import (
	"io"

	"github.com/newlix/thtml"
)

// ConsoleProse styles markdown's HTML by its elements, with no class inside (decision 54): Children is often one
// thtml.Raw, listed as the analyzer asks.
type ConsoleProse struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Children []thtml.Flow
}

func (p ConsoleProse) HTML() []thtml.Flow {
	return []thtml.Flow{thtml.Div{Class: class("cui-console-prose"), Children: p.Children}}
}

func (p ConsoleProse) Render(w io.Writer) error { return thtml.RenderAll(w, p.HTML()) }
