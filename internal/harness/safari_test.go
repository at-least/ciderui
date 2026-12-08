package harness

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
	"github.com/mxschmitt/playwright-go"
)

// fakeSafari is a Safari page: an expression holding one of the test's keys gets that key's answer, the
// JSON its Run gives a script's result
type fakeSafari struct {
	expressions []string
	sizes       [][2]int
	answers     map[string]ojson.Value
}

// answer is the value a script's result comes as from Safari, parsed from JSON
func answer(t *testing.T, text string) ojson.Value {
	t.Helper()
	value, err := ojson.Parse([]byte(text))
	if err != nil {
		t.Fatalf("ojson.Parse(%q): %v", text, err)
	}
	return value
}

func (f *fakeSafari) Label() string         { return "safari 27.2 on macOS 27.2" }
func (f *fakeSafari) Click(string) error    { return nil }
func (f *fakeSafari) Dblclick(string) error { return nil }
func (f *fakeSafari) Press(string) error    { return nil }
func (f *fakeSafari) Type(string) error     { return nil }
func (f *fakeSafari) Move(_, _ float64, _ time.Duration) error {
	return nil
}
func (f *fakeSafari) Go(string) error { return nil }
func (f *fakeSafari) Size(width, height int) error {
	f.sizes = append(f.sizes, [2]int{width, height})
	return nil
}
func (f *fakeSafari) Shot() (string, error)       { return "", errors.New("no picture") }
func (f *fakeSafari) Close() error                { return nil }
func (f *fakeSafari) Playwright() playwright.Page { return nil }

func (f *fakeSafari) Run(expr string) (ojson.Value, error) {
	f.expressions = append(f.expressions, expr)
	for key, answer := range f.answers {
		if strings.Contains(expr, key) {
			return answer, nil
		}
	}
	return nil, errors.New("no answer for " + expr)
}

var _ probe.Page = (*fakeSafari)(nil)

// a resize returns with the window sized at the page's height, its width read back, every scroller
// parked and the page settled, in that order
func TestSafariPageResizeSizesReadsTheWidthBackParksTheScrollersThenSettles(t *testing.T) {
	fake := &fakeSafari{answers: map[string]ojson.Value{"innerWidth": answer(t, `390`), "scrollLeft": nil, "getAnimations": nil}}
	if err := (&safariPage{page: fake, height: 900}).Resize(390); err != nil {
		t.Fatalf("Resize(390) of a page Safari lays out 390 wide = %v, want nil", err)
	}
	if want := [][2]int{{390, 900}}; !slices.Equal(fake.sizes, want) {
		t.Errorf("Resize(390) of a page 900 high sized the window %v, want %v", fake.sizes, want)
	}
	want := []string{"Promise.resolve(innerWidth)", safariScrollParked, "(" + browser.SettleScript + ")()"}
	if !slices.Equal(fake.expressions, want) {
		t.Errorf("Resize(390) ran %q, want %q", fake.expressions, want)
	}
}

// Safari's window lays a page out at another width than the one set (a sidebar, the Mac's least width)
func TestSafariPageResizeRefusesAWidthSafariLaidOutOtherwise(t *testing.T) {
	fake := &fakeSafari{answers: map[string]ojson.Value{"innerWidth": answer(t, `1223`)}}
	err := (&safariPage{page: fake, height: 800}).Resize(1200)
	want := "safari: the page is 1223 wide at the 1200px width: Safari's window laid it out at another width (a sidebar open, or the Mac's least window width, decision 66); quit Safari and run the round again"
	if err == nil || err.Error() != want {
		t.Errorf("Resize(1200) of a page Safari lays out 1223 wide = %v, want %q", err, want)
	}
}

// the round drives no input, and a case that has one read without it would be recorded as if it had run:
// Safari's page refuses the case leftToChromium names, should the run ever hand it one
func TestSafariPageInputsRefusesACaseLeftToChromium(t *testing.T) {
	page := &safariPage{page: &fakeSafari{}}
	if err := page.Inputs(Case{Name: "plain"}); err != nil {
		t.Errorf("Inputs(a case with no input) = %v, want nil", err)
	}
	want := "safari: menu is left to Chromium (input): Safari's page runs no such case"
	if err := page.Inputs(Case{Name: "menu", Click: []string{"button"}}); err == nil || err.Error() != want {
		t.Errorf("Inputs(a case with a click) = %v, want %q", err, want)
	}
}

// a script runs inside a promise, as probe.Page's Run needs, and its result comes back decoded
func TestSafariPageEvaluate(t *testing.T) {
	fake := &fakeSafari{answers: map[string]ojson.Value{
		"a + b":           answer(t, `12`),
		"() => undefined": nil,
	}}
	page := &safariPage{page: fake}
	got, err := page.Evaluate("([a, b]) => a + b", []any{1, 2})
	if err != nil || got != float64(12) {
		t.Errorf(`Evaluate("([a, b]) => a + b", [1, 2]) = (%#v, %v), want (12, nil)`, got, err)
	}
	if got, err = page.Evaluate("() => undefined", nil); err != nil || got != nil {
		t.Errorf(`Evaluate("() => undefined") = (%#v, %v), want (nil, nil)`, got, err)
	}
	if len(fake.expressions) != 2 {
		t.Fatalf("Run called %d times, want 2: %q", len(fake.expressions), fake.expressions)
	}
	for _, expr := range fake.expressions {
		if !strings.HasPrefix(expr, "Promise.resolve().then(") {
			t.Errorf("Run(%q): not a promise, and probe.Page's Run appends .then to it", expr)
		}
	}
	if expr := fake.expressions[0]; !strings.Contains(expr, `=> a + b)(...[[1,2]])`) {
		t.Errorf("Run(%q): the argument is not the one array the script destructures", expr)
	}
}

// a read gives each prop as a string, as Chromium's page does
func TestSafariPageRead(t *testing.T) {
	fake := &fakeSafari{answers: map[string]ojson.Value{
		browser.ReadValues: answer(t, `{"color":"rgb(0, 0, 0)","box-width":"12px"}`),
	}}
	got, err := (&safariPage{page: fake}).Read(".cui-x", []string{"color", "box-width"}, browser.ReadOptions{})
	want := map[string]string{"color": "rgb(0, 0, 0)", "box-width": "12px"}
	if !maps.Equal(got, want) {
		t.Errorf("Read(.cui-x, color, box-width) = (%v, %v), want (%v, nil)", got, err, want)
	}
	if expr := fake.expressions[0]; !strings.Contains(expr, `[".cui-x",["color","box-width"],""]`) {
		t.Errorf("Read(.cui-x, color, box-width): the selector, the props and the pseudo are not the script's argument: %q", expr)
	}
}

// a pseudo element is read in place of the element, as Chromium's page reads it
func TestSafariPageReadsThePseudoElement(t *testing.T) {
	fake := &fakeSafari{answers: map[string]ojson.Value{
		browser.ReadValues: answer(t, `{"content":"\"x\""}`),
	}}
	got, err := (&safariPage{page: fake}).Read(".cui-x", []string{"content"}, browser.ReadOptions{Pseudo: "::before"})
	want := map[string]string{"content": `"x"`}
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("Read(.cui-x, content, ::before) = (%v, %v), want (%v, nil)", got, err, want)
	}
	if expr := fake.expressions[0]; !strings.Contains(expr, `[".cui-x",["content"],"::before"]`) {
		t.Errorf("Read(.cui-x, content, ::before): the pseudo element is not the script's argument: %q", expr)
	}
}

// a read that fails names the selector it read
func TestSafariPageReadNamesTheSelectorWhenSafariFails(t *testing.T) {
	fake := &fakeSafari{}
	_, err := (&safariPage{page: fake}).Read(".cui-x", []string{"color"}, browser.ReadOptions{})
	want := "safari: read .cui-x: "
	if err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("Read(.cui-x) without an answer = %v, want an error starting %q", err, want)
	}
}

// what the round leaves to Chromium, each with its reason
func TestLeftToChromium(t *testing.T) {
	cases := []struct {
		name     string
		testCase Case
		want     string
	}{
		{name: "plain", testCase: Case{}, want: ""},
		{name: "widths and height", testCase: Case{Widths: []int{390}, Height: 600}, want: ""},
		{name: "touch", testCase: Case{Touch: true}, want: "emulation"},
		{name: "reduced motion", testCase: Case{ReducedMotion: true}, want: "emulation"},
		{name: "forced colors", testCase: Case{ForcedColors: true}, want: "emulation"},
		{name: "click", testCase: Case{Click: []string{"a"}}, want: "input"},
		{name: "press", testCase: Case{Press: []string{"Tab"}}, want: "input"},
		{name: "first frame", testCase: Case{FirstFrame: true}, want: "input"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := leftToChromium(tc.testCase); got != tc.want {
				t.Errorf("leftToChromium(%+v) = %q, want %q", tc.testCase, got, tc.want)
			}
		})
	}
}

// a color's parts rounded to three decimals, whichever browser printed them; other values as they are
func TestSafariValue(t *testing.T) {
	cases := map[string]string{
		"oklch(0.542 0.162 251.899994)":         "oklch(0.542 0.162 251.9)",
		"oklch(0.359 0.012 285.799988 / 0.13)":  "oklch(0.359 0.012 285.8 / 0.13)",
		"oklch(0.968 0.001 286.399994)":         "oklch(0.968 0.001 286.4)",
		"rgb(41, 151, 255)":                     "rgb(41, 151, 255)",
		"rgba(0, 0, 0, 0.13)":                   "rgba(0, 0, 0, 0.13)",
		"12px":                                  "12px",
		"oklch(0.7 0.1 200)":                    "oklch(0.7 0.1 200)",
		"color(display-p3 1 0.50001 0.2 / 0.5)": "color(display-p3 1 0.5 0.2 / 0.5)",
		"oklch(0.5 0.1 123.4567)":               "oklch(0.5 0.1 123.457)",
		// a color function inside a longer value is no color alone: the whole value is kept
		"oklch(0.5 0.1 123.4567) 0px 1px 2px": "oklch(0.5 0.1 123.4567) 0px 1px 2px",
	}
	for in, want := range cases {
		if got := safariValue(in); got != want {
			t.Errorf("safariValue(%q) = %q, want %q", in, got, want)
		}
	}
}

// user-select is read under Safari's name and reported under the references'
func TestSafariPageReadsPrefixed(t *testing.T) {
	fake := &fakeSafari{answers: map[string]ojson.Value{browser.ReadValues: answer(t, `{"-webkit-user-select":"none","color":"rgb(0, 0, 0)"}`)}}
	got, err := (&safariPage{page: fake}).Read(".cui-x", []string{"user-select", "color"}, browser.ReadOptions{})
	want := map[string]string{"user-select": "none", "color": "rgb(0, 0, 0)"}
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("Read(.cui-x, user-select, color) = (%v, %v), want (%v, nil)", got, err, want)
	}
	if expr := fake.expressions[0]; !strings.Contains(expr, `["-webkit-user-select","color"]`) {
		t.Errorf("Read(.cui-x, user-select, color): user-select was not read under Safari's name: %q", expr)
	}
}

// a read leaves the props it was given as they were: they are a case's own
func TestSafariPageReadLeavesThePropsItWasGiven(t *testing.T) {
	fake := &fakeSafari{answers: map[string]ojson.Value{browser.ReadValues: answer(t, `{"-webkit-user-select":"none"}`)}}
	props := []string{"user-select"}
	if _, err := (&safariPage{page: fake}).Read(".cui-x", props, browser.ReadOptions{}); err != nil || !slices.Equal(props, []string{"user-select"}) {
		t.Errorf("after Read(.cui-x, user-select) the props are (%q, %v), want [user-select] and no error", props, err)
	}
}
