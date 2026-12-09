package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	h "maragu.dev/gomponents/html"
)

func TestStatusRendersTheExamples(t *testing.T) {
	example.Check(t, h.Div(h.Class("cui-console-page"), console.ConsoleStatus{Label: "No response", Detail: ""}), "../../components/console/console-status/examples/status.html")

	example.Check(t, h.Div(h.Class("cui-console-page"), console.ConsoleStatus{Label: "No response", Detail: "Timed out · 10 s"}), "../../components/console/console-status/examples/detail.html")
}

func TestStatusPanicsWithoutALabel(t *testing.T) {
	if got, want := panicOf(console.ConsoleStatus{Label: "", Detail: ""}), "console.ConsoleStatus needs a Label"; got != want {
		t.Errorf("a Status with no Label: Render panicked with %q, want %q", got, want)
	}
}
