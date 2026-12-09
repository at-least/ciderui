package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func message(words string) console.ConsoleMessage[thtml.P] {
	var children []thtml.Phrasing
	if words != "" {
		children = []thtml.Phrasing{thtml.Text(words)}
	}
	return console.ConsoleMessage[thtml.P]{Element: thtml.P{Children: children}, Error: false}
}

func errorMessage(words string) console.ConsoleMessage[thtml.P] {
	failed := message(words)
	failed.Error = true
	return failed
}

func TestMessageRendersTheExample(t *testing.T) {
	messages := div("cui-console-page max-w-md",
		message("Saved."),
		errorMessage("The batch could not be saved. Try again."),
		message(""),
	)
	example.Check(t, messages, "../../components/console/console-message/examples/message.html")
}

func TestMessagePanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleMessage[thtml.P])
		want   string
	}{
		{"an Element of a Role", func(m *console.ConsoleMessage[thtml.P]) { m.Element = builtApart(thtml.P{Role: thtml.RoleAlert}) }, "console.ConsoleMessage writes its Element's Role itself: leave Role out, and set what the part's own fields offer"},
		{"a data-state of the page's", func(m *console.ConsoleMessage[thtml.P]) { m.Element.Dataset = thtml.Dataset{"state": "x"} }, "console.ConsoleMessage writes data-state itself: leave it out of Dataset"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := message("x")
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Message with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestMessageMayBeABlock(t *testing.T) {
	// a result that is a list: the slot is a <div>
	result := console.ConsoleMessage[thtml.Div]{Element: thtml.Div{ID: "result", Children: []thtml.Flow{thtml.Ul{Children: []thtml.Li{{Children: []thtml.Flow{thtml.Text("A1")}}}}}}, Error: true}
	want := `<div class="cui-console-message" id="result" role="alert" data-state="error"><ul><li>A1</li></ul></div>`
	if got := example.Render(result); got != want {
		t.Errorf("a block message wrote\n got: %s\nwant: %s", got, want)
	}
}

func TestMessageOnADivPanicsOnItsRole(t *testing.T) {
	const want = "console.ConsoleMessage writes its Element's Role itself: leave Role out, and set what the part's own fields offer"
	if got := panicOf(console.ConsoleMessage[thtml.Div]{Element: builtApart(thtml.Div{Role: thtml.RoleAlert}), Error: false}); got != want {
		t.Errorf("a block Message with a Role: Render panicked with %q, want %q", got, want)
	}
}
