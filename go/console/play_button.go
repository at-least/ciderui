package console

import (
	"io"

	"github.com/at-least/ciderui/go/internal/attr"
	"github.com/at-least/ciderui/go/internal/need"
	"github.com/at-least/ciderui/go/lucide"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

// ConsolePlayButton is a button that plays one audio clip and stops it, written
// at rest: paused. It holds both glyphs and both words; the page's script
// sets data-state="playing" (and an icon-only one's aria-label) and, while
// playing, --cui-console-play-button-progress (0% to 100%), the ring round the glyph.
// An icon-only one is large, a labelled one small.
type ConsolePlayButton struct {
	// AriaLabel is an icon-only button's name at rest, what pressing it does
	// ("Play"); "" with Words, whose words name it.
	AriaLabel string
	// Words is the words after the glyph; nil for a round button of the
	// glyph alone.
	Words *ConsolePlayButtonWords
}

// ConsolePlayButtonWords are a play button's words, one pair for one button.
type ConsolePlayButtonWords struct {
	// Paused is the words while paused.
	Paused string
	// Playing is the words while playing.
	Playing string
}

func (p ConsolePlayButton) Render(w io.Writer) error {
	labelled := p.Words != nil
	if labelled == (p.AriaLabel != "") {
		panic("console.ConsolePlayButton needs an AriaLabel without Words, and none with Words")
	}
	root, size, words := "cui-console-btn cui-console-btn-icon cui-console-play-button", ConsoleBtnSizeLarge, g.Node(nil)
	if p.Words != nil {
		need.Field("console.ConsolePlayButtonWords", "a Paused", p.Words.Paused)
		need.Field("console.ConsolePlayButtonWords", "a Playing", p.Words.Playing)
		root, size, words = "cui-console-btn cui-console-play-button", ConsoleBtnSizeSmall, g.Group{
			h.Span(h.Class("cui-console-play-button-paused"), g.Text(p.Words.Paused)),
			h.Span(h.Class("cui-console-play-button-playing"), g.Text(p.Words.Playing)),
		}
	}
	return h.Button(h.Class(root),
		h.Data("size", size.value), h.Data("shape", "capsule"),
		h.Type("button"), attr.Optional("aria-label", p.AriaLabel),
		h.Span(h.Class("cui-console-play-button-glyph"), lucide.Play.Class("cui-console-play-button-paused"), lucide.Square.Class("cui-console-play-button-playing")),
		words,
	).Render(w)
}
