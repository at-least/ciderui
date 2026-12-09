package console_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/lucide"
	h "maragu.dev/gomponents/html"
)

func sidebarNodes() console.ConsoleSidebar {
	signOut := h.Form(h.Action("#sign-out"), h.Method("post"),
		console.ConsoleBtn{Href: "", Label: "Sign Out", Submit: true, Variant: console.ConsoleBtnVariantPlain, Size: console.ConsoleBtnSizeMedium, Destructive: false, Attrs: nil},
	)
	return console.ConsoleSidebar{AriaLabel: "CrashCart", Home: "#home", Wordmark: "CrashCart", SkipLabel: "Skip to Content", OpenAriaLabel: "Menu", CloseAriaLabel: "Close", Footer: signOut, Current: "#issues", Sections: []console.ConsoleMenuSection{
		{Title: "", Items: []console.ConsoleMenuItem{
			{Href: "#projects", Label: "All Projects", Icon: lucide.LayoutGrid},
			{Href: "#issues", Label: "All Issues", Icon: lucide.Bug},
		}},
		{Title: "Projects", Items: []console.ConsoleMenuItem{
			{Href: "#shop", Label: "Shop", Icon: lucide.Icon{}},
			{Href: "#demo", Label: "Demo Shop", Icon: lucide.Icon{}},
		}},
		{Title: "", Items: []console.ConsoleMenuItem{
			{Href: "#alerts", Label: "Alerts", Icon: lucide.Bell},
		}},
	}}
}

func TestSidebarRendersTheExample(t *testing.T) {
	example.Check(t, sidebarNodes(), "../../components/console/console-sidebar/examples/sidebar.html")
}

func sidebar() console.ConsoleSidebar {
	return console.ConsoleSidebar{AriaLabel: "x", Home: "/", Wordmark: "x", SkipLabel: "Skip", OpenAriaLabel: "Menu", CloseAriaLabel: "Close", Footer: nil, Current: "#y", Sections: []console.ConsoleMenuSection{
		{Title: "", Items: []console.ConsoleMenuItem{{Href: "#x", Label: "x", Icon: lucide.Icon{}}}},
		{Title: "", Items: []console.ConsoleMenuItem{{Href: "#y", Label: "y", Icon: lucide.Icon{}}, {Href: "#z", Label: "z", Icon: lucide.Icon{}}}},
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

func TestSidebarSetsASectionWithNoTitleAfterTheFirstApartByARule(t *testing.T) {
	got := example.Render(sidebar())
	if want := `<span class="cui-console-menu-label">x</span></a><hr class="cui-console-menu-rule"><a class="cui-console-menu-item" href="#y" aria-current="page">`; !strings.Contains(got, want) {
		t.Errorf("a Sidebar whose second section has no Title wrote\n%s\nwant …%s…, a rule between the first section's last item and the second's first", got, want)
	}
	if count := strings.Count(got, "<hr "); count != 1 {
		t.Errorf("a Sidebar of two sections with no Title wrote %d rules, want 1: before the first section there is nothing to set apart", count)
	}
}
