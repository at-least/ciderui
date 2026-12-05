package console_test

import (
	"strings"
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
	example.Check(t, console.ConsoleTabs{AriaLabel: "Project", Tabs: underlined, Current: "#overview"}, "console/console-tabs/examples/tabs.html", "")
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

func segmentedControl() console.ConsoleSegmentedControl {
	return console.ConsoleSegmentedControl{AriaLabel: "About", Name: "about", Segments: []console.ConsoleSegment{
		{Value: "picture", Label: "The picture"},
		{Value: "line", Label: "The line"},
	}, Value: "picture"}
}

func TestSegmentedControlRendersTheExample(t *testing.T) {
	example.Check(t, segmentedControl(), "console/console-tabs/examples/radios.html", "")
}

func TestSegmentedControlPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleSegmentedControl)
		want   string
	}{
		{"no AriaLabel", func(c *console.ConsoleSegmentedControl) { c.AriaLabel = "" }, "console.ConsoleSegmentedControl needs an AriaLabel"},
		{"no Name", func(c *console.ConsoleSegmentedControl) { c.Name = "" }, "console.ConsoleSegmentedControl needs a Name"},
		{"one Segment", func(c *console.ConsoleSegmentedControl) { c.Segments = c.Segments[:1] }, "console.ConsoleSegmentedControl needs two Segments at least: one is no choice"},
		{"Segments[1] with no Label", func(c *console.ConsoleSegmentedControl) { c.Segments[1].Label = "" }, "console.ConsoleSegmentedControl.Segments[1] needs a Label"},
		{"Segments[1] with no Value", func(c *console.ConsoleSegmentedControl) { c.Segments[1].Value = "" }, "console.ConsoleSegmentedControl.Segments[1] needs a Value"},
		{"no Value", func(c *console.ConsoleSegmentedControl) { c.Value = "" }, `console.ConsoleSegmentedControl.Value "" matches no segment's Value`},
		{"a Value naming no segment", func(c *console.ConsoleSegmentedControl) { c.Value = "sound" }, `console.ConsoleSegmentedControl.Value "sound" matches no segment's Value`},
		{"two segments of one Value", func(c *console.ConsoleSegmentedControl) { c.Segments[1].Value = "picture" }, `console.ConsoleSegmentedControl has two segments "picture": each needs a Value of its own`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := segmentedControl()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a SegmentedControl with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestSegmentedControlChecksTheSegmentOfItsValueAlone(t *testing.T) {
	control := segmentedControl()
	control.Segments = append(control.Segments, console.ConsoleSegment{Value: "sound", Label: "The sound"})
	control.Value = "line"
	got := example.Render(control)
	for _, want := range []string{`value="picture">The picture`, `value="line" checked>The line`, `value="sound">The sound`} {
		if !strings.Contains(got, want) {
			t.Errorf("a segmented control whose Value is %q does not check that segment alone, lacking %s:\n got: %s", control.Value, want, got)
		}
	}
}
