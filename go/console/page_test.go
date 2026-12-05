package console_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui"
	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/lucide"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func consoleContent() console.ConsoleContent {
	return console.ConsoleContent{Sidebar: nil, Back: nil, Title: "Jobs", Detail: "", Actions: nil, Children: nil}
}

func consolePage() console.ConsolePage {
	return console.ConsolePage{Lang: "en", Head: nil, Scheme: console.ConsoleSchemeSystem, Content: consoleContent(), Overlays: h.P(g.Text("x"))}
}

func TestConsolePageWritesTheDocumentItsHeadAfterTheStylesheet(t *testing.T) {
	page := consolePage()
	page.Scheme = console.ConsoleSchemeLight
	page.Head = h.Link(h.Rel("stylesheet"), h.Href("/own.css"))
	want := `<!doctype html><html lang="en" class="cui-light"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Jobs</title><link rel="stylesheet" href="` + ciderui.ConsoleStylesheet() + `"><link rel="stylesheet" href="/own.css"></head><body class="cui-console-page">` + example.Render(consoleContent()) + `<p>x</p></body></html>`
	if got := example.Render(page); got != want {
		t.Errorf("the page is not the document, its <title> its content's Title, its <html> taking the scheme's class, its head after the console stylesheet, its <body> cui-console-page holding its content then its overlays:\n got: %s\nwant: %s", got, want)
	}
}

func TestConsolePageTitleAddsTheSidebarsWordmark(t *testing.T) {
	sidebar := console.ConsoleSidebar{AriaLabel: "Main", Home: "/", Wordmark: "CrashCart", SkipLabel: "Skip", OpenAriaLabel: "Menu", CloseAriaLabel: "Close", Top: nil, Footer: nil, Current: "/jobs", Sections: []console.ConsoleMenuSection{
		{Title: "", Items: []console.ConsoleMenuItem{{Href: "/jobs", Label: "Jobs", Icon: lucide.Icon{}, Children: nil}}},
	}}
	for _, tc := range []struct {
		sidebar *console.ConsoleSidebar
		title   string
		want    string
	}{
		{nil, "Jobs", "<title>Jobs</title>"},
		{&sidebar, "Jobs", "<title>Jobs - CrashCart</title>"},
		{&sidebar, "CrashCart", "<title>CrashCart</title>"},
	} {
		content := consoleContent()
		content.Sidebar, content.Title = tc.sidebar, tc.title
		page := consolePage()
		page.Content = content
		if got := example.Render(page); !strings.Contains(got, tc.want) {
			t.Errorf("page rendered %s, want %s", got, tc.want)
		}
	}
}

func TestConsolePagePanics(t *testing.T) {
	example.Panics(t, consolePage, []example.Break[console.ConsolePage]{
		{Want: "console.ConsolePage needs a Lang", Change: func(p *console.ConsolePage) { p.Lang = "" }},
		{Want: "console.ConsolePage needs a Content", Change: func(p *console.ConsolePage) { p.Content = nil }},
		{Want: "console.ConsolePage.Content needs a Title", Change: func(p *console.ConsolePage) {
			content := consoleContent()
			content.Title = ""
			p.Content = content
		}},
		{Want: "console.ConsolePage.Content needs a Title", Change: func(p *console.ConsolePage) {
			p.Content = console.ConsoleCanvas{Back: nil, Title: "", Actions: nil, Children: nil}
		}},
	})
}

func TestConsolePageOfACanvasWritesItsBarThenItsChildren(t *testing.T) {
	page := consolePage()
	page.Content = console.ConsoleCanvas{Back: nil, Title: "Player", Actions: nil, Children: g.Text("film")}
	want := `<title>Player</title>`
	got := example.Render(page)
	if !strings.Contains(got, want) || !strings.Contains(got, `<body class="cui-console-page"><header class="cui-console-canvas-bar"><h1 class="cui-console-h6-emph">Player</h1></header><main id="main" tabindex="-1">film</main><p>x</p></body>`) {
		t.Errorf("the canvas page is not its title, then its bar, its children and its overlays in the body: %s", got)
	}
}

func TestConsolePageWritesItsScheme(t *testing.T) {
	for _, tc := range []struct {
		scheme console.ConsoleScheme
		html   string
	}{
		{console.ConsoleSchemeSystem, `<html lang="en">`},
		{console.ConsoleSchemeLight, `<html lang="en" class="cui-light">`},
		{console.ConsoleSchemeDark, `<html lang="en" class="cui-dark">`},
	} {
		page := consolePage()
		page.Scheme = tc.scheme
		if got := example.Render(page); !strings.Contains(got, tc.html) {
			t.Errorf("page rendered %s, want %s", got, tc.html)
		}
	}
}

func canvasBar() console.ConsoleCanvas {
	return console.ConsoleCanvas{
		Back:  &console.ConsoleContentBack{Href: "#story", Label: "Shore Story"},
		Title: "Episode 1",
		Actions: g.Group{
			console.ConsoleSwitch{Label: "Only what needs you", Control: input(h.Name("todo"))},
			console.ConsoleBtn{Href: "#assets", Label: "Assets", Submit: false, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeMedium, Destructive: false, Attrs: nil, Class: ""},
		},
		Children: h.P(g.Text("The film")),
	}
}

func TestCanvasRendersTheExample(t *testing.T) {
	example.Check(t, canvasBar(), "console/console-canvas/examples/bar.html", "")
}

func TestCanvasPanics(t *testing.T) {
	example.Panics(t, canvasBar, []example.Break[console.ConsoleCanvas]{
		{Want: "console.ConsoleCanvas needs a Title", Change: func(c *console.ConsoleCanvas) { c.Title = "" }},
		{Want: "console.ConsoleCanvas.Back needs an Href", Change: func(c *console.ConsoleCanvas) { c.Back.Href = "" }},
		{Want: "console.ConsoleCanvas.Back needs a Label", Change: func(c *console.ConsoleCanvas) { c.Back.Label = "" }},
	})
}
