package glyph_test

import (
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/at-least/ciderui/go/internal/glyph"
	"github.com/newlix/thtml"
)

func render(t *testing.T, icon thtml.SVG) string {
	t.Helper()
	var out strings.Builder
	if err := icon.Render(&out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestNoneIsAnIconWithNothingToDraw(t *testing.T) {
	if !glyph.None(thtml.SVG{}) {
		t.Error("None(SVG{}) = false, want true: a field left out")
	}
	if glyph.None(glyph.Menu) {
		t.Error("None(Menu) = true, want false")
	}
}

func TestClassWritesTheKitsClassBeforeThePagesAndLeavesTheIconAlone(t *testing.T) {
	page := glyph.Menu
	page.Class = []thtml.Class{"page"}
	got := glyph.Class(page, "cui-console-menu-icon")
	if want := []thtml.Class{"cui-console-menu-icon", "page"}; !slices.Equal(got.Class, want) {
		t.Errorf("Class = %q, want %q", got.Class, want)
	}
	if want := []thtml.Class{"page"}; !slices.Equal(page.Class, want) {
		t.Errorf("Class changed the page's icon's classes to %q", page.Class)
	}
	if glyph.Menu.Class != nil {
		t.Errorf("Class changed glyph.Menu's classes to %q", glyph.Menu.Class)
	}
}

func TestBuiltInIconsRenderTheirOwnBoxesAndShapes(t *testing.T) {
	for _, tc := range []struct {
		name string
		icon thtml.SVG
		want string
	}{
		{"Menu", glyph.Menu, `<svg viewBox="0 0 18 18" width="18" height="18" aria-hidden="true"><path d="M2 5H16" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"></path><path d="M2 12H16" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linecap="round"></path></svg>`},
		{"Disclosure", glyph.Disclosure, `<svg viewBox="0 0 17 8.85" width="17" height="17" aria-hidden="true"><path d="M15 1.13 8.5 7.72 2 1.13" fill="none" stroke="currentColor" stroke-width="2.25" stroke-linecap="round" stroke-linejoin="round"></path></svg>`},
		{"Alert", glyph.Alert, `<svg viewBox="0 0 1171 995" width="1.171em" height="0.995em" aria-hidden="true"><circle cx="585" cy="497.5" r="456.25" fill="none" stroke="currentColor" stroke-width="82.5"></circle><path d="M584 280V550" fill="none" stroke="currentColor" stroke-width="70" stroke-linecap="round"></path><circle cx="585" cy="692.5" r="50" fill="currentColor"></circle></svg>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := render(t, tc.icon); got != tc.want {
				t.Errorf("%s rendered\n%s\nwant\n%s", tc.name, got, tc.want)
			}
		})
	}
}

// globalnav.css turns Menu's two lines into the close button's X, each
// about its own middle, onto one point: a move of a line must move those transforms too
func TestGlobalnavCSSTurnsMenusLinesIntoAnX(t *testing.T) {
	stylesheet, err := os.ReadFile("../../../components/site/globalnav/globalnav.css")
	if err != nil {
		t.Fatal(err)
	}
	lines := regexp.MustCompile(`M(\d+) (\d+)H(\d+)`).FindAllStringSubmatch(render(t, glyph.Menu), -1)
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
