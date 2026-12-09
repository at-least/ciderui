package site

import (
	"io"

	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

// List is Apple's forums' list of threads, each row a link to its page.
type List struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Rows []ListRow
}

type ListRow struct {
	Title string
	Href  thtml.URL
	// Detail: the line under the title ("" for none).
	Detail string
	// Aside: the row's figures at its end ("3 replies · 8m"; "" for none).
	Aside string
}

func (l List) HTML() []thtml.Flow {
	if len(l.Rows) == 0 {
		return nil
	}
	rows := make([]thtml.Li, len(l.Rows))
	for i, row := range l.Rows {
		path := need.At("site.List.Rows", i)
		need.Field(path, "an Href", row.Href)
		var text []thtml.Flow
		if row.Title != "" { // a record with no title: no words, so no link
			text = append(text, thtml.A{Class: []thtml.Class{"cui-list-title"}, Href: row.Href, Children: []thtml.Phrasing{thtml.Text(row.Title)}})
		}
		if row.Detail != "" {
			text = append(text, thtml.P{Class: []thtml.Class{"cui-list-detail"}, Children: []thtml.Phrasing{thtml.Text(row.Detail)}})
		}
		cells := []thtml.Flow{thtml.Div{Children: text}}
		if row.Aside != "" {
			cells = append(cells, thtml.Div{Class: []thtml.Class{"cui-list-aside"}, Children: []thtml.Flow{thtml.Text(row.Aside)}})
		}
		rows[i] = thtml.Li{Class: []thtml.Class{"cui-list-row"}, Children: cells}
	}
	return []thtml.Flow{thtml.Ul{Class: []thtml.Class{"cui-list"}, Children: rows}}
}

func (l List) Render(w io.Writer) error { return thtml.RenderAll(w, l.HTML()) }
