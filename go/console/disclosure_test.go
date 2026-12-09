package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func TestDisclosureRendersTheExamples(t *testing.T) {
	lines := div("cui-console-page grid gap-3",
		console.ConsoleDisclosure{Summary: "12 system frames", Children: []thtml.Flow{p("libsystem_kernel.dylib __pthread_kill + 8")}},
		console.ConsoleDisclosure{Summary: "Source", Children: []thtml.Flow{p("let total = items.reduce(0, +)")}},
	)
	example.Check(t, lines, "../../components/console/console-disclosure/examples/disclosure.html")
}

func TestDisclosurePanicsWithoutASummary(t *testing.T) {
	if got, want := panicOf(console.ConsoleDisclosure{Summary: "", Children: nil}), "console.ConsoleDisclosure needs a Summary"; got != want {
		t.Errorf("a Disclosure with no Summary: Render panicked with %q, want %q", got, want)
	}
}
