package console

import (
	"io"

	"github.com/newlix/thtml"
)

// ConsoleDl is a record's fields, each a term and its value.
type ConsoleDl struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Items []ConsoleDlItem
}

type ConsoleDlItem struct {
	Term    string
	Details []thtml.Flow
}

func (d ConsoleDl) HTML() []thtml.Flow {
	if len(d.Items) == 0 {
		return nil
	}
	var items []thtml.DlChild
	for _, item := range d.Items {
		items = append(items, thtml.Dt{Children: []thtml.Flow{thtml.Text(item.Term)}}, thtml.Dd{Children: item.Details})
	}
	return []thtml.Flow{thtml.Dl{Class: class("cui-console-dl"), Children: items}}
}

func (d ConsoleDl) Render(w io.Writer) error { return thtml.RenderAll(w, d.HTML()) }
