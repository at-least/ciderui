package acceptance

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui"
	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/lucide"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func TestConsolePageAndContentRenderSidebarHeaderViewerAndTitle(t *testing.T) {
	sidebar := console.ConsoleSidebar{
		AriaLabel:      "Navigation",
		Home:           "/",
		Wordmark:       "Acme",
		SkipLabel:      "Skip to content",
		OpenAriaLabel:  "Open navigation",
		CloseAriaLabel: "Close navigation",
		Top:            nil,
		Footer:         h.P(g.Text("v1")),
		Sections: []console.ConsoleMenuSection{
			{
				Title: "Work",
				Items: []console.ConsoleMenuItem{
					{Href: "/jobs", Label: "Jobs", Icon: lucide.Activity, Children: nil},
				},
			},
			{
				Title: "",
				Items: []console.ConsoleMenuItem{
					{Href: "/settings", Label: "Settings", Icon: lucide.Icon{}, Children: nil},
				},
			},
		},
		Current: "/jobs",
	}
	doc := console.ConsolePage{
		Lang:   "en",
		Head:   h.Link(h.Rel("stylesheet"), h.Href("/console-app.css")),
		Scheme: console.ConsoleSchemeDark,
		Content: console.ConsoleContent{
			Sidebar:  &sidebar,
			Back:     &console.ConsoleContentBack{Href: "/", Label: "Home"},
			Title:    "Jobs",
			Detail:   "Queued and running tasks.",
			Actions:  nil,
			Children: h.P(g.Text("Body")),
		},
		Overlays: console.ConsoleViewer{
			AriaLabel:      "Preview",
			CloseAriaLabel: "Close preview",
			Src:            "/frame.png",
			Label:          "Frame 1",
			Children:       nil,
		},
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
		`<html lang="en" class="cui-dark">`,
		`<title>Jobs - Acme</title>`,
		`id="` + console.ConsoleSidebarID + `"`,
		`popovertarget="` + console.ConsoleSidebarID + `"`,
		`<hr class="cui-console-menu-rule">`,
		`href="/jobs" aria-current="page"`,
		`<a class="cui-console-link cui-console-link-back" href="/">`,
		`<h1 class="cui-console-h2">Jobs</h1>`,
		`<p class="cui-console-header-detail">Queued and running tasks.</p>`,
		`<p>Body</p>`,
		`id="` + console.ConsoleViewerID + `"`,
		`<img class="cui-console-viewer-image" src="/frame.png" alt="">`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("console.ConsolePage = %q, missing %q", got, want)
		}
	}

	unmatched := sidebar
	unmatched.Current = "/missing"
	gotPanic, panicked, err := renderPanic(unmatched)
	if err != nil {
		t.Fatalf("console.ConsoleSidebar(unmatched Current).Render: %v", err)
	}
	if !panicked || !strings.Contains(gotPanic, `"/missing" matches no item's Href`) {
		t.Errorf("console.ConsoleSidebar(unmatched Current) = (%q, panicked=%v), want panic containing unmatched Href message", gotPanic, panicked)
	}
}

func TestConsoleCanvasAndSectionRenderBarAndSectionHeader(t *testing.T) {
	doc := console.ConsolePage{
		Lang:   "en",
		Head:   nil,
		Scheme: console.ConsoleSchemeSystem,
		Content: console.ConsoleCanvas{
			Back:    &console.ConsoleContentBack{Href: "/projects", Label: "Projects"},
			Title:   "Review",
			Actions: h.Span(g.Text("Saved")),
			Children: console.ConsoleSection{
				Title:    "Notes",
				Detail:   "Visible to the team.",
				Attrs:    h.Data("section", "notes"),
				Children: h.P(g.Text("All clear.")),
			},
		},
		Overlays: nil,
	}
	got, err := renderHTML(doc)
	if err != nil {
		t.Fatalf("console.ConsoleCanvas.Render: %v", err)
	}
	for _, want := range []string{
		`<title>Review</title>`,
		`<header class="cui-console-canvas-bar">`,
		`<a class="cui-console-link cui-console-link-back" href="/projects">`,
		`<div class="cui-console-canvas-actions"><span>Saved</span></div>`,
		`<section class="cui-console-section" data-section="notes">`,
		`<h2 class="cui-console-h4-emph">Notes</h2>`,
		`<p class="cui-console-header-detail">Visible to the team.</p>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("console.ConsoleCanvas = %q, missing %q", got, want)
		}
	}
}

func TestConsoleArtworkBadgeBannerBtnAndStatusRenderStates(t *testing.T) {
	fallbackArt, err := renderHTML(console.ConsoleArtwork{Src: "", Label: "Scene 1"})
	if err != nil {
		t.Fatalf("ConsoleArtwork(empty Src).Render: %v", err)
	}
	if want := `<span class="cui-console-artwork">Scene 1</span>`; fallbackArt != want {
		t.Errorf("ConsoleArtwork(empty Src) = %q, want %q", fallbackArt, want)
	}
	imgArt, err := renderHTML(console.ConsoleArtwork{Src: "/scene.jpg", Label: "Scene 1"})
	if err != nil {
		t.Fatalf("ConsoleArtwork(Src).Render: %v", err)
	}
	if want := `<img class="cui-console-artwork" src="/scene.jpg" alt="Scene 1" loading="lazy">`; imgArt != want {
		t.Errorf("ConsoleArtwork(Src) = %q, want %q", imgArt, want)
	}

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

	infoBanner, err := renderHTML(console.ConsoleBanner{Color: console.ConsoleColorInfo, Title: "Queued", Body: nil, Actions: nil})
	if err != nil {
		t.Fatalf("ConsoleBanner(info).Render: %v", err)
	}
	if !strings.Contains(infoBanner, `data-color="info" role="status"`) {
		t.Errorf("ConsoleBanner(info) = %q, want role=status", infoBanner)
	}
	errBanner, err := renderHTML(console.ConsoleBanner{Color: console.ConsoleColorError, Title: "Failed", Body: h.P(g.Text("Timed out.")), Actions: nil})
	if err != nil {
		t.Fatalf("ConsoleBanner(error).Render: %v", err)
	}
	if !strings.Contains(errBanner, `data-color="error" role="alert"`) {
		t.Errorf("ConsoleBanner(error) = %q, want role=alert", errBanner)
	}

	dangerBtn, err := renderHTML(console.ConsoleBtn{
		Href:        "",
		Label:       "Delete",
		Submit:      true,
		Variant:     console.ConsoleBtnVariantFilled,
		Size:        console.ConsoleBtnSizeSmall,
		Destructive: true,
		Attrs:       nil,
		Class:       "",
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

func TestConsoleControlsFieldDisclosureEmptyChartAndList(t *testing.T) {
	chart, err := renderHTML(console.ConsoleChart{
		AriaLabel: "Requests: peak 20",
		Scale:     &console.ConsoleChartScale{Peak: "20", Half: "10"},
		Empty:     "",
		Axis:      console.ConsoleChartAxis{Start: "Mon", End: "Sun"},
		Children:  h.SVG(h.Class("cui-console-chart-svg")),
	})
	if err != nil {
		t.Fatalf("ConsoleChart.Render: %v", err)
	}
	for _, want := range []string{`class="cui-console-chart-grid"`, `>20</span>`, `data-at="half" aria-hidden="true">10</span>`} {
		if !strings.Contains(chart, want) {
			t.Errorf("ConsoleChart = %q, missing %q", chart, want)
		}
	}

	checkbox, err := renderHTML(console.ConsoleCheckbox{
		Label:   "Notify team",
		Control: func(attrs g.Node) g.Node { return h.Input(attrs, h.Name("notify")) },
	})
	if err != nil {
		t.Fatalf("ConsoleCheckbox.Render: %v", err)
	}
	for _, want := range []string{`class="cui-console-checkbox-input" type="checkbox" name="notify"`, `Notify team</label>`} {
		if !strings.Contains(checkbox, want) {
			t.Errorf("ConsoleCheckbox = %q, missing %q", checkbox, want)
		}
	}

	toggle, err := renderHTML(console.ConsoleSwitch{
		Label:   "Auto-deploy",
		Control: func(attrs g.Node) g.Node { return h.Input(attrs, h.Name("autodeploy")) },
	})
	if err != nil {
		t.Fatalf("ConsoleSwitch.Render: %v", err)
	}
	if !strings.Contains(toggle, `class="cui-console-switch-input" type="checkbox" role="switch" name="autodeploy"`) {
		t.Errorf("ConsoleSwitch = %q, want role=switch input", toggle)
	}

	disclosure, err := renderHTML(console.ConsoleDisclosure{
		Summary:  "Advanced",
		Children: h.P(g.Text("Retries: 3")),
	})
	if err != nil {
		t.Fatalf("ConsoleDisclosure.Render: %v", err)
	}
	if !strings.Contains(disclosure, `Retries: 3`) {
		t.Errorf("ConsoleDisclosure = %q, missing Children", disclosure)
	}

	largeEmpty, err := renderHTML(console.ConsoleEmpty{
		Size:  console.ConsoleEmptySizeLarge,
		Title: "No builds",
		Body:  "Push a commit to start a build.",
	})
	if err != nil {
		t.Fatalf("ConsoleEmpty(large).Render: %v", err)
	}
	if !strings.Contains(largeEmpty, `class="cui-console-empty-icon"`) {
		t.Errorf("ConsoleEmpty(large) = %q, missing cui-console-empty-icon", largeEmpty)
	}

	field, err := renderHTML(console.ConsoleField{
		ID:    "role",
		Label: "Role",
		Error: "Select a role.",
		Control: func(attrs g.Node) g.Node {
			return console.ConsoleSelect{Children: h.Select(attrs, h.Option(g.Text("Admin")))}
		},
	})
	if err != nil {
		t.Fatalf("ConsoleField.Render: %v", err)
	}
	for _, want := range []string{`class="cui-console-select"`, `aria-invalid="true" aria-describedby="role-error"`, `<p class="cui-console-field-error" id="role-error">Select a role.</p>`} {
		if !strings.Contains(field, want) {
			t.Errorf("ConsoleField = %q, missing %q", field, want)
		}
	}

	list, err := renderHTML(console.ConsoleList{
		Rows: []console.ConsoleListRow{{Label: "Region", Detail: "ap-northeast-1", Children: nil}},
	})
	if err != nil {
		t.Fatalf("ConsoleList.Render: %v", err)
	}
	if !strings.Contains(list, `<span class="cui-console-list-detail">ap-northeast-1</span>`) {
		t.Errorf("ConsoleList = %q, missing row detail", list)
	}
	gotPanic, panicked, err := renderPanic(console.ConsoleList{
		Rows: []console.ConsoleListRow{{Label: "", Detail: "", Children: nil}},
	})
	if err != nil {
		t.Fatalf("ConsoleList(empty row).Render: %v", err)
	}
	if want := "console.ConsoleList.Rows[0] needs a Label or Children"; !panicked || gotPanic != want {
		t.Errorf("ConsoleList(empty row) = (%q, panicked=%v), want (%q, panicked=true)", gotPanic, panicked, want)
	}
}

func TestConsoleTabsSegmentedControlTableAndStrip(t *testing.T) {
	tabs, err := renderHTML(console.ConsoleTabs{
		AriaLabel: "Sections",
		Tabs: []console.ConsoleTab{
			{Label: "Overview", Href: "/overview"},
			{Label: "Logs", Href: "/logs"},
		},
		Current: "/logs",
	})
	if err != nil {
		t.Fatalf("ConsoleTabs.Render: %v", err)
	}
	if !strings.Contains(tabs, `<a class="cui-console-tab" href="/logs" aria-current="page">Logs</a>`) {
		t.Errorf("ConsoleTabs = %q, want aria-current=page on /logs", tabs)
	}

	seg, err := renderHTML(console.ConsoleSegmentedControl{
		AriaLabel: "Range",
		Name:      "range",
		Segments: []console.ConsoleSegment{
			{Value: "7d", Label: "7 Days"},
			{Value: "30d", Label: "30 Days"},
		},
		Value: "30d",
	})
	if err != nil {
		t.Fatalf("ConsoleSegmentedControl.Render: %v", err)
	}
	if !strings.Contains(seg, `<input type="radio" name="range" value="30d" checked>30 Days`) {
		t.Errorf("ConsoleSegmentedControl = %q, want 30d checked", seg)
	}

	tbl := console.ConsoleTable{
		Columns: []console.ConsoleTableColumn{
			{Label: "Job", Figure: false},
			{Label: "Duration", Figure: true},
		},
		Rows: []console.ConsoleTableRow{
			{Cells: []g.Node{console.ConsoleTableCell{Href: "/jobs/1", Label: "Build", Detail: "main"}, nil}},
		},
		BodyAttrs: nil,
	}
	tableHTML, err := renderHTML(tbl)
	if err != nil {
		t.Fatalf("ConsoleTable.Render: %v", err)
	}
	for _, want := range []string{`<a class="cui-console-table-link" href="/jobs/1">Build</a>`, `<td class="cui-console-table-figure" data-label="Duration" data-empty>—</td>`} {
		if !strings.Contains(tableHTML, want) {
			t.Errorf("ConsoleTable = %q, missing %q", tableHTML, want)
		}
	}
	rowHTML, err := renderHTML(tbl.Row(tbl.Rows[0]))
	if err != nil {
		t.Fatalf("ConsoleTable.Row.Render: %v", err)
	}
	if !strings.HasPrefix(rowHTML, "<tr>") || !strings.Contains(rowHTML, `<a class="cui-console-table-link" href="/jobs/1">Build</a>`) {
		t.Errorf("ConsoleTable.Row = %q, want <tr> containing /jobs/1 link", rowHTML)
	}

	strip, err := renderHTML(console.ConsoleStrip{
		AriaLabel: "Shots",
		Groups: []console.ConsoleStripGroup{
			{
				Title: "Scene 1",
				Items: []console.ConsoleStripItem{
					{
						Href:   "#shot-1",
						Src:    "/1.jpg",
						Alt:    "Opening",
						Crop:   console.ConsoleStripItemCropLeading,
						Label:  "Shot 1",
						Detail: "2 s",
						Unused: false,
						Tip:    "Hello.",
						Mark:   &console.ConsoleStripItemMark{State: console.ConsoleStripMarkWaiting, AriaLabel: "Waiting"},
					},
				},
			},
		},
		Current: "#shot-1",
	})
	if err != nil {
		t.Fatalf("ConsoleStrip.Render: %v", err)
	}
	for _, want := range []string{`href="#shot-1"`, `aria-current="true"`, `data-state="waiting"`} {
		if !strings.Contains(strip, want) {
			t.Errorf("ConsoleStrip = %q, missing %q", strip, want)
		}
	}
}

func TestConsolePlayButtonPlayerAndChoiceMenu(t *testing.T) {
	iconPlay, err := renderHTML(console.ConsolePlayButton{
		AriaLabel: "Play",
		Words:     nil,
	})
	if err != nil {
		t.Fatalf("ConsolePlayButton(icon).Render: %v", err)
	}
	if !strings.Contains(iconPlay, `data-size="lg"`) || !strings.Contains(iconPlay, `aria-label="Play"`) {
		t.Errorf("ConsolePlayButton(icon) = %q, want lg size and Play aria-label", iconPlay)
	}

	labelledPlay, err := renderHTML(console.ConsolePlayButton{
		AriaLabel: "",
		Words:     &console.ConsolePlayButtonWords{Paused: "Listen", Playing: "Stop"},
	})
	if err != nil {
		t.Fatalf("ConsolePlayButton(labelled).Render: %v", err)
	}
	if !strings.Contains(labelledPlay, `data-size="sm"`) || !strings.Contains(labelledPlay, `>Listen</span><span class="cui-console-play-button-playing">Stop</span>`) {
		t.Errorf("ConsolePlayButton(labelled) = %q, want sm size and Listen/Stop spans", labelledPlay)
	}

	menu := console.ConsoleChoiceMenu{
		AriaLabel: "Audio and Subtitles",
		Columns: []console.ConsoleChoiceColumn{
			{
				Column: "audio",
				Title:  "Audio",
				Options: []console.ConsoleChoiceOption{
					{Label: "English", Value: "en", Lang: "en"},
					{Label: "Japanese", Value: "ja", Lang: "ja"},
				},
			},
			{
				Column: "subtitles",
				Title:  "Subtitles",
				Options: []console.ConsoleChoiceOption{
					{Label: "Off", Value: "off", Lang: ""},
					{Label: "Traditional Chinese", Value: "zh-Hant", Lang: "zh-Hant"},
				},
			},
		},
		Checked: "ja",
	}
	player, err := renderHTML(console.ConsolePlayer{
		Video:               h.Video(h.Src("/clip.mp4")),
		PlayAriaLabel:       "Play",
		VolumeAriaLabel:     "Volume",
		MuteAriaLabel:       "Mute",
		ScrubberAriaLabel:   "Position",
		SubtitlesMenu:       &menu,
		FullScreenAriaLabel: "Full Screen",
		FullScreenControls:  nil,
		Intro: &console.ConsolePlayerIntro{
			Title:        "Episode 1",
			Detail:       "4 min",
			Body:         "Opening scene.",
			StartLabel:   "Play",
			RestartLabel: "Start Over",
		},
		End: &console.ConsolePlayerEnd{
			Title:       "Up Next",
			ReplayLabel: "Replay",
		},
		Popovers: nil,
	})
	if err != nil {
		t.Fatalf("ConsolePlayer.Render: %v", err)
	}
	for _, want := range []string{
		`<div class="cui-console-player" data-intro>`,
		`role="menuitemradio" aria-checked="false" value="en"`,
		`role="menuitemradio" aria-checked="true" value="ja"`,
		`role="menuitemradio" aria-checked="true" value="off"`,
		`data-control="replay">Replay</button>`,
	} {
		if !strings.Contains(player, want) {
			t.Errorf("ConsolePlayer = %q, missing %q", player, want)
		}
	}
}

func TestConsolePartsRefuseABlankRequiredField(t *testing.T) {
	var noSize console.ConsoleEmptySize
	refuseEach(t, []refused{
		{"a page with no Content", console.ConsolePage{Lang: "en", Head: nil, Scheme: console.ConsoleSchemeSystem, Content: nil, Overlays: nil}, "console.ConsolePage needs a Content"},
		{"a page whose content has no Title", console.ConsolePage{Lang: "en", Head: nil, Scheme: console.ConsoleSchemeSystem, Content: console.ConsoleContent{Sidebar: nil, Back: nil, Title: "", Detail: "", Actions: nil, Children: nil}, Overlays: nil}, "console.ConsolePage.Content needs a Title"},
		{"a sidebar with no Sections", console.ConsoleSidebar{AriaLabel: "Navigation", Home: "/", Wordmark: "Acme", SkipLabel: "Skip to content", OpenAriaLabel: "Open navigation", CloseAriaLabel: "Close navigation", Top: nil, Footer: nil, Sections: nil, Current: ""}, "console.ConsoleSidebar needs Sections"},
		{"a button that is both a link and a submit", console.ConsoleBtn{Href: "/x", Label: "Go", Submit: true, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false, Attrs: nil, Class: ""}, "console.ConsoleBtn has an Href and Submit: a link sends no form"},
		{"a field with no ID", console.ConsoleField{ID: "", Label: "Role", Error: "", Control: func(attrs g.Node) g.Node { return h.Input(attrs) }}, "console.ConsoleField needs an ID"},
		{"a field with no Control", console.ConsoleField{ID: "role", Label: "Role", Error: "", Control: nil}, "console.ConsoleField needs a Control"},
		{"a checkbox with no Label", console.ConsoleCheckbox{Label: "", Control: func(attrs g.Node) g.Node { return h.Input(attrs) }}, "console.ConsoleCheckbox needs a Label"},
		{"a segmented control's segment with no Value", console.ConsoleSegmentedControl{AriaLabel: "Range", Name: "range", Segments: []console.ConsoleSegment{{Value: "7d", Label: "7 Days"}, {Value: "", Label: "All"}}, Value: "7d"}, "console.ConsoleSegmentedControl.Segments[1] needs a Value"},
		{"a segmented control of one segment", console.ConsoleSegmentedControl{AriaLabel: "Range", Name: "range", Segments: []console.ConsoleSegment{{Value: "7d", Label: "7 Days"}}, Value: "7d"}, "console.ConsoleSegmentedControl needs two Segments at least: one is no choice"},
		{"a table row with a cell too few", console.ConsoleTable{Columns: []console.ConsoleTableColumn{{Label: "Job", Figure: false}, {Label: "Duration", Figure: true}}, Rows: []console.ConsoleTableRow{{Cells: []g.Node{h.Td()}}}, BodyAttrs: nil}, "console.ConsoleTable.Rows[0] needs a cell for each column: 2 columns, 1 cells"},
		{"a strip item with a Detail and no Label", console.ConsoleStrip{AriaLabel: "Shots", Groups: []console.ConsoleStripGroup{{Title: "", Items: []console.ConsoleStripItem{{Href: "/1", Src: "", Alt: "", Crop: console.ConsoleStripItemCropCenter, Label: "", Detail: "2 s", Unused: false, Tip: "", Mark: nil}}}}, Current: ""}, "console.ConsoleStrip.Groups[0].Items[0] needs a Label with a Detail"},
		{"a player with no Video", console.ConsolePlayer{Video: nil, PlayAriaLabel: "Play", VolumeAriaLabel: "Volume", MuteAriaLabel: "Mute", ScrubberAriaLabel: "Position", SubtitlesMenu: nil, FullScreenAriaLabel: "Full Screen", FullScreenControls: nil, Intro: nil, End: nil, Popovers: nil}, "console.ConsolePlayer needs a Video"},
		{"a play button with an AriaLabel and Words", console.ConsolePlayButton{AriaLabel: "Play", Words: &console.ConsolePlayButtonWords{Paused: "Listen", Playing: "Stop"}}, "console.ConsolePlayButton needs an AriaLabel without Words, and none with Words"},
		{"a play button with neither", console.ConsolePlayButton{AriaLabel: "", Words: nil}, "console.ConsolePlayButton needs an AriaLabel without Words, and none with Words"},
		{"play words with no Paused", console.ConsolePlayButton{AriaLabel: "", Words: &console.ConsolePlayButtonWords{Paused: "", Playing: "Stop"}}, "console.ConsolePlayButtonWords needs a Paused"},
		{"a choice menu whose Checked names no option", console.ConsoleChoiceMenu{AriaLabel: "Audio", Columns: []console.ConsoleChoiceColumn{{Column: "audio", Title: "Audio", Options: []console.ConsoleChoiceOption{{Label: "English", Value: "en", Lang: "en"}}}}, Checked: "zz"}, `console.ConsoleChoiceMenu.Checked "zz" matches no option's Value`},
		{"a disclosure with no Summary", console.ConsoleDisclosure{Summary: "", Children: nil}, "console.ConsoleDisclosure needs a Summary"},
		{"an empty state with no Size", console.ConsoleEmpty{Size: noSize, Title: "No builds", Body: ""}, "console.ConsoleEmpty needs a Size: ConsoleEmptySizeSmall (a card) or ConsoleEmptySizeLarge (a whole page)"},
		{"a table cell with no Label", console.ConsoleTableCell{Href: "", Label: "", Detail: ""}, "console.ConsoleTableCell needs a Label"},
		{"a chart with no AriaLabel", console.ConsoleChart{AriaLabel: "", Scale: nil, Empty: "", Axis: console.ConsoleChartAxis{Start: "Mon", End: "Sun"}, Children: nil}, "console.ConsoleChart needs an AriaLabel"},
		{"a list with no Rows", console.ConsoleList{Rows: nil}, "console.ConsoleList needs Rows: a page with none shows a ConsoleEmpty"},
		{"an artwork with no Label", console.ConsoleArtwork{Src: "/a.jpg", Label: ""}, "console.ConsoleArtwork needs a Label"},
		{"a badge with no Label", console.ConsoleBadge{Label: "", Color: console.ConsoleColorNeutral}, "console.ConsoleBadge needs a Label"},
		{"a banner of no color", console.ConsoleBanner{Color: console.ConsoleColorNeutral, Title: "Queued", Body: nil, Actions: nil}, "console.ConsoleBanner needs a Color: ConsoleColorInfo, ConsoleColorSuccess, ConsoleColorWarning or ConsoleColorError"},
		{"a banner with nothing to show", console.ConsoleBanner{Color: console.ConsoleColorInfo, Title: "", Body: nil, Actions: nil}, "console.ConsoleBanner needs a Title, a Body or Actions"},
		{"a status with no Label", console.ConsoleStatus{Label: "", Detail: "10 s"}, "console.ConsoleStatus needs a Label"},
		{"a section with no Title", console.ConsoleSection{Title: "", Detail: "", Attrs: nil, Children: nil}, "console.ConsoleSection needs a Title"},
	})
}

func TestConsolePartsNameTheirElementsClassesAndAttributes(t *testing.T) {
	sidebar := console.ConsoleSidebar{
		AriaLabel:      "Navigation",
		Home:           "/home",
		Wordmark:       "Acme",
		SkipLabel:      "Skip to content",
		OpenAriaLabel:  "Open navigation",
		CloseAriaLabel: "Close navigation",
		Top:            nil,
		Footer:         h.P(g.Text("v1")),
		Sections: []console.ConsoleMenuSection{
			{Title: "Work", Items: []console.ConsoleMenuItem{{Href: "/jobs", Label: "Jobs", Icon: lucide.Activity, Children: nil}}},
			{Title: "", Items: []console.ConsoleMenuItem{{Href: "/settings", Label: "Settings", Icon: lucide.Icon{}, Children: nil}}},
		},
		Current: "/jobs",
	}
	menu := console.ConsoleChoiceMenu{
		AriaLabel: "Audio",
		Columns: []console.ConsoleChoiceColumn{
			{Column: "audio", Title: "Audio", Options: []console.ConsoleChoiceOption{{Label: "Japanese", Value: "ja", Lang: "ja"}}},
		},
		Checked: "ja",
	}
	containsEach(t, []written{
		{"the page's body and the canvas", console.ConsolePage{Lang: "en", Head: nil, Scheme: console.ConsoleSchemeSystem, Content: console.ConsoleCanvas{Back: nil, Title: "Review", Actions: nil, Children: nil}, Overlays: nil}, []string{
			`<body class="cui-console-page">`,
			`<main id="main" tabindex="-1"></main>`,
			`<h1 class="cui-console-h6-emph">Review</h1>`,
		}},
		{"the content's main, open button and back link", console.ConsoleContent{
			Sidebar: &sidebar, Back: &console.ConsoleContentBack{Href: "/projects", Label: "Projects"}, Title: "Builds", Detail: "", Actions: nil, Children: nil,
		}, []string{
			`<main id="main" tabindex="-1" class="cui-console-content-main">`,
			`<button class="cui-console-btn cui-console-btn-icon cui-console-sidebar-open" data-variant="plain" type="button" aria-label="Open navigation" popovertarget="` + console.ConsoleSidebarID + `"><svg aria-hidden="true"`,
			`<a class="cui-console-link cui-console-link-back" href="/projects"><svg aria-hidden="true"`,
		}},
		{"the sidebar's skip link, menu and footer", sidebar, []string{
			`<a class="cui-console-btn cui-console-skip" data-variant="filled" href="#main">Skip to content</a>`,
			`<nav class="cui-console-sidebar" id="` + console.ConsoleSidebarID + `" popover aria-label="Navigation">`,
			`<div class="cui-console-sidebar-header"><a class="cui-console-sidebar-wordmark" href="/home">Acme</a>`,
			`<button class="cui-console-btn cui-console-btn-icon cui-console-sidebar-close" data-variant="plain" type="button" aria-label="Close navigation" popovertarget="` + console.ConsoleSidebarID + `" popovertargetaction="hide" autofocus>`,
			`<div class="cui-console-sidebar-body cui-console-menu" data-variant="sidebar">`,
			`<a class="cui-console-menu-item" href="/jobs" aria-current="page"><svg class="cui-console-menu-icon" aria-hidden="true"`,
			`<span class="cui-console-menu-label">Jobs</span>`,
			`<div class="cui-console-sidebar-footer"><p>v1</p></div>`,
		}},
		{"a link button of the page's class with the page's Attrs", console.ConsoleBtn{Href: "/x", Label: "More", Submit: false, Variant: console.ConsoleBtnVariantPlain, Size: console.ConsoleBtnSizeMedium, Destructive: false, Attrs: h.Aria("disabled", "true"), Class: "mt-2"}, []string{
			`<a class="cui-console-btn mt-2" data-variant="plain" href="/x" aria-disabled="true">More</a>`,
		}},
		{"a button that sends no form, with the page's Attrs", console.ConsoleBtn{Href: "", Label: "Go", Submit: false, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeSmall, Destructive: false, Attrs: h.Disabled(), Class: ""}, []string{
			`<button class="cui-console-btn" data-size="sm" type="button" disabled>Go</button>`,
		}},
		{"a field's label and its select's chevron", console.ConsoleField{ID: "role", Label: "Role", Error: "", Control: func(attrs g.Node) g.Node {
			return console.ConsoleSelect{Children: h.Select(attrs, h.Option(g.Text("Admin")))}
		}}, []string{
			`<label class="cui-console-field-label" for="role">Role</label>`,
			`<select class="cui-console-field-input" id="role"><option>Admin</option></select><svg class="cui-console-select-chevron" aria-hidden="true"`,
		}},
		{"a checkbox", console.ConsoleCheckbox{Label: "Notify team", Control: func(attrs g.Node) g.Node { return h.Input(attrs) }}, []string{
			`<label class="cui-console-checkbox"><input class="cui-console-checkbox-input" type="checkbox"><span class="cui-console-checkbox-box" aria-hidden="true">`,
		}},
		{"a switch", console.ConsoleSwitch{Label: "Auto-deploy", Control: func(attrs g.Node) g.Node { return h.Input(attrs) }}, []string{
			`<label class="cui-console-switch"><input class="cui-console-switch-input" type="checkbox" role="switch"><span class="cui-console-switch-track" aria-hidden="true"></span>Auto-deploy</label>`,
		}},
		{"tabs", console.ConsoleTabs{AriaLabel: "Sections", Tabs: []console.ConsoleTab{{Label: "Overview", Href: "/overview"}, {Label: "Logs", Href: "/logs"}}, Current: "/logs"}, []string{
			`<nav class="cui-console-tabs" aria-label="Sections">`,
			`<a class="cui-console-tab" href="/overview">Overview</a>`,
		}},
		{"a segmented control's unchecked segment", console.ConsoleSegmentedControl{AriaLabel: "Range", Name: "range", Segments: []console.ConsoleSegment{{Value: "7d", Label: "7 Days"}, {Value: "30d", Label: "30 Days"}}, Value: "30d"}, []string{
			`<div class="cui-console-tabs" data-variant="filled" role="group" aria-label="Range">`,
			`<label class="cui-console-tab"><input type="radio" name="range" value="7d">7 Days</label>`,
		}},
		{"a table with a class on its body", console.ConsoleTable{
			Columns:   []console.ConsoleTableColumn{{Label: "Job", Figure: false}, {Label: "Duration", Figure: true}},
			Rows:      []console.ConsoleTableRow{{Cells: []g.Node{console.ConsoleTableCell{Href: "", Label: "Build", Detail: ""}, h.Time(g.Text("2 s"))}}},
			BodyAttrs: h.Class("rows"),
		}, []string{
			`<table class="cui-console-table" data-stack><thead><tr><th scope="col">Job</th><th scope="col" class="cui-console-table-figure">Duration</th></tr></thead><tbody class="rows">`,
			`<td class="cui-console-table-figure" data-label="Duration"><time>2 s</time></td>`,
		}},
		{"a strip and its unused item", console.ConsoleStrip{AriaLabel: "Shots", Groups: []console.ConsoleStripGroup{{Title: "Scene 1", Items: []console.ConsoleStripItem{{Href: "#shot-2", Src: "", Alt: "", Crop: console.ConsoleStripItemCropLeading, Label: "", Detail: "", Unused: true, Tip: "", Mark: nil}}}}, Current: ""}, []string{
			`<nav class="cui-console-strip" aria-label="Shots">`,
			`<p class="cui-console-strip-header"><span class="cui-console-strip-title">Scene 1</span></p>`,
			`<a class="cui-console-strip-item" href="#shot-2" data-crop="leading" data-state="unused"><img loading="lazy"></a>`,
		}},
		{"the player's play button and ranges", console.ConsolePlayer{
			Video: h.Video(h.Src("/clip.mp4")), PlayAriaLabel: "Play", VolumeAriaLabel: "Volume", MuteAriaLabel: "Mute", ScrubberAriaLabel: "Position", SubtitlesMenu: nil,
			FullScreenAriaLabel: "Full Screen", FullScreenControls: nil, Intro: &console.ConsolePlayerIntro{Title: "Episode 1", Detail: "", Body: "", StartLabel: "Play", RestartLabel: "Start Over"}, End: nil, Popovers: nil,
		}, []string{
			`<button class="cui-console-player-play" type="button" data-control="play" aria-label="Play">`,
			`<input class="cui-console-player-range" type="range" data-control="volume" min="0" max="100" value="100" aria-label="Volume" style="--cui-console-player-value: 100%">`,
			`<button class="cui-console-player-intro-play" type="button" data-control="start"><svg aria-hidden="true"`,
		}},
		{"an icon play button", console.ConsolePlayButton{AriaLabel: "Play", Words: nil}, []string{
			`<button class="cui-console-btn cui-console-btn-icon cui-console-play-button" data-size="lg" data-shape="capsule" type="button" aria-label="Play"><span class="cui-console-play-button-glyph">`,
		}},
		{"a choice menu", menu, []string{
			`<div class="cui-console-popover" id="` + console.ConsoleSubtitlesMenuID + `" popover>`,
			`<div class="cui-console-menu" data-column="audio">`,
			`<button class="cui-console-menu-item" type="button" role="menuitemradio" aria-checked="true" value="ja" popovertarget="` + console.ConsoleSubtitlesMenuID + `" popovertargetaction="hide">`,
			`<span class="cui-console-menu-label" lang="ja">Japanese</span>`,
		}},
		{"the viewer and its close button", console.ConsoleViewer{AriaLabel: "Preview", CloseAriaLabel: "Close preview", Src: "/frame.png", Label: "Frame 1", Children: nil}, []string{
			`<dialog class="cui-console-viewer" id="` + console.ConsoleViewerID + `" aria-label="Preview"><form method="dialog" class="cui-console-viewer-close"><button class="cui-console-btn cui-console-btn-icon" data-size="sm" data-shape="capsule" type="submit" aria-label="Close preview"><svg aria-hidden="true"`,
		}},
		{"a disclosure", console.ConsoleDisclosure{Summary: "Advanced", Children: h.P(g.Text("Retries: 3"))}, []string{
			`<details class="cui-console-disclosure"><summary class="cui-console-disclosure-summary"><svg class="cui-console-disclosure-chevron" aria-hidden="true"`,
		}},
		{"an empty state of a card", console.ConsoleEmpty{Size: console.ConsoleEmptySizeSmall, Title: "No builds", Body: ""}, []string{
			`<div class="cui-console-empty" data-size="sm"><p class="cui-console-empty-title">No builds</p></div>`,
		}},
		{"an empty state of a whole page", console.ConsoleEmpty{Size: console.ConsoleEmptySizeLarge, Title: "No builds", Body: ""}, []string{
			`<div class="cui-console-empty" data-size="lg"><svg class="cui-console-empty-icon" aria-hidden="true"`,
		}},
		{"a chart", console.ConsoleChart{AriaLabel: "Requests", Scale: &console.ConsoleChartScale{Peak: "20", Half: "10"}, Empty: "", Axis: console.ConsoleChartAxis{Start: "Mon", End: "Sun"}, Children: nil}, []string{
			`<figure class="cui-console-chart" aria-label="Requests">`,
			`<line x1="0" x2="100%" y1="0" y2="0"></line><line x1="0" x2="100%" y1="50%" y2="50%"></line>`,
		}},
		{"a list of a row's words and a row's children", console.ConsoleList{Rows: []console.ConsoleListRow{{Label: "Region", Detail: "ap-northeast-1", Children: nil}, {Label: "", Detail: "", Children: h.Button(h.Type("button"), g.Text("Go"))}}}, []string{
			`<div class="cui-console-list"><div class="cui-console-list-row"><span class="cui-console-list-label">Region</span><span class="cui-console-list-detail">ap-northeast-1</span></div><div class="cui-console-list-row"><button type="button">Go</button></div></div>`,
		}},
		{"a banner's icon", console.ConsoleBanner{Color: console.ConsoleColorWarning, Title: "Slow", Body: nil, Actions: nil}, []string{
			`<div class="cui-console-banner" data-color="warning" role="status"><svg class="cui-console-banner-icon" aria-hidden="true"`,
		}},
	})
}
