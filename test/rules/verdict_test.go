package rules

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"testing"

	"github.com/at-least/ciderui/internal/harness"
)

// rule 9's exception, read in its part's test: a site's text field draws its
// edge in the ring's place
var noRing = []string{"cui-field-input"}

// rule 9's moved rings: a control at an edge that clips draws the ring inside itself, its own width in
var ringInside = []string{".cui-console-sidebar-footer .cui-console-btn"}

// a keyboard stop of an example and its outline, focused
type tabStop struct {
	Own     []string `json:"own"`
	Inside  string   `json:"inside"`
	focused map[string]string
}

// focusVerdict judges a stop's focused outline against apple.com's ring: the properties off (none for a part
// noRing lets off), and the exceptions of noRing and ringInside the stop used
func focusVerdict(stop tabStop, ring map[string]string) (off, used []string) {
	want := ring
	if stop.Inside != "" {
		want = maps.Clone(ring)
		want["outline-offset"] = "-" + ring["outline-width"]
		used = append(used, stop.Inside)
	}
	for _, prop := range harness.Outline {
		if stop.focused[prop] != want[prop] {
			off = append(off, prop+" "+stop.focused[prop])
		}
	}
	var exempt []string
	for _, c := range noRing {
		if slices.Contains(stop.Own, c) {
			exempt = append(exempt, c)
		}
	}
	if len(exempt) == 0 {
		return off, used
	}
	// an exception is used only where its stop draws other than the ring
	if len(off) > 0 {
		used = append(used, exempt...)
	}
	return nil, used
}

// idleExceptions gives the exceptions of noRing and ringInside no stop used, in their order
func idleExceptions(used map[string]bool) []string {
	var idle []string
	for _, c := range slices.Concat(noRing, ringInside) {
		if !used[c] {
			idle = append(idle, c)
		}
	}
	return idle
}

// WCAG 2's contrast ratio of two opaque sRGB colors, each channel 0 to 255
func contrast(a, b [3]float64) float64 {
	luminance := func(color [3]float64) float64 {
		sum := 0.0
		for i, weight := range [3]float64{0.2126, 0.7152, 0.0722} {
			channel := color[i] / 255
			if channel <= 0.04045 {
				channel /= 12.92
			} else {
				channel = math.Pow((channel+0.055)/1.055, 2.4)
			}
			sum += channel * weight
		}
		return sum
	}
	lighter, darker := luminance(a), luminance(b)
	if darker > lighter {
		lighter, darker = darker, lighter
	}
	return (lighter + 0.05) / (darker + 0.05)
}

func TestContrastIsTheLighterColorsLuminanceOverTheDarkers(t *testing.T) {
	white, black, gray := [3]float64{255, 255, 255}, [3]float64{0, 0, 0}, [3]float64{118, 118, 118}
	for _, tc := range []struct {
		a, b [3]float64
		want float64
	}{
		{a: white, b: black, want: 21},
		{a: black, b: white, want: 21},
		{a: gray, b: gray, want: 1},
		{a: gray, b: white, want: 4.54},
		{a: [3]float64{255, 0, 0}, b: white, want: 4},
		{a: [3]float64{0, 0, 255}, b: white, want: 8.59},
	} {
		if got := contrast(tc.a, tc.b); math.Abs(got-tc.want) > 0.005 {
			t.Errorf("contrast(%v, %v) = %.3f, want %.2f", tc.a, tc.b, got, tc.want)
		}
	}
}

type painted struct {
	Ground  [3]float64 `json:"ground"`
	Outline [3]float64 `json:"outline"`
	Fill    [3]float64 `json:"fill"`
}

// WCAG 2.2's 1.4.11 asks 3:1 of what shows a control's state against what is beside it
const focusContrast = 3

// the ring on a tinted banner on a dark card is under 3:1 (2.74:1 on the warning's tint, 2.94:1 on
// the success's): the accent is one color in both schemes, and no fitting of it is decided. Each
// entry fails once its ring stands 3:1, so the list holds only what is short.
var shortOnADarkCardsBanner = []string{
	"banner.html on card dark: a.cui-console-link",
	"banner.html on card dark: a.cui-console-btn[data-size=sm]",
	"colors.html on card dark: a.cui-console-link",
}

// a focused stop's outline as read and painted
type outlineRead struct {
	// example is the example and its surface, "<file> on <surface>"
	example string
	width   int
	stop    string
	style   string
	lineW   string
	// painted is read only for an outline of some width
	painted painted
}

// outlineVerdict judges one focused outline: its failures, and the stop as shortOnADarkCardsBanner names it
// where that list lets its contrast off
// drawsALine says whether the outline has a style and a width, the outline a stop must draw
func (r outlineRead) drawsALine() bool {
	return r.style != "none" && r.lineW != "0px"
}

func outlineVerdict(r outlineRead, letOff []string) (failures []string, letOffAs string) {
	where := fmt.Sprintf("%s at %dpx", r.example, r.width)
	if !r.drawsALine() {
		return []string{fmt.Sprintf("%s: %s focused draws outline %s %s, want a line of some width", where, r.stop, r.style, r.lineW)}, ""
	}
	p := r.painted
	ratio := contrast(p.Outline, p.Ground)
	if known := r.example + ": " + r.stop; ratio < focusContrast && slices.Contains(letOff, known) {
		letOffAs = known
	} else if ratio < focusContrast {
		failures = append(failures, fmt.Sprintf("%s: %s focused draws its outline rgb%v on rgb%v, %.2f:1, want at least %d:1", where, r.stop, p.Outline, p.Ground, ratio, focusContrast))
	}
	if p.Outline == p.Fill {
		failures = append(failures, fmt.Sprintf("%s: %s focused draws its outline in its own fill, rgb%v, want another color", where, r.stop, p.Fill))
	}
	return failures, letOffAs
}

func TestAStopsFocusIsOffWhereItIsNotTheRingAndAPartLetOffUsesItsExceptionOnlyWhereItDrawsAnother(t *testing.T) {
	ring := map[string]string{"outline-style": "solid", "outline-color": "rgb(0, 113, 227)", "outline-width": "2px", "outline-offset": "1px"}
	with := func(prop, value string) map[string]string {
		changed := maps.Clone(ring)
		changed[prop] = value
		return changed
	}
	for _, tc := range []struct {
		name     string
		stop     tabStop
		wantOff  []string
		wantUsed []string
	}{
		{name: "the ring", stop: tabStop{Own: []string{"cui-btn"}, Inside: "", focused: ring}, wantOff: nil, wantUsed: nil},
		{name: "no ring", stop: tabStop{Own: []string{"cui-btn"}, Inside: "", focused: with("outline-style", "none")}, wantOff: []string{"outline-style none"}, wantUsed: nil},
		{name: "drawn inside, its own width in", stop: tabStop{Own: nil, Inside: ringInside[0], focused: with("outline-offset", "-2px")}, wantOff: nil, wantUsed: []string{ringInside[0]}},
		{name: "drawn inside where it should not be", stop: tabStop{Own: nil, Inside: "", focused: with("outline-offset", "-2px")}, wantOff: []string{"outline-offset -2px"}, wantUsed: nil},
		{name: "a part let off drawing another", stop: tabStop{Own: []string{noRing[0]}, Inside: "", focused: with("outline-style", "none")}, wantOff: nil, wantUsed: []string{noRing[0]}},
		{name: "a part let off drawing the ring", stop: tabStop{Own: []string{noRing[0]}, Inside: "", focused: ring}, wantOff: nil, wantUsed: nil},
	} {
		off, used := focusVerdict(tc.stop, ring)
		if !slices.Equal(off, tc.wantOff) || !slices.Equal(used, tc.wantUsed) {
			t.Errorf("%s: focusVerdict(%v, ring) = (%q, %q), want (%q, %q)", tc.name, tc.stop, off, used, tc.wantOff, tc.wantUsed)
		}
	}
}

func TestAnExceptionNoStopUsedIsIdle(t *testing.T) {
	if got := idleExceptions(map[string]bool{noRing[0]: true}); !slices.Equal(got, ringInside) {
		t.Errorf("idleExceptions(%s used) = %q, want %q", noRing[0], got, ringInside)
	}
	if got := idleExceptions(map[string]bool{noRing[0]: true, ringInside[0]: true}); len(got) != 0 {
		t.Errorf("idleExceptions(every one used) = %q, want none", got)
	}
}

func TestAFocusedOutlineFailsWithNoLineUnderThreeToOneOrInItsOwnFillUnlessItsStopIsLetOff(t *testing.T) {
	white, black, accent := [3]float64{255, 255, 255}, [3]float64{0, 0, 0}, [3]float64{0, 113, 227}
	tint := [3]float64{60, 50, 20}
	letOff := []string{"banner.html on card dark: a.cui-console-link"}
	read := func(example, stop, style, lineW string, p painted) outlineRead {
		return outlineRead{example: example, width: 1200, stop: stop, style: style, lineW: lineW, painted: p}
	}
	for _, tc := range []struct {
		name       string
		read       outlineRead
		wantFails  int
		wantLetOff string
	}{
		{name: "a line that stands", read: read("a.html on page", "a.cui-console-link", "solid", "2px", painted{Ground: white, Outline: accent, Fill: white}), wantFails: 0, wantLetOff: ""},
		{name: "no style", read: read("a.html on page", "a.cui-console-link", "none", "2px", painted{Ground: white, Outline: white, Fill: white}), wantFails: 1, wantLetOff: ""},
		{name: "no width", read: read("a.html on page", "a.cui-console-link", "solid", "0px", painted{Ground: white, Outline: white, Fill: white}), wantFails: 1, wantLetOff: ""},
		{name: "under 3:1", read: read("a.html on card dark", "a.cui-console-link", "solid", "2px", painted{Ground: tint, Outline: accent, Fill: black}), wantFails: 1, wantLetOff: ""},
		{name: "under 3:1, let off", read: read("banner.html on card dark", "a.cui-console-link", "solid", "2px", painted{Ground: tint, Outline: accent, Fill: black}), wantFails: 0, wantLetOff: letOff[0]},
		{name: "in its own fill", read: read("a.html on page", "a.cui-console-btn", "solid", "2px", painted{Ground: white, Outline: black, Fill: black}), wantFails: 1, wantLetOff: ""},
	} {
		failures, letOffAs := outlineVerdict(tc.read, letOff)
		if len(failures) != tc.wantFails || letOffAs != tc.wantLetOff {
			t.Errorf("%s: outlineVerdict(%+v) = (%q, %q), want %d failures and %q", tc.name, tc.read, failures, letOffAs, tc.wantFails, tc.wantLetOff)
		}
	}
}
