package main

import (
	"math"
	"slices"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
)

type popoverFixture struct {
	closed      map[string]any
	opened      map[string]any
	tabbed      map[string]any
	closedAgain map[string]any
	afterEscape map[string]any
	openSample  map[string]any
	closeSample map[string]any
}

func (fixture popoverFixture) value() map[string]any {
	return map[string]any{
		"closed":      fixture.closed,
		"opened":      fixture.opened,
		"tabbed":      fixture.tabbed,
		"closedAgain": fixture.closedAgain,
		"afterEscape": fixture.afterEscape,
		"samples":     []any{fixture.openSample, fixture.closeSample},
	}
}

func passingPopoverRun() popoverFixture {
	return popoverFixture{
		closed: map[string]any{
			"open":         false,
			"display":      "flex",
			"position":     "static",
			"height":       48.0,
			"rootOverflow": "visible",
		},
		opened: map[string]any{
			"open":         true,
			"position":     "fixed",
			"top":          0.0,
			"height":       900.0,
			"windowHeight": 900.0,
			"rowOpacity":   1.0,
			"rootOverflow": "hidden",
			"focus":        "close",
			"lines": []any{
				[]any{3.5, 3.5, 11.5, 11.5},
				[]any{3.5, 3.5, 11.5, 11.5},
			},
		},
		tabbed: map[string]any{
			"focus": "one",
		},
		closedAgain: map[string]any{
			"open":         false,
			"position":     "static",
			"height":       48.0,
			"rootOverflow": "visible",
			"focus":        "button",
		},
		afterEscape: map[string]any{
			"open":  false,
			"focus": "button",
		},
		openSample: map[string]any{
			"to": "open",
			"frames": []any{
				[]any{1.0, 48.0, 0.0, 0.004},
				[]any{30.0, 200.0, 0.4, 2.5},
				[]any{120.0, 900.0, 1.0, 11.5},
			},
		},
		closeSample: map[string]any{
			"to": "closed",
			"frames": []any{
				[]any{1.0, 48.0, 1.0, nil},
				[]any{16.0, 48.0, 1.0, nil},
			},
		},
	}
}

func TestClaimsOfDesktopPass(t *testing.T) {
	got := claimsOf(passingPopoverRun().value(), pointer)
	want := []claim{
		{name: "closed, the page shows the list as its row", ok: true},
		{name: "its button opens it over the window", ok: true},
		{name: "it grows from the bar: a frame between 48px and the window", ok: true},
		{name: "its rows come in from transparent", ok: true},
		{name: "the page is held while it is open", ok: true},
		{name: "the focus is on its close button", ok: true},
		{name: "the close button's lines turn from two lines (a frame with a line under 1px tall) into an X, each 11.5 by 11.5 from 3.5, 3.5", ok: true},
		{name: "Tab goes from the close button to the first link", ok: true},
		{name: "the close button closes it at once", ok: true},
		{name: "the focus is back on the button", ok: true},
		{name: "Escape closes it, the focus back on the button", ok: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("claimsOf(desktop) = %+v, want %+v", got, want)
	}
}

func TestClaimsOfSafariKeyboardPass(t *testing.T) {
	got := claimsOf(passingPopoverRun().value(), keyboard)
	want := []claim{
		{name: "closed, the page shows the list as its row", ok: true},
		{name: "its button opens it over the window", ok: true},
		{name: "it grows from the bar: a frame between 48px and the window", ok: true},
		{name: "its rows come in from transparent", ok: true},
		{name: "the page is held while it is open", ok: true},
		{name: "the focus is on its close button", ok: true},
		{name: "the close button's lines turn from two lines (a frame with a line under 1px tall) into an X, each 11.5 by 11.5 from 3.5, 3.5", ok: true},
		{name: "Option-Tab goes from the close button to the first link", ok: true},
		{name: "the close button closes it at once", ok: true},
		{name: "the focus is back on the button", ok: true},
		{name: "Escape closes it, the focus back on the button", ok: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("claimsOf(safari) = %+v, want %+v", got, want)
	}
}

func TestClaimsOfIOSOmitsTabFocusReturnAndEscape(t *testing.T) {
	input := passingPopoverRun().value()
	delete(input, "tabbed")
	delete(input, "afterEscape")
	got := claimsOf(input, script)
	want := []claim{
		{name: "closed, the page shows the list as its row", ok: true},
		{name: "its button opens it over the window", ok: true},
		{name: "it grows from the bar: a frame between 48px and the window", ok: true},
		{name: "its rows come in from transparent", ok: true},
		{name: "the page is held while it is open", ok: true},
		{name: "the focus is on its close button", ok: true},
		{name: "the close button's lines turn from two lines (a frame with a line under 1px tall) into an X, each 11.5 by 11.5 from 3.5, 3.5", ok: true},
		{name: "the close button closes it at once", ok: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("claimsOf(ios) = %+v, want %+v", got, want)
	}
}

func TestClaimsOfFailures(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*popoverFixture)
		wantIdx int
	}{
		{
			name: "closed height not 48",
			mutate: func(fixture *popoverFixture) {
				fixture.closed["height"] = 60.0
			},
			wantIdx: 0,
		},
		{
			name: "opened does not fill window height",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["height"] = 800.0
			},
			wantIdx: 1,
		},
		{
			name: "no growing frame between 48.5 and windowHeight-0.5",
			mutate: func(fixture *popoverFixture) {
				fixture.openSample["frames"] = []any{
					[]any{1.0, 48.0, 0.0, 0.004},
					[]any{120.0, 900.0, 1.0, 11.5},
				}
			},
			wantIdx: 2,
		},
		{
			name: "rows do not start transparent",
			mutate: func(fixture *popoverFixture) {
				fixture.openSample["frames"] = []any{
					[]any{1.0, 48.0, 0.5, 0.004},
					[]any{30.0, 200.0, 0.8, 2.5},
				}
			},
			wantIdx: 3,
		},
		{
			name: "root overflow stays hidden after close",
			mutate: func(fixture *popoverFixture) {
				fixture.closedAgain["rootOverflow"] = "hidden"
			},
			wantIdx: 4,
		},
		{
			name: "initial focus not on close button",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["focus"] = "BODY"
			},
			wantIdx: 5,
		},
		{
			name: "close lines never under 1px tall",
			mutate: func(fixture *popoverFixture) {
				fixture.openSample["frames"] = []any{
					[]any{1.0, 48.0, 0.0, 1.2},
					[]any{30.0, 200.0, 0.4, 2.5},
				}
			},
			wantIdx: 6,
		},
		{
			name: "close lines missing",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["lines"] = nil
			},
			wantIdx: 6,
		},
		{
			name: "close lines wrong length",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["lines"] = []any{
					[]any{3.5, 3.5, 11.5, 11.5},
					[]any{3.5, 3.5, 11.5, 11.5},
					[]any{3.5, 3.5, 11.5, 11.5},
				}
			},
			wantIdx: 6,
		},
		{
			name: "close lines wrong coordinate count",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["lines"] = []any{
					[]any{3.5, 3.5, 11.5},
					[]any{3.5, 3.5, 11.5, 11.5},
				}
			},
			wantIdx: 6,
		},
		{
			name: "close lines outside tolerance",
			mutate: func(fixture *popoverFixture) {
				fixture.opened["lines"] = []any{
					[]any{3.5, 3.5, 11.5, 11.5},
					[]any{3.5, 3.5, 11.5, 11.6},
				}
			},
			wantIdx: 6,
		},
		{
			name: "Tab did not reach first link",
			mutate: func(fixture *popoverFixture) {
				fixture.tabbed["focus"] = "close"
			},
			wantIdx: 7,
		},
		{
			name: "close animation not flat at 48",
			mutate: func(fixture *popoverFixture) {
				fixture.closeSample["frames"] = []any{
					[]any{1.0, 300.0, 1.0, nil},
					[]any{16.0, 48.0, 1.0, nil},
				}
			},
			wantIdx: 8,
		},
		{
			name: "focus not returned to button",
			mutate: func(fixture *popoverFixture) {
				fixture.closedAgain["focus"] = "BODY"
			},
			wantIdx: 9,
		},
		{
			name: "Escape left popover open",
			mutate: func(fixture *popoverFixture) {
				fixture.afterEscape["open"] = true
			},
			wantIdx: 10,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := passingPopoverRun()
			tc.mutate(&fixture)
			got := claimsOf(fixture.value(), pointer)
			if got[tc.wantIdx].ok {
				t.Errorf("claims[%d] (%q).ok = true, want false", tc.wantIdx, got[tc.wantIdx].name)
			}
		})
	}
}

func TestValueHelpers(t *testing.T) {
	gotNil, err := js(nil)
	if err != nil {
		t.Fatalf("js(nil) error = %v, want nil", err)
	}
	if gotNil != nil {
		t.Errorf("js(nil) = %v, want nil", gotNil)
	}

	gotObj, err := js(ojson.Object{
		{Key: "n", Value: ojson.Float(48)},
		{Key: "arr", Value: ojson.Array{ojson.String("a"), ojson.Bool(true)}},
	})
	if err != nil {
		t.Fatalf("js(object) error = %v, want nil", err)
	}
	if got := number(at(gotObj, "n")); got != 48 {
		t.Errorf("number(at(obj, \"n\")) = %v, want 48", got)
	}
	if got := at(gotObj, "arr", 0); got != "a" {
		t.Errorf("at(obj, \"arr\", 0) = %v, want \"a\"", got)
	}
	if got := at(gotObj, "arr", -1); got != nil {
		t.Errorf("at(obj, \"arr\", -1) = %v, want nil", got)
	}
	if got := at(gotObj, "arr", 5); got != nil {
		t.Errorf("at(obj, \"arr\", 5) = %v, want nil", got)
	}
	if got := at("not-a-map", "key"); got != nil {
		t.Errorf("at(non-map, \"key\") = %v, want nil", got)
	}
	if got := number("48"); !math.IsNaN(got) {
		t.Errorf("number(\"48\") = %v, want NaN", got)
	}
	if got := list("not-a-slice"); got != nil {
		t.Errorf("list(non-slice) = %v, want nil", got)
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
	}{{script, " (clicked by script; no Tab, no Escape)"}, {keyboard, " (by its keyboard: Return, Option-Tab)"}, {pointer, ""}} {
		if got := tc.drive.said(); got != tc.want {
			t.Errorf("drive(%d).said() = %q, want %q", tc.drive, got, tc.want)
		}
	}
}
