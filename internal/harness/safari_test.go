package harness

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
	"github.com/mxschmitt/playwright-go"
)

// @external: fakeSafari is a Safari page: an expression holding one of the test's keys gets that key's answer.
type fakeSafari struct {
	expressions []string
	answers     map[string]ojson.Value
}

func (f *fakeSafari) Label() string         { return "safari 27.2 on macOS 27.2" }
func (f *fakeSafari) Click(string) error    { return nil }
func (f *fakeSafari) Dblclick(string) error { return nil }
func (f *fakeSafari) Press(string) error    { return nil }
func (f *fakeSafari) Type(string) error     { return nil }
func (f *fakeSafari) Move(_, _ float64, _ time.Duration) error {
	return nil
}
func (f *fakeSafari) Go(string) error             { return nil }
func (f *fakeSafari) Size(_, _ int) error         { return nil }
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

// @invariant: a script runs inside a promise, as probe.Page's Run needs, and its JSON comes back decoded
func TestSafariReaderEvaluate(t *testing.T) {
	fake := &fakeSafari{answers: map[string]ojson.Value{
		"a + b":           ojson.String(`"12"`),
		"() => undefined": nil,
	}}
	reader := &safariReader{page: fake}
	got, err := reader.Evaluate("([a, b]) => a + b", []any{1, 2})
	if err != nil || got != "12" {
		t.Errorf("Evaluate = (%#v, %v), want (\"12\", nil)", got, err)
	}
	if got, err = reader.Evaluate("() => undefined", nil); err != nil || got != nil {
		t.Errorf("Evaluate(undefined) = (%#v, %v), want (nil, nil)", got, err)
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

// @invariant: a read gives each prop as a string, as Chromium's page does
func TestSafariReaderRead(t *testing.T) {
	fake := &fakeSafari{answers: map[string]ojson.Value{
		browser.ReadValues: ojson.String(`{"color":"rgb(0, 0, 0)","box-width":"12px"}`),
	}}
	got, err := (&safariReader{page: fake}).Read(".cui-x", []string{"color", "box-width"}, browser.ReadOptions{})
	want := map[string]string{"color": "rgb(0, 0, 0)", "box-width": "12px"}
	if err != nil || len(got) != 2 || got["color"] != want["color"] || got["box-width"] != want["box-width"] {
		t.Errorf("Read = (%v, %v), want (%v, nil)", got, err, want)
	}
	if expr := fake.expressions[0]; !strings.Contains(expr, `[".cui-x",["color","box-width"],""]`) {
		t.Errorf("Run: the selector, the props and the pseudo are not the script's argument: %q", expr)
	}
}

// @invariant: what the round leaves to Chromium, each with its reason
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
		{name: "hover", testCase: Case{Hover: []string{"a"}}, want: "input"},
		{name: "scroll", testCase: Case{Scroll: &Scroll{Selector: "div"}}, want: "input"},
		{name: "wait", testCase: Case{Wait: time.Second}, want: "input"},
		{name: "first frame", testCase: Case{FirstFrame: true}, want: "input"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := leftToChromium(tc.testCase); got != tc.want {
				t.Errorf("leftToChromium = %q, want %q", got, tc.want)
			}
		})
	}
}

// @invariant: a color's parts rounded to three decimals, whichever browser printed them; other values as they are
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
	}
	for in, want := range cases {
		if got := safariValue(in); got != want {
			t.Errorf("safariValue(%q) = %q, want %q", in, got, want)
		}
	}
}

// @invariant: user-select is read under Safari's name and reported under the references'
func TestSafariReaderReadsPrefixed(t *testing.T) {
	fake := &fakeSafari{answers: map[string]ojson.Value{browser.ReadValues: ojson.String(`{"-webkit-user-select":"none","color":"rgb(0, 0, 0)"}`)}}
	got, err := (&safariReader{page: fake}).Read(".cui-x", []string{"user-select", "color"}, browser.ReadOptions{})
	if _, extra := got["-webkit-user-select"]; err != nil || len(got) != 2 || extra || got["user-select"] != "none" || got["color"] != "rgb(0, 0, 0)" {
		t.Errorf("Read = (%v, %v), want user-select none under that name", got, err)
	}
	if expr := fake.expressions[0]; !strings.Contains(expr, `["-webkit-user-select","color"]`) {
		t.Errorf("Run: user-select was not read under Safari's name: %q", expr)
	}
}

// @invariant: a check the round sets aside loses just the props listed for it, and reports them
func TestWithoutKnown(t *testing.T) {
	testCase := Case{Name: "strip"}
	chk := Check{Target: ".cui-console-strip-group:nth-child(1) > .cui-console-strip-item:nth-of-type(1) > img", Props: []string{"box-width", "cursor", "box-height"}}
	rest, known := withoutKnown("console-strip", testCase, chk)
	if len(known) != 1 || known[0] != "cursor" || !slices.Equal(rest.Props, []string{"box-width", "box-height"}) {
		t.Errorf("withoutKnown = (%v, %v), want cursor alone set aside", rest.Props, known)
	}
	if !slices.Equal(chk.Props, []string{"box-width", "cursor", "box-height"}) {
		t.Errorf("the check itself was changed: %v", chk.Props)
	}
	other := Check{Target: ".cui-console-link", Props: []string{"cursor"}}
	if rest, known = withoutKnown("console-link", testCase, other); len(known) != 0 || !slices.Equal(rest.Props, other.Props) {
		t.Errorf("withoutKnown(unlisted) = (%v, %v), want nothing set aside", rest.Props, known)
	}
}
