package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/lucide"
	"github.com/newlix/thtml"
)

func analyticsMenu() console.ConsoleMenu {
	return console.ConsoleMenu{AriaLabel: "Analytics", Current: "#overview", Sections: []console.ConsoleMenuSection{
		{Title: "", Items: []console.ConsoleMenuItem{
			{Href: "#overview", Label: "Overview", Icon: lucide.LayoutGrid},
			{Href: "#sources", Label: "Sources", Icon: thtml.SVG{}},
		}},
		{Title: "Projects", Items: []console.ConsoleMenuItem{
			{Href: "#shop", Label: "Shop", Icon: thtml.SVG{}},
			{Href: "#demo", Label: "Demo Shop", Icon: thtml.SVG{}},
		}},
		{Title: "", Items: []console.ConsoleMenuItem{
			{Href: "#alerts", Label: "Alerts", Icon: thtml.SVG{}},
		}},
	}}
}

func TestMenuRendersTheExample(t *testing.T) {
	example.Check(t, analyticsMenu(), "../../components/console/console-menu/examples/menu.html")
}

func TestMenuPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleMenu)
		want   string
	}{
		{"no AriaLabel", func(m *console.ConsoleMenu) { m.AriaLabel = "" }, "console.ConsoleMenu needs an AriaLabel"},
		{"no Sections", func(m *console.ConsoleMenu) { m.Sections = nil }, "console.ConsoleMenu needs Sections"},
		{"Sections[1] with no Items", func(m *console.ConsoleMenu) { m.Sections[1].Items = nil }, "console.ConsoleMenu.Sections[1] needs Items"},
		{"a Current naming no item", func(m *console.ConsoleMenu) { m.Current = "#nowhere" }, `console.ConsoleMenu.Current "#nowhere" matches no item's Href`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := analyticsMenu()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Menu with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
