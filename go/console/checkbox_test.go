package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	h "maragu.dev/gomponents/html"
)

func TestCheckboxRendersTheExample(t *testing.T) {
	checkboxes := h.Div(h.Class("grid gap-3"),
		console.ConsoleCheckbox{Label: "Mute this issue", Control: input(h.Name("mute"))},
		console.ConsoleCheckbox{Label: "Notify me when it comes back", Control: input(h.Name("notify"), h.Checked())},
		console.ConsoleCheckbox{Label: "Share with every project", Control: input(h.Name("share"), h.Disabled())},
	)
	example.Check(t, checkboxes, "../../components/console/console-checkbox/examples/checkbox.html")
}

func TestCheckboxPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleCheckbox)
		want   string
	}{
		{"no Label", func(c *console.ConsoleCheckbox) { c.Label = "" }, "console.ConsoleCheckbox needs a Label"},
		{"no Control", func(c *console.ConsoleCheckbox) { c.Control = nil }, "console.ConsoleCheckbox needs a Control"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := console.ConsoleCheckbox{Label: "x", Control: input()}
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Checkbox with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
