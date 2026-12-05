package console_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/console"
	"github.com/at-least/ciderui/go/internal/example"
	h "maragu.dev/gomponents/html"
)

func TestStripRendersTheExample(t *testing.T) {
	const path = "console/console-strip/examples/strip.html"
	shot := func(scene, num int, tip string, mark *console.ConsoleStripItemMark) console.ConsoleStripItem {
		alt := fmt.Sprintf("Shot %d.%d", scene, num)
		return console.ConsoleStripItem{Href: fmt.Sprintf("#shot-%d-%d", scene, num), Src: exampleSrc(path, alt), Alt: alt, Crop: console.ConsoleStripItemCropCenter, Label: fmt.Sprintf("S%02d-%02d", scene, num), Detail: "", Unused: false, Tip: tip, Mark: mark}
	}
	const line = "Once upon a time, a miller had three sons."
	waiting := &console.ConsoleStripItemMark{State: console.ConsoleStripMarkWaiting, AriaLabel: "Waiting for you"}
	redraw := &console.ConsoleStripItemMark{State: console.ConsoleStripMarkWorking, AriaLabel: "To redraw"}
	fixed := &console.ConsoleStripItemMark{State: console.ConsoleStripMarkWorking, AriaLabel: "Being fixed"}
	strip := h.Div(h.Class("cui-console-page"),
		console.ConsoleStrip{AriaLabel: "Shots", Current: "#shot-2-2", Groups: []console.ConsoleStripGroup{
			{Title: "Scene 1", Items: []console.ConsoleStripItem{shot(1, 1, line, nil), shot(1, 2, "", nil), shot(1, 3, "", waiting)}},
			{Title: "Scene 2", Items: []console.ConsoleStripItem{shot(2, 1, "", nil), shot(2, 2, "", redraw), shot(2, 3, "", nil), shot(2, 4, "", waiting)}},
			{Title: "Scene 3", Items: []console.ConsoleStripItem{shot(3, 1, "", nil), shot(3, 2, "", fixed), shot(3, 3, "", nil)}},
		}},
	)
	example.Check(t, strip, path, "")
}

func TestStripRendersTheAssetsExample(t *testing.T) {
	const path = "console/console-strip/examples/assets.html"
	center := console.ConsoleStripItemCropCenter
	leading := console.ConsoleStripItemCropLeading
	strip := h.Div(h.Class("cui-console-page"),
		console.ConsoleStrip{AriaLabel: "Assets", Current: "#ann", Groups: []console.ConsoleStripGroup{
			{Title: "Characters", Items: []console.ConsoleStripItem{
				{Href: "#ann", Src: exampleSrc(path, "Ann’s sheet"), Alt: "Ann’s sheet", Crop: leading, Label: "Ann", Detail: "3 shots", Unused: false, Tip: "", Mark: nil},
				{Href: "#ben", Src: exampleSrc(path, "Ben’s sheet"), Alt: "Ben’s sheet", Crop: leading, Label: "Ben", Detail: "Not used", Unused: true, Tip: "", Mark: nil},
			}},
			{Title: "Props", Items: []console.ConsoleStripItem{
				{Href: "#lamp", Src: exampleSrc(path, "The lamp"), Alt: "The lamp", Crop: center, Label: "Lamp", Detail: "1 shot", Unused: false, Tip: "", Mark: nil},
			}},
			{Title: "Places", Items: []console.ConsoleStripItem{
				{Href: "#field", Src: exampleSrc(path, "The field"), Alt: "The field", Crop: center, Label: "Field", Detail: "5 shots", Unused: false, Tip: "", Mark: nil},
			}},
		}},
	)
	example.Check(t, strip, path, "")
}

func TestStripRendersTheUndrawnExample(t *testing.T) {
	const path = "console/console-strip/examples/undrawn.html"
	drawn := console.ConsoleStripItem{Href: "#shot-4-2", Src: exampleSrc(path, "Shot 4.2"), Alt: "Shot 4.2", Crop: console.ConsoleStripItemCropCenter, Label: "S04-02", Detail: "", Unused: false, Tip: "", Mark: nil}
	strip := h.Div(h.Class("cui-console-page"),
		console.ConsoleStrip{AriaLabel: "Shots", Groups: []console.ConsoleStripGroup{
			{Title: "Scene 4", Items: []console.ConsoleStripItem{
				{Href: "#shot-4-1", Src: "", Alt: "", Crop: console.ConsoleStripItemCropCenter, Label: "S04-01", Detail: "", Unused: false, Tip: "", Mark: nil},
				drawn,
			}},
		}, Current: ""},
	)
	example.Check(t, strip, path, "")
}

func TestStripRendersTheUntitledExample(t *testing.T) {
	const path = "console/console-strip/examples/untitled.html"
	strip := h.Div(h.Class("cui-console-page"),
		console.ConsoleStrip{AriaLabel: "Shots", Groups: []console.ConsoleStripGroup{
			{Title: "", Items: []console.ConsoleStripItem{
				{Href: "#shot-1-1", Src: exampleSrc(path, "Shot 1.1"), Alt: "Shot 1.1", Crop: console.ConsoleStripItemCropCenter, Label: "S01-01", Detail: "", Unused: false, Tip: "", Mark: nil},
			}},
		}, Current: ""},
	)
	example.Check(t, strip, path, "")
}

func stripShot(href string) console.ConsoleStripItem {
	return console.ConsoleStripItem{Href: href, Src: "/a.png", Alt: "Shot 1", Crop: console.ConsoleStripItemCropCenter, Label: "", Detail: "", Unused: false, Tip: "", Mark: nil}
}

func validStrip() console.ConsoleStrip {
	return console.ConsoleStrip{AriaLabel: "Shots", Groups: []console.ConsoleStripGroup{{Title: "Scene 1", Items: []console.ConsoleStripItem{stripShot("#a")}}}, Current: ""}
}

func TestStripPanics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*console.ConsoleStrip)
		want   string
	}{
		{"no AriaLabel", func(s *console.ConsoleStrip) { s.AriaLabel = "" }, "console.ConsoleStrip needs an AriaLabel"},
		{"no Groups", func(s *console.ConsoleStrip) { s.Groups = nil }, "console.ConsoleStrip needs Groups"},
		{"Groups[1] with no Items", func(s *console.ConsoleStrip) {
			s.Groups = append(s.Groups, console.ConsoleStripGroup{Title: "Scene 2", Items: nil})
		}, "console.ConsoleStrip.Groups[1] needs Items"},
		{"a Current naming no item", func(s *console.ConsoleStrip) { s.Current = "#b" }, `console.ConsoleStrip.Current "#b" matches no item's Href`},
		{"two items of one Href", func(s *console.ConsoleStrip) {
			s.Groups = append(s.Groups, console.ConsoleStripGroup{Title: "Scene 2", Items: []console.ConsoleStripItem{stripShot("#a")}})
		}, `console.ConsoleStrip has two items "#a": each needs an Href of its own`},
		{"Groups[1].Items[1] with no Href", func(s *console.ConsoleStrip) {
			s.Groups = append(s.Groups, console.ConsoleStripGroup{Title: "Scene 2", Items: []console.ConsoleStripItem{stripShot("#b"), stripShot("")}})
		}, "console.ConsoleStrip.Groups[1].Items[1] needs an Href"},
		{"Groups[0].Items[0] with a Detail and no Label", func(s *console.ConsoleStrip) { s.Groups[0].Items[0].Detail = "3 shots" }, "console.ConsoleStrip.Groups[0].Items[0] needs a Label with a Detail"},
		{"Groups[0].Items[0].Mark with no AriaLabel", func(s *console.ConsoleStrip) {
			s.Groups[0].Items[0].Mark = &console.ConsoleStripItemMark{State: console.ConsoleStripMarkWaiting, AriaLabel: ""}
		}, "console.ConsoleStrip.Groups[0].Items[0].Mark needs an AriaLabel"},
		{"Groups[0].Items[0].Mark with no State", func(s *console.ConsoleStrip) {
			s.Groups[0].Items[0].Mark = &console.ConsoleStripItemMark{State: console.ConsoleStripMark{}, AriaLabel: "Waiting for you"}
		}, "console.ConsoleStrip.Groups[0].Items[0].Mark needs a State: ConsoleStripMarkWaiting or ConsoleStripMarkWorking"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := validStrip()
			tc.change(&shown)
			if got := panicOf(shown); got != tc.want {
				t.Errorf("a Strip with %s: Render panicked with %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestStripItemWritesNoLabelItHasNone(t *testing.T) {
	want := `<a class="cui-console-strip-item" href="#a"><img src="/a.png" alt="Shot 1" loading="lazy"></a>`
	if got := example.Render(validStrip()); !strings.Contains(got, want) {
		t.Errorf("an item with no Label, Detail, Tip or Mark wrote more than its picture:\n got: %s\nwant: %s", got, want)
	}
}
