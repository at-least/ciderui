package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

func TestCodeRendersTheExample(t *testing.T) {
	code := func(words string, class string) console.ConsoleCode {
		return console.ConsoleCode{Element: thtml.Code{Class: classes(class), Children: []thtml.Phrasing{thtml.Text(words)}}}
	}
	lines := div("cui-console-page grid gap-3",
		thtml.P{Children: []thtml.Phrasing{thtml.Text("Type "), code("shop", ""), thtml.Text(" to confirm.")}},
		thtml.P{Children: []thtml.Phrasing{code("cc_pub_7f3a9e2b41d0c8e6", "break-all")}},
	)
	example.Check(t, lines, "../../components/console/console-code/examples/code.html")
}
