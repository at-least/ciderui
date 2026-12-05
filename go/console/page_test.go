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
	return console.ConsoleContent{Sidebar: nil, Back: nil, Title: "Jobs", Detail: "", Children: nil}
}

func consolePage() console.ConsolePage {
	return console.ConsolePage{Lang: "en", Head: nil, Scheme: console.ConsoleSchemeSystem, Content: consoleContent(), Overlays: h.P(g.Text("x"))}
}

func TestConsolePageWritesTheDocumentItsHeadAfterTheStylesheet(t *testing.T) {
	page := consolePage()
	page.Scheme, page.Head = console.ConsoleSchemeLight, h.Link(h.Rel("stylesheet"), h.Href("/own.css"))
	want := `<!doctype html><html lang="en" class="cui-light"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Jobs</title><link rel="stylesheet" href="` + ciderui.ConsoleStylesheet() + `"><link rel="stylesheet" href="/own.css"></head><body class="cui-console-page">` + example.Render(consoleContent()) + `<p>x</p></body></html>`
	if got := example.Render(page); got != want {
		t.Errorf("the page is not the document, its <title> its content's Title, its <html> taking the scheme's class, its head after the console stylesheet, its <body> cui-console-page holding its content then its overlays:\n got: %s\nwant: %s", got, want)
	}
}

func TestConsolePageWritesItsScheme(t *testing.T) {
	for _, tc := range []struct {
		name   string
		scheme console.ConsoleScheme
		want   string
	}{
		{"the system's appearance", console.ConsoleSchemeSystem, `<html lang="en">`},
		{"light", console.ConsoleSchemeLight, `<html lang="en" class="cui-light">`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := consolePage()
			page.Scheme = tc.scheme
			if got := example.Render(page); !strings.Contains(got, tc.want) {
				t.Errorf("a page kept %s did not write %s on its <html>:\n got: %s", tc.name, tc.want, got)
			}
		})
	}
}

func TestConsolePageTitleAddsTheSidebarsWordmarkUnlessItIsTheTitle(t *testing.T) {
	sidebar := console.ConsoleSidebar{AriaLabel: "Main", Home: "/", Wordmark: "CrashCart", SkipLabel: "Skip", OpenAriaLabel: "Menu", CloseAriaLabel: "Close", Footer: nil, Current: "/jobs", Sections: []console.ConsoleMenuSection{
		{Title: "", Items: []console.ConsoleMenuItem{{Href: "/jobs", Label: "Jobs", Icon: lucide.Icon{}}}},
	}}
	for _, tc := range []struct {
		name    string
		sidebar *console.ConsoleSidebar
		title   string
		want    string
	}{
		{"no sidebar", nil, "Jobs", "<title>Jobs</title>"},
		{"a sidebar of another word", &sidebar, "Jobs", "<title>Jobs - CrashCart</title>"},
		{"a sidebar of the page's own word", &sidebar, "CrashCart", "<title>CrashCart</title>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			content := consoleContent()
			content.Sidebar, content.Title = tc.sidebar, tc.title
			page := consolePage()
			page.Content = content
			if got := example.Render(page); !strings.Contains(got, tc.want) {
				t.Errorf("a page titled %q with %s did not write %s", tc.title, tc.name, tc.want)
			}
		})
	}
}

func TestConsolePagePanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsolePage)
		want   string
	}{
		{"no Lang", func(p *console.ConsolePage) { p.Lang = "" }, "console.ConsolePage needs a Lang"},
		{"a Content with no Title", func(p *console.ConsolePage) {
			content := consoleContent()
			content.Title = ""
			p.Content = content
		}, "console.ConsolePage.Content needs a Title"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := consolePage()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Page with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
