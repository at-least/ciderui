package glyph_test

import (
	"errors"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/internal/glyph"
)

func TestAZeroIconRendersNothing(t *testing.T) {
	var out strings.Builder
	if err := (glyph.Icon{}).Render(&out); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "" {
		t.Errorf("Icon{}.Render wrote %q, want nothing", got)
	}
}

func TestAZeroIconWithAClassRendersNothing(t *testing.T) {
	var out strings.Builder
	if err := (glyph.Icon{}).Class("cui-console-menu-icon").Render(&out); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "" {
		t.Errorf("Icon{}.Class(%q).Render wrote %q, want nothing", "cui-console-menu-icon", got)
	}
}

func TestLucideRendersOneEmInlineSVGWithPaint(t *testing.T) {
	icon := glyph.Lucide("0 0 24 24", `fill="none" stroke="currentColor"`, `<path d="M0 0"/>`)
	var out strings.Builder
	if err := icon.Render(&out); err != nil {
		t.Fatal(err)
	}
	want := `<svg aria-hidden="true" width="1em" height="1em" viewBox="0 0 24 24" fill="none" stroke="currentColor"><path d="M0 0"/></svg>`
	if got := out.String(); got != want {
		t.Errorf("Lucide icon rendered %q, want %q", got, want)
	}
}

func TestClassEscapesTheClassItAdds(t *testing.T) {
	var out strings.Builder
	if err := glyph.Menu.Class(`a"b<c&d`).Render(&out); err != nil {
		t.Fatal(err)
	}
	want := `<svg class="a&#34;b&lt;c&amp;d" aria-hidden="true" width="18" height="18" viewBox="0 0 18 18"><path d="M2 5H16" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/><path d="M2 12H16" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/></svg>`
	if got := out.String(); got != want {
		t.Errorf("Menu.Class(%q) rendered\n%s\nwant\n%s", `a"b<c&d`, got, want)
	}
}

func TestBuiltInIconsRenderTheirOwnBoxesAndShapes(t *testing.T) {
	for _, tc := range []struct {
		name string
		icon glyph.Icon
		want string
	}{
		{"Menu", glyph.Menu, `<svg aria-hidden="true" width="18" height="18" viewBox="0 0 18 18"><path d="M2 5H16" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/><path d="M2 12H16" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"/></svg>`},
		{"Disclosure", glyph.Disclosure, `<svg aria-hidden="true" width="17" height="17" viewBox="0 0 17 8.85"><path d="M15 1.13 8.5 7.72 2 1.13" fill="none" stroke="currentColor" stroke-width="2.25" stroke-linecap="round" stroke-linejoin="round"/></svg>`},
		{"Alert", glyph.Alert, `<svg aria-hidden="true" width="1.171em" height="0.995em" viewBox="0 0 1171 995"><circle cx="585" cy="497.5" r="456.25" fill="none" stroke="currentColor" stroke-width="82.5"/><path d="M584 280V550" fill="none" stroke="currentColor" stroke-width="70" stroke-linecap="round"/><circle cx="585" cy="692.5" r="50" fill="currentColor"/></svg>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			if err := tc.icon.Render(&out); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); got != tc.want {
				t.Errorf("%s rendered\n%s\nwant\n%s", tc.name, got, tc.want)
			}
		})
	}
}

var errDiskFull = errors.New("disk full")

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errDiskFull }

func TestARenderReturnsTheWritersError(t *testing.T) {
	if err := glyph.Menu.Render(failingWriter{}); !errors.Is(err, errDiskFull) {
		t.Errorf("Menu.Render to a failing writer returned %v, want %v", err, errDiskFull)
	}
}

func TestAClassReturnsTheWritersError(t *testing.T) {
	if err := glyph.Menu.Class("cui-console-menu-icon").Render(failingWriter{}); !errors.Is(err, errDiskFull) {
		t.Errorf("Menu.Class(cui-console-menu-icon).Render to a failing writer returned %v, want %v", err, errDiskFull)
	}
}

// globalnav.css turns Menu's two lines into the close button's X, each
// about its own middle, onto one point: a move of a line must move those transforms too
func TestGlobalnavCSSTurnsMenusLinesIntoAnX(t *testing.T) {
	stylesheet, err := os.ReadFile("../../../components/site/globalnav/globalnav.css")
	if err != nil {
		t.Fatal(err)
	}
	var menu strings.Builder
	if err := glyph.Menu.Render(&menu); err != nil {
		t.Fatal(err)
	}
	lines := regexp.MustCompile(`M(\d+) (\d+)H(\d+)`).FindAllStringSubmatch(menu.String(), -1)
	turns := regexp.MustCompile(`transform-origin: (\d+)px (\d+)px;\s+transform: translate\((-?[\d.]+)px, (-?[\d.]+)px\) rotate`).FindAllStringSubmatch(string(stylesheet), -1)
	if len(lines) != 2 || len(turns) != 2 {
		t.Fatalf("got %d lines in Menu and %d transforms in globalnav.css, want 2 of each", len(lines), len(turns))
	}
	parseNum := func(raw string) float64 {
		val, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			t.Fatal(err)
		}
		return val
	}
	var crossings [2][2]float64
	for i := range lines {
		middle := (parseNum(lines[i][1]) + parseNum(lines[i][3])) / 2
		lineY := parseNum(lines[i][2])
		if parseNum(turns[i][1]) != middle || parseNum(turns[i][2]) != lineY {
			t.Errorf("globalnav.css gives Menu's line %d a transform-origin of %s %s px, want the line's own middle %v %v px", i+1, turns[i][1], turns[i][2], middle, lineY)
		}
		crossings[i] = [2]float64{middle + parseNum(turns[i][3]), lineY + parseNum(turns[i][4])}
	}
	if crossings[0] != crossings[1] {
		t.Errorf("X lines cross at %v and %v, want one shared point", crossings[0], crossings[1])
	}
}
