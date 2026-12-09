package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

type ConsoleList struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Rows []ConsoleListRow
}

func (l ConsoleList) HTML() []thtml.Flow {
	need.Some("console.ConsoleList", "Rows: a page with none shows a ConsoleEmpty", l.Rows)
	rows := make([]thtml.Flow, len(l.Rows))
	for i, row := range l.Rows {
		rows[i] = row.node(need.At("console.ConsoleList.Rows", i))
	}
	return []thtml.Flow{thtml.Div{Class: class("cui-console-list"), Children: rows}}
}

func (l ConsoleList) Render(w io.Writer) error { return thtml.RenderAll(w, l.HTML()) }

type ConsoleListRow struct {
	Label  string
	Detail string
	// Children: the row's controls or lines, after its label.
	Children []thtml.Flow
}

func (l ConsoleListRow) node(path string) thtml.Div {
	if l.Label == "" && len(l.Children) == 0 {
		panic(path + " needs a Label or Children")
	}
	var content []thtml.Flow
	for _, span := range append(optionalSpan("cui-console-list-label", l.Label), optionalSpan("cui-console-list-detail", l.Detail)...) {
		content = append(content, span)
	}
	return thtml.Div{Class: class("cui-console-list-row"), Children: append(content, l.Children...)}
}
