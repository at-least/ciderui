package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func message(words string, failed bool) console.ConsoleMessage {
	var children []thtml.Phrasing
	if words != "" {
		children = []thtml.Phrasing{thtml.Text(words)}
	}
	return console.ConsoleMessage{Element: thtml.P{Children: children}, Error: failed}
}

func TestMessageRendersTheExample(t *testing.T) {
	messages := div("cui-console-page max-w-md",
		message("Saved.", false),
		message("The batch could not be saved. Try again.", true),
		message("", false),
	)
	example.Check(t, messages, "../../components/console/console-message/examples/message.html")
}

func TestMessagePanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleMessage)
		want   string
	}{
		{"an Element of a Role", func(m *console.ConsoleMessage) { m.Element = builtApart(thtml.P{Role: thtml.RoleAlert}) }, "console.ConsoleMessage writes its Element's Role itself: leave Role out, and set what the part's own fields offer"},
		{"a data-state of the page's", func(m *console.ConsoleMessage) { m.Element.Dataset = thtml.Dataset{"state": "x"} }, "console.ConsoleMessage writes data-state itself: leave it out of Dataset"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := message("x", false)
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Message with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
