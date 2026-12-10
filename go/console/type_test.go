package console_test

import (
	"regexp"
	"slices"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/newlix/thtml"
)

var ladder = []thtml.Class{
	console.ConsoleTypeH1Plus, console.ConsoleTypeH1PlusEmph, console.ConsoleTypeH1, console.ConsoleTypeH1Emph,
	console.ConsoleTypeH2, console.ConsoleTypeH3, console.ConsoleTypeH3Emph, console.ConsoleTypeH4, console.ConsoleTypeH4Emph,
	console.ConsoleTypeH5, console.ConsoleTypeH5Emph, console.ConsoleTypeH6, console.ConsoleTypeH6Emph,
	console.ConsoleTypeBody, console.ConsoleTypeBodyEmph, console.ConsoleTypeSmall, console.ConsoleTypeSmallEmph,
	console.ConsoleTypeXs, console.ConsoleTypeXsEmph, console.ConsoleTypeMono,
}

// the ladder is whole (decision 38): a rung the stylesheet adds or drops fails here until type.go follows
func TestTypeConstantsAreTheStylesheetsLadder(t *testing.T) {
	var rungs []thtml.Class
	for _, match := range regexp.MustCompile(`(?m)^@utility (cui-[a-z0-9-]+)`).FindAllStringSubmatch(readRaw(t, "console/console-page/console-page.css"), -1) {
		rungs = append(rungs, thtml.Class(match[1]))
	}
	if !slices.Equal(ladder, rungs) {
		t.Errorf("type.go's constants are\n%v\nwant the stylesheet's rungs\n%v", ladder, rungs)
	}
}

func TestTypeRendersTheExample(t *testing.T) {
	lines := make([]thtml.Flow, len(ladder))
	for i, rung := range ladder {
		lines[i] = thtml.P{Class: []thtml.Class{rung}, Children: []thtml.Phrasing{thtml.Text(string(rung)[len("cui-console-"):])}}
	}
	example.Check(t, div("cui-console-page", lines...), "../../components/console/console-page/examples/type.html")
}
