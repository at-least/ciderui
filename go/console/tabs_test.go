package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
)

func TestTabsRendersTheExamples(t *testing.T) {
	underlined := []console.ConsoleTab{
		{Label: "Overview", Href: "#overview"},
		{Label: "Issues", Href: "#issues"},
		{Label: "Releases", Href: "#releases"},
	}
	example.Check(t, console.ConsoleTabs{AriaLabel: "Project", Tabs: underlined, Current: "#overview"}, "../../components/console/console-tabs/examples/tabs.html")
}

func TestTabsWithNoCurrentMarkNoTab(t *testing.T) {
	want := `<nav class="cui-console-tabs" aria-label="Project"><a class="cui-console-tab" href="#overview">Overview</a></nav>`
	if got := example.Render(console.ConsoleTabs{AriaLabel: "Project", Tabs: []console.ConsoleTab{{Label: "Overview", Href: "#overview"}}, Current: ""}); got != want {
		t.Errorf("tabs with no Current marked a tab current or wrote more than the tab:\n got: %s\nwant: %s", got, want)
	}
}

func TestTabsPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleTabs)
		want   string
	}{
		{"no AriaLabel", func(t *console.ConsoleTabs) { t.AriaLabel = "" }, "console.ConsoleTabs needs an AriaLabel"},
		{"no Tabs", func(t *console.ConsoleTabs) { t.Tabs = nil }, "console.ConsoleTabs needs Tabs"},
		{"a Current naming no tab", func(t *console.ConsoleTabs) { t.Current = "#c" }, `console.ConsoleTabs.Current "#c" matches no tab's Href`},
		{"two tabs of one Href", func(t *console.ConsoleTabs) { t.Current, t.Tabs[1].Href = "", "#a" }, `console.ConsoleTabs has two tabs "#a": each needs an Href of its own`},
		{"Tabs[1] with no Label", func(t *console.ConsoleTabs) { t.Tabs[1].Label = "" }, "console.ConsoleTabs.Tabs[1] needs a Label"},
		{"Tabs[1] with no Href", func(t *console.ConsoleTabs) { t.Tabs[1].Href = "" }, "console.ConsoleTabs.Tabs[1] needs an Href"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := console.ConsoleTabs{AriaLabel: "X", Tabs: []console.ConsoleTab{{Label: "A", Href: "#a"}, {Label: "B", Href: "#b"}}, Current: "#a"}
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("Tabs with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
