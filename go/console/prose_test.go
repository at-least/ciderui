package console_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	markup "github.com/at-least/ciderui/internal/example"
	"github.com/newlix/thtml"
)

// the prose is markdown's HTML, which a page gives as it came: the examples' own, inside the part's block
func TestProseRendersTheExamples(t *testing.T) {
	const open, close = `<div class="cui-console-page max-w-xl"><div class="cui-console-prose">`, `</div></div>`
	for _, name := range []string{"prose", "code"} {
		path := "console/console-prose/examples/" + name + ".html"
		trimmed := markup.Trimmed(readRaw(t, path))
		inner, ok := strings.CutPrefix(trimmed, open)
		inner, closed := strings.CutSuffix(inner, close)
		if !ok || !closed {
			t.Fatalf("%s is\n%s\nwant markdown's HTML between %s and %s", path, trimmed, open, close)
		}
		prose := console.ConsoleProse{Children: []thtml.Flow{thtml.Raw(inner)}} //thtml:raw markdown's HTML, as a page gives it
		example.Check(t, div("cui-console-page max-w-xl", prose), "../../components/"+path)
	}
}
