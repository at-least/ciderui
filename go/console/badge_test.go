package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func TestBadgeRendersTheExample(t *testing.T) {
	badges := g.Group{
		console.ConsoleBadge{Label: "Unhandled", Color: console.ConsoleColorNeutral},
		console.ConsoleBadge{Label: "Info", Color: console.ConsoleColorInfo},
		console.ConsoleBadge{Label: "Resolved", Color: console.ConsoleColorSuccess},
		console.ConsoleBadge{Label: "Warning", Color: console.ConsoleColorWarning},
		console.ConsoleBadge{Label: "Fatal", Color: console.ConsoleColorError},
	}
	example.Check(t, h.P(h.Class("flex flex-wrap gap-2"), badges), "../../components/console/console-badge/examples/badges.html")
}

func TestBadgePanicsWithoutALabel(t *testing.T) {
	if got, want := panicOf(console.ConsoleBadge{Label: "", Color: console.ConsoleColorInfo}), "console.ConsoleBadge needs a Label"; got != want {
		t.Errorf("a Badge with no Label: Render panicked with %q, want %q", got, want)
	}
}
