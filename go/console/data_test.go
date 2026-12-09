package console_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

// A value a site reads from its data (a record's text, how many records, the request's path) renders whatever it is,
// the empty value included: a render-time panic is for a mistake in code, and a blank in a hand-edited store would
// otherwise take the whole page down.
func TestDataValuesRenderEmpty(t *testing.T) {
	tabs := []console.ConsoleTab{{Label: "Overview", Href: "/a"}, {Label: "Keys", Href: "/a/keys"}}
	sidebar := sidebarNodes()
	sidebar.Current = "#nowhere"
	for _, tc := range []struct {
		name string
		node thtml.Node
		want string
	}{
		{"a table cell of no Label", console.ConsoleTableCell{Href: "/keys/1", Label: "", Detail: "unnamed"}, `<span class="cui-console-table-detail">unnamed</span>`},
		{"a list of no Rows", console.ConsoleList{Rows: nil}, ``},
		{"a list row of no Title or Children", console.ConsoleList{Rows: []console.ConsoleListRow{{Title: "", Detail: "", Children: nil}}}, `<div class="cui-console-list"><div class="cui-console-list-row"></div></div>`},
		{"a dl of no Items", console.ConsoleDl{Items: nil}, ``},
		{"a dl item of no Term", console.ConsoleDl{Items: []console.ConsoleDlItem{{Term: "", Details: []thtml.Flow{thtml.Text("v")}}}}, `<dl class="cui-console-dl"><dt></dt><dd>v</dd></dl>`},
		{"a badge of no Label", console.ConsoleBadge{Label: "", Color: console.ConsoleColorSuccess}, ``},
		{"a status of no Label", console.ConsoleStatus{Label: "", Detail: "", Color: console.ConsoleColorWarning}, `<span class="cui-console-status" data-color="warning"><span class="cui-console-status-mark"></span></span>`},
		{"a banner of no Title, Body or Actions", console.ConsoleBanner{Color: console.ConsoleColorError, Title: "", Body: nil, Actions: nil}, ``},
		{"a checkbox of no Label", console.ConsoleCheckbox{Label: "", Input: thtml.Input{Name: "album"}}, `<label class="cui-console-checkbox"><input name="album" type="checkbox" class="cui-console-checkbox-input">`},
		{"a section of no Title", console.ConsoleSection{Title: "", Detail: "", Children: nil}, `<section class="cui-console-section"><header class="cui-console-header"><h2 class="cui-console-h4-emph"></h2></header></section>`},
		{"a content of no Title", console.ConsoleContent{Sidebar: nil, Back: nil, Title: "", Detail: "", Children: nil}, `<h1 class="cui-console-h2"></h1>`},
		{"a chart bar of no Title", console.ConsoleChart{AriaLabel: "Events", Axis: console.ConsoleChartAxis{Start: "1", End: "2"}, Scale: nil, Empty: "", Plot: thtml.SVG{}, Bars: []console.ConsoleChartBar{{Title: "", Mark: thtml.SVGRect{}}}}, `<g class="cui-console-chart-bar"><title></title><rect class="cui-console-chart-mark"></rect></g>`},
		{"tabs whose Current is no tab's", console.ConsoleTabs{AriaLabel: "Sections", Tabs: tabs, Current: "/a?page=2"}, `<nav class="cui-console-tabs" aria-label="Sections"><a href="/a" class="cui-console-tab">Overview</a><a href="/a/keys" class="cui-console-tab">Keys</a></nav>`},
		{"a sidebar whose Current is no item's", sidebar, `aria-label="CrashCart"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if message := panicOf(tc.node); message != "" {
				t.Fatalf("%s: Render panicked with %q, want it rendered", tc.name, message)
			}
			got := example.Render(tc.node)
			if !contains(got, tc.want) {
				t.Errorf("%s rendered\n got: %s\nwant: %s", tc.name, got, tc.want)
			}
			if strings.Contains(tc.name, "Current") && strings.Contains(got, "aria-current") {
				t.Errorf("%s marked an item current: %s", tc.name, got)
			}
		})
	}
}

// contains is equality for an empty want, so a part that should write nothing writes nothing
func contains(got, want string) bool {
	if want == "" {
		return got == ""
	}
	return strings.Contains(got, want)
}
