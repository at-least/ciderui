package console_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

// the header examples show a header alone, so each is cut
// from the part that writes it, between that part's own markup around it
func headerOf(t *testing.T, part thtml.Node, before, after string) thtml.Raw {
	t.Helper()
	got := example.Render(part)
	inner, foundBefore := strings.CutPrefix(got, before)
	inner, foundAfter := strings.CutSuffix(inner, after)
	if !foundBefore || !foundAfter {
		t.Fatalf("%T rendered %s, want only the header between %s and %s", part, got, before, after)
	}
	return thtml.Raw(inner) //thtml:raw markup the part rendered, cut to the header the example shows
}

const (
	contentOpen   = `<div class="cui-console-content">`
	contentMain   = `<main class="cui-console-content-main" id="main" tabindex="-1">`
	contentBefore = contentOpen + contentMain
	contentAfter  = `</main></div>`
)

func TestContentAndSectionWriteTheHeaderExamples(t *testing.T) {
	page := headerOf(t, console.ConsoleContent{Sidebar: nil, Back: nil, Title: "Issues", Detail: "New and regressed issues in this project.", Children: nil}, contentBefore, contentAfter)
	example.Check(t, div("cui-console-page max-w-4xl", page, p("The page’s content.")), "../../components/console/console-header/examples/page.html")
	section := headerOf(t, console.ConsoleSection{Title: "Alerts", Detail: "Who hears about a new issue, and how.", Children: nil}, `<section class="cui-console-section">`, `</section>`)
	example.Check(t, div("cui-console-page max-w-4xl", section, p("The section’s content.")), "../../components/console/console-header/examples/section.html")
	back := headerOf(t, console.ConsoleContent{Sidebar: nil, Back: &console.ConsoleContentBack{Href: "#needs-you", Label: "Needs You"}, Title: "Checkout times out", Detail: "", Children: nil}, contentBefore, contentAfter)
	example.Check(t, div("cui-console-page max-w-4xl", back), "../../components/console/console-header/examples/back.html")
}
