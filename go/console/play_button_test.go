package console_test

import (
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func playing(rest, ariaLabel string) string {
	html := strings.Replace(rest, `data-shape="capsule"`, `data-shape="capsule" data-state="playing"`, 1)
	if ariaLabel != "" {
		html = strings.Replace(html, `aria-label="Play"`, `aria-label="`+ariaLabel+`"`, 1)
	}
	return html
}

func TestPlayRendersTheExamples(t *testing.T) {
	for _, tc := range []struct {
		path, stopAriaLabel string
		rest                console.ConsolePlayButton
	}{
		{"console/console-play-button/examples/play.html", "Stop", console.ConsolePlayButton{AriaLabel: "Play", Words: nil}},
		{"console/console-play-button/examples/labelled.html", "", console.ConsolePlayButton{AriaLabel: "", Words: &console.ConsolePlayButtonWords{Paused: "Play This Line", Playing: "Stop"}}},
	} {
		example.Check(t, h.Div(h.Class("flex flex-wrap items-center gap-3"), tc.rest, g.Raw(playing(example.Render(tc.rest), tc.stopAriaLabel))), tc.path, "")
	}
}

func TestPlayPanics(t *testing.T) {
	example.Panics(t, func() console.ConsolePlayButton {
		return console.ConsolePlayButton{AriaLabel: "Play", Words: nil}
	}, []example.Break[console.ConsolePlayButton]{
		{Want: "console.ConsolePlayButton needs an AriaLabel without Words, and none with Words", Change: func(p *console.ConsolePlayButton) { p.AriaLabel = "" }},
		{Want: "console.ConsolePlayButton needs an AriaLabel without Words, and none with Words", Change: func(p *console.ConsolePlayButton) {
			p.Words = &console.ConsolePlayButtonWords{Paused: "Play This Line", Playing: "Stop"}
		}},
		{Want: "console.ConsolePlayButtonWords needs a Paused", Change: func(p *console.ConsolePlayButton) {
			p.AriaLabel, p.Words = "", &console.ConsolePlayButtonWords{Paused: "", Playing: "Stop"}
		}},
		{Want: "console.ConsolePlayButtonWords needs a Playing", Change: func(p *console.ConsolePlayButton) {
			p.AriaLabel, p.Words = "", &console.ConsolePlayButtonWords{Paused: "Play This Line", Playing: ""}
		}},
	})
}
