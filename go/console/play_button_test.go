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
	for _, tc := range []struct {
		name   string
		change func(*console.ConsolePlayButton)
		want   string
	}{
		{"neither an AriaLabel nor Words", func(p *console.ConsolePlayButton) { p.AriaLabel = "" }, "console.ConsolePlayButton needs an AriaLabel without Words, and none with Words"},
		{"both an AriaLabel and Words", func(p *console.ConsolePlayButton) {
			p.Words = &console.ConsolePlayButtonWords{Paused: "Play This Line", Playing: "Stop"}
		}, "console.ConsolePlayButton needs an AriaLabel without Words, and none with Words"},
		{"Words with no Paused", func(p *console.ConsolePlayButton) {
			p.AriaLabel, p.Words = "", &console.ConsolePlayButtonWords{Paused: "", Playing: "Stop"}
		}, "console.ConsolePlayButtonWords needs a Paused"},
		{"Words with no Playing", func(p *console.ConsolePlayButton) {
			p.AriaLabel, p.Words = "", &console.ConsolePlayButtonWords{Paused: "Play This Line", Playing: ""}
		}, "console.ConsolePlayButtonWords needs a Playing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := console.ConsolePlayButton{AriaLabel: "Play", Words: nil}
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a PlayButton with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
