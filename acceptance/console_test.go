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
		Attrs:    nil,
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
		Attrs: nil,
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
		AriaLabel:    "Play",
		Label:        "",
		PlayingLabel: "",
		Attrs:        nil,
	})
	if err != nil {
		t.Fatalf("ConsolePlayButton(icon).Render: %v", err)
	}
	if !strings.Contains(iconPlay, `data-size="lg"`) || !strings.Contains(iconPlay, `aria-label="Play"`) {
		t.Errorf("ConsolePlayButton(icon) = %q, want lg size and Play aria-label", iconPlay)
	}

	labelledPlay, err := renderHTML(console.ConsolePlayButton{
		AriaLabel:    "",
		Label:        "Listen",
		PlayingLabel: "Stop",
		Attrs:        nil,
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
