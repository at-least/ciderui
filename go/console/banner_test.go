package console_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func TestBannerRendersTheExamples(t *testing.T) {
	upload := console.ConsoleBtn[thtml.A]{Element: thtml.A{Href: "#upload"}, Label: "Upload dSYM", Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeSmall, Destructive: false}
	warning := console.ConsoleBanner{
		Color: console.ConsoleColorWarning, Title: "Symbols are missing",
		Body:    []thtml.Flow{thtml.Text("Upload a dSYM in "), textLink("#settings", "Settings"), thtml.Text(" to see function names in this crash.")},
		Actions: []thtml.Phrasing{upload},
	}
	example.Check(t, warning, "../../components/console/console-banner/examples/banner.html")

	rows := []struct {
		color console.ConsoleColor
		body  []thtml.Flow
	}{
		{console.ConsoleColorInfo, []thtml.Flow{thtml.Text("A new version of the SDK is out. Read the "), textLink("#release-notes", "release notes"), thtml.Text(".")}},
		{console.ConsoleColorSuccess, []thtml.Flow{thtml.Text("The alert channel works. See the "), textLink("#delivery-log", "delivery log"), thtml.Text(".")}},
		{console.ConsoleColorError, []thtml.Flow{thtml.Text("The upload failed. "), textLink("#retry", "Try again"), thtml.Text(" or check your connection.")}},
	}
	var banners []thtml.Flow
	for _, row := range rows {
		banners = append(banners, console.ConsoleBanner{Color: row.color, Title: "", Body: row.body, Actions: nil})
	}
	example.Check(t, div("grid gap-3", banners...), "../../components/console/console-banner/examples/colors.html")
}

func TestBannerWithNoBodyOrActionsWritesNoBlockForThem(t *testing.T) {
	want := `<div><p class="cui-console-banner-title">Synced</p></div></div>`
	if got := example.Render(console.ConsoleBanner{Color: console.ConsoleColorInfo, Title: "Synced", Body: nil, Actions: nil}); !strings.HasSuffix(got, want) {
		t.Errorf("a Banner with no Body or Actions rendered\n got: %s\nwant: …%s", got, want)
	}
}

func TestBannerOfActionsAloneWritesThem(t *testing.T) {
	want := `<div><p class="cui-console-banner-actions">Try Again</p></div></div>`
	if got := example.Render(console.ConsoleBanner{Color: console.ConsoleColorInfo, Title: "", Body: nil, Actions: []thtml.Phrasing{thtml.Text("Try Again")}}); !strings.HasSuffix(got, want) {
		t.Errorf("a Banner of Actions alone rendered\n got: %s\nwant: …%s", got, want)
	}
}

func TestBannerPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleBanner)
		want   string
	}{
		{"the neutral Color", func(p *console.ConsoleBanner) { p.Color = console.ConsoleColorNeutral }, "console.ConsoleBanner needs a Color: ConsoleColorInfo, ConsoleColorSuccess, ConsoleColorWarning or ConsoleColorError"},
		{"no Title, Body or Actions", func(p *console.ConsoleBanner) { p.Title = "" }, "console.ConsoleBanner needs a Title, a Body or Actions"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := console.ConsoleBanner{Color: console.ConsoleColorInfo, Title: "x", Body: nil, Actions: nil}
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Banner with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func textLink(href thtml.URL, words string) console.ConsoleLink {
	return console.ConsoleLink{Element: thtml.A{Href: href, Children: []thtml.Phrasing{thtml.Text(words)}}}
}
