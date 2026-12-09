package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
)

func TestStatusRendersTheExamples(t *testing.T) {
	example.Check(t, div("cui-console-page", console.ConsoleStatus{Label: "No response", Detail: "", Color: console.ConsoleColorWarning}), "../../components/console/console-status/examples/status.html")

	example.Check(t, div("cui-console-page", console.ConsoleStatus{Label: "No response", Detail: "Timed out · 10 s", Color: console.ConsoleColorWarning}), "../../components/console/console-status/examples/detail.html")
}

func TestStatusRendersTheColorsExample(t *testing.T) {
	status := func(label string, color console.ConsoleColor) console.ConsoleStatus {
		return console.ConsoleStatus{Label: label, Detail: "", Color: color}
	}
	example.Check(t, div("cui-console-page flex flex-col gap-3",
		status("Plenty left", console.ConsoleColorSuccess),
		status("Under half", console.ConsoleColorWarning),
		status("Under a quarter", console.ConsoleColorError),
		status("Not yet used", console.ConsoleColorInfo),
	), "../../components/console/console-status/examples/colors.html")
}

func TestStatusPanicsWithoutAColor(t *testing.T) {
	const want = "console.ConsoleStatus needs a Color: ConsoleColorInfo, ConsoleColorSuccess, ConsoleColorWarning or ConsoleColorError"
	if got := panicOf(console.ConsoleStatus{Label: "Stalled", Detail: "", Color: console.ConsoleColorNeutral}); got != want {
		t.Errorf("a Status of the neutral color: Render panicked with %q, want %q", got, want)
	}
}
