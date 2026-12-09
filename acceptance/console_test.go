package acceptance

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/at-least/ciderui"
	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/lucide"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func TestConsolePageAndContentRenderSidebarHeaderOverlaysAndTitle(t *testing.T) {
	sidebar := console.ConsoleSidebar{
		AriaLabel:      "Navigation",
		Home:           "/",
		Wordmark:       "Acme",
		SkipLabel:      "Skip to content",
		OpenAriaLabel:  "Open navigation",
		CloseAriaLabel: "Close navigation",
		Footer:         h.P(g.Text("v1")),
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
					{Href: "/settings", Label: "Settings", Icon: lucide.Icon{}},
				},
			},
		},
		Current: "/jobs",
	}
	doc := console.ConsolePage{
		Lang:   "en",
		Head:   h.Link(h.Rel("stylesheet"), h.Href("/console-app.css")),
		Scheme: console.ConsoleSchemeLight,
		Content: console.ConsoleContent{
			Sidebar:  &sidebar,
			Back:     &console.ConsoleContentBack{Href: "/", Label: "Home"},
			Title:    "Jobs",
			Detail:   "Queued and running tasks.",
			Children: h.P(g.Text("Body")),
		},
		Overlays: h.Dialog(h.Class("cui-console-dialog"), h.ID("confirm"), h.Aria("label", "Confirm")),
	}
	got, err := renderHTML(doc)
	if err != nil {
		t.Fatalf("console.ConsolePage.Render: %v", err)
	}
	if problems := ciderui.CheckMarkup(got); len(problems) > 0 {
		t.Errorf("CheckMarkup(console.ConsolePage) = %q, want nil", problems)
	}
	sheetAt := strings.Index(got, `href="`+ciderui.ConsoleStylesheet()+`"`)
	ownAt := strings.Index(got, `href="/console-app.css"`)
	if sheetAt < 0 || ownAt <= sheetAt {
		t.Errorf("console.ConsolePage = %q, want %s before /console-app.css", got, ciderui.ConsoleStylesheet())
	}
	for _, want := range []string{
		`<html lang="en" class="cui-light">`,
		`<title>Jobs - Acme</title>`,
		`id="cui-console-sidebar"`,
		`popovertarget="cui-console-sidebar"`,
		`<hr class="cui-console-menu-rule">`,
		`href="/jobs" aria-current="page"`,
		`<a class="cui-console-link cui-console-link-back" href="/">`,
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
		Sections:       []console.ConsoleMenuSection{{Title: "", Items: []console.ConsoleMenuItem{{Href: "/", Label: "Home", Icon: lucide.Icon{}}}}},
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

	dangerBtn, err := renderHTML(console.ConsoleBtn{
		Href:        "",
		Label:       "Delete",
		Submit:      true,
		Variant:     console.ConsoleBtnVariantFilled,
		Size:        console.ConsoleBtnSizeSmall,
		Destructive: true,
		Attrs:       nil,
	})
	if err != nil {
		t.Fatalf("ConsoleBtn.Render: %v", err)
	}
	if want := `<button class="cui-console-btn" data-variant="filled" data-color="error" data-size="sm" type="submit">Delete</button>`; dangerBtn != want {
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

func TestConsoleCheckboxWritesItsAttributesBeforeThePagesOwn(t *testing.T) {
	checkbox, err := renderHTML(console.ConsoleCheckbox{
		Label:   "Notify team",
		Control: func(attrs g.Node) g.Node { return h.Input(attrs, h.Name("notify")) },
	})
	if err != nil {
		t.Fatalf("ConsoleCheckbox.Render: %v", err)
	}
	if want := `<input class="cui-console-checkbox-input" type="checkbox" name="notify">`; !strings.Contains(checkbox, want) {
		t.Errorf("ConsoleCheckbox = %q, missing %q", checkbox, want)
	}
}

func TestConsoleTableRowWritesOneRowAsItsTableDoes(t *testing.T) {
	table := console.ConsoleTable{
		Columns:   []console.ConsoleTableColumn{{Label: "Job", Figure: false}, {Label: "Duration", Figure: true}},
		Rows:      nil,
		BodyAttrs: nil,
	}
	got, err := renderHTML(table.Row(console.ConsoleTableRow{Cells: []g.Node{console.ConsoleTableCell{Href: "/jobs/1", Label: "Build", Detail: "main"}, nil}}))
	if err != nil {
		t.Fatalf("ConsoleTable.Row.Render: %v", err)
	}
	want := `<tr><td><a class="cui-console-table-link" href="/jobs/1">Build</a><span class="cui-console-table-detail">main</span></td><td class="cui-console-table-figure" data-label="Duration" data-empty>—</td></tr>`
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
				{Title: "Work", Items: []console.ConsoleMenuItem{{Href: "/jobs", Label: "Jobs", Icon: lucide.Icon{}}, {Href: "/builds", Label: "Builds", Icon: lucide.Icon{}}}},
				{Title: "", Items: []console.ConsoleMenuItem{{Href: "/settings", Label: "Settings", Icon: lucide.Icon{}}}},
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
		{"a button that is both a link and a submit", console.ConsoleBtn{Href: "/x", Label: "Go", Submit: true, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false, Attrs: nil}, "console.ConsoleBtn has an Href and Submit: a link sends no form"},
		{"a field with no ID", console.ConsoleField{ID: "", Label: "Role", Error: "", Control: func(attrs g.Node) g.Node { return h.Input(attrs) }}, "console.ConsoleField needs an ID"},
		{"a field with no Control", console.ConsoleField{ID: "role", Label: "Role", Error: "", Control: nil}, "console.ConsoleField needs a Control"},
		{"a checkbox with no Label", console.ConsoleCheckbox{Label: "", Control: func(attrs g.Node) g.Node { return h.Input(attrs) }}, "console.ConsoleCheckbox needs a Label"},
		{"a disclosure with no Summary", console.ConsoleDisclosure{Summary: "", Children: nil}, "console.ConsoleDisclosure needs a Summary"},
		{"an empty state with no Size", console.ConsoleEmpty{Size: noSize, Title: "No builds", Body: ""}, "console.ConsoleEmpty needs a Size: ConsoleEmptySizeSmall (a card) or ConsoleEmptySizeLarge (a whole page)"},
		{"a table cell with no Label", console.ConsoleTableCell{Href: "", Label: "", Detail: ""}, "console.ConsoleTableCell needs a Label"},
		{"a chart with no AriaLabel", console.ConsoleChart{AriaLabel: "", Scale: nil, Empty: "", Axis: console.ConsoleChartAxis{Start: "Mon", End: "Sun"}, Children: nil}, "console.ConsoleChart needs an AriaLabel"},
		{"a list with no Rows", console.ConsoleList{Rows: nil}, "console.ConsoleList needs Rows: a page with none shows a ConsoleEmpty"},
		{"a badge with no Label", console.ConsoleBadge{Label: "", Color: console.ConsoleColorNeutral}, "console.ConsoleBadge needs a Label"},
		{"a banner of no color", console.ConsoleBanner{Color: console.ConsoleColorNeutral, Title: "Queued", Body: nil, Actions: nil}, "console.ConsoleBanner needs a Color: ConsoleColorInfo, ConsoleColorSuccess, ConsoleColorWarning or ConsoleColorError"},
		{"a banner with nothing to show", console.ConsoleBanner{Color: console.ConsoleColorInfo, Title: "", Body: nil, Actions: nil}, "console.ConsoleBanner needs a Title, a Body or Actions"},
		{"a status with no Label", console.ConsoleStatus{Label: "", Detail: "10 s"}, "console.ConsoleStatus needs a Label"},
		{"a section with no Title", console.ConsoleSection{Title: "", Detail: "", Children: nil}, "console.ConsoleSection needs a Title"},
		{"a button with no Label", console.ConsoleBtn{Href: "", Label: "", Submit: false, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false, Attrs: nil}, "console.ConsoleBtn needs a Label"},
		{"a chart whose scale has no Peak", console.ConsoleChart{AriaLabel: "Requests", Scale: &console.ConsoleChartScale{Peak: "", Half: "10"}, Empty: "", Axis: console.ConsoleChartAxis{Start: "Mon", End: "Sun"}, Children: nil}, "console.ConsoleChart.Scale needs a Peak"},
		{"a chart whose scale has no Half", console.ConsoleChart{AriaLabel: "Requests", Scale: &console.ConsoleChartScale{Peak: "20", Half: ""}, Empty: "", Axis: console.ConsoleChartAxis{Start: "Mon", End: "Sun"}, Children: nil}, "console.ConsoleChart.Scale needs a Half"},
		{"a chart whose axis has no Start", console.ConsoleChart{AriaLabel: "Requests", Scale: nil, Empty: "", Axis: console.ConsoleChartAxis{Start: "", End: "Sun"}, Children: nil}, "console.ConsoleChart.Axis needs a Start"},
		{"a chart whose axis has no End", console.ConsoleChart{AriaLabel: "Requests", Scale: nil, Empty: "", Axis: console.ConsoleChartAxis{Start: "Mon", End: ""}, Children: nil}, "console.ConsoleChart.Axis needs an End"},
		{"a checkbox with no Control", console.ConsoleCheckbox{Label: "Notify team", Control: nil}, "console.ConsoleCheckbox needs a Control"},
		{"a content with no Title", console.ConsoleContent{Sidebar: nil, Back: nil, Title: "", Detail: "", Children: nil}, "console.ConsoleContent needs a Title"},
		{"a content whose back link has no Href", console.ConsoleContent{Sidebar: nil, Back: &console.ConsoleContentBack{Href: "", Label: "Projects"}, Title: "Builds", Detail: "", Children: nil}, "console.ConsoleContent.Back needs an Href"},
		{"a content whose back link has no Label", console.ConsoleContent{Sidebar: nil, Back: &console.ConsoleContentBack{Href: "/projects", Label: ""}, Title: "Builds", Detail: "", Children: nil}, "console.ConsoleContent.Back needs a Label"},
		{"an empty state with no Title", console.ConsoleEmpty{Size: console.ConsoleEmptySizeSmall, Title: "", Body: ""}, "console.ConsoleEmpty needs a Title"},
		{"a field with no Label", console.ConsoleField{ID: "role", Label: "", Error: "", Control: func(attrs g.Node) g.Node { return h.Input(attrs) }}, "console.ConsoleField needs a Label"},
		{"a list row whose Children write nothing", console.ConsoleList{Rows: []console.ConsoleListRow{{Label: "", Detail: "", Children: g.Group{}}}}, "console.ConsoleList.Rows[0] needs a Label or Children"},
		{"a table with no Columns", console.ConsoleTable{Columns: nil, Rows: nil, BodyAttrs: nil}, "console.ConsoleTable needs Columns"},
		{"a table whose second column has no Label", console.ConsoleTable{Columns: []console.ConsoleTableColumn{{Label: "Job", Figure: false}, {Label: "", Figure: true}}, Rows: nil, BodyAttrs: nil}, "console.ConsoleTable.Columns[1] needs a Label"},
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
		{"a table row with a cell too few", console.ConsoleTable{Columns: []console.ConsoleTableColumn{{Label: "Job", Figure: false}, {Label: "Duration", Figure: true}}, Rows: []console.ConsoleTableRow{{Cells: []g.Node{h.Td()}}}, BodyAttrs: nil}, "console.ConsoleTable.Rows[0] needs a cell for each column: 2 columns, 1 cells"},
		{"a table row with a cell too many", console.ConsoleTable{Columns: []console.ConsoleTableColumn{{Label: "Job", Figure: false}}, Rows: []console.ConsoleTableRow{{Cells: []g.Node{h.Td(), h.Td()}}}, BodyAttrs: nil}, "console.ConsoleTable.Rows[0] needs a cell for each column: 1 columns, 2 cells"},
		{"a row swapped alone with a cell too few", g.NodeFunc(func(w io.Writer) error {
			table := console.ConsoleTable{Columns: []console.ConsoleTableColumn{{Label: "Job", Figure: false}, {Label: "Duration", Figure: true}}, Rows: nil, BodyAttrs: nil}
			return table.Row(console.ConsoleTableRow{Cells: []g.Node{h.Td()}}).Render(w)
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
				{Title: "Work", Items: []console.ConsoleMenuItem{{Href: "/jobs", Label: "Jobs", Icon: lucide.Icon{}}, {Href: "/builds", Label: "Builds", Icon: lucide.Icon{}}}},
				{Title: "", Items: []console.ConsoleMenuItem{{Href: "/settings", Label: "Settings", Icon: lucide.Icon{}}}},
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
	failed := errors.New("the row's query failed")
	list := console.ConsoleList{Rows: []console.ConsoleListRow{{Label: "Region", Detail: "", Children: g.NodeFunc(func(io.Writer) error { return failed })}}}
	if got, err := renderHTML(list); !errors.Is(err, failed) {
		t.Errorf("console.ConsoleList of a row whose Children fail = (%q, %v), want the error %v", got, err, failed)
	}
}

// a page's node may cost, or render differently, a second time
func TestConsoleListRendersARowsChildrenOnce(t *testing.T) {
	renders := 0
	children := g.NodeFunc(func(w io.Writer) error {
		renders++
		_, err := io.WriteString(w, "<b>Go</b>")
		return err
	})
	got, err := renderHTML(console.ConsoleList{Rows: []console.ConsoleListRow{{Label: "", Detail: "", Children: children}}})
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
	got, err := renderHTML(console.ConsoleField{ID: "role", Label: "Role", Error: "", Control: func(attrs g.Node) g.Node { return h.Input(attrs) }})
	if err != nil {
		t.Fatalf("console.ConsoleField.Render: %v", err)
	}
	if want := `<div class="cui-console-field"><label class="cui-console-field-label" for="role">Role</label><input class="cui-console-field-input" id="role"></div>`; got != want {
		t.Errorf("console.ConsoleField with no Error = %q, want %q", got, want)
	}
}

func iconHTML(t *testing.T, icon g.Node) string {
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
		Footer:         h.P(g.Text("v1")),
		Sections: []console.ConsoleMenuSection{
			{Title: "Work", Items: []console.ConsoleMenuItem{{Href: "/jobs", Label: "Jobs", Icon: lucide.Activity}}},
			{Title: "", Items: []console.ConsoleMenuItem{{Href: "/settings", Label: "Settings", Icon: lucide.Icon{}}}},
		},
		Current: "/jobs",
	}
	untitled := sidebar
	untitled.Sections = []console.ConsoleMenuSection{{Title: "", Items: []console.ConsoleMenuItem{{Href: "/settings", Label: "Settings", Icon: lucide.Icon{}}}}}
	untitled.Current = ""
	banner := func(color, role string, icon lucide.Icon, inside string) string {
		return `<div class="cui-console-banner" data-color="` + color + `" role="` + role + `">` + iconHTML(t, icon.Class("cui-console-banner-icon")) + `<div>` + inside + `</div></div>`
	}
	cases := []written{
		{"the page's body", console.ConsolePage{Lang: "en", Head: nil, Scheme: console.ConsoleSchemeSystem, Content: console.ConsoleContent{Sidebar: nil, Back: nil, Title: "Review", Detail: "", Children: nil}, Overlays: nil}, []string{
			`<body class="cui-console-page">`,
			`<h1 class="cui-console-h2">Review</h1>`,
		}},
		{"the sidebar's skip link, menu and footer", sidebar, []string{
			`<a class="cui-console-btn cui-console-skip" data-variant="filled" href="#main">Skip to content</a>`,
			`<nav class="cui-console-sidebar" id="cui-console-sidebar" popover aria-label="Navigation">`,
			`<div class="cui-console-sidebar-header"><a class="cui-console-sidebar-wordmark" href="/home">Acme</a>`,
			`<button class="cui-console-btn cui-console-btn-icon cui-console-sidebar-close" data-variant="plain" type="button" aria-label="Close navigation" popovertarget="cui-console-sidebar" popovertargetaction="hide" autofocus>`,
			`popovertargetaction="hide" autofocus>` + iconHTML(t, lucide.X) + `</button></div>`,
			`<div class="cui-console-sidebar-body cui-console-menu" data-variant="sidebar"><p class="cui-console-menu-title">Work</p><a class="cui-console-menu-item" href="/jobs" aria-current="page">` + iconHTML(t, lucide.Activity.Class("cui-console-menu-icon")) + `<span class="cui-console-menu-label">Jobs</span></a><hr class="cui-console-menu-rule"><a class="cui-console-menu-item" href="/settings"><span class="cui-console-menu-label">Settings</span></a></div>`,
			`<div class="cui-console-sidebar-footer"><p>v1</p></div>`,
		}},
		{"a link button with the page's Attrs", console.ConsoleBtn{Href: "/x", Label: "More", Submit: false, Variant: console.ConsoleBtnVariantPlain, Size: console.ConsoleBtnSizeMedium, Destructive: false, Attrs: h.Aria("disabled", "true")}, []string{
			`<a class="cui-console-btn" data-variant="plain" href="/x" aria-disabled="true">More</a>`,
		}},
		{"a button that sends no form, with the page's Attrs", console.ConsoleBtn{Href: "", Label: "Go", Submit: false, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeSmall, Destructive: false, Attrs: h.Disabled()}, []string{
			`<button class="cui-console-btn" data-size="sm" type="button" disabled>Go</button>`,
		}},
		{"a field's label and its select's chevron", console.ConsoleField{ID: "role", Label: "Role", Error: "", Control: func(attrs g.Node) g.Node {
			return console.ConsoleSelect{Children: h.Select(attrs, h.Option(g.Text("Admin")))}
		}}, []string{
			`<label class="cui-console-field-label" for="role">Role</label>`,
			`<span class="cui-console-select"><select class="cui-console-field-input" id="role"><option>Admin</option></select><svg class="cui-console-select-chevron" aria-hidden="true"`,
		}},
		{"a checkbox", console.ConsoleCheckbox{Label: "Notify team", Control: func(attrs g.Node) g.Node { return h.Input(attrs) }}, []string{
			`<label class="cui-console-checkbox"><input class="cui-console-checkbox-input" type="checkbox"><span class="cui-console-checkbox-box" aria-hidden="true">` + iconHTML(t, lucide.Check) + iconHTML(t, lucide.Minus) + `</span>Notify team</label>`,
		}},
		{"a table with a class on its body", console.ConsoleTable{
			Columns:   []console.ConsoleTableColumn{{Label: "Job", Figure: false}, {Label: "Duration", Figure: true}},
			Rows:      []console.ConsoleTableRow{{Cells: []g.Node{console.ConsoleTableCell{Href: "", Label: "Build", Detail: ""}, h.Time(g.Text("2 s"))}}},
			BodyAttrs: h.Class("rows"),
		}, []string{
			`<table class="cui-console-table" data-stack><thead><tr><th scope="col">Job</th><th scope="col" class="cui-console-table-figure">Duration</th></tr></thead><tbody class="rows">`,
			`<td class="cui-console-table-figure" data-label="Duration"><time>2 s</time></td>`,
		}},
		{"an empty state of a card", console.ConsoleEmpty{Size: console.ConsoleEmptySizeSmall, Title: "No builds", Body: ""}, []string{
			`<div class="cui-console-empty" data-size="sm"><p class="cui-console-empty-title">No builds</p></div>`,
		}},
		{"a list of a row's words and a row's children", console.ConsoleList{Rows: []console.ConsoleListRow{{Label: "Region", Detail: "ap-northeast-1", Children: nil}, {Label: "", Detail: "", Children: h.Button(h.Type("button"), g.Text("Go"))}}}, []string{
			`<div class="cui-console-list"><div class="cui-console-list-row"><span class="cui-console-list-label">Region</span><span class="cui-console-list-detail">ap-northeast-1</span></div><div class="cui-console-list-row"><button type="button">Go</button></div></div>`,
		}},
		{"a success badge", console.ConsoleBadge{Label: "Live", Color: console.ConsoleColorSuccess}, []string{`<span class="cui-console-badge" data-color="success">Live</span>`}},
		{"an info banner of a title", console.ConsoleBanner{Color: console.ConsoleColorInfo, Title: "Queued", Body: nil, Actions: nil}, []string{
			banner("info", "status", lucide.Info, `<p class="cui-console-banner-title">Queued</p>`),
		}},
		{"a success banner of a title", console.ConsoleBanner{Color: console.ConsoleColorSuccess, Title: "Saved", Body: nil, Actions: nil}, []string{
			banner("success", "status", lucide.CircleCheck, `<p class="cui-console-banner-title">Saved</p>`),
		}},
		{"a warning banner of a body alone", console.ConsoleBanner{Color: console.ConsoleColorWarning, Title: "", Body: h.P(g.Text("Builds are slow.")), Actions: nil}, []string{
			banner("warning", "status", lucide.TriangleAlert, `<div class="cui-console-banner-body"><p>Builds are slow.</p></div>`),
		}},
		{"an error banner of actions alone", console.ConsoleBanner{Color: console.ConsoleColorError, Title: "", Body: nil, Actions: h.A(h.Href("/retry"), g.Text("Retry"))}, []string{
			banner("error", "alert", lucide.CircleAlert, `<p class="cui-console-banner-actions"><a href="/retry">Retry</a></p>`),
		}},
		{"a chart with a scale around the page's plot", console.ConsoleChart{AriaLabel: "Requests", Scale: &console.ConsoleChartScale{Peak: "20", Half: "10"}, Empty: "", Axis: console.ConsoleChartAxis{Start: "Mon", End: "Sun"}, Children: h.SVG(h.Class("cui-console-chart-svg"))}, []string{
			`<figure class="cui-console-chart" aria-label="Requests"><div class="cui-console-chart-plot"><svg class="cui-console-chart-grid" aria-hidden="true"><line x1="0" x2="100%" y1="0" y2="0"></line><line x1="0" x2="100%" y1="50%" y2="50%"></line></svg><span class="cui-console-chart-scale" aria-hidden="true">20</span><span class="cui-console-chart-scale" data-at="half" aria-hidden="true">10</span><svg class="cui-console-chart-svg"></svg></div><div class="cui-console-chart-axis" aria-hidden="true"><span>Mon</span><span>Sun</span></div></figure>`,
		}},
		{"a chart with no data", console.ConsoleChart{AriaLabel: "Requests", Scale: nil, Empty: "No data in this window", Axis: console.ConsoleChartAxis{Start: "Mon", End: "Sun"}, Children: nil}, []string{
			`<div class="cui-console-chart-plot"><p class="cui-console-chart-empty">No data in this window</p></div>`,
		}},
		{"a content's main in order", console.ConsoleContent{Sidebar: &sidebar, Back: &console.ConsoleContentBack{Href: "/projects", Label: "Projects"}, Title: "Builds", Detail: "Every build.", Children: h.P(g.Text("Body"))}, []string{
			`</nav><main id="main" tabindex="-1" class="cui-console-content-main"><button class="cui-console-btn cui-console-btn-icon cui-console-sidebar-open" data-variant="plain" type="button" aria-label="Open navigation" popovertarget="cui-console-sidebar">` + iconHTML(t, lucide.Menu) + `</button>` +
				`<header class="cui-console-header"><a class="cui-console-link cui-console-link-back" href="/projects">` + iconHTML(t, lucide.ChevronLeft) + `Projects</a><h1 class="cui-console-h2">Builds</h1><p class="cui-console-header-detail">Every build.</p></header><p>Body</p></main></div>`,
		}},
		{"a disclosure", console.ConsoleDisclosure{Summary: "Advanced", Children: h.P(g.Text("Retries: 3"))}, []string{
			`<details class="cui-console-disclosure"><summary class="cui-console-disclosure-summary">` + iconHTML(t, lucide.ChevronRight.Class("cui-console-disclosure-chevron")) + `Advanced</summary><p>Retries: 3</p></details>`,
		}},
		{"an empty state of a whole page with a body", console.ConsoleEmpty{Size: console.ConsoleEmptySizeLarge, Title: "No builds", Body: "Push a commit to start a build."}, []string{
			`<div class="cui-console-empty" data-size="lg">` + iconHTML(t, lucide.Inbox.Class("cui-console-empty-icon")) + `<p class="cui-console-empty-title">No builds</p><p class="cui-console-empty-body">Push a commit to start a build.</p></div>`,
		}},
		{"a field with an error", console.ConsoleField{ID: "role", Label: "Role", Error: "Select a role.", Control: func(attrs g.Node) g.Node { return h.Input(attrs) }}, []string{
			`<div class="cui-console-field"><label class="cui-console-field-label" for="role">Role</label><input class="cui-console-field-input" id="role" aria-invalid="true" aria-describedby="role-error"><p class="cui-console-field-error" id="role-error">Select a role.</p></div>`,
		}},
		{"a section", console.ConsoleSection{Title: "Notes", Detail: "Visible to the team.", Children: h.P(g.Text("All clear."))}, []string{
			`<section class="cui-console-section"><header class="cui-console-header"><h2 class="cui-console-h4-emph">Notes</h2><p class="cui-console-header-detail">Visible to the team.</p></header><p>All clear.</p></section>`,
		}},
		{"a sidebar whose first section has no Title, and no current page", untitled, []string{
			`<div class="cui-console-sidebar-body cui-console-menu" data-variant="sidebar"><a class="cui-console-menu-item" href="/settings"><span class="cui-console-menu-label">Settings</span></a></div>`,
		}},
		{"tabs with a current page", console.ConsoleTabs{AriaLabel: "Sections", Tabs: []console.ConsoleTab{{Label: "Overview", Href: "/overview"}, {Label: "Logs", Href: "/logs"}}, Current: "/logs"}, []string{
			`<nav class="cui-console-tabs" aria-label="Sections"><a class="cui-console-tab" href="/overview">Overview</a><a class="cui-console-tab" href="/logs" aria-current="page">Logs</a></nav>`,
		}},
		{"tabs with no current page", console.ConsoleTabs{AriaLabel: "Sections", Tabs: []console.ConsoleTab{{Label: "Overview", Href: "/overview"}, {Label: "Logs", Href: "/logs"}}, Current: ""}, []string{
			`<nav class="cui-console-tabs" aria-label="Sections"><a class="cui-console-tab" href="/overview">Overview</a><a class="cui-console-tab" href="/logs">Logs</a></nav>`,
		}},
		{"a table's first cell with a detail", console.ConsoleTable{
			Columns:   []console.ConsoleTableColumn{{Label: "Job", Figure: false}, {Label: "Duration", Figure: true}},
			Rows:      []console.ConsoleTableRow{{Cells: []g.Node{console.ConsoleTableCell{Href: "/jobs/1", Label: "Build", Detail: "main"}, nil}}},
			BodyAttrs: nil,
		}, []string{
			`<tbody><tr><td><a class="cui-console-table-link" href="/jobs/1">Build</a><span class="cui-console-table-detail">main</span></td><td class="cui-console-table-figure" data-label="Duration" data-empty>—</td></tr></tbody></table>`,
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
