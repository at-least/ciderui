package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func sectionNodes() thtml.Div {
	return div("cui-console-page max-w-4xl",
		console.ConsoleSection{
			Title:    "Alerts",
			Detail:   "Who hears about a new issue, and how.",
			Children: []thtml.Flow{p("A section’s first block."), p("Its second.")},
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
