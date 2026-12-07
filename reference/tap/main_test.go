package main

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/at-least/ciderui/internal/ojson"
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

func TestClaimsOfPass(t *testing.T) {
	claims := claimsOf(passingFixture().recorded())
	if len(claims) != 7 {
		t.Fatalf("len(claimsOf) = %d, want 7", len(claims))
	}
	for i, item := range claims {
		if !item.ok {
			t.Errorf("claim[%d] (%s) = false, want true", i, item.name)
		}
	}
}

func TestClaimsOfFailures(t *testing.T) {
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

func TestClaimsOfEmpty(t *testing.T) {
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

func TestValueHelpers(t *testing.T) {
	nested := []any{map[string]any{"a": "ok"}}
	if got := at(nested, 0, "a"); got != "ok" {
		t.Errorf("at(nested, 0, \"a\") = %v, want %q", got, "ok")
	}
	if got := at(nested, -1, "a"); got != nil {
		t.Errorf("at(nested, -1, \"a\") = %v, want nil", got)
	}
	if got := at(nested, 2, "a"); got != nil {
		t.Errorf("at(nested, 2, \"a\") = %v, want nil", got)
	}

	if truthy(nil) || truthy(false) || truthy("") || truthy(float64(0)) || truthy(math.NaN()) {
		t.Errorf("falsy values reported truthy")
	}
	if !truthy(true) || !truthy("x") || !truthy(float64(1)) || !truthy(map[string]any{}) {
		t.Errorf("truthy values reported falsy")
	}

	if got := text(nil); got != "undefined" {
		t.Errorf("text(nil) = %q, want %q", got, "undefined")
	}
	if got := text("plain"); got != "plain" {
		t.Errorf("text(\"plain\") = %q, want %q", got, "plain")
	}
	if got := text(true); got != "true" {
		t.Errorf("text(true) = %q, want %q", got, "true")
	}

	decoded, err := js(ojson.Array{ojson.Object{{Key: "ok", Value: ojson.Bool(true)}}})
	if err != nil {
		t.Fatalf("js() error = %v, want nil", err)
	}
	if got := at(list(decoded), 0, "ok"); got != true {
		t.Errorf("at(list(decoded), 0, \"ok\") = %v, want true", got)
	}
}

// take gives the report the page sent after a tap as it comes, and waits the wait it is given before it
// gives up, naming the wait and what was tapped
func TestTake(t *testing.T) {
	reports := make(chan ojson.Value, 1)
	reports <- ojson.String("plain's report")
	got, err := take(reports, reportWait, "plain")
	if err != nil || got != ojson.String("plain's report") {
		t.Errorf("take(a channel holding plain's report, %s, %q) = (%v, %v), want (%q, nil)", reportWait, "plain", got, err, "plain's report")
	}
	if _, err := take(reports, 5*time.Millisecond, "gated"); err == nil || err.Error() != "no report 5ms after tapping gated" {
		t.Errorf("take(a channel holding nothing, 5ms, %q) error = %v, want %q", "gated", err, "no report 5ms after tapping gated")
	}
	began := time.Now()
	if _, err := take(reports, 150*time.Millisecond, "gated"); err == nil || err.Error() != "no report 150ms after tapping gated" {
		t.Errorf("take(a channel holding nothing, 150ms, %q) error = %v, want %q", "gated", err, "no report 150ms after tapping gated")
	}
	if waited := time.Since(began); waited < 150*time.Millisecond {
		t.Errorf("take(a channel holding nothing, 150ms, %q) gave up after %s, want no sooner than 150ms", "gated", waited)
	}
}

// arrived takes each report the page has sent, in the order it came, and waits for none
func TestArrived(t *testing.T) {
	reports := make(chan ojson.Value, len(steps))
	if got := arrived(reports); string(ojson.MarshalCompact(got)) != "[]" {
		t.Errorf("arrived(a channel holding nothing) = %s, want []", ojson.MarshalCompact(got))
	}
	reports <- ojson.String("plain")
	reports <- ojson.String("gated")
	want := ojson.Array{ojson.String("plain"), ojson.String("gated")}
	if got := arrived(reports); !slices.Equal(got, want) {
		t.Errorf("arrived(a channel holding two reports) = %s, want %s", ojson.MarshalCompact(got), ojson.MarshalCompact(want))
	}
}
