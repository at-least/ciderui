package acceptance

import (
	"io"
	"strings"
	"testing"

	"github.com/at-least/ciderui"
	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/lucide"
	"github.com/newlix/thtml"
)

// withClass is an icon with the kit's class before its own, as a part writes it.
func withClass(icon thtml.SVG, class thtml.Class) thtml.SVG {
	icon.Class = append([]thtml.Class{class}, icon.Class...)
	return icon
}

// nodeFunc is a node whose Render is a function: a row a response writes alone.
type nodeFunc func(io.Writer) error

func (f nodeFunc) Render(w io.Writer) error { return f(w) }

// counted is a page's part that counts how often its markup is asked for.
type counted struct {
	thtml.FlowPart `exhaustruct:"optional"`

	renders *int
}

func (c counted) HTML() []thtml.Flow {
	*c.renders++
	return flow(thtml.B{Children: words("Go")})
}

func (c counted) Render(w io.Writer) error { return thtml.RenderAll(w, c.HTML()) }

func TestConsolePageAndContentRenderSidebarHeaderOverlaysAndTitle(t *testing.T) {
	sidebar := console.ConsoleSidebar{
		AriaLabel:      "Navigation",
		Home:           "/",
		Wordmark:       "Acme",
		SkipLabel:      "Skip to content",
		OpenAriaLabel:  "Open navigation",
		CloseAriaLabel: "Close navigation",
		Footer:         flow(para("v1")),
		Sections: []console.ConsoleMenuSection{
			{
				Title: "Work",
				Items: []console.ConsoleMenuItem{
					{Href: "/jobs", Label: "Jobs", Icon: lucide.Activity},
				},
			},
			{
				Title: "",
				Items: []console.ConsoleMenuItem{
					{Href: "/settings", Label: "Settings", Icon: thtml.SVG{}},
				},
			},
		},
		Current: "/jobs",
	}
	doc := console.ConsolePage{
		Lang:   "en",
		Head:   []thtml.Metadata{thtml.Link{Rel: []thtml.Rel{thtml.RelStylesheet}, Href: "/console-app.css"}},
		Scheme: console.ConsoleSchemeLight,
		Content: console.ConsoleContent{
			Sidebar:  &sidebar,
			Back:     &console.ConsoleContentBack{Href: "/", Label: "Home"},
			Title:    "Jobs",
			Detail:   "Queued and running tasks.",
			Children: flow(para("Body")),
		},
		Overlays: flow(thtml.Dialog{Class: []thtml.Class{"cui-console-dialog"}, ID: "confirm", ARIA: thtml.ARIA{Label: "Confirm"}}),
	}
	got, err := renderHTML(doc)
	if err != nil {
		t.Fatalf("console.ConsolePage.Render: %v", err)
	}
	if problems := ciderui.CheckMarkup(got); len(problems) > 0 {
		t.Errorf("CheckMarkup(console.ConsolePage) = %q, want nil", problems)
	}
	sheetAt := strings.Index(got, `href="`+string(ciderui.ConsoleStylesheet())+`"`)
	ownAt := strings.Index(got, `href="/console-app.css"`)
	if sheetAt < 0 || ownAt <= sheetAt {
		t.Errorf("console.ConsolePage = %q, want %s before /console-app.css", got, ciderui.ConsoleStylesheet())
	}
	for _, want := range []string{
		`<html class="cui-light" lang="en">`,
		`<title>Jobs - Acme</title>`,
		`id="cui-console-sidebar"`,
		`popovertarget="cui-console-sidebar"`,
		`<hr class="cui-console-menu-rule">`,
		`href="/jobs" class="cui-console-menu-item" aria-current="page"`,
		`<a href="/" class="cui-console-link cui-console-link-back">`,
		`<h1 class="cui-console-h2">Jobs</h1>`,
		`<p class="cui-console-header-detail">Queued and running tasks.</p>`,
		`<p>Body</p>`,
		`</main></div><dialog class="cui-console-dialog" id="confirm" aria-label="Confirm"></dialog></body>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("console.ConsolePage = %q, missing %q", got, want)
		}
	}
}

func TestConsolePageTitledAsItsWordmarkWritesItOnce(t *testing.T) {
	sidebar := console.ConsoleSidebar{
		AriaLabel:      "Navigation",
		Home:           "/",
		Wordmark:       "Acme",
		SkipLabel:      "Skip to content",
		OpenAriaLabel:  "Open navigation",
		CloseAriaLabel: "Close navigation",
		Footer:         nil,
		Sections:       []console.ConsoleMenuSection{{Title: "", Items: []console.ConsoleMenuItem{{Href: "/", Label: "Home", Icon: thtml.SVG{}}}}},
		Current:        "/",
	}
	got, err := renderHTML(console.ConsolePage{Lang: "en", Head: nil, Scheme: console.ConsoleSchemeSystem, Content: console.ConsoleContent{Sidebar: &sidebar, Back: nil, Title: "Acme", Detail: "", Children: nil}, Overlays: nil})
	if err != nil {
		t.Fatalf("console.ConsolePage.Render: %v", err)
	}
	if want := `<title>Acme</title>`; !strings.Contains(got, want) {
		t.Errorf("console.ConsolePage titled Acme under the wordmark Acme = %q, missing %q", got, want)
	}
}

func TestConsoleBadgeBtnAndStatusRenderStates(t *testing.T) {
	neutralBadge, err := renderHTML(console.ConsoleBadge{Label: "Draft", Color: console.ConsoleColorNeutral})
	if err != nil {
		t.Fatalf("ConsoleBadge(neutral).Render: %v", err)
	}
	if want := `<span class="cui-console-badge">Draft</span>`; neutralBadge != want {
		t.Errorf("ConsoleBadge(neutral) = %q, want %q", neutralBadge, want)
	}
	warnBadge, err := renderHTML(console.ConsoleBadge{Label: "Slow", Color: console.ConsoleColorWarning})
	if err != nil {
		t.Fatalf("ConsoleBadge(warning).Render: %v", err)
	}
	if want := `<span class="cui-console-badge" data-color="warning">Slow</span>`; warnBadge != want {
		t.Errorf("ConsoleBadge(warning) = %q, want %q", warnBadge, want)
	}

	dangerBtn, err := renderHTML(console.ConsoleBtn[thtml.Button]{
		Element:     thtml.Button{Type: thtml.ButtonTypeSubmit},
		Label:       "Delete",
		Variant:     console.ConsoleBtnVariantFilled,
		Size:        console.ConsoleBtnSizeSmall,
		Destructive: true,
	})
	if err != nil {
		t.Fatalf("ConsoleBtn.Render: %v", err)
	}
	if want := `<button type="submit" class="cui-console-btn" data-color="error" data-size="sm" data-variant="filled">Delete</button>`; dangerBtn != want {
		t.Errorf("ConsoleBtn = %q, want %q", dangerBtn, want)
	}

	status, err := renderHTML(console.ConsoleStatus{Label: "Stalled", Detail: "10 s"})
	if err != nil {
		t.Fatalf("ConsoleStatus.Render: %v", err)
	}
	for _, want := range []string{`<span class="cui-console-status"><span class="cui-console-status-mark"></span>Stalled</span>`, `<span class="cui-console-status-detail">10 s</span>`} {
		if !strings.Contains(status, want) {
			t.Errorf("ConsoleStatus = %q, missing %q", status, want)
		}
	}
}

func TestConsoleCheckboxKeepsThePagesInput(t *testing.T) {
	checkbox, err := renderHTML(console.ConsoleCheckbox{
		Label: "Notify team",
		Input: thtml.Input{Name: "notify", Checked: true},
	})
	if err != nil {
		t.Fatalf("ConsoleCheckbox.Render: %v", err)
	}
	if want := `<input checked name="notify" type="checkbox" class="cui-console-checkbox-input">`; !strings.Contains(checkbox, want) {
		t.Errorf("ConsoleCheckbox = %q, missing %q", checkbox, want)
	}
}

func TestConsoleTableRowWritesOneRowAsItsTableDoes(t *testing.T) {
	table := console.ConsoleTable{
		Columns:  []console.ConsoleTableColumn{{Label: "Job", Figure: false}, {Label: "Duration", Figure: true}},
		Rows:     nil,
		Body:     thtml.Tbody{},
		Headless: false,
	}
	got, err := renderHTML(table.Row(console.ConsoleTableRow{Cells: []thtml.Flow{console.ConsoleTableCell{Href: "/jobs/1", Label: "Build", Detail: "main"}, nil}}))
	if err != nil {
		t.Fatalf("ConsoleTable.Row.Render: %v", err)
	}
	want := `<tr><td><a href="/jobs/1" class="cui-console-table-link">Build</a><span class="cui-console-table-detail">main</span></td><td class="cui-console-table-figure" data-empty="" data-label="Duration">—</td></tr>`
	if got != want {
		t.Errorf("ConsoleTable.Row = %q, want %q", got, want)
	}
}

func TestConsolePartsRefuseABlankRequiredField(t *testing.T) {
	var noSize console.ConsoleEmptySize
	sidebar := func(change func(*console.ConsoleSidebar)) console.ConsoleSidebar {
		shown := console.ConsoleSidebar{
			AriaLabel:      "Navigation",
			Home:           "/",
			Wordmark:       "Acme",
			SkipLabel:      "Skip to content",
			OpenAriaLabel:  "Open navigation",
			CloseAriaLabel: "Close navigation",
			Footer:         nil,
			Sections: []console.ConsoleMenuSection{
				{Title: "Work", Items: []console.ConsoleMenuItem{{Href: "/jobs", Label: "Jobs", Icon: thtml.SVG{}}, {Href: "/builds", Label: "Builds", Icon: thtml.SVG{}}}},
				{Title: "", Items: []console.ConsoleMenuItem{{Href: "/settings", Label: "Settings", Icon: thtml.SVG{}}}},
			},
			Current: "",
		}
		change(&shown)
		return shown
	}
	tabs := func(change func(*console.ConsoleTabs)) console.ConsoleTabs {
		shown := console.ConsoleTabs{
			AriaLabel: "Sections",
			Tabs:      []console.ConsoleTab{{Label: "Overview", Href: "/overview"}, {Label: "Logs", Href: "/logs"}},
			Current:   "",
		}
		change(&shown)
		return shown
	}
	cases := []refused{
		{"a page whose content has no Title", console.ConsolePage{Lang: "en", Head: nil, Scheme: console.ConsoleSchemeSystem, Content: console.ConsoleContent{Sidebar: nil, Back: nil, Title: "", Detail: "", Children: nil}, Overlays: nil}, "console.ConsolePage.Content needs a Title"},
		{"a sidebar with no Sections", console.ConsoleSidebar{AriaLabel: "Navigation", Home: "/", Wordmark: "Acme", SkipLabel: "Skip to content", OpenAriaLabel: "Open navigation", CloseAriaLabel: "Close navigation", Footer: nil, Sections: nil, Current: ""}, "console.ConsoleSidebar needs Sections"},
		{"a field whose control has no ID", console.ConsoleField[thtml.Input]{Label: "Role", Error: "", Control: thtml.Input{}}, "console.ConsoleField.Control needs an ID"},
		{"a field whose control writes its own ARIA", console.ConsoleField[thtml.Textarea]{Label: "Note", Error: "", Control: builtApart(thtml.Textarea{ID: "note", ARIA: thtml.ARIA{Invalid: thtml.True}})}, "console.ConsoleField writes its Control's ARIA itself: leave ARIA out, and set what the part's own fields offer"},
		{"a checkbox with no Label", console.ConsoleCheckbox{Label: "", Input: thtml.Input{}}, "console.ConsoleCheckbox needs a Label"},
		{"a checkbox whose input has a type", console.ConsoleCheckbox{Label: "Notify team", Input: builtApart(thtml.Input{Type: thtml.InputTypeRadio})}, "console.ConsoleCheckbox writes its Input's Type itself: leave Type out, and set what the part's own fields offer"},
		{"a disclosure with no Summary", console.ConsoleDisclosure{Summary: "", Children: nil}, "console.ConsoleDisclosure needs a Summary"},
		{"an empty state with no Size", console.ConsoleEmpty{Size: noSize, Title: "No builds", Body: ""}, "console.ConsoleEmpty needs a Size: ConsoleEmptySizeSmall (a card) or ConsoleEmptySizeLarge (a whole page)"},
		{"a table cell with no Label", console.ConsoleTableCell{Href: "", Label: "", Detail: ""}, "console.ConsoleTableCell needs a Label"},
		{"a chart with no AriaLabel", console.ConsoleChart{AriaLabel: "", Scale: nil, Empty: "", Axis: console.ConsoleChartAxis{Start: "Mon", End: "Sun"}, Plot: thtml.SVG{}, Bars: nil}, "console.ConsoleChart needs an AriaLabel"},
		{"a list with no Rows", console.ConsoleList{Rows: nil}, "console.ConsoleList needs Rows: a page with none shows a ConsoleEmpty"},
		{"a badge with no Label", console.ConsoleBadge{Label: "", Color: console.ConsoleColorNeutral}, "console.ConsoleBadge needs a Label"},
		{"a banner of no color", console.ConsoleBanner{Color: console.ConsoleColorNeutral, Title: "Queued", Body: nil, Actions: nil}, "console.ConsoleBanner needs a Color: ConsoleColorInfo, ConsoleColorSuccess, ConsoleColorWarning or ConsoleColorError"},
		{"a banner with nothing to show", console.ConsoleBanner{Color: console.ConsoleColorInfo, Title: "", Body: nil, Actions: nil}, "console.ConsoleBanner needs a Title, a Body or Actions"},
		{"a status with no Label", console.ConsoleStatus{Label: "", Detail: "10 s"}, "console.ConsoleStatus needs a Label"},
		{"a section with no Title", console.ConsoleSection{Title: "", Detail: "", Children: nil}, "console.ConsoleSection needs a Title"},
		{"a button with no Label", console.ConsoleBtn[thtml.Button]{Element: thtml.Button{}, Label: "", Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false}, "console.ConsoleBtn needs a Label"},
		{"a link button whose element has children", console.ConsoleBtn[thtml.A]{Element: builtApart(thtml.A{Href: "/x", Children: words("Go")}), Label: "Go", Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false}, "console.ConsoleBtn writes its Element's Children itself: leave Children out, and set what the part's own fields offer"},
		{"a chart whose plot has children", console.ConsoleChart{AriaLabel: "Requests", Scale: nil, Empty: "", Axis: console.ConsoleChartAxis{Start: "Mon", End: "Sun"}, Plot: builtApart(thtml.SVG{Children: []thtml.SVGChild{thtml.SVGRect{}}}), Bars: nil}, "console.ConsoleChart writes its Plot's Children itself: leave Children out, and set what the part's own fields offer"},
		{"a chart's bar with no Title", console.ConsoleChart{AriaLabel: "Requests", Scale: nil, Empty: "", Axis: console.ConsoleChartAxis{Start: "Mon", End: "Sun"}, Plot: thtml.SVG{}, Bars: []console.ConsoleChartBar{{Title: "", Mark: thtml.SVGRect{}}}}, "console.ConsoleChart.Bars[0] needs a Title"},
		{"a chart whose scale has no Peak", console.ConsoleChart{AriaLabel: "Requests", Scale: &console.ConsoleChartScale{Peak: "", Half: "10"}, Empty: "", Axis: console.ConsoleChartAxis{Start: "Mon", End: "Sun"}, Plot: thtml.SVG{}, Bars: nil}, "console.ConsoleChart.Scale needs a Peak"},
		{"a chart whose scale has no Half", console.ConsoleChart{AriaLabel: "Requests", Scale: &console.ConsoleChartScale{Peak: "20", Half: ""}, Empty: "", Axis: console.ConsoleChartAxis{Start: "Mon", End: "Sun"}, Plot: thtml.SVG{}, Bars: nil}, "console.ConsoleChart.Scale needs a Half"},
		{"a chart whose axis has no Start", console.ConsoleChart{AriaLabel: "Requests", Scale: nil, Empty: "", Axis: console.ConsoleChartAxis{Start: "", End: "Sun"}, Plot: thtml.SVG{}, Bars: nil}, "console.ConsoleChart.Axis needs a Start"},
		{"a chart whose axis has no End", console.ConsoleChart{AriaLabel: "Requests", Scale: nil, Empty: "", Axis: console.ConsoleChartAxis{Start: "Mon", End: ""}, Plot: thtml.SVG{}, Bars: nil}, "console.ConsoleChart.Axis needs an End"},
		{"a content with no Title", console.ConsoleContent{Sidebar: nil, Back: nil, Title: "", Detail: "", Children: nil}, "console.ConsoleContent needs a Title"},
		{"a content whose back link has no Href", console.ConsoleContent{Sidebar: nil, Back: &console.ConsoleContentBack{Href: "", Label: "Projects"}, Title: "Builds", Detail: "", Children: nil}, "console.ConsoleContent.Back needs an Href"},
		{"a content whose back link has no Label", console.ConsoleContent{Sidebar: nil, Back: &console.ConsoleContentBack{Href: "/projects", Label: ""}, Title: "Builds", Detail: "", Children: nil}, "console.ConsoleContent.Back needs a Label"},
		{"an empty state with no Title", console.ConsoleEmpty{Size: console.ConsoleEmptySizeSmall, Title: "", Body: ""}, "console.ConsoleEmpty needs a Title"},
		{"a field with no Label", console.ConsoleField[thtml.Input]{Label: "", Error: "", Control: thtml.Input{ID: "role"}}, "console.ConsoleField needs a Label"},
		{"a list row whose Children are an empty list", console.ConsoleList{Rows: []console.ConsoleListRow{{Label: "", Detail: "", Children: []thtml.Flow{}}}}, "console.ConsoleList.Rows[0] needs a Label or Children"},
		{"a table with no Columns", console.ConsoleTable{Columns: nil, Rows: nil, Body: thtml.Tbody{}, Headless: false}, "console.ConsoleTable needs Columns"},
		{"a table whose second column has no Label", console.ConsoleTable{Columns: []console.ConsoleTableColumn{{Label: "Job", Figure: false}, {Label: "", Figure: true}}, Rows: nil, Body: thtml.Tbody{}, Headless: false}, "console.ConsoleTable.Columns[1] needs a Label"},
		{"a table whose body has rows of its own", console.ConsoleTable{Columns: []console.ConsoleTableColumn{{Label: "Job", Figure: false}}, Rows: nil, Body: builtApart(thtml.Tbody{Children: []thtml.Tr{{}}}), Headless: false}, "console.ConsoleTable writes its Body's Children itself: leave Children out, and set what the part's own fields offer"},
		{"a list row with no Label and no Children", console.ConsoleList{Rows: []console.ConsoleListRow{{Label: "", Detail: "", Children: nil}}}, "console.ConsoleList.Rows[0] needs a Label or Children"},
		{"a sidebar with no AriaLabel", sidebar(func(shown *console.ConsoleSidebar) { shown.AriaLabel = "" }), "console.ConsoleSidebar needs an AriaLabel"},
		{"a sidebar with no Home", sidebar(func(shown *console.ConsoleSidebar) { shown.Home = "" }), "console.ConsoleSidebar needs a Home"},
		{"a sidebar with no Wordmark", sidebar(func(shown *console.ConsoleSidebar) { shown.Wordmark = "" }), "console.ConsoleSidebar needs a Wordmark"},
		{"a sidebar with no SkipLabel", sidebar(func(shown *console.ConsoleSidebar) { shown.SkipLabel = "" }), "console.ConsoleSidebar needs a SkipLabel"},
		{"a sidebar with no OpenAriaLabel", sidebar(func(shown *console.ConsoleSidebar) { shown.OpenAriaLabel = "" }), "console.ConsoleSidebar needs an OpenAriaLabel"},
		{"a sidebar with no CloseAriaLabel", sidebar(func(shown *console.ConsoleSidebar) { shown.CloseAriaLabel = "" }), "console.ConsoleSidebar needs a CloseAriaLabel"},
		{"a sidebar whose second section has no Items", sidebar(func(shown *console.ConsoleSidebar) { shown.Sections[1].Items = nil }), "console.ConsoleSidebar.Sections[1] needs Items"},
		{"a sidebar item with no Href", sidebar(func(shown *console.ConsoleSidebar) { shown.Sections[1].Items[0].Href = "" }), "console.ConsoleSidebar.Sections[1].Items[0] needs an Href"},
		{"a sidebar item with no Label", sidebar(func(shown *console.ConsoleSidebar) { shown.Sections[0].Items[1].Label = "" }), "console.ConsoleSidebar.Sections[0].Items[1] needs a Label"},
		{"tabs with no AriaLabel", tabs(func(shown *console.ConsoleTabs) { shown.AriaLabel = "" }), "console.ConsoleTabs needs an AriaLabel"},
		{"tabs with no Tabs", tabs(func(shown *console.ConsoleTabs) { shown.Tabs = nil }), "console.ConsoleTabs needs Tabs"},
		{"a second tab with no Label", tabs(func(shown *console.ConsoleTabs) { shown.Tabs[1].Label = "" }), "console.ConsoleTabs.Tabs[1] needs a Label"},
		{"a second tab with no Href", tabs(func(shown *console.ConsoleTabs) { shown.Tabs[1].Href = "" }), "console.ConsoleTabs.Tabs[1] needs an Href"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, panicked, err := renderPanic(tc.node)
			if err != nil {
				t.Fatalf("%s.Render: %v", tc.name, err)
			}
			if !panicked || got != tc.want {
				t.Errorf("%s = (%q, panicked=%v), want (%q, panicked=true)", tc.name, got, panicked, tc.want)
			}
		})
	}
}

func TestConsoleTableRefusesARowWithAnotherCountOfCellsThanColumns(t *testing.T) {
	cases := []refused{
		{"a table row with a cell too few", console.ConsoleTable{Columns: []console.ConsoleTableColumn{{Label: "Job", Figure: false}, {Label: "Duration", Figure: true}}, Rows: []console.ConsoleTableRow{{Cells: flow(thtml.Text("Build"))}}, Body: thtml.Tbody{}, Headless: false}, "console.ConsoleTable.Rows[0] needs a cell for each column: 2 columns, 1 cells"},
		{"a table row with a cell too many", console.ConsoleTable{Columns: []console.ConsoleTableColumn{{Label: "Job", Figure: false}}, Rows: []console.ConsoleTableRow{{Cells: flow(thtml.Text("Build"), thtml.Text("2 s"))}}, Body: thtml.Tbody{}, Headless: false}, "console.ConsoleTable.Rows[0] needs a cell for each column: 1 columns, 2 cells"},
		{"a row swapped alone with a cell too few", nodeFunc(func(w io.Writer) error {
			table := console.ConsoleTable{Columns: []console.ConsoleTableColumn{{Label: "Job", Figure: false}, {Label: "Duration", Figure: true}}, Rows: nil, Body: thtml.Tbody{}, Headless: false}
			return table.Row(console.ConsoleTableRow{Cells: flow(thtml.Text("Build"))}).Render(w)
		}), "console.ConsoleTableRow needs a cell for each column: 2 columns, 1 cells"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, panicked, err := renderPanic(tc.node)
			if err != nil {
				t.Fatalf("%s.Render: %v", tc.name, err)
			}
			if !panicked || got != tc.want {
				t.Errorf("%s = (%q, panicked=%v), want (%q, panicked=true)", tc.name, got, panicked, tc.want)
			}
		})
	}
}

func TestConsoleSidebarAndTabsRefuseAnHrefTwiceAndACurrentOfNone(t *testing.T) {
	sidebar := func(change func(*console.ConsoleSidebar)) console.ConsoleSidebar {
		shown := console.ConsoleSidebar{
			AriaLabel:      "Navigation",
			Home:           "/",
			Wordmark:       "Acme",
			SkipLabel:      "Skip to content",
			OpenAriaLabel:  "Open navigation",
			CloseAriaLabel: "Close navigation",
			Footer:         nil,
			Sections: []console.ConsoleMenuSection{
				{Title: "Work", Items: []console.ConsoleMenuItem{{Href: "/jobs", Label: "Jobs", Icon: thtml.SVG{}}, {Href: "/builds", Label: "Builds", Icon: thtml.SVG{}}}},
				{Title: "", Items: []console.ConsoleMenuItem{{Href: "/settings", Label: "Settings", Icon: thtml.SVG{}}}},
			},
			Current: "",
		}
		change(&shown)
		return shown
	}
	tabs := func(change func(*console.ConsoleTabs)) console.ConsoleTabs {
		shown := console.ConsoleTabs{
			AriaLabel: "Sections",
			Tabs:      []console.ConsoleTab{{Label: "Overview", Href: "/overview"}, {Label: "Logs", Href: "/logs"}},
			Current:   "",
		}
		change(&shown)
		return shown
	}
	cases := []refused{
		{"a sidebar with two items of one Href", sidebar(func(shown *console.ConsoleSidebar) { shown.Sections[1].Items[0].Href = "/jobs" }), `console.ConsoleSidebar has two items "/jobs": each needs an Href of its own`},
		{"a sidebar whose Current is no item's", sidebar(func(shown *console.ConsoleSidebar) { shown.Current = "/missing" }), `console.ConsoleSidebar.Current "/missing" matches no item's Href`},
		{"two tabs of one Href", tabs(func(shown *console.ConsoleTabs) { shown.Tabs[1].Href = "/overview" }), `console.ConsoleTabs has two tabs "/overview": each needs an Href of its own`},
		{"tabs whose Current is no tab's", tabs(func(shown *console.ConsoleTabs) { shown.Current = "/missing" }), `console.ConsoleTabs.Current "/missing" matches no tab's Href`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, panicked, err := renderPanic(tc.node)
			if err != nil {
				t.Fatalf("%s.Render: %v", tc.name, err)
			}
			if !panicked || got != tc.want {
				t.Errorf("%s = (%q, panicked=%v), want (%q, panicked=true)", tc.name, got, panicked, tc.want)
			}
		})
	}
}

func TestConsoleListReturnsTheErrorOfARowsChildren(t *testing.T) {
	list := console.ConsoleList{Rows: []console.ConsoleListRow{{Label: "Region", Detail: "", Children: flow(thtml.Div{Class: []thtml.Class{thtml.Class(builtApart("two words"))}})}}}
	if got, err := renderHTML(list); err == nil {
		t.Errorf("console.ConsoleList of a row whose Children thtml refuses = (%q, nil), want the refusal", got)
	}
}

// a page's part may cost, or render differently, a second time
func TestConsoleListRendersARowsChildrenOnce(t *testing.T) {
	renders := 0
	got, err := renderHTML(console.ConsoleList{Rows: []console.ConsoleListRow{{Label: "", Detail: "", Children: flow(counted{renders: &renders})}}})
	if err != nil {
		t.Fatalf("console.ConsoleList.Render: %v", err)
	}
	if want := `<div class="cui-console-list"><div class="cui-console-list-row"><b>Go</b></div></div>`; got != want {
		t.Errorf("console.ConsoleList of a row of Children alone = %q, want %q", got, want)
	}
	if renders != 1 {
		t.Errorf("console.ConsoleList rendered its row's Children %d times, want 1", renders)
	}
}

func TestConsoleFieldWithNoErrorWritesNoErrorLineAndNoInvalidState(t *testing.T) {
	got, err := renderHTML(console.ConsoleField[thtml.Input]{Label: "Role", Error: "", Control: thtml.Input{ID: "role"}})
	if err != nil {
		t.Fatalf("console.ConsoleField.Render: %v", err)
	}
	if want := `<div class="cui-console-field"><label for="role" class="cui-console-field-label">Role</label><input class="cui-console-field-input" id="role"></div>`; got != want {
		t.Errorf("console.ConsoleField with no Error = %q, want %q", got, want)
	}
}

func iconHTML(t *testing.T, icon thtml.Node) string {
	t.Helper()
	got, err := renderHTML(icon)
	if err != nil {
		t.Fatalf("an icon's Render: %v", err)
	}
	return got
}

func TestConsolePartsNameTheirElementsClassesAndAttributes(t *testing.T) {
	sidebar := console.ConsoleSidebar{
		AriaLabel:      "Navigation",
		Home:           "/home",
		Wordmark:       "Acme",
		SkipLabel:      "Skip to content",
		OpenAriaLabel:  "Open navigation",
		CloseAriaLabel: "Close navigation",
		Footer:         flow(para("v1")),
		Sections: []console.ConsoleMenuSection{
			{Title: "Work", Items: []console.ConsoleMenuItem{{Href: "/jobs", Label: "Jobs", Icon: lucide.Activity}}},
			{Title: "", Items: []console.ConsoleMenuItem{{Href: "/settings", Label: "Settings", Icon: thtml.SVG{}}}},
		},
		Current: "/jobs",
	}
	untitled := sidebar
	untitled.Sections = []console.ConsoleMenuSection{{Title: "", Items: []console.ConsoleMenuItem{{Href: "/settings", Label: "Settings", Icon: thtml.SVG{}}}}}
	untitled.Current = ""
	banner := func(color, role string, icon thtml.SVG, inside string) string {
		return `<div class="cui-console-banner" role="` + role + `" data-color="` + color + `">` + iconHTML(t, withClass(icon, "cui-console-banner-icon")) + `<div>` + inside + `</div></div>`
	}
	cases := []written{
		{"the page's body", console.ConsolePage{Lang: "en", Head: nil, Scheme: console.ConsoleSchemeSystem, Content: console.ConsoleContent{Sidebar: nil, Back: nil, Title: "Review", Detail: "", Children: nil}, Overlays: nil}, []string{
			`<body class="cui-console-page">`,
			`<h1 class="cui-console-h2">Review</h1>`,
		}},
		{"the sidebar's skip link, menu and footer", sidebar, []string{
			`<a href="#main" class="cui-console-btn cui-console-skip" data-variant="filled">Skip to content</a>`,
			`<nav class="cui-console-sidebar" id="cui-console-sidebar" popover="auto" aria-label="Navigation">`,
			`<div class="cui-console-sidebar-header"><a href="/home" class="cui-console-sidebar-wordmark">Acme</a>`,
			`<button popovertarget="cui-console-sidebar" popovertargetaction="hide" type="button" autofocus class="cui-console-btn cui-console-btn-icon cui-console-sidebar-close" aria-label="Close navigation" data-variant="plain">`,
			`data-variant="plain">` + iconHTML(t, lucide.X) + `</button></div>`,
			`<div class="cui-console-sidebar-body cui-console-menu" data-variant="sidebar"><p class="cui-console-menu-title">Work</p><a href="/jobs" class="cui-console-menu-item" aria-current="page">` + iconHTML(t, withClass(lucide.Activity, "cui-console-menu-icon")) + `<span class="cui-console-menu-label">Jobs</span></a><hr class="cui-console-menu-rule"><a href="/settings" class="cui-console-menu-item"><span class="cui-console-menu-label">Settings</span></a></div>`,
			`<div class="cui-console-sidebar-footer"><p>v1</p></div>`,
		}},
		{"a link button on the page's link", console.ConsoleBtn[thtml.A]{Element: thtml.A{Href: "/x", ARIA: thtml.ARIA{Disabled: thtml.True}}, Label: "More", Variant: console.ConsoleBtnVariantPlain, Size: console.ConsoleBtnSizeMedium, Destructive: false}, []string{
			`<a href="/x" class="cui-console-btn" aria-disabled="true" data-variant="plain">More</a>`,
		}},
		{"a button that sends no form, on the page's button", console.ConsoleBtn[thtml.Button]{Element: thtml.Button{Disabled: true}, Label: "Go", Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeSmall, Destructive: false}, []string{
			`<button disabled type="button" class="cui-console-btn" data-size="sm">Go</button>`,
		}},
		{"a field's label and its select's chevron", console.ConsoleField[thtml.Select]{Label: "Role", Error: "", Control: thtml.Select{ID: "role", Children: []thtml.SelectChild{thtml.Option{Children: words("Admin")}}}}, []string{
			`<label for="role" class="cui-console-field-label">Role</label>`,
			`<span class="cui-console-select"><select class="cui-console-field-input" id="role"><option>Admin</option></select><svg viewBox="0 0 24 24" width="1em" height="1em" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="cui-console-select-chevron" aria-hidden="true"><path d="m7 15 5 5 5-5"></path><path d="m7 9 5-5 5 5"></path></svg></span>`,
		}},
		{"a checkbox", console.ConsoleCheckbox{Label: "Notify team", Input: thtml.Input{}}, []string{
			`<label class="cui-console-checkbox"><input type="checkbox" class="cui-console-checkbox-input"><span class="cui-console-checkbox-box" aria-hidden="true">` + iconHTML(t, lucide.Check) + iconHTML(t, lucide.Minus) + `</span>Notify team</label>`,
		}},
		{"a table with a class on its body", console.ConsoleTable{
			Columns:  []console.ConsoleTableColumn{{Label: "Job", Figure: false}, {Label: "Duration", Figure: true}},
			Rows:     []console.ConsoleTableRow{{Cells: flow(console.ConsoleTableCell{Href: "", Label: "Build", Detail: ""}, thtml.Time{Children: words("2 s")})}},
			Body:     thtml.Tbody{Class: []thtml.Class{"rows"}},
			Headless: false,
		}, []string{
			`<table class="cui-console-table" data-stack=""><thead><tr><th scope="col">Job</th><th scope="col" class="cui-console-table-figure">Duration</th></tr></thead><tbody class="rows">`,
			`<td class="cui-console-table-figure" data-label="Duration"><time>2 s</time></td>`,
		}},
		{"an empty state of a card", console.ConsoleEmpty{Size: console.ConsoleEmptySizeSmall, Title: "No builds", Body: ""}, []string{
			`<div class="cui-console-empty" data-size="sm"><p class="cui-console-empty-title">No builds</p></div>`,
		}},
		{"a list of a row's words and a row's children", console.ConsoleList{Rows: []console.ConsoleListRow{{Label: "Region", Detail: "ap-northeast-1", Children: nil}, {Label: "", Detail: "", Children: flow(thtml.Button{Type: thtml.ButtonTypeButton, Children: words("Go")})}}}, []string{
			`<div class="cui-console-list"><div class="cui-console-list-row"><span class="cui-console-list-label">Region</span><span class="cui-console-list-detail">ap-northeast-1</span></div><div class="cui-console-list-row"><button type="button">Go</button></div></div>`,
		}},
		{"a success badge", console.ConsoleBadge{Label: "Live", Color: console.ConsoleColorSuccess}, []string{`<span class="cui-console-badge" data-color="success">Live</span>`}},
		{"an info banner of a title", console.ConsoleBanner{Color: console.ConsoleColorInfo, Title: "Queued", Body: nil, Actions: nil}, []string{
			banner("info", "status", lucide.Info, `<p class="cui-console-banner-title">Queued</p>`),
		}},
		{"a success banner of a title", console.ConsoleBanner{Color: console.ConsoleColorSuccess, Title: "Saved", Body: nil, Actions: nil}, []string{
			banner("success", "status", lucide.CircleCheck, `<p class="cui-console-banner-title">Saved</p>`),
		}},
		{"a warning banner of a body alone", console.ConsoleBanner{Color: console.ConsoleColorWarning, Title: "", Body: flow(para("Builds are slow.")), Actions: nil}, []string{
			banner("warning", "status", lucide.TriangleAlert, `<div class="cui-console-banner-body"><p>Builds are slow.</p></div>`),
		}},
		{"an error banner of actions alone", console.ConsoleBanner{Color: console.ConsoleColorError, Title: "", Body: nil, Actions: []thtml.Phrasing{thtml.A{Href: "/retry", Children: words("Retry")}}}, []string{
			banner("error", "alert", lucide.CircleAlert, `<p class="cui-console-banner-actions"><a href="/retry">Retry</a></p>`),
		}},
		{"a chart with a scale around the page's plot", console.ConsoleChart{AriaLabel: "Requests", Scale: &console.ConsoleChartScale{Peak: "20", Half: "10"}, Empty: "", Axis: console.ConsoleChartAxis{Start: "Mon", End: "Sun"}, Plot: thtml.SVG{ViewBox: "0 0 600 140"}, Bars: []console.ConsoleChartBar{{Title: "Mon: 20", Mark: thtml.SVGRect{X: "0", Y: "0", Width: "80", Height: "140", Rx: "3"}}}}, []string{
			`<figure class="cui-console-chart" aria-label="Requests"><div class="cui-console-chart-plot"><svg class="cui-console-chart-grid" aria-hidden="true"><line x1="0" y1="0" x2="100%" y2="0"></line><line x1="0" y1="50%" x2="100%" y2="50%"></line></svg><span class="cui-console-chart-scale" aria-hidden="true">20</span><span class="cui-console-chart-scale" aria-hidden="true" data-at="half">10</span><svg viewBox="0 0 600 140" class="cui-console-chart-svg"><g class="cui-console-chart-bar"><title>Mon: 20</title><rect x="0" y="0" width="80" height="140" rx="3" class="cui-console-chart-mark"></rect></g></svg></div><div class="cui-console-chart-axis" aria-hidden="true"><span>Mon</span><span>Sun</span></div></figure>`,
		}},
		{"a chart with no data", console.ConsoleChart{AriaLabel: "Requests", Scale: nil, Empty: "No data in this window", Axis: console.ConsoleChartAxis{Start: "Mon", End: "Sun"}, Plot: thtml.SVG{}, Bars: nil}, []string{
			`<div class="cui-console-chart-plot"><p class="cui-console-chart-empty">No data in this window</p><svg class="cui-console-chart-svg"></svg></div>`,
		}},
		{"a content's main in order", console.ConsoleContent{Sidebar: &sidebar, Back: &console.ConsoleContentBack{Href: "/projects", Label: "Projects"}, Title: "Builds", Detail: "Every build.", Children: flow(para("Body"))}, []string{
			`</nav><main class="cui-console-content-main" id="main" tabindex="-1"><button popovertarget="cui-console-sidebar" type="button" class="cui-console-btn cui-console-btn-icon cui-console-sidebar-open" aria-label="Open navigation" data-variant="plain">` + iconHTML(t, lucide.Menu) + `</button>` +
				`<header class="cui-console-header"><a href="/projects" class="cui-console-link cui-console-link-back">` + iconHTML(t, lucide.ChevronLeft) + `Projects</a><h1 class="cui-console-h2">Builds</h1><p class="cui-console-header-detail">Every build.</p></header><p>Body</p></main></div>`,
		}},
		{"a disclosure", console.ConsoleDisclosure{Summary: "Advanced", Children: flow(para("Retries: 3"))}, []string{
			`<details class="cui-console-disclosure"><summary class="cui-console-disclosure-summary">` + iconHTML(t, withClass(lucide.ChevronRight, "cui-console-disclosure-chevron")) + `Advanced</summary><p>Retries: 3</p></details>`,
		}},
		{"an empty state of a whole page with a body", console.ConsoleEmpty{Size: console.ConsoleEmptySizeLarge, Title: "No builds", Body: "Push a commit to start a build."}, []string{
			`<div class="cui-console-empty" data-size="lg">` + iconHTML(t, withClass(lucide.Inbox, "cui-console-empty-icon")) + `<p class="cui-console-empty-title">No builds</p><p class="cui-console-empty-body">Push a commit to start a build.</p></div>`,
		}},
		{"a field with an error", console.ConsoleField[thtml.Input]{Label: "Role", Error: "Select a role.", Control: thtml.Input{ID: "role"}}, []string{
			`<div class="cui-console-field"><label for="role" class="cui-console-field-label">Role</label><input class="cui-console-field-input" id="role" aria-describedby="role-error" aria-invalid="true"><p class="cui-console-field-error" id="role-error">Select a role.</p></div>`,
		}},
		{"a section", console.ConsoleSection{Title: "Notes", Detail: "Visible to the team.", Children: flow(para("All clear."))}, []string{
			`<section class="cui-console-section"><header class="cui-console-header"><h2 class="cui-console-h4-emph">Notes</h2><p class="cui-console-header-detail">Visible to the team.</p></header><p>All clear.</p></section>`,
		}},
		{"a sidebar whose first section has no Title, and no current page", untitled, []string{
			`<div class="cui-console-sidebar-body cui-console-menu" data-variant="sidebar"><a href="/settings" class="cui-console-menu-item"><span class="cui-console-menu-label">Settings</span></a></div>`,
		}},
		{"tabs with a current page", console.ConsoleTabs{AriaLabel: "Sections", Tabs: []console.ConsoleTab{{Label: "Overview", Href: "/overview"}, {Label: "Logs", Href: "/logs"}}, Current: "/logs"}, []string{
			`<nav class="cui-console-tabs" aria-label="Sections"><a href="/overview" class="cui-console-tab">Overview</a><a href="/logs" class="cui-console-tab" aria-current="page">Logs</a></nav>`,
		}},
		{"tabs with no current page", console.ConsoleTabs{AriaLabel: "Sections", Tabs: []console.ConsoleTab{{Label: "Overview", Href: "/overview"}, {Label: "Logs", Href: "/logs"}}, Current: ""}, []string{
			`<nav class="cui-console-tabs" aria-label="Sections"><a href="/overview" class="cui-console-tab">Overview</a><a href="/logs" class="cui-console-tab">Logs</a></nav>`,
		}},
		{"a table's first cell with a detail", console.ConsoleTable{
			Columns:  []console.ConsoleTableColumn{{Label: "Job", Figure: false}, {Label: "Duration", Figure: true}},
			Rows:     []console.ConsoleTableRow{{Cells: flow(console.ConsoleTableCell{Href: "/jobs/1", Label: "Build", Detail: "main"}, nil)}},
			Body:     thtml.Tbody{},
			Headless: false,
		}, []string{
			`<tbody><tr><td><a href="/jobs/1" class="cui-console-table-link">Build</a><span class="cui-console-table-detail">main</span></td><td class="cui-console-table-figure" data-empty="" data-label="Duration">—</td></tr></tbody></table>`,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := renderHTML(tc.node)
			if err != nil {
				t.Fatalf("%s.Render: %v", tc.name, err)
			}
			for _, want := range tc.wants {
				if !strings.Contains(got, want) {
					t.Errorf("%s = %q, missing %q", tc.name, got, want)
				}
			}
		})
	}
}

// builtApart is a value built away from the literal that uses it, which thtml's analyzer cannot follow: the case a
// part's render-time check is for
func builtApart[T any](value T) T { return value }

// crashcart's section title once was a second h1 inside the content, beside the h1 ConsoleContent writes
func TestConsolePagePanicsOnASecondH1ItsContentHolds(t *testing.T) {
	page := console.ConsolePage{Lang: "en", Head: nil, Scheme: console.ConsoleSchemeSystem, Content: console.ConsoleContent{Sidebar: nil, Back: nil, Title: "Overview", Detail: "", Children: flow(
		thtml.H1{Class: []thtml.Class{console.ConsoleTypeH2}, Children: words("Needs You")},
	)}, Overlays: nil}
	got, panicked, err := renderPanic(page)
	if err != nil {
		t.Fatal(err)
	}
	want := `console.ConsolePage, refused by ciderui.CheckMarkup under go test: <h1 class="cui-console-h2">: a console page has one h1, its ConsoleContent's Title: write this title as a console.ConsoleSection's, whose heading is an h2`
	if !panicked || got != want {
		t.Errorf("a console page with a second h1 = (%q, panicked=%v), want (%q, panicked=true)", got, panicked, want)
	}
}
