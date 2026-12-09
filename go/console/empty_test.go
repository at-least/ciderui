package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
)

func TestEmptyRendersTheExamples(t *testing.T) {
	example.Check(t, console.ConsoleEmpty{Size: console.ConsoleEmptySizeSmall, Title: "No Data", Detail: "Nothing was reported in this period."}, "../../components/console/console-empty/examples/small.html")

	example.Check(t, console.ConsoleEmpty{Size: console.ConsoleEmptySizeLarge, Title: "No Projects", Detail: "Create a project to get a DSN for your app."}, "../../components/console/console-empty/examples/large.html")
}

func TestEmptyWithNoDetailWritesNoDetailLine(t *testing.T) {
	want := `<div class="cui-console-empty" data-size="sm"><p class="cui-console-empty-title">No Data</p></div>`
	if got := example.Render(console.ConsoleEmpty{Size: console.ConsoleEmptySizeSmall, Title: "No Data", Detail: ""}); got != want {
		t.Errorf("an empty state with no Detail wrote a line for one:\n got: %s\nwant: %s", got, want)
	}
}

func TestEmptyPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleEmpty)
		want   string
	}{
		{"no Size", func(e *console.ConsoleEmpty) { e.Size = console.ConsoleEmptySize{} }, "console.ConsoleEmpty needs a Size: ConsoleEmptySizeSmall (a card) or ConsoleEmptySizeLarge (a whole page)"},
		{"no Title", func(e *console.ConsoleEmpty) { e.Title = "" }, "console.ConsoleEmpty needs a Title"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := console.ConsoleEmpty{Size: console.ConsoleEmptySizeSmall, Title: "x", Detail: ""}
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("an Empty with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
