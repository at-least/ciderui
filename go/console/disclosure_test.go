package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func TestDisclosureRendersTheExamples(t *testing.T) {
	lines := h.Div(h.Class("cui-console-page grid gap-3"),
		console.ConsoleDisclosure{Summary: "12 system frames", Children: h.P(g.Text("libsystem_kernel.dylib __pthread_kill + 8"))},
		console.ConsoleDisclosure{Summary: "Source", Children: h.P(g.Text("let total = items.reduce(0, +)"))},
	)
	example.Check(t, lines, "../../components/console/console-disclosure/examples/disclosure.html")
}

func TestDisclosurePanicsWithoutASummary(t *testing.T) {
	if got, want := panicOf(console.ConsoleDisclosure{Summary: "", Children: nil}), "console.ConsoleDisclosure needs a Summary"; got != want {
		t.Errorf("a Disclosure with no Summary: Render panicked with %q, want %q", got, want)
	}
}
