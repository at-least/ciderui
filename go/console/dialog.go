package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

// ConsoleDialog is a modal on the page's own <dialog>, Element: its id (required: the command that opens it names
// it), htmx and ARIA are the page's; its aria-labelledby, naming it by its Title's heading, its aria-describedby, to
// the body holding its Children, and its children are the part's. It opens by showModal() or a button's
// command="show-modal": an open attribute shows it with no backdrop, and Escape does not close it. Its Actions are the
// buttons of a form that closes it (method="dialog").
type ConsoleDialog struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Element thtml.Dialog `thtml:"owns=ARIA.Labelledby,ARIA.Describedby,Children"`
	// Title: the heading that names the dialog; "" writes it empty, for the page's script to fill before it opens
	// (a confirmation asking about the row it was opened from).
	Title    string
	Children []thtml.Flow
	Actions  []thtml.Phrasing
}

func (d ConsoleDialog) HTML() []thtml.Flow {
	dialog := d.Element
	need.Field("console.ConsoleDialog.Element", "an ID", dialog.ID)
	need.Some("console.ConsoleDialog", "Actions", d.Actions)
	need.Unset("console.ConsoleDialog", "Element", "ARIA.Labelledby", dialog.ARIA.Labelledby)
	need.Unset("console.ConsoleDialog", "Element", "ARIA.Describedby", dialog.ARIA.Describedby)
	need.Unset("console.ConsoleDialog", "Element", "Children", dialog.Children)
	title, body := dialog.ID+"-title", dialog.ID+"-body"
	dialog.Class = attr.Classes(dialog.Class, "cui-console-dialog")
	dialog.ARIA.Labelledby = []thtml.ID{title}
	dialog.Children = []thtml.Flow{thtml.H2{Class: class("cui-console-dialog-title"), ID: title, Children: text(d.Title)}}
	if len(d.Children) > 0 {
		dialog.ARIA.Describedby = []thtml.ID{body}
		dialog.Children = append(dialog.Children, thtml.Div{ID: body, Children: d.Children})
	}
	dialog.Children = append(dialog.Children, thtml.Form{Method: thtml.MethodDialog, Class: class("cui-console-dialog-actions"), Children: phrasingAsFlow(d.Actions)})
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
