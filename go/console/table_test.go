package console_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func jobsTable() console.ConsoleTable {
	link := func(href, label string) g.Node {
		return h.A(h.Class("cui-console-table-link"), h.Href(href), g.Text(label))
	}
	return console.ConsoleTable{
		Columns: []console.ConsoleTableColumn{
			{Label: "Job", Figure: false},
			{Label: "Schedule", Figure: false},
			{Label: "Runs", Figure: true},
			{Label: "Paused until", Figure: false},
		},
		Rows: []console.ConsoleTableRow{
			{Cells: []g.Node{link("#backup", "nightly-backup"), g.Text("every 5 minutes"), g.Text("142"), nil}},
			{Cells: []g.Node{link("#mailer", "report-mailer"), g.Text("17 3 * * *"), g.Text("9"), g.Text("Nov 2")}},
		},
		BodyAttrs: nil,
	}
}

func TestTableRendersTheExample(t *testing.T) {
	example.Check(t, jobsTable(), "../../components/console/console-table/examples/stack.html")
}

func TestTableBodyAttrsGoOnItsBody(t *testing.T) {
	jobs := jobsTable()
	jobs.Rows, jobs.BodyAttrs = nil, h.ID("rows")
	want := `<tbody id="rows"></tbody>`
	if got := example.Render(jobs); !strings.Contains(got, want) {
		t.Errorf("a table with BodyAttrs wrote %s, want %s on its <tbody>", got, want)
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
		{"Rows[1] with a cell too few", func(t *console.ConsoleTable) { t.Rows[1].Cells = t.Rows[1].Cells[:3] }, "console.ConsoleTable.Rows[1] needs a cell for each column: 4 columns, 3 cells"},
		{"Rows[1] with a cell too many", func(t *console.ConsoleTable) { t.Rows[1].Cells = append(t.Rows[1].Cells, g.Text("x")) }, "console.ConsoleTable.Rows[1] needs a cell for each column: 4 columns, 5 cells"},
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
	want := `<a class="cui-console-table-link" href="#v1">2025.10.16</a>`
	if got := example.Render(console.ConsoleTableCell{Href: "#v1", Label: "2025.10.16", Detail: ""}); got != want {
		t.Errorf("a cell with no Detail wrote %s, not %s", got, want)
	}
}

func TestTableCellPanicsWithoutALabel(t *testing.T) {
	if got, want := panicOf(console.ConsoleTableCell{Href: "#v1", Label: "", Detail: ""}), "console.ConsoleTableCell needs a Label"; got != want {
		t.Errorf("a TableCell with no Label: Render panicked with %q, want %q", got, want)
	}
}
