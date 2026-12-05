package console_test

import (
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	"github.com/at-least/ciderui/go/lucide"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func viewer() console.ConsoleViewer {
	return console.ConsoleViewer{AriaLabel: "Cover", CloseAriaLabel: "Close", Src: "", Label: "", Children: nil}
}

func viewerOpener() g.Node {
	return h.Button(h.Class("cui-console-btn"), h.Type("button"), g.Attr("commandfor", console.ConsoleViewerID), g.Attr("command", "show-modal"), g.Text("View Cover"))
}

func TestViewerRendersTheExample(t *testing.T) {
	example.Check(t, g.Group{viewerOpener(), viewer()}, "console/console-viewer/examples/viewer.html", "")
}

func TestViewerRendersTheFilledExample(t *testing.T) {
	example.Check(t, g.Group{viewerOpener(), console.ConsoleViewer{
		AriaLabel: "Cover", CloseAriaLabel: "Close",
		Src:   "data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIxNjAwIiBoZWlnaHQ9IjkwMCI+PHJlY3Qgd2lkdGg9IjE2MDAiIGhlaWdodD0iOTAwIiBmaWxsPSIjOGU4ZTkzIi8+PC9zdmc+",
		Label: "Drawn 2 November",
		Children: h.Div(h.Class("flex gap-2"),
			h.Button(h.Class("cui-console-btn cui-console-btn-icon"), h.Data("shape", "capsule"), h.Type("button"), h.Aria("label", "Previous"), lucide.ChevronLeft),
			h.Button(h.Class("cui-console-btn cui-console-btn-icon"), h.Data("shape", "capsule"), h.Type("button"), h.Aria("label", "Next"), lucide.ChevronRight),
		),
	}}, "console/console-viewer/examples/filled.html", "")
}

func TestViewerPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleViewer)
		want   string
	}{
		{"no AriaLabel", func(v *console.ConsoleViewer) { v.AriaLabel = "" }, "console.ConsoleViewer needs an AriaLabel"},
		{"no CloseAriaLabel", func(v *console.ConsoleViewer) { v.CloseAriaLabel = "" }, "console.ConsoleViewer needs a CloseAriaLabel"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := viewer()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Viewer with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
