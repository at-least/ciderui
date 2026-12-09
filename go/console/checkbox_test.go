package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func TestCheckboxRendersTheExample(t *testing.T) {
	checkboxes := div("grid gap-3",
		console.ConsoleCheckbox{Label: "Mute this issue", Input: thtml.Input{Name: "mute"}},
		console.ConsoleCheckbox{Label: "Notify me when it comes back", Input: thtml.Input{Name: "notify", Checked: true}},
		console.ConsoleCheckbox{Label: "Share with every project", Input: thtml.Input{Name: "share", Disabled: true}},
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
		{"an Input of a Type", func(c *console.ConsoleCheckbox) { c.Input = builtApart(thtml.Input{Type: thtml.InputTypeRadio}) }, "console.ConsoleCheckbox writes its Input's Type itself: leave Type out, and set what the part's own fields offer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := console.ConsoleCheckbox{Label: "x", Input: thtml.Input{Name: "x"}}
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Checkbox with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
