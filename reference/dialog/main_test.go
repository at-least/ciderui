package main

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
)

func passingDialogRun() ojson.Object {
	closed := ojson.Object{
		{Key: "open", Value: ojson.Bool(false)},
		{Key: "modal", Value: ojson.Bool(false)},
		{Key: "rootOverflow", Value: ojson.String("visible")},
		{Key: "command", Value: ojson.Bool(true)},
	}
	opened := ojson.Object{
		{Key: "open", Value: ojson.Bool(true)},
		{Key: "modal", Value: ojson.Bool(true)},
		{Key: "position", Value: ojson.String("fixed")},
		{Key: "top", Value: ojson.Float(0)},
		{Key: "left", Value: ojson.Float(0)},
		{Key: "width", Value: ojson.Float(1440)},
		{Key: "height", Value: ojson.Float(900)},
		{Key: "windowWidth", Value: ojson.Float(1440)},
		{Key: "windowHeight", Value: ojson.Float(900)},
		{Key: "backdrop", Value: ojson.String("rgba(0, 0, 0, 0.48)")},
		{Key: "scrolls", Value: ojson.Bool(true)},
		{Key: "rootOverflow", Value: ojson.String("hidden")},
		{Key: "hit", Value: ojson.String("modal")},
		{Key: "focus", Value: ojson.String("close")},
	}
	closedAgain := ojson.Object{
		{Key: "open", Value: ojson.Bool(false)},
		{Key: "rootOverflow", Value: ojson.String("visible")},
		{Key: "focus", Value: ojson.String("button")},
	}
	afterEscape := ojson.Object{
		{Key: "open", Value: ojson.Bool(false)},
		{Key: "focus", Value: ojson.String("button")},
	}
	samples := ojson.Array{
		ojson.Object{
			{Key: "frames", Value: ojson.Array{
				ojson.Array{ojson.Float(0), ojson.Float(1), ojson.Float(1), ojson.Bool(false)},
				ojson.Array{ojson.Float(16), ojson.Float(0.25), ojson.Float(0.25), ojson.Bool(true)},
				ojson.Array{ojson.Float(200), ojson.Float(1), ojson.Float(1), ojson.Bool(true)},
			}},
		},
	}
	formButton := ojson.Object{
		{Key: "open", Value: ojson.Bool(true)},
		{Key: "hash", Value: ojson.String("")},
	}
	formSubmit := ojson.Object{
		{Key: "open", Value: ojson.Bool(false)},
		{Key: "hash", Value: ojson.String("")},
	}
	return ojson.Object{
		{Key: "closed", Value: closed},
		{Key: "opened", Value: opened},
		{Key: "closedAgain", Value: closedAgain},
		{Key: "afterEscape", Value: afterEscape},
		{Key: "samples", Value: samples},
		{Key: "formButton", Value: formButton},
		{Key: "formSubmit", Value: formSubmit},
	}
}

func TestClaimsOfHoldsAPointersRunToEveryClaim(t *testing.T) {
	got, err := claimsOf(passingDialogRun(), probe.Playwright)
	if err != nil {
		t.Fatalf("claimsOf() error = %v, want nil", err)
	}
	want := []claim{
		{text: "the browser has the command attribute", ok: true},
		{text: "the page's button opens it as a modal dialog, with no script", ok: true},
		{text: "it is the layer over the window", ok: true},
		{text: "the page is dimmed under it", ok: true},
		{text: "the page is held while it is open", ok: true},
		{text: "the layer scrolls the panel taller than the window", ok: true},
		{text: "a point above the panel hits the layer, not the page", ok: true},
		{text: "the focus is on its close button, the dialog's first control", ok: true},
		{text: "it fades in: an open frame under 1, then 1", ok: true},
		{text: "its close button closes it", ok: true},
		{text: "the focus is back on the button that opened it", ok: true},
		{text: "Escape closes it, the focus back on the button", ok: true},
		{text: "a button in a form, its type button, opens it, the form not sent", ok: true},
		{text: "a button in a form with no type does nothing, the dialog closed and the form not sent (the control)", ok: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("claimsOf() = %+v, want %+v", got, want)
	}
}

func TestClaimsOfIOSOmitsFocusReturnAndEscape(t *testing.T) {
	input := passingDialogRun().With(ojson.Member{Key: "afterEscape", Value: nil})
	got, err := claimsOf(input, probe.Simulator)
	if err != nil {
		t.Fatalf("claimsOf(ios) error = %v, want nil", err)
	}
	want := []claim{
		{text: "the browser has the command attribute", ok: true},
		{text: "the page's button opens it as a modal dialog, with no script", ok: true},
		{text: "it is the layer over the window", ok: true},
		{text: "the page is dimmed under it", ok: true},
		{text: "the page is held while it is open", ok: true},
		{text: "the layer scrolls the panel taller than the window", ok: true},
		{text: "a point above the panel hits the layer, not the page", ok: true},
		{text: "the focus is on its close button, the dialog's first control", ok: true},
		{text: "it fades in: an open frame under 1, then 1", ok: true},
		{text: "its close button closes it", ok: true},
		{text: "a button in a form, its type button, opens it, the form not sent", ok: true},
		{text: "a button in a form with no type does nothing, the dialog closed and the form not sent (the control)", ok: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("claimsOf(ios) = %+v, want %+v", got, want)
	}
}

func TestClaimsOfFailsShowingTheSamplesItCannotRead(t *testing.T) {
	cases := []struct {
		name    string
		samples ojson.Value
		want    string
	}{
		{name: "missing", samples: nil, want: "no samples: <nil>"},
		{name: "empty array", samples: ojson.Array{}, want: "no samples: []"},
		{name: "wrong type", samples: ojson.String("none"), want: "no samples: none"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := passingDialogRun().With(ojson.Member{Key: "samples", Value: tc.samples})
			got, err := claimsOf(input, probe.Playwright)
			if err == nil || err.Error() != tc.want {
				t.Errorf("claimsOf(samples %v): error %v, want %s", tc.samples, err, tc.want)
			}
			if got != nil {
				t.Errorf("claimsOf(samples %v) = %+v, want nil", tc.samples, got)
			}
		})
	}
}

func TestClaimsOfFailsTheOneClaimAStateBreaks(t *testing.T) {
	base := passingDialogRun()
	openedBase, _ := base.Get("opened").(ojson.Object)
	closedBase, _ := base.Get("closed").(ojson.Object)
	closedAgainBase, _ := base.Get("closedAgain").(ojson.Object)
	afterEscapeBase, _ := base.Get("afterEscape").(ojson.Object)
	formButtonBase, _ := base.Get("formButton").(ojson.Object)
	formSubmitBase, _ := base.Get("formSubmit").(ojson.Object)

	cases := []struct {
		name     string
		override ojson.Member
		wantIdx  int
	}{
		{
			name:     "layer not fixed",
			override: ojson.Member{Key: "opened", Value: openedBase.With(ojson.Member{Key: "position", Value: ojson.String("absolute")})},
			wantIdx:  2,
		},
		{
			name:     "layer below the window's top",
			override: ojson.Member{Key: "opened", Value: openedBase.With(ojson.Member{Key: "top", Value: ojson.Float(10)})},
			wantIdx:  2,
		},
		{
			name:     "layer right of the window's left",
			override: ojson.Member{Key: "opened", Value: openedBase.With(ojson.Member{Key: "left", Value: ojson.Float(10)})},
			wantIdx:  2,
		},
		{
			name:     "layer height mismatch",
			override: ojson.Member{Key: "opened", Value: openedBase.With(ojson.Member{Key: "height", Value: ojson.Float(800)})},
			wantIdx:  2,
		},
		{
			name:     "root overflow not hidden while open",
			override: ojson.Member{Key: "opened", Value: openedBase.With(ojson.Member{Key: "rootOverflow", Value: ojson.String("visible")})},
			wantIdx:  4,
		},
		{
			name:     "root overflow hidden before the dialog opens",
			override: ojson.Member{Key: "closed", Value: closedBase.With(ojson.Member{Key: "rootOverflow", Value: ojson.String("hidden")})},
			wantIdx:  4,
		},
		{
			name: "only a closed frame under 1",
			override: ojson.Member{Key: "samples", Value: ojson.Array{
				ojson.Object{{Key: "frames", Value: ojson.Array{
					ojson.Array{ojson.Float(0), ojson.Float(0.2), ojson.Float(0.2), ojson.Bool(false)},
					ojson.Array{ojson.Float(16), ojson.Float(1), ojson.Float(1), ojson.Bool(true)},
				}}},
			}},
			wantIdx: 8,
		},
		{
			name:     "close state with no word of the dialog",
			override: ojson.Member{Key: "closedAgain", Value: closedAgainBase.With(ojson.Member{Key: "open", Value: ojson.Null{}})},
			wantIdx:  9,
		},
		{
			name:     "focus not back on the button after Escape",
			override: ojson.Member{Key: "afterEscape", Value: afterEscapeBase.With(ojson.Member{Key: "focus", Value: ojson.String("BODY")})},
			wantIdx:  11,
		},
		{
			name:     "form button did not open dialog",
			override: ojson.Member{Key: "formButton", Value: formButtonBase.With(ojson.Member{Key: "open", Value: ojson.Bool(false)})},
			wantIdx:  12,
		},
		{
			name:     "form submit button sent the form",
			override: ojson.Member{Key: "formSubmit", Value: formSubmitBase.With(ojson.Member{Key: "hash", Value: ojson.String("#sent")})},
			wantIdx:  13,
		},
		{
			name:     "command attribute missing",
			override: ojson.Member{Key: "closed", Value: closedBase.With(ojson.Member{Key: "command", Value: ojson.Bool(false)})},
			wantIdx:  0,
		},
		{
			name:     "not modal",
			override: ojson.Member{Key: "opened", Value: openedBase.With(ojson.Member{Key: "modal", Value: ojson.Bool(false)})},
			wantIdx:  1,
		},
		{
			name:     "layer width mismatch",
			override: ojson.Member{Key: "opened", Value: openedBase.With(ojson.Member{Key: "width", Value: ojson.Float(800)})},
			wantIdx:  2,
		},
		{
			name:     "wrong backdrop color",
			override: ojson.Member{Key: "opened", Value: openedBase.With(ojson.Member{Key: "backdrop", Value: ojson.String("rgba(0, 0, 0, 0)")})},
			wantIdx:  3,
		},
		{
			name:     "root overflow stays hidden after close",
			override: ojson.Member{Key: "closedAgain", Value: closedAgainBase.With(ojson.Member{Key: "rootOverflow", Value: ojson.String("hidden")})},
			wantIdx:  4,
		},
		{
			name:     "panel does not scroll",
			override: ojson.Member{Key: "opened", Value: openedBase.With(ojson.Member{Key: "scrolls", Value: ojson.Bool(false)})},
			wantIdx:  5,
		},
		{
			name:     "hit outside panel reaches page",
			override: ojson.Member{Key: "opened", Value: openedBase.With(ojson.Member{Key: "hit", Value: ojson.String("page")})},
			wantIdx:  6,
		},
		{
			name:     "initial focus not on close button",
			override: ojson.Member{Key: "opened", Value: openedBase.With(ojson.Member{Key: "focus", Value: ojson.String("BODY")})},
			wantIdx:  7,
		},
		{
			name: "no open frames",
			override: ojson.Member{Key: "samples", Value: ojson.Array{
				ojson.Object{{Key: "frames", Value: ojson.Array{
					ojson.Array{ojson.Float(0), ojson.Float(0.2), ojson.Float(0.2), ojson.Bool(false)},
				}}},
			}},
			wantIdx: 8,
		},
		{
			name: "no open frame under 1",
			override: ojson.Member{Key: "samples", Value: ojson.Array{
				ojson.Object{{Key: "frames", Value: ojson.Array{
					ojson.Array{ojson.Float(0), ojson.Float(1), ojson.Float(1), ojson.Bool(true)},
				}}},
			}},
			wantIdx: 8,
		},
		{
			name: "fade-in never reaches 1",
			override: ojson.Member{Key: "samples", Value: ojson.Array{
				ojson.Object{{Key: "frames", Value: ojson.Array{
					ojson.Array{ojson.Float(0), ojson.Float(0.5), ojson.Float(0.5), ojson.Bool(true)},
					ojson.Array{ojson.Float(200), ojson.Float(0.8), ojson.Float(0.8), ojson.Bool(true)},
				}}},
			}},
			wantIdx: 8,
		},
		{
			name:     "close button left dialog open",
			override: ojson.Member{Key: "closedAgain", Value: closedAgainBase.With(ojson.Member{Key: "open", Value: ojson.Bool(true)})},
			wantIdx:  9,
		},
		{
			name:     "focus not returned to opener button",
			override: ojson.Member{Key: "closedAgain", Value: closedAgainBase.With(ojson.Member{Key: "focus", Value: ojson.String("BODY")})},
			wantIdx:  10,
		},
		{
			name:     "Escape did not close dialog",
			override: ojson.Member{Key: "afterEscape", Value: afterEscapeBase.With(ojson.Member{Key: "open", Value: ojson.Bool(true)})},
			wantIdx:  11,
		},
		{
			name:     "form button submitted form",
			override: ojson.Member{Key: "formButton", Value: formButtonBase.With(ojson.Member{Key: "hash", Value: ojson.String("#sent")})},
			wantIdx:  12,
		},
		{
			name:     "form submit button opened dialog",
			override: ojson.Member{Key: "formSubmit", Value: formSubmitBase.With(ojson.Member{Key: "open", Value: ojson.Bool(true)})},
			wantIdx:  13,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := claimsOf(base.With(tc.override), probe.Playwright)
			if err != nil {
				t.Fatalf("claimsOf() error = %v, want nil", err)
			}
			for i, entry := range got {
				if want := i != tc.wantIdx; entry.ok != want {
					t.Errorf("claims[%d] (%q).ok = %v, want %v", i, entry.text, entry.ok, want)
				}
			}
		})
	}
}

func TestClaimsOfFailsTheModalAndFadeClaimsForADialogNotOpen(t *testing.T) {
	base := passingDialogRun()
	opened, _ := base.Get("opened").(ojson.Object)
	got, err := claimsOf(base.With(ojson.Member{Key: "opened", Value: opened.With(ojson.Member{Key: "open", Value: ojson.Bool(false)})}), probe.Playwright)
	if err != nil {
		t.Fatalf("claimsOf(opened.open false): %v", err)
	}
	for i, entry := range got {
		if want := i != 1 && i != 8; entry.ok != want {
			t.Errorf("claims[%d] (%q).ok = %v, want %v", i, entry.text, entry.ok, want)
		}
	}
}

func TestGetAndAtAreNilOutsideWhatTheyRead(t *testing.T) {
	if got := get(ojson.String("not-an-object"), "key"); got != nil {
		t.Errorf("get(non-object) = %v, want nil", got)
	}
	if got := at(ojson.String("not-an-array"), 0); got != nil {
		t.Errorf("at(non-array, 0) = %v, want nil", got)
	}
	if got := at(ojson.Array{ojson.Float(1)}, -1); got != nil {
		t.Errorf("at(array, -1) = %v, want nil", got)
	}
	if got := at(ojson.Array{ojson.Float(1)}, 1); got != nil {
		t.Errorf("at(array, 1) = %v, want nil", got)
	}
	if got := at(ojson.Array{ojson.Float(7)}, 0); got != ojson.Float(7) {
		t.Errorf("at(array, 0) = %v, want 7", got)
	}
}

func TestNumberIsNaNForWhatIsNoNumber(t *testing.T) {
	if got := number(ojson.String("123")); !math.IsNaN(got) {
		t.Errorf("number(string) = %v, want NaN", got)
	}
	if got := number(ojson.Number("bad")); !math.IsNaN(got) {
		t.Errorf("number(invalid) = %v, want NaN", got)
	}
}

func TestIsHoldsOnlyForTheStringWanted(t *testing.T) {
	cases := []struct {
		value ojson.Value
		want  bool
	}{
		{value: ojson.String("true"), want: true},
		{value: ojson.String("false"), want: false},
		{value: ojson.Bool(true), want: false},
		{value: nil, want: false},
	}
	for _, tc := range cases {
		if got := is(tc.value, "true"); got != tc.want {
			t.Errorf("is(%#v, %q) = %v, want %v", tc.value, "true", got, tc.want)
		}
	}
}

func TestTruthyIsJavaScriptsTruthiness(t *testing.T) {
	truthyCases := []struct {
		name  string
		value ojson.Value
		want  bool
	}{
		{name: "nil", value: nil, want: false},
		{name: "false", value: ojson.Bool(false), want: false},
		{name: "true", value: ojson.Bool(true), want: true},
		{name: "zero", value: ojson.Float(0), want: false},
		{name: "non-zero", value: ojson.Float(2), want: true},
		{name: "empty string", value: ojson.String(""), want: false},
		{name: "non-empty string", value: ojson.String("x"), want: true},
		{name: "empty object", value: ojson.Object{}, want: true},
		{name: "empty array", value: ojson.Array{}, want: true},
	}
	for _, tc := range truthyCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := truthy(tc.value); got != tc.want {
				t.Errorf("truthy(%v) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

func TestSaidNamesTheDriveThatIsNotThePointers(t *testing.T) {
	for _, tc := range []struct {
		drive probe.Drive
		want  string
	}{{probe.Simulator, " (clicked by script; no Escape)"}, {probe.Safari, " (by its keyboard: Return)"}, {probe.Playwright, ""}} {
		if got := said(tc.drive); got != tc.want {
			t.Errorf("said(%d) = %q, want %q", tc.drive, got, tc.want)
		}
	}
}

// stepPage records each call steps makes, in order, and fails the call numbered failAt.
type stepPage struct {
	probe.Page

	log    []string
	failAt int
	err    error
	closed int
}

func (p *stepPage) note(line string) error {
	p.log = append(p.log, line)
	if len(p.log) == p.failAt {
		return p.err
	}
	return nil
}

func (p *stepPage) Size(width, height int) error {
	return p.note(fmt.Sprintf("size %dx%d", width, height))
}
func (p *stepPage) Click(selector string) error { return p.note("click " + selector) }
func (p *stepPage) Press(key string) error      { return p.note("press " + key) }
func (p *stepPage) Run(expr string) (ojson.Value, error) {
	return ojson.String(expr), p.note("run " + expr)
}

func (p *stepPage) Close() error {
	p.closed++
	return p.err
}

func callNamed(fn string) string { return "call " + fn }

const formState = "Promise.resolve({ open: document.querySelector('#modal').open, hash: location.hash })"

func pointerSteps() []string {
	return []string{
		"size 1440x900",
		"run " + probe.Wait(300),
		"run call state()",
		"run call watch()",
		"click #button",
		"run " + probe.Wait(700),
		"run call state()",
		"click #close",
		"run " + probe.Wait(300),
		"run call state()",
		"click #button",
		"run " + probe.Wait(500),
		"press Escape",
		"run " + probe.Wait(300),
		"run call state()",
		"run Promise.resolve(window.cuiSamples)",
		"click #form-button",
		"run " + probe.Wait(500),
		"run " + formState,
		"click #close",
		"run " + probe.Wait(300),
		"click #form-submit",
		"run " + probe.Wait(1000),
		"run " + formState,
	}
}

func TestStepsDrivesTheDialogAndKeepsEachStateUnderItsKey(t *testing.T) {
	page := &stepPage{Page: nil, log: nil, failAt: 0, err: nil, closed: 0}
	got, err := steps(page, probe.Playwright, callNamed)
	if err != nil {
		t.Fatalf("steps(page, Playwright): %v", err)
	}
	if want := pointerSteps(); !slices.Equal(page.log, want) {
		t.Errorf("steps(page, Playwright) made the calls\n%s\nwant\n%s", strings.Join(page.log, "\n"), strings.Join(want, "\n"))
	}
	want := ojson.Object{
		{Key: "closed", Value: ojson.String("call state()")},
		{Key: "opened", Value: ojson.String("call state()")},
		{Key: "closedAgain", Value: ojson.String("call state()")},
		{Key: "afterEscape", Value: ojson.String("call state()")},
		{Key: "samples", Value: ojson.String("Promise.resolve(window.cuiSamples)")},
		{Key: "formButton", Value: ojson.String(formState)},
		{Key: "formSubmit", Value: ojson.String(formState)},
	}
	if !slices.Equal(got, want) {
		t.Errorf("steps(page, Playwright) = %v, want %v", got, want)
	}
}

func TestStepsOnTheSimulatorNeitherSizesThePageNorPressesEscape(t *testing.T) {
	page := &stepPage{Page: nil, log: nil, failAt: 0, err: nil, closed: 0}
	got, err := steps(page, probe.Simulator, callNamed)
	if err != nil {
		t.Fatalf("steps(page, Simulator): %v", err)
	}
	for _, line := range page.log {
		if strings.HasPrefix(line, "size ") || strings.HasPrefix(line, "press ") || strings.HasPrefix(line, "click ") {
			t.Errorf("steps(page, Simulator) made the call %q, want scripts alone", line)
		}
	}
	keys := make([]string, 0, len(got))
	for _, member := range got {
		keys = append(keys, member.Key)
	}
	if want := []string{"closed", "opened", "closedAgain", "samples", "formButton", "formSubmit"}; !slices.Equal(keys, want) {
		t.Errorf("steps(page, Simulator) keys = %v, want %v", keys, want)
	}
}

func TestStepsStopsAtTheCallThatFails(t *testing.T) {
	errCall := errors.New("the page is gone")
	for failAt, line := range pointerSteps() {
		t.Run(fmt.Sprintf("call %d %s", failAt+1, line), func(t *testing.T) {
			page := &stepPage{Page: nil, log: nil, failAt: failAt + 1, err: errCall, closed: 0}
			got, err := steps(page, probe.Playwright, callNamed)
			if !errors.Is(err, errCall) {
				t.Errorf("steps(page failing call %d): error %v, want %v", failAt+1, err, errCall)
			}
			if got != nil {
				t.Errorf("steps(page failing call %d) = %v, want nil", failAt+1, got)
			}
			if len(page.log) != failAt+1 {
				t.Errorf("steps(page failing call %d) made %d calls, want %d", failAt+1, len(page.log), failAt+1)
			}
		})
	}
}

func TestCloseAfterClosesThePageAndKeepsTheFirstError(t *testing.T) {
	errRun := errors.New("run failed")
	errClose := errors.New("close failed")
	cases := []struct {
		name     string
		runErr   error
		closeErr error
		want     error
	}{
		{name: "neither fails", runErr: nil, closeErr: nil, want: nil},
		{name: "the close fails", runErr: nil, closeErr: errClose, want: errClose},
		{name: "the run fails", runErr: errRun, closeErr: nil, want: errRun},
		{name: "both fail", runErr: errRun, closeErr: errClose, want: errRun},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			page := &stepPage{Page: nil, log: nil, failAt: 0, err: tc.closeErr, closed: 0}
			if got := closeAfter(page, tc.runErr); !errors.Is(got, tc.want) {
				t.Errorf("closeAfter(page, %v) = %v, want %v", tc.runErr, got, tc.want)
			}
			if page.closed != 1 {
				t.Errorf("closeAfter(page, %v) closed the page %d times, want 1", tc.runErr, page.closed)
			}
		})
	}
}

func TestRunRefusesToStartWithNoBrowserNamed(t *testing.T) {
	t.Setenv("BROWSER", "")
	held, err := run()
	if !errors.Is(err, probe.ErrNoBrowser) {
		t.Errorf("run() with BROWSER empty: error %v, want probe.ErrNoBrowser", err)
	}
	if held {
		t.Errorf("run() with BROWSER empty = true, want false")
	}
}
