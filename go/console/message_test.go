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

func TestMessageKeepsThePagesDataBesideItsState(t *testing.T) {
	page := thtml.Dataset{"form": "batch"}
	for _, tc := range []struct {
		name    string
		message thtml.Node
		want    string
	}{
		{"a line", console.ConsoleMessage[thtml.P]{Element: thtml.P{Dataset: page}, Error: true}, `<p class="cui-console-message" role="alert" data-form="batch" data-state="error"></p>`},
		{"a block", console.ConsoleMessage[thtml.Div]{Element: thtml.Div{Dataset: page}, Error: true}, `<div class="cui-console-message" role="alert" data-form="batch" data-state="error"></div>`},
	} {
		if got := example.Render(tc.message); got != tc.want {
			t.Errorf("an error ConsoleMessage on %s carrying the page's data-form=\"batch\" wrote\n got: %s\nwant: %s", tc.name, got, tc.want)
		}
	}
}

func TestMessageRefusesADataStateOfThePages(t *testing.T) {
	const want = "console.ConsoleMessage writes data-state itself: leave it out of Dataset"
	page := thtml.Dataset{"state": "x"}
	for _, tc := range []struct {
		name    string
		message thtml.Node
	}{
		{"a line", console.ConsoleMessage[thtml.P]{Element: thtml.P{Dataset: page}, Error: false}},
		{"a block", console.ConsoleMessage[thtml.Div]{Element: thtml.Div{Dataset: page}, Error: false}},
	} {
		if got := panicOf(tc.message); got != want {
			t.Errorf("a ConsoleMessage on %s whose Dataset holds data-state=\"x\": Render panicked with %q, want %q", tc.name, got, want)
		}
	}
}
