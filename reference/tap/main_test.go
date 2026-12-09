package main

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
)

type tapFixture struct {
	events    []map[string]any
	plain     map[string]any
	gated     map[string]any
	elsewhere map[string]any
	menu      map[string]any
	closed    map[string]any
}

func passingFixture() tapFixture {
	media := map[string]any{"hover": false, "coarse": true}
	events := []map[string]any{
		{"type": "pointerdown", "pointer": "touch", "trusted": true, "on": "plain"},
		{"type": "pointerup", "pointer": "touch", "trusted": true, "on": "plain"},
		{"type": "mouseover", "pointer": nil, "trusted": true, "on": "plain"},
		{"type": "mousedown", "pointer": nil, "trusted": true, "on": "plain"},
		{"type": "mouseup", "pointer": nil, "trusted": true, "on": "plain"},
		{"type": "click", "pointer": "touch", "trusted": true, "on": "plain"},
	}
	return tapFixture{
		events: events,
		plain: map[string]any{
			"hover":        true,
			"focus":        true,
			"focusVisible": false,
			"background":   "rgb(0, 118, 223)",
		},
		gated: map[string]any{
			"hover":        true,
			"focus":        true,
			"focusVisible": false,
			"background":   "rgb(0, 113, 227)",
		},
		elsewhere: map[string]any{
			"after": "elsewhere",
			"media": media,
			"gated": map[string]any{"hover": false},
		},
		menu: map[string]any{
			"after":    "menu-button",
			"media":    media,
			"menuOpen": true,
		},
		closed: map[string]any{
			"after":    "menu-close",
			"media":    media,
			"menuOpen": false,
		},
	}
}

// the reports as the page's JSON reads: written in Go's maps for its cases to change one value each
func (f tapFixture) recorded() ojson.Value {
	return pageJSON(f.reports())
}

func pageJSON(value any) ojson.Value {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	parsed, err := ojson.Parse(raw)
	if err != nil {
		panic(err)
	}
	return parsed
}

func (f tapFixture) reports() []any {
	media := map[string]any{"hover": false, "coarse": true}
	events := make([]any, len(f.events))
	for i, event := range f.events {
		events[i] = event
	}
	return []any{
		map[string]any{
			"after":  "plain",
			"media":  media,
			"events": events,
			"plain":  f.plain,
		},
		map[string]any{
			"after": "gated",
			"media": media,
			"plain": map[string]any{"hover": false},
			"gated": f.gated,
		},
		f.elsewhere,
		f.menu,
		f.closed,
	}
}

func TestClaimsOfHoldsATapsReportsToEveryClaim(t *testing.T) {
	claims := claimsOf(passingFixture().recorded())
	if len(claims) != 7 {
		t.Fatalf("len(claimsOf) = %d, want 7", len(claims))
	}
	wantNames := []string{
		"a tap is a touch: its pointerdown and pointerup `touch` and trusted, then mouseover, mousedown, mouseup and a click on the button",
		"the screen has no hover: (hover: hover) does not match, (pointer: coarse) does",
		"the tapped button is left hovered (:hover 800ms on), and a hover rule of its own shows there (apple.com's way: #0076df)",
		"a hover behind (hover: hover) does not: the tapped button hovered, at its rest #0071e3 (ciderui's way)",
		"no focus ring after a tap: :focus-visible on neither button",
		"the menu's button opens its popover by a tap",
		"its close button, tapped, closes it",
	}
	for i, item := range claims {
		if !item.OK {
			t.Errorf("claim[%d] (%s) = false, want true", i, item.Text)
		}
		if item.Text != wantNames[i] {
			t.Errorf("claim[%d].Text = %q, want %q", i, item.Text, wantNames[i])
		}
	}
}

func TestClaimsOfFailsTheOneClaimAReportBreaks(t *testing.T) {
	cases := []struct {
		name      string
		mutate    func(fix *tapFixture)
		failIndex int
	}{
		{
			name: "mouse pointer instead of touch",
			mutate: func(fix *tapFixture) {
				fix.events[0]["pointer"] = "mouse"
			},
			failIndex: 0,
		},
		{
			name: "untrusted click event",
			mutate: func(fix *tapFixture) {
				fix.events[5]["trusted"] = false
			},
			failIndex: 0,
		},
		{
			name: "the mouseover on another element",
			mutate: func(fix *tapFixture) {
				fix.events[2]["on"] = "gated"
			},
			failIndex: 0,
		},
		{
			name: "no pointerup",
			mutate: func(fix *tapFixture) {
				fix.events[1]["type"] = "pointercancel"
			},
			failIndex: 0,
		},
		{
			name: "pointer media not coarse",
			mutate: func(fix *tapFixture) {
				fix.elsewhere["media"] = map[string]any{"hover": false, "coarse": false}
			},
			failIndex: 1,
		},
		{
			name: "plain button not left hovered",
			mutate: func(fix *tapFixture) {
				fix.plain["hover"] = false
			},
			failIndex: 2,
		},
		{
			name: "gated button not left hovered",
			mutate: func(fix *tapFixture) {
				fix.gated["hover"] = false
			},
			failIndex: 3,
		},
		{
			name: "focus-visible ring shown on plain button",
			mutate: func(fix *tapFixture) {
				fix.plain["focusVisible"] = true
			},
			failIndex: 4,
		},
		{
			name: "menu open in a report of another tap",
			mutate: func(fix *tapFixture) {
				fix.menu["after"] = "elsewhere"
			},
			failIndex: 5,
		},
		{
			name: "menu shut in a report of another tap",
			mutate: func(fix *tapFixture) {
				fix.closed["after"] = "menu-button"
			},
			failIndex: 6,
		},
		{
			name: "close report with no word of the menu",
			mutate: func(fix *tapFixture) {
				delete(fix.closed, "menuOpen")
			},
			failIndex: 6,
		},
		{
			name: "hover media matches",
			mutate: func(fix *tapFixture) {
				fix.elsewhere["media"] = map[string]any{"hover": true, "coarse": true}
			},
			failIndex: 1,
		},
		{
			name: "plain button hover background missing",
			mutate: func(fix *tapFixture) {
				fix.plain["background"] = "rgb(0, 113, 227)"
			},
			failIndex: 2,
		},
		{
			name: "gated button took hover color",
			mutate: func(fix *tapFixture) {
				fix.gated["background"] = "rgb(0, 118, 223)"
			},
			failIndex: 3,
		},
		{
			name: "focus-visible ring shown on gated button",
			mutate: func(fix *tapFixture) {
				fix.gated["focusVisible"] = true
			},
			failIndex: 4,
		},
		{
			name: "menu button did not open popover",
			mutate: func(fix *tapFixture) {
				fix.menu["menuOpen"] = false
			},
			failIndex: 5,
		},
		{
			name: "menu close button did not close popover",
			mutate: func(fix *tapFixture) {
				fix.closed["menuOpen"] = true
			},
			failIndex: 6,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fix := passingFixture()
			tc.mutate(&fix)
			claims := claimsOf(fix.recorded())
			for i, item := range claims {
				want := i != tc.failIndex
				if item.OK != want {
					t.Errorf("claim[%d] (%s) = %v, want %v", i, item.Text, item.OK, want)
				}
			}
		})
	}
}

func TestClaimsOfWithNoReportsFailsEveryClaim(t *testing.T) {
	claims := claimsOf(nil)
	if len(claims) != 7 {
		t.Fatalf("len(claimsOf(nil)) = %d, want 7", len(claims))
	}
	wantOK := []bool{false, false, false, false, false, false, false}
	for i, want := range wantOK {
		if claims[i].OK != want {
			t.Errorf("claim[%d] = %v, want %v", i, claims[i].OK, want)
		}
	}
}

func TestTextWritesAStringBareUndefinedByNameAndTheRestAsJSON(t *testing.T) {
	cases := []struct {
		value ojson.Value
		want  string
	}{
		{value: nil, want: "undefined"},
		{value: ojson.Null{}, want: "undefined"},
		{value: ojson.String("plain"), want: "plain"},
		{value: ojson.Bool(true), want: "true"},
	}
	for _, tc := range cases {
		if got := text(tc.value); got != tc.want {
			t.Errorf("text(%#v) = %q, want %q", tc.value, got, tc.want)
		}
	}
}

func TestClaimsOfFindsEachReportByTheTapItCameAfter(t *testing.T) {
	reports := passingFixture().reports()
	slices.Reverse(reports)
	for i, item := range claimsOf(pageJSON(reports)) {
		if !item.OK {
			t.Errorf("claimsOf(the reports in reverse)[%d] (%s) = false, want true", i, item.Text)
		}
	}
}

func TestReportAfterIsTheReportOfTheTapOnAnIDAndNilForNone(t *testing.T) {
	reports := passingFixture().recorded()
	for _, id := range []string{"plain", "gated", "elsewhere", "menu-button", "menu-close"} {
		if got := ojson.At(reportAfter(reports, id), "after"); !ojson.Is(got, id) {
			t.Errorf("reportAfter(reports, %q).after = %v, want %q", id, got, id)
		}
	}
	if got := reportAfter(reports, "nowhere"); got != nil {
		t.Errorf("reportAfter(reports, %q) = %v, want nil", "nowhere", got)
	}
}

func TestTakeGivesTheReportThatCameOrFailsNamingTheWaitAndTheTap(t *testing.T) {
	reports := &probe.Reports{}
	reports.Add(ojson.String("plain's report"))
	if got, err := take(reports, reportWait, "plain"); err != nil || got != ojson.String("plain's report") {
		t.Errorf("take(reports holding plain's report, %s, %q) = (%v, %v), want (%q, nil)", reportWait, "plain", got, err, "plain's report")
	}
	if _, err := take(reports, 5*time.Millisecond, "gated"); err == nil || err.Error() != "no report 5ms after tapping gated" {
		t.Errorf("take(reports holding nothing, 5ms, %q) error = %v, want %q", "gated", err, "no report 5ms after tapping gated")
	}
}

func TestRunRefusesSafariNamingTheBrowsersItTakes(t *testing.T) {
	t.Setenv("BROWSER", "safari")
	held, err := run(kit.Repo{})
	if want := "no browser safari: chromium, chrome, firefox or ios"; err == nil || err.Error() != want {
		t.Errorf("run() with BROWSER=safari: error %v, want %s", err, want)
	}
	if held {
		t.Errorf("run() with BROWSER=safari = true, want false")
	}
}

func TestRunRefusesToStartWithNoBrowserNamed(t *testing.T) {
	t.Setenv("BROWSER", "")
	pass, err := run(kit.Repo{})
	if !errors.Is(err, probe.ErrNoBrowser) {
		t.Errorf("run() with BROWSER empty: error %v, want probe.ErrNoBrowser", err)
	}
	if pass {
		t.Errorf("run() with BROWSER empty = true, want false")
	}
}
