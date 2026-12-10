package console_test

import (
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

func TestTableRendersTheReleasesAndTheSelectedIssues(t *testing.T) {
	cell := func(href thtml.URL, label, detail string) console.ConsoleTableCell {
		return console.ConsoleTableCell{Href: href, Label: label, Detail: detail}
	}
	releases := console.ConsoleTable{
		Columns: []console.ConsoleTableColumn{{Label: "Version", Figure: false}, {Label: "Released", Figure: false}, {Label: "Crashes", Figure: true}},
		Rows: []console.ConsoleTableRow{
			{Cells: []thtml.Flow{cell("#v1", "2025.10.16", "iOS"), thtml.Text("Oct 16"), thtml.Text("86")}},
			{Cells: []thtml.Flow{cell("#v2", "2026.04.24", "iOS"), thtml.Text("Apr 24"), thtml.Text("18")}},
			{Cells: []thtml.Flow{cell("", "2.12", "iOS"), thtml.Text("Jan 3"), thtml.Text("11")}},
		},
		Body: thtml.Tbody{},
	}
	example.Check(t, releases, "../../components/console/console-table/examples/table.html")
	pick := func(value, name string, checked bool) console.ConsoleCheckbox {
		return console.ConsoleCheckbox{Label: "", Input: thtml.Input{Name: "issue", Value: new(value), Checked: checked, ARIA: thtml.ARIA{Label: "Select " + name}}}
	}
	issues := console.ConsoleTable{
		Columns: []console.ConsoleTableColumn{{Label: "Select", Figure: false}, {Label: "Issue", Figure: false}, {Label: "Events", Figure: true}, {Label: "Last Seen", Figure: true}},
		Rows: []console.ConsoleTableRow{
			{Cells: []thtml.Flow{pick("npe", "NullPointerException", true), cell("#npe", "NullPointerException", "CartFragment in renderItems"), thtml.Text("348"), thtml.Text("3h ago")}},
			{Cells: []thtml.Flow{pick("abrt", "SIGABRT", false), cell("#abrt", "SIGABRT", "CheckoutViewController.total.getter"), thtml.Text("281"), thtml.Text("3h ago")}},
		},
		Body: thtml.Tbody{},
	}
	example.Check(t, issues, "../../components/console/console-table/examples/selected.html")
}
