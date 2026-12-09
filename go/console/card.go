package console

import (
	"io"

	"github.com/newlix/thtml"
)

// ConsoleCard is a block on the card's ground, its header (a Title and Actions, each optional) above its Children.
type ConsoleCard struct {
	thtml.FlowPart `exhaustruct:"optional"`

	// Title: the header's words, or a link (an order's code that opens it); nil for none.
	Title []thtml.Phrasing
	// Actions: the header's controls at its end (a plain ConsoleBtn, "See All").
	Actions  []thtml.Phrasing
	Children []thtml.Flow
}

func (c ConsoleCard) HTML() []thtml.Flow {
	var content []thtml.Flow
	if len(c.Title) > 0 || len(c.Actions) > 0 {
		var head []thtml.Flow
		if len(c.Title) > 0 {
			head = append(head, thtml.P{Class: class("cui-console-card-title"), Children: c.Title})
		}
		for _, action := range c.Actions {
			head = append(head, action)
		}
		content = append(content, thtml.Div{Class: class("cui-console-card-header"), Children: head})
	}
	return []thtml.Flow{thtml.Div{Class: class("cui-console-card"), Children: append(content, c.Children...)}}
}

func (c ConsoleCard) Render(w io.Writer) error { return thtml.RenderAll(w, c.HTML()) }
