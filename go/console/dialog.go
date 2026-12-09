package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

// ConsoleDialog is a modal on the page's own <dialog>, Element: its id (required: the command that opens it names
// it) and htmx are the page's; its ARIA, naming it by its Title, and its children are the part's. It opens by
// showModal() or a button's command="show-modal": an open attribute shows it with no backdrop, and Escape does not
// close it. Its Actions are the buttons of a form that closes it (method="dialog").
type ConsoleDialog struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Element  thtml.Dialog `thtml:"owns=ARIA,Children"`
	Title    string
	Children []thtml.Flow
	Actions  []thtml.Phrasing
}

func (d ConsoleDialog) HTML() []thtml.Flow {
	dialog := d.Element
	need.Field("console.ConsoleDialog.Element", "an ID", dialog.ID)
	need.Field("console.ConsoleDialog", "a Title", d.Title)
	need.Some("console.ConsoleDialog", "Actions", d.Actions)
	need.Unset("console.ConsoleDialog", "Element", "ARIA", dialog.ARIA)
	need.Unset("console.ConsoleDialog", "Element", "Children", dialog.Children)
	title := dialog.ID + "-title"
	dialog.Class = attr.Classes(dialog.Class, "cui-console-dialog")
	dialog.ARIA = thtml.ARIA{Labelledby: []thtml.ID{title}}
	dialog.Children = append(append([]thtml.Flow{
		thtml.H2{Class: class("cui-console-dialog-title"), ID: title, Children: text(d.Title)},
	}, d.Children...), thtml.Form{Method: thtml.MethodDialog, Class: class("cui-console-dialog-actions"), Children: phrasingAsFlow(d.Actions)})
	return []thtml.Flow{dialog}
}

func (d ConsoleDialog) Render(w io.Writer) error { return thtml.RenderAll(w, d.HTML()) }

func phrasingAsFlow(nodes []thtml.Phrasing) []thtml.Flow {
	flow := make([]thtml.Flow, len(nodes))
	for i, node := range nodes {
		flow[i] = node
	}
	return flow
}
