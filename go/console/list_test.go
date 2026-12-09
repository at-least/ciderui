package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func TestListRendersTheExamples(t *testing.T) {
	list := div("max-w-md", console.ConsoleList{Rows: []console.ConsoleListRow{
		{Title: "Shop App", Detail: "8 open issues · crash-free 99.2%", Children: nil},
		{Title: "Orders API", Detail: "2 open issues", Children: nil},
		{Title: "nightly-backup", Detail: "Last run 4 hours ago", Children: nil},
	}})
	example.Check(t, list, "../../components/console/console-list/examples/list.html")

	pause := console.ConsoleBtn[thtml.Button]{Element: thtml.Button{}, Label: "Pause", Icon: nil, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false}
	content := div("max-w-md", console.ConsoleList{Rows: []console.ConsoleListRow{
		{
			Title: "nightly-backup", Detail: "Last run 4 hours ago",
			Children: []thtml.Flow{thtml.P{Class: classes("mt-2"), Children: []thtml.Phrasing{pause}}},
		},
	}})
	example.Check(t, content, "../../components/console/console-list/examples/content.html")
}

func TestListRowOfItsOwnContentWritesItWithNoTitle(t *testing.T) {
	want := `<div class="cui-console-list"><div class="cui-console-list-row"><p>Shop App</p></div></div>`
	if got := example.Render(console.ConsoleList{Rows: []console.ConsoleListRow{{Title: "", Detail: "", Children: []thtml.Flow{p("Shop App")}}}}); got != want {
		t.Errorf("a row of its own content wrote more than that content:\n got: %s\nwant: %s", got, want)
	}
}
