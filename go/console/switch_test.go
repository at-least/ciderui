package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	h "maragu.dev/gomponents/html"
)

func TestSwitchRendersTheExample(t *testing.T) {
	switches := h.Div(h.Class("grid gap-3"),
		console.ConsoleSwitch{Label: "Only what needs you", Control: input(h.Name("todo"))},
		console.ConsoleSwitch{Label: "Show live events", Control: input(h.Name("live"), h.Checked())},
		console.ConsoleSwitch{Label: "Share with every project", Control: input(h.Name("share"), h.Disabled())},
	)
	example.Check(t, switches, "console/console-switch/examples/switch.html", "")
}

func TestSwitchPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleSwitch)
		want   string
	}{
		{"no Label", func(s *console.ConsoleSwitch) { s.Label = "" }, "console.ConsoleSwitch needs a Label"},
		{"no Control", func(s *console.ConsoleSwitch) { s.Control = nil }, "console.ConsoleSwitch needs a Control"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := console.ConsoleSwitch{Label: "x", Control: input()}
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Switch with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
