package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/lucide"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func sidebarNodes() console.ConsoleSidebar {
	signOut := h.Form(h.Action("#sign-out"), h.Method("post"),
		console.ConsoleBtn{Href: "", Label: "Sign Out", Submit: true, Variant: console.ConsoleBtnVariantPlain, Size: console.ConsoleBtnSizeMedium, Destructive: false, Attrs: nil, Class: ""},
	)
	return console.ConsoleSidebar{AriaLabel: "CrashCart", Home: "#home", Wordmark: "CrashCart", SkipLabel: "Skip to Content", OpenAriaLabel: "Menu", CloseAriaLabel: "Close", Top: nil, Footer: signOut, Current: "#issues", Sections: []console.ConsoleMenuSection{
		{Title: "", Items: []console.ConsoleMenuItem{
			{Href: "#projects", Label: "All Projects", Icon: lucide.LayoutGrid, Children: nil},
			{Href: "#issues", Label: "All Issues", Icon: lucide.Bug, Children: nil},
		}},
		{Title: "Projects", Items: []console.ConsoleMenuItem{
			{Href: "#shop", Label: "Shop", Icon: lucide.Icon{}, Children: nil},
			{Href: "#demo", Label: "Demo Shop", Icon: lucide.Icon{}, Children: nil},
		}},
		{Title: "", Items: []console.ConsoleMenuItem{
			{Href: "#alerts", Label: "Alerts", Icon: lucide.Bell, Children: nil},
		}},
	}}
}

func TestSidebarRendersTheExamples(t *testing.T) {
	example.Check(t, sidebarNodes(), "console/console-sidebar/examples/sidebar.html", "")

	jump := sidebarNodes()
	jump.Top = g.Group{
		h.P(h.Class("cui-console-menu-title"), g.Text("Shots")),
		h.A(h.Class("cui-console-menu-item"), h.Href("#shot-1"), h.Span(h.Class("cui-console-menu-label"), g.Text("Shot 1"))),
		h.A(h.Class("cui-console-menu-item"), h.Href("#shot-2"), h.Span(h.Class("cui-console-menu-label"), g.Text("Shot 2"))),
	}
	example.Check(t, jump, "console/console-sidebar/examples/top.html", "")

	counted := sidebarNodes()
	counted.Sections[1].Items[1].Children = g.Group{
		h.P(h.Class("cui-console-list-detail"), g.Text("14 takes")),
		h.P(h.Class("cui-console-list-detail"), g.Text("2 with errors")),
	}
	example.Check(t, counted, "console/console-sidebar/examples/item-children.html", "")
}

func sidebar() console.ConsoleSidebar {
	return console.ConsoleSidebar{AriaLabel: "x", Home: "/", Wordmark: "x", SkipLabel: "Skip", OpenAriaLabel: "Menu", CloseAriaLabel: "Close", Top: nil, Footer: nil, Current: "#y", Sections: []console.ConsoleMenuSection{
		{Title: "", Items: []console.ConsoleMenuItem{{Href: "#x", Label: "x", Icon: lucide.Icon{}, Children: nil}}},
		{Title: "", Items: []console.ConsoleMenuItem{{Href: "#y", Label: "y", Icon: lucide.Icon{}, Children: nil}, {Href: "#z", Label: "z", Icon: lucide.Icon{}, Children: nil}}},
	}}
}

func TestSidebarPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleSidebar)
		want   string
	}{
		{"no AriaLabel", func(s *console.ConsoleSidebar) { s.AriaLabel = "" }, "console.ConsoleSidebar needs an AriaLabel"},
		{"no Home", func(s *console.ConsoleSidebar) { s.Home = "" }, "console.ConsoleSidebar needs a Home"},
		{"no Wordmark", func(s *console.ConsoleSidebar) { s.Wordmark = "" }, "console.ConsoleSidebar needs a Wordmark"},
		{"no SkipLabel", func(s *console.ConsoleSidebar) { s.SkipLabel = "" }, "console.ConsoleSidebar needs a SkipLabel"},
		{"no OpenAriaLabel", func(s *console.ConsoleSidebar) { s.OpenAriaLabel = "" }, "console.ConsoleSidebar needs an OpenAriaLabel"},
		{"no CloseAriaLabel", func(s *console.ConsoleSidebar) { s.CloseAriaLabel = "" }, "console.ConsoleSidebar needs a CloseAriaLabel"},
		{"no Sections", func(s *console.ConsoleSidebar) { s.Sections = nil }, "console.ConsoleSidebar needs Sections"},
		{"Sections[1] with no Items", func(s *console.ConsoleSidebar) { s.Sections[1].Items = nil }, "console.ConsoleSidebar.Sections[1] needs Items"},
		{"Sections[1].Items[1] with no Href", func(s *console.ConsoleSidebar) { s.Sections[1].Items[1].Href = "" }, "console.ConsoleSidebar.Sections[1].Items[1] needs an Href"},
		{"Sections[1].Items[1] with no Label", func(s *console.ConsoleSidebar) { s.Sections[1].Items[1].Label = "" }, "console.ConsoleSidebar.Sections[1].Items[1] needs a Label"},
		{"two items of one Href", func(s *console.ConsoleSidebar) { s.Current, s.Sections[1].Items[1].Href = "", "#x" }, `console.ConsoleSidebar has two items "#x": each needs an Href of its own`},
		{"a Current naming no item", func(s *console.ConsoleSidebar) { s.Current = "#nowhere" }, `console.ConsoleSidebar.Current "#nowhere" matches no item's Href`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := sidebar()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Sidebar with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
