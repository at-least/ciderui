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
