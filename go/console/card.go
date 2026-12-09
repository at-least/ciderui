package console

import (
	"io"

	"github.com/newlix/thtml"
)

// ConsoleCard is a block on the card's ground, its header (a Title and Actions, each optional) above its Children.
type ConsoleCard struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Title string
	// Actions: the header's controls at its end (a plain ConsoleBtn, "See All").
	Actions  []thtml.Phrasing
	Children []thtml.Flow
}

func (c ConsoleCard) HTML() []thtml.Flow {
	var content []thtml.Flow
	if c.Title != "" || c.Actions != nil {
		head := optionalP("cui-console-card-title", c.Title)
		for _, action := range c.Actions {
			head = append(head, action)
		}
		content = append(content, thtml.Div{Class: class("cui-console-card-header"), Children: head})
	}
	return []thtml.Flow{thtml.Div{Class: class("cui-console-card"), Children: append(content, c.Children...)}}
}

func (c ConsoleCard) Render(w io.Writer) error { return thtml.RenderAll(w, c.HTML()) }
