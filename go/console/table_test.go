package console_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func jobsTable() console.ConsoleTable {
	link := func(href thtml.URL, label string) console.ConsoleTableCell {
		return console.ConsoleTableCell{Href: href, Label: label, Detail: ""}
	}
	return console.ConsoleTable{
		Columns: []console.ConsoleTableColumn{
			{Label: "Job", Figure: false},
			{Label: "Schedule", Figure: false},
			{Label: "Runs", Figure: true},
			{Label: "Paused until", Figure: false},
		},
		Rows: []console.ConsoleTableRow{
			{Cells: []thtml.Flow{link("#backup", "nightly-backup"), thtml.Text("every 5 minutes"), thtml.Text("142"), nil}},
			{Cells: []thtml.Flow{link("#mailer", "report-mailer"), thtml.Text("17 3 * * *"), thtml.Text("9"), thtml.Text("Nov 2")}},
		},
		Body: thtml.Tbody{},
	}
}

func TestTableRendersTheExample(t *testing.T) {
	example.Check(t, jobsTable(), "../../components/console/console-table/examples/stack.html")
}

// a row is named by its index, so a page finds the record whose cells are short
func TestTableNamesTheRowWithACellTooFew(t *testing.T) {
	jobs := jobsTable()
	jobs.Rows[1].Cells = jobs.Rows[1].Cells[:3]
	if got, want := panicOf(jobs), "console.ConsoleTable.Rows[1] needs a cell for each column: 4 columns, 3 cells"; got != want {
		t.Errorf("a table of 4 columns whose second row has 3 cells: Render panicked with %q, want %q", got, want)
	}
}

// table.html and selected.html are tables no part writes whole (no data-stack; selected.html's checkboxes no
// ConsoleCheckbox): their link cells are the part's
func TestTableCellIsTheExamplesCell(t *testing.T) {
	for file, cells := range map[string][]console.ConsoleTableCell{
		"table.html": {
			{Href: "#v1", Label: "2025.10.16", Detail: "iOS"},
			{Href: "", Label: "2.12", Detail: "iOS"},
		},
		"selected.html": {
			{Href: "#npe", Label: "NullPointerException", Detail: "CartFragment in renderItems"},
			{Href: "#abrt", Label: "SIGABRT", Detail: "CheckoutViewController.total.getter"},
		},
	} {
		table := readRaw(t, "console/console-table/examples/"+file)
		for _, cell := range cells {
			if got := example.Render(cell); !strings.Contains(table, "<td>"+got+"</td>") {
				t.Errorf("the cell %+v wrote %s, which %s holds in no <td>", cell, got, file)
			}
		}
	}
}
