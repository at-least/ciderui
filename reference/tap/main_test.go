package main

import (
	"errors"
	"math"
	"testing"
	"time"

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

func (f tapFixture) recorded() []any {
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
		if !item.ok {
			t.Errorf("claim[%d] (%s) = false, want true", i, item.name)
		}
		if item.name != wantNames[i] {
			t.Errorf("claim[%d].name = %q, want %q", i, item.name, wantNames[i])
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
				if item.ok != want {
					t.Errorf("claim[%d] (%s) = %v, want %v", i, item.name, item.ok, want)
				}
			}
		})
	}
}

func TestClaimsOfWithNoReportsFailsEveryClaimThatNeedsOne(t *testing.T) {
	claims := claimsOf(nil)
	if len(claims) != 7 {
		t.Fatalf("len(claimsOf(nil)) = %d, want 7", len(claims))
	}
	wantOK := []bool{false, true, false, false, true, false, false}
	for i, want := range wantOK {
		if claims[i].ok != want {
			t.Errorf("claim[%d] = %v, want %v", i, claims[i].ok, want)
		}
	}
}

func TestAtFollowsAPathAndIsNilOutsideAList(t *testing.T) {
	nested := []any{map[string]any{"a": "ok"}}
	cases := []struct {
		name string
		path []any
		want any
	}{
		{name: "an item's key", path: []any{0, "a"}, want: "ok"},
		{name: "before the list", path: []any{-1, "a"}, want: nil},
		{name: "one past the list's end", path: []any{1, "a"}, want: nil},
		{name: "far past the list's end", path: []any{2, "a"}, want: nil},
		{name: "a key the item has not", path: []any{0, "b"}, want: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := at(nested, tc.path...); got != tc.want {
				t.Errorf("at(nested, %v) = %v, want %v", tc.path, got, tc.want)
			}
		})
	}
}

func TestTruthyIsJavaScriptsTruthiness(t *testing.T) {
	cases := []struct {
		name  string
		value any
		want  bool
	}{
		{name: "undefined", value: nil, want: false},
		{name: "false", value: false, want: false},
		{name: "the empty string", value: "", want: false},
		{name: "zero", value: float64(0), want: false},
		{name: "NaN", value: math.NaN(), want: false},
		{name: "true", value: true, want: true},
		{name: "a string", value: "x", want: true},
		{name: "a number", value: float64(1), want: true},
		{name: "an empty object", value: map[string]any{}, want: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := truthy(tc.value); got != tc.want {
				t.Errorf("truthy(%#v) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

func TestTextWritesAStringBareUndefinedByNameAndTheRestAsJSON(t *testing.T) {
	cases := []struct {
		value any
		want  string
	}{
		{value: nil, want: "undefined"},
		{value: "plain", want: "plain"},
		{value: true, want: "true"},
	}
	for _, tc := range cases {
		if got := text(tc.value); got != tc.want {
			t.Errorf("text(%#v) = %q, want %q", tc.value, got, tc.want)
		}
	}
}

func TestJSDecodesAValueIntoGosMapsAndLists(t *testing.T) {
	decoded, err := js(ojson.Array{ojson.Object{{Key: "ok", Value: ojson.Bool(true)}}})
	if err != nil {
		t.Fatalf("js([{ok: true}]): %v", err)
	}
	if got := at(list(decoded), 0, "ok"); got != true {
		t.Errorf("js([{ok: true}])[0].ok = %v, want true", got)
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

func TestRunRefusesToStartWithNoBrowserNamed(t *testing.T) {
	t.Setenv("BROWSER", "")
	pass, err := run()
	if !errors.Is(err, probe.ErrNoBrowser) {
		t.Errorf("run() with BROWSER empty: error %v, want probe.ErrNoBrowser", err)
	}
	if pass {
		t.Errorf("run() with BROWSER empty = true, want false")
	}
}
