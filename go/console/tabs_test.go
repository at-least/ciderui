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
	got := example.Render(console.ConsoleTabs{AriaLabel: "Project", Tabs: []console.ConsoleTab{{Label: "Overview", Href: "#overview"}}, Current: ""})
	if want := `<nav class="cui-console-tabs" aria-label="Project"><a class="cui-console-tab" href="#overview">Overview</a></nav>`; got != want {
		t.Errorf("tabs with no Current marked a tab current or wrote more than the tab:\n got: %s\nwant: %s", got, want)
	}
}

func TestTabsPanics(t *testing.T) {
	example.Panics(t, func() console.ConsoleTabs {
		return console.ConsoleTabs{AriaLabel: "X", Tabs: []console.ConsoleTab{{Label: "A", Href: "#a"}, {Label: "B", Href: "#b"}}, Current: "#a"}
	}, []example.Break[console.ConsoleTabs]{
		{Want: "console.ConsoleTabs needs an AriaLabel", Change: func(p *console.ConsoleTabs) { p.AriaLabel = "" }},
		{Want: "console.ConsoleTabs needs Tabs", Change: func(p *console.ConsoleTabs) { p.Tabs = nil }},
		{Want: `console.ConsoleTabs.Current "#c" matches no tab's Href`, Change: func(p *console.ConsoleTabs) { p.Current = "#c" }},
		{Want: `console.ConsoleTabs has two tabs "#a": each needs an Href of its own`, Change: func(p *console.ConsoleTabs) { p.Current = ""; p.Tabs[1].Href = "#a" }},
		{Want: "console.ConsoleTabs.Tabs[1] needs a Label", Change: func(p *console.ConsoleTabs) { p.Tabs[1].Label = "" }},
		{Want: "console.ConsoleTabs.Tabs[1] needs an Href", Change: func(p *console.ConsoleTabs) { p.Tabs[1].Href = "" }},
	})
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
	example.Panics(t, segmentedControl, []example.Break[console.ConsoleSegmentedControl]{
		{Want: "console.ConsoleSegmentedControl needs an AriaLabel", Change: func(p *console.ConsoleSegmentedControl) { p.AriaLabel = "" }},
		{Want: "console.ConsoleSegmentedControl needs a Name", Change: func(p *console.ConsoleSegmentedControl) { p.Name = "" }},
		{Want: "console.ConsoleSegmentedControl needs two Segments at least: one is no choice", Change: func(p *console.ConsoleSegmentedControl) { p.Segments = p.Segments[:1] }},
		{Want: "console.ConsoleSegmentedControl.Segments[1] needs a Label", Change: func(p *console.ConsoleSegmentedControl) { p.Segments[1].Label = "" }},
		{Want: "console.ConsoleSegmentedControl.Segments[1] needs a Value", Change: func(p *console.ConsoleSegmentedControl) { p.Segments[1].Value = "" }},
		{Want: `console.ConsoleSegmentedControl.Value "" matches no segment's Value`, Change: func(p *console.ConsoleSegmentedControl) { p.Value = "" }},
		{Want: `console.ConsoleSegmentedControl.Value "sound" matches no segment's Value`, Change: func(p *console.ConsoleSegmentedControl) { p.Value = "sound" }},
		{Want: `console.ConsoleSegmentedControl has two segments "picture": each needs a Value of its own`, Change: func(p *console.ConsoleSegmentedControl) { p.Segments[1].Value = "picture" }},
	})
}

func TestSegmentedControlChecksTheSegmentOfItsValue(t *testing.T) {
	control := segmentedControl()
	control.Segments = append(control.Segments, console.ConsoleSegment{Value: "sound", Label: "The sound"})
	control.Value = "line"
	got := example.Render(control)
	for _, segment := range control.Segments {
		radio := `<input type="radio" name="about" value="` + segment.Value + `"`
		checked := radio + ` checked>`
		if segment.Value == control.Value && !strings.Contains(got, checked) {
			t.Errorf("the segment of the Value %q is not checked: %s", segment.Value, got)
		}
		if segment.Value != control.Value && (strings.Contains(got, checked) || !strings.Contains(got, radio+`>`)) {
			t.Errorf("the segment %q, not the Value's, is checked or missing: %s", segment.Value, got)
		}
	}
}
