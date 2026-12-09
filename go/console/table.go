package console

import (
	"fmt"
	"io"

	"github.com/at-least/ciderui/go/internal/need"
	"github.com/newlix/thtml"
)

// ConsoleTable is a table whose rows stack on a phone, each cell after the
// first named by its column.
type ConsoleTable struct {
	thtml.FlowPart `exhaustruct:"optional"`

	Columns []ConsoleTableColumn
	Rows    []ConsoleTableRow
	// Body: the page's <tbody> (an id a swap targets, htmx), whose rows are the table's.
	Body thtml.Tbody `thtml:"owns=Children"`
	// Headless: no header row, each column's Label "", and no stacking on a phone, as no name heads a cell there:
	// a card's short list of a name and a figure.
	Headless bool
}

type ConsoleTableColumn struct {
	// Label: the column's header, "" in a Headless table.
	Label string
	// Figure: its numbers at the cell's end.
	Figure bool
}

// ConsoleTableRow is drawn selected while a cell's own checkbox, a
// [ConsoleCheckbox] that is the cell's child, is checked.
type ConsoleTableRow struct {
	// Cells: one for each of the table's Columns; nil for a cell that says
	// nothing, the table writing "—" and leaving it out of its stacked row on
	// a phone.
	Cells []thtml.Flow
}

// ConsoleTableCell is a cell's words: its Label, a link where Href is set
// (the whole row its target, as a row has one link), and a quieter Detail
// line under it ("" for none). A Label of "" (a record with no name) writes
// no words and so no link.
type ConsoleTableCell struct {
	thtml.PhrasingPart `exhaustruct:"optional"`

	Href   thtml.URL
	Label  string
	Detail string
}

func (c ConsoleTableCell) HTML() []thtml.Phrasing {
	var label []thtml.Phrasing
	switch {
	case c.Label == "":
	case c.Href != "":
		label = []thtml.Phrasing{thtml.A{Class: class("cui-console-table-link"), Href: c.Href, Children: text(c.Label)}}
	default:
		label = text(c.Label)
	}
	return append(label, optionalSpan("cui-console-table-detail", c.Detail)...)
}

func (c ConsoleTableCell) Render(w io.Writer) error { return thtml.RenderAll(w, c.HTML()) }

func (t ConsoleTable) HTML() []thtml.Flow {
	need.Some("console.ConsoleTable", "Columns", t.Columns)
	need.Unset("console.ConsoleTable", "Body", "Children", t.Body.Children)
	for i, c := range t.Columns {
		if !t.Headless {
			need.Field(need.At("console.ConsoleTable.Columns", i), "a Label", c.Label)
		} else if c.Label != "" {
			panic(fmt.Sprintf("console.ConsoleTable.Columns[%d] has a Label, which a Headless table does not write: leave it out, or write the header row", i))
		}
	}
	body := t.Body
	for i, r := range t.Rows {
		body.Children = append(body.Children, t.row(need.At("console.ConsoleTable.Rows", i), r))
	}
	if t.Headless {
		return []thtml.Flow{thtml.Table{Class: class("cui-console-table"), Children: []thtml.TableChild{body}}}
	}
	headers := make([]thtml.TrChild, len(t.Columns))
	for i, c := range t.Columns {
		headers[i] = thtml.Th{Scope: thtml.ScopeCol, Class: figure(c), Children: []thtml.Flow{thtml.Text(c.Label)}}
	}
	return []thtml.Flow{thtml.Table{Class: class("cui-console-table"), Dataset: thtml.Dataset{"stack": ""}, Children: []thtml.TableChild{
		thtml.Thead{Children: []thtml.Tr{{Children: headers}}},
		body,
	}}}
}

func (t ConsoleTable) Render(w io.Writer) error { return thtml.RenderAll(w, t.HTML()) }

func figure(c ConsoleTableColumn) []thtml.Class {
	if c.Figure {
		return class("cui-console-table-figure")
	}
	return nil
}

// Row is one row as this table writes it, for a response that swaps one row.
func (t ConsoleTable) Row(r ConsoleTableRow) thtml.Tr {
	return t.row("console.ConsoleTableRow", r)
}

func (t ConsoleTable) row(path string, r ConsoleTableRow) thtml.Tr {
	if len(r.Cells) != len(t.Columns) {
		panic(fmt.Sprintf("%s needs a cell for each column: %d columns, %d cells", path, len(t.Columns), len(r.Cells)))
	}
	cells := make([]thtml.TrChild, len(r.Cells))
	for i, content := range r.Cells {
		column := t.Columns[i]
		cell := thtml.Td{Class: figure(column), Dataset: thtml.Dataset{}, Children: []thtml.Flow{content}}
		if i > 0 && !t.Headless {
			cell.Dataset["label"] = column.Label
		}
		if content == nil {
			cell.Dataset["empty"] = ""
			cell.Children = []thtml.Flow{thtml.Text("—")}
		}
		cells[i] = cell
	}
	return thtml.Tr{Children: cells}
}
