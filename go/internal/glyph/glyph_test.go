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

func TestZeroIconRendersNothing(t *testing.T) {
	var plainOut strings.Builder
	if err := (glyph.Icon{}).Render(&plainOut); err != nil {
		t.Fatal(err)
	}
	if got := plainOut.String(); got != "" {
		t.Errorf("zero Icon.Render wrote %q, want empty string", got)
	}

	var classedOut strings.Builder
	if err := (glyph.Icon{}).Class("cui-console-menu-icon").Render(&classedOut); err != nil {
		t.Fatal(err)
	}
	if got := classedOut.String(); got != "" {
		t.Errorf("zero Icon.Class.Render wrote %q, want empty string", got)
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

func TestClassAddsEscapedClassAttributeToSVG(t *testing.T) {
	var out strings.Builder
	if err := glyph.Menu.Class(`a"b<c&d`).Render(&out); err != nil {
		t.Fatal(err)
	}
	wantPrefix := `<svg class="a&#34;b&lt;c&amp;d" aria-hidden="true" `
	if got := out.String(); !strings.HasPrefix(got, wantPrefix) {
		t.Errorf("icon with class starts %q, want prefix %q", got, wantPrefix)
	}
}

func TestBuiltInIconsRenderWithTheirFixedBoxes(t *testing.T) {
	cases := []struct {
		name       string
		icon       glyph.Icon
		wantPrefix string
	}{
		{
			name:       "Menu",
			icon:       glyph.Menu,
			wantPrefix: `<svg aria-hidden="true" width="18" height="18" viewBox="0 0 18 18"><`,
		},
		{
			name:       "Disclosure",
			icon:       glyph.Disclosure,
			wantPrefix: `<svg aria-hidden="true" width="17" height="17" viewBox="0 0 17 8.85"><`,
		},
		{
			name:       "Alert",
			icon:       glyph.Alert,
			wantPrefix: `<svg aria-hidden="true" width="1.171em" height="0.995em" viewBox="0 0 1171 995"><`,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var out strings.Builder
			if err := testCase.icon.Render(&out); err != nil {
				t.Fatal(err)
			}
			got := out.String()
			if !strings.HasPrefix(got, testCase.wantPrefix) {
				t.Errorf("%s icon starts %q, want prefix %q", testCase.name, got, testCase.wantPrefix)
			}
			if !strings.HasSuffix(got, "</svg>") {
				t.Errorf("%s icon ends %q, want closing </svg>", testCase.name, got)
			}
		})
	}
}

var errDiskFull = errors.New("disk full")

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errDiskFull }

func TestRenderPropagatesWriterError(t *testing.T) {
	if err := glyph.Menu.Render(failingWriter{}); !errors.Is(err, errDiskFull) {
		t.Errorf("Render to failing writer returned %v, want %v", err, errDiskFull)
	}
}

// @invariant: globalnav.css turns Menu's two lines into the close button's X, each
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
			t.Errorf("line %d transform-origin is %s %s, want line middle %v %v", i, turns[i][1], turns[i][2], middle, lineY)
		}
		crossings[i] = [2]float64{middle + parseNum(turns[i][3]), lineY + parseNum(turns[i][4])}
	}
	if crossings[0] != crossings[1] {
		t.Errorf("X lines cross at %v and %v, want one shared point", crossings[0], crossings[1])
	}
}
