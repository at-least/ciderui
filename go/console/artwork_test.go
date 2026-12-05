package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	h "maragu.dev/gomponents/html"
)

func artwork() console.ConsoleArtwork {
	return console.ConsoleArtwork{Src: exampleSrc("console/console-artwork/examples/artwork.html", "The feast"), Label: "The feast"}
}

func TestArtworkRendersTheExample(t *testing.T) {
	example.Check(t, h.Div(h.Class("grid w-80 grid-cols-3 gap-2"),
		artwork(),
		console.ConsoleArtwork{Src: "", Label: "The Little Red Hen"},
	), "console/console-artwork/examples/artwork.html", "")
}

func TestArtworkPanicsWithoutALabel(t *testing.T) {
	shown := artwork()
	shown.Label = ""
	if got, want := panicOf(shown), "console.ConsoleArtwork needs a Label"; got != want {
		t.Errorf("an Artwork with no Label: Render panicked with %q, want %q", got, want)
	}
}
