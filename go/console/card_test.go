package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func TestCardRendersTheExample(t *testing.T) {
	seeAll := console.ConsoleBtn[thtml.A]{Element: thtml.A{Href: "#all"}, Label: "See All", Variant: console.ConsoleBtnVariantPlain, Size: console.ConsoleBtnSizeMedium, Destructive: false}
	versionRow := func(href thtml.URL, label, count string) console.ConsoleTableRow {
		return console.ConsoleTableRow{Cells: []thtml.Flow{console.ConsoleTableCell{Href: href, Label: label, Detail: ""}, thtml.Text(count)}}
	}
	versions := console.ConsoleTable{Columns: []console.ConsoleTableColumn{{Label: "", Figure: false}, {Label: "", Figure: true}}, Rows: []console.ConsoleTableRow{
		versionRow("#v1", "2025.10.16 (iOS)", "86"),
		versionRow("#v2", "2026.04.24 (iOS)", "18"),
	}, Body: thtml.Tbody{}, Headless: true}
	card := console.ConsoleCard{Title: "Crashes by App Version", Actions: []thtml.Phrasing{seeAll}, Children: []thtml.Flow{versions}}
	example.Check(t, card, "../../components/console/console-card/examples/list.html")
}

func TestCardOfNoTitleOrActionsWritesNoHeader(t *testing.T) {
	want := `<div class="cui-console-card"><p>x</p></div>`
	if got := example.Render(console.ConsoleCard{Title: "", Actions: nil, Children: []thtml.Flow{p("x")}}); got != want {
		t.Errorf("a card of no Title or Actions wrote\n got: %s\nwant: %s", got, want)
	}
}

func TestCardOfActionsAloneWritesThemInItsHeader(t *testing.T) {
	want := `<div class="cui-console-card"><div class="cui-console-card-header">Go</div></div>`
	if got := example.Render(console.ConsoleCard{Title: "", Actions: []thtml.Phrasing{thtml.Text("Go")}, Children: nil}); got != want {
		t.Errorf("a card of Actions alone wrote\n got: %s\nwant: %s", got, want)
	}
}
