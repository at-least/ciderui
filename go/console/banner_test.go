package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func TestBannerRendersTheExamples(t *testing.T) {
	upload := console.ConsoleBtn[thtml.A]{Element: thtml.A{Href: "#upload"}, Label: "Upload dSYM", Icon: nil, Variant: console.ConsoleBtnVariantGray, Size: console.ConsoleBtnSizeSmall, Destructive: false}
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

func textLink(href thtml.URL, words string) console.ConsoleLink {
	return console.ConsoleLink{Element: thtml.A{Href: href, Children: []thtml.Phrasing{thtml.Text(words)}}}
}
