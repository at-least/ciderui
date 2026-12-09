package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func sectionNodes() g.Node {
	return h.Div(h.Class("cui-console-page max-w-4xl"),
		console.ConsoleSection{
			Title:    "Alerts",
			Detail:   "Who hears about a new issue, and how.",
			Children: g.Group{h.P(g.Text("A section’s first block.")), h.P(g.Text("Its second."))},
		},
	)
}

func TestSectionRendersTheExample(t *testing.T) {
	example.Check(t, sectionNodes(), "../../components/console/console-section/examples/section.html")
}

func TestSectionPanicsWithoutATitle(t *testing.T) {
	if got, want := panicOf(console.ConsoleSection{Title: "", Detail: "", Children: nil}), "console.ConsoleSection needs a Title"; got != want {
		t.Errorf("a Section with no Title: Render panicked with %q, want %q", got, want)
	}
}
