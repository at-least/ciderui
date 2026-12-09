package console_test

import (
	"bytes"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func TestListRendersTheExamples(t *testing.T) {
	list := div("max-w-md", console.ConsoleList{Rows: []console.ConsoleListRow{
		{Label: "Shop App", Detail: "8 open issues · crash-free 99.2%", Children: nil},
		{Label: "Orders API", Detail: "2 open issues", Children: nil},
		{Label: "nightly-backup", Detail: "Last run 4 hours ago", Children: nil},
	}})
	example.Check(t, list, "../../components/console/console-list/examples/list.html")

	pause := console.ConsoleBtn[thtml.Button]{Element: thtml.Button{}, Label: "Pause", Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false}
	content := div("max-w-md", console.ConsoleList{Rows: []console.ConsoleListRow{
		{
			Label: "nightly-backup", Detail: "Last run 4 hours ago",
			Children: []thtml.Flow{thtml.P{Class: classes("mt-2"), Children: []thtml.Phrasing{pause}}},
		},
	}})
	example.Check(t, content, "../../components/console/console-list/examples/content.html")
}

func TestListRowOfItsOwnContentWritesItWithNoLabel(t *testing.T) {
	want := `<div class="cui-console-list"><div class="cui-console-list-row"><p>Shop App</p></div></div>`
	if got := example.Render(console.ConsoleList{Rows: []console.ConsoleListRow{{Label: "", Detail: "", Children: []thtml.Flow{p("Shop App")}}}}); got != want {
		t.Errorf("a row of its own content wrote more than that content:\n got: %s\nwant: %s", got, want)
	}
}

func TestListPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleList)
		want   string
	}{
		{"no Rows", func(l *console.ConsoleList) { l.Rows = nil }, "console.ConsoleList needs Rows: a page with none shows a ConsoleEmpty"},
		{"Rows[1] with no Label and no Children", func(l *console.ConsoleList) { l.Rows[1].Label = "" }, "console.ConsoleList.Rows[1] needs a Label or Children"},
		{"Rows[1] with no Label and empty Children", func(l *console.ConsoleList) { l.Rows[1].Label, l.Rows[1].Children = "", []thtml.Flow{} }, "console.ConsoleList.Rows[1] needs a Label or Children"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := console.ConsoleList{Rows: []console.ConsoleListRow{{Label: "x", Detail: "", Children: nil}, {Label: "y", Detail: "", Children: nil}}}
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a List with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestListWritesNothingBeforeARowPanics(t *testing.T) {
	list := console.ConsoleList{Rows: []console.ConsoleListRow{
		{Label: "first", Detail: "", Children: nil},
		{Label: "", Detail: "", Children: nil},
	}}
	var buf bytes.Buffer
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		if err := list.Render(&buf); err != nil {
			t.Errorf("Render of a list whose second row is empty returned %v, want a panic", err)
		}
	}()
	if got, want := recovered, "console.ConsoleList.Rows[1] needs a Label or Children"; got != want {
		t.Errorf("a list whose second row is empty panicked with %v, want %q", got, want)
	}
	if got := buf.String(); got != "" {
		t.Errorf("a list whose second row is empty wrote %q before panicking, want nothing", got)
	}
}
