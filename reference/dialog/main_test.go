package main

import (
	"math"
	"slices"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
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

func TestClaimsOfDesktopPass(t *testing.T) {
	got, err := claimsOf(passingDialogRun(), pointer)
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
	got, err := claimsOf(input, script)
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

func TestClaimsOfNoSamplesErrors(t *testing.T) {
	cases := []struct {
		name    string
		samples ojson.Value
	}{
		{name: "missing", samples: nil},
		{name: "empty array", samples: ojson.Array{}},
		{name: "wrong type", samples: ojson.String("none")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := passingDialogRun().With(ojson.Member{Key: "samples", Value: tc.samples})
			got, err := claimsOf(input, pointer)
			if err == nil {
				t.Fatalf("claimsOf() error = nil, want non-nil")
			}
			if got != nil {
				t.Errorf("claimsOf() = %+v, want nil", got)
			}
		})
	}
}

func TestClaimsOfFailures(t *testing.T) {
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
			got, err := claimsOf(base.With(tc.override), pointer)
			if err != nil {
				t.Fatalf("claimsOf() error = %v, want nil", err)
			}
			if got[tc.wantIdx].ok {
				t.Errorf("claims[%d] (%q).ok = true, want false", tc.wantIdx, got[tc.wantIdx].text)
			}
		})
	}
}

func TestJSONHelpers(t *testing.T) {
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
	if got := number(ojson.String("123")); !math.IsNaN(got) {
		t.Errorf("number(string) = %v, want NaN", got)
	}
	if got := number(ojson.Number("bad")); !math.IsNaN(got) {
		t.Errorf("number(invalid) = %v, want NaN", got)
	}
	if got := is(ojson.Bool(true), "true"); got {
		t.Errorf("is(bool, \"true\") = true, want false")
	}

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

// the simulator's page is driven by script, Safari's by its keyboard, the others' by the pointer
func TestDriveOf(t *testing.T) {
	for _, tc := range []struct {
		browser string
		want    drive
	}{{"ios", script}, {"safari", keyboard}, {"chrome", pointer}, {"chromium", pointer}, {"firefox", pointer}} {
		if got := driveOf(tc.browser); got != tc.want {
			t.Errorf("driveOf(%q) = %d, want %d", tc.browser, got, tc.want)
		}
	}
}

// a run's first line names the drive that is not the pointer's
func TestDriveSaid(t *testing.T) {
	for _, tc := range []struct {
		drive drive
		want  string
	}{{script, " (clicked by script; no Escape)"}, {keyboard, " (by its keyboard: Return)"}, {pointer, ""}} {
		if got := tc.drive.said(); got != tc.want {
			t.Errorf("drive(%d).said() = %q, want %q", tc.drive, got, tc.want)
		}
	}
}
