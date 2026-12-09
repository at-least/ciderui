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
		Body:     thtml.Tbody{},
		Headless: false,
	}
}

func TestTableRendersTheExample(t *testing.T) {
	example.Check(t, jobsTable(), "../../components/console/console-table/examples/stack.html")
}

func TestTableBodyIsThePagesBody(t *testing.T) {
	jobs := jobsTable()
	jobs.Rows, jobs.Body = nil, thtml.Tbody{ID: "rows"}
	want := `<tbody id="rows"></tbody>`
	if got := example.Render(jobs); !strings.Contains(got, want) {
		t.Errorf("a table with a Body of an id wrote %s, want %s", got, want)
	}
}

func TestTablePanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleTable)
		want   string
	}{
		{"no Columns", func(t *console.ConsoleTable) { t.Columns = nil }, "console.ConsoleTable needs Columns"},
		{"Columns[1] with no Label", func(t *console.ConsoleTable) { t.Columns[1].Label = "" }, "console.ConsoleTable.Columns[1] needs a Label"},
		{"Columns[0] with no Label", func(t *console.ConsoleTable) { t.Columns[0].Label = "" }, "console.ConsoleTable.Columns[0] needs a Label"},
		{"a Headless table's Columns[1] with a Label", func(t *console.ConsoleTable) {
			t.Headless = true
			t.Columns[0].Label = ""
		}, "console.ConsoleTable.Columns[1] has a Label, which a Headless table does not write: leave it out, or write the header row"},
		{"Rows[1] with a cell too few", func(t *console.ConsoleTable) { t.Rows[1].Cells = t.Rows[1].Cells[:3] }, "console.ConsoleTable.Rows[1] needs a cell for each column: 4 columns, 3 cells"},
		{"Rows[1] with a cell too many", func(t *console.ConsoleTable) { t.Rows[1].Cells = append(t.Rows[1].Cells, thtml.Text("x")) }, "console.ConsoleTable.Rows[1] needs a cell for each column: 4 columns, 5 cells"},
		{"a Body of rows", func(t *console.ConsoleTable) { t.Body = builtApart(thtml.Tbody{Children: []thtml.Tr{{}}}) }, "console.ConsoleTable writes its Body's Children itself: leave Children out, and set what the part's own fields offer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := jobsTable()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Table with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestTableRowIsTheRowTheTableWrites(t *testing.T) {
	jobs := jobsTable()
	row := example.Render(jobs.Row(jobs.Rows[1]))
	if table := example.Render(jobs); !strings.Contains(table, row) {
		t.Errorf("Row wrote %s, which the table does not hold: %s", row, table)
	}
}

func TestTableRowPanicsNamingItselfWhenACellIsMissing(t *testing.T) {
	jobs := jobsTable()
	jobs.Rows[1].Cells = jobs.Rows[1].Cells[:3]
	recovered := func() (recovered any) {
		defer func() { recovered = recover() }()
		jobs.Row(jobs.Rows[1])
		return nil
	}()
	if got, want := recovered, "console.ConsoleTableRow needs a cell for each column: 4 columns, 3 cells"; got != want {
		t.Errorf("Row of a row with 3 cells panicked with %v, want %q", got, want)
	}
}

func TestTableCellRendersTheExamplesCells(t *testing.T) {
	table := readRaw(t, "console/console-table/examples/table.html")
	for _, cell := range []console.ConsoleTableCell{
		{Href: "#v1", Label: "2025.10.16", Detail: "iOS"},
		{Href: "", Label: "2.12", Detail: "iOS"},
	} {
		if got := example.Render(cell); !strings.Contains(table, "<td>"+got+"</td>") {
			t.Errorf("the cell wrote %s, which table.html holds in no <td>", got)
		}
	}
	want := `<a href="#v1" class="cui-console-table-link">2025.10.16</a>`
	if got := example.Render(console.ConsoleTableCell{Href: "#v1", Label: "2025.10.16", Detail: ""}); got != want {
		t.Errorf("a cell with no Detail wrote %s, not %s", got, want)
	}
}

func TestTableCellPanicsWithoutALabel(t *testing.T) {
	if got, want := panicOf(console.ConsoleTableCell{Href: "#v1", Label: "", Detail: ""}), "console.ConsoleTableCell needs a Label"; got != want {
		t.Errorf("a TableCell with no Label: Render panicked with %q, want %q", got, want)
	}
}
