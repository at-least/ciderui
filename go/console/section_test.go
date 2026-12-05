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
			Attrs:    nil,
			Children: g.Group{h.P(g.Text("A section’s first block.")), h.P(g.Text("Its second."))},
		},
	)
}

func TestSectionRendersTheExamples(t *testing.T) {
	example.Check(t, sectionNodes(), "console/console-section/examples/section.html", "")

	anchored := h.Div(h.Class("cui-console-page max-w-4xl"),
		console.ConsoleSection{
			Title:    "Alerts",
			Detail:   "Who hears about a new issue, and how.",
			Attrs:    h.ID("shot-1"),
			Children: g.Group{h.P(g.Text("A section’s first block.")), h.P(g.Text("Its second."))},
		},
	)
	example.Check(t, anchored, "console/console-section/examples/attrs.html", "")
}

func TestSectionPanicsWithoutATitle(t *testing.T) {
	if got, want := panicOf(console.ConsoleSection{Title: "", Detail: "", Attrs: nil, Children: nil}), "console.ConsoleSection needs a Title"; got != want {
		t.Errorf("a Section with no Title: Render panicked with %q, want %q", got, want)
	}
}
