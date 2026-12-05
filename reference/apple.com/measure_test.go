package main

import (
	"fmt"
	"testing"

	"github.com/at-least/ciderui/internal/pagespec"
)

// @invariant: strip holds strip to the Node probe's: each want is what its strip gave. The head as a result
// records it without the page's words
func TestStrip(t *testing.T) {
	cases := []struct{ name, head, want string }{
		{name: "a labelled element", head: `<nav id="g" aria-label="Global">x</nav>`, want: `<nav id="g" aria-label="…"></nav>`},
		{name: "two attributes and a cut one", head: `<a title="Hi there" alt="A">b</a><img placeholder="cut`, want: `<a title="…" alt="…"></a><img placeholder="…`},
		{name: "an empty label is no word", head: `<p class="x">text<span aria-label="">y`, want: `<p class="x"><span aria-label="">`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := strip(tc.head); got != tc.want {
				t.Errorf("strip(%q) = %q, want %q", tc.head, got, tc.want)
			}
		})
	}
}

// @invariant: action holds action to what the browser loop performed for each field: every kind, both
// refusals, the first kind a probe names alone, and a point over a selector
func TestAction(t *testing.T) {
	at := pagespec.At(120, 44)
	cases := []struct {
		name    string
		probe   pagespec.Probe
		clicked bool
		touch   bool
		want    string
		wantErr string
	}{
		{name: "no action field", probe: pagespec.Probe{Name: "p"}, clicked: false, touch: false, wantErr: "", want: `none "" - [] false`},
		{name: "hover", probe: pagespec.Probe{Name: "p", Hover: ".a"}, clicked: false, touch: false, wantErr: "", want: `hover ".a" - [] true`},
		{name: "hover at a later width", probe: pagespec.Probe{Name: "p", Hover: ".a"}, clicked: true, touch: false, wantErr: "", want: `hover ".a" - [] false`},
		{name: "hover at a point over a selector", probe: pagespec.Probe{Name: "p", Hover: ".a", HoverAt: at}, clicked: false, touch: false, wantErr: "", want: `hover ".a" [120 44] [] true`},
		{name: "a point alone hovers", probe: pagespec.Probe{Name: "p", HoverAt: at}, clicked: false, touch: false, wantErr: "", want: `hover "" [120 44] [] true`},
		{name: "hover and click: hover alone", probe: pagespec.Probe{Name: "p", Hover: ".a", Click: ".c"}, clicked: false, touch: false, wantErr: "", want: `hover ".a" - [] true`},
		{name: "hover and click at a later width", probe: pagespec.Probe{Name: "p", Hover: ".a", Click: ".c"}, clicked: true, touch: false, wantErr: "", want: `hover ".a" - [] false`},
		{name: "a hover on a touch spec", probe: pagespec.Probe{Name: "p", Hover: ".a"}, clicked: false, touch: true, wantErr: "p: a hover on a touch spec", want: ""},
		{name: "a hover on a touch spec at a later width", probe: pagespec.Probe{Name: "p", Hover: ".a"}, clicked: true, touch: true, wantErr: "p: a hover on a touch spec", want: ""},
		{name: "tap", probe: pagespec.Probe{Name: "p", Tap: ".b"}, clicked: false, touch: true, wantErr: "", want: `tap ".b" - [] true`},
		{name: "a tap at a later width", probe: pagespec.Probe{Name: "p", Tap: ".b"}, clicked: true, touch: true, wantErr: "", want: `none "" - [] false`},
		{name: "a tap on a spec that is not touch", probe: pagespec.Probe{Name: "p", Tap: ".b"}, clicked: false, touch: false, wantErr: "p: a tap on a spec that is not touch", want: ""},
		{name: "tap and type: tap alone", probe: pagespec.Probe{Name: "p", Tap: ".b", Type: []string{"m", "a"}}, clicked: false, touch: true, wantErr: "", want: `tap ".b" - [] true`},
		{name: "type", probe: pagespec.Probe{Name: "p", Type: []string{"m", "a"}}, clicked: false, touch: false, wantErr: "", want: `typing "" - [m a] true`},
		{name: "type and click: typing alone", probe: pagespec.Probe{Name: "p", Type: []string{"m"}, Click: ".c"}, clicked: false, touch: false, wantErr: "", want: `typing "" - [m] true`},
		{name: "click", probe: pagespec.Probe{Name: "p", Click: ".c"}, clicked: false, touch: false, wantErr: "", want: `click ".c" - [] true`},
		{name: "a click at a later width", probe: pagespec.Probe{Name: "p", Click: ".c"}, clicked: true, touch: false, wantErr: "", want: `none "" - [] false`},
		{name: "click at a point over a selector", probe: pagespec.Probe{Name: "p", Click: ".c", ClickAt: at}, clicked: false, touch: false, wantErr: "", want: `click ".c" [120 44] [] true`},
	}
	kinds := []string{"none", "hover", "tap", "typing", "click"}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := action(tc.probe, tc.clicked, tc.touch)
			switch {
			case tc.wantErr != "":
				if err == nil || err.Error() != tc.wantErr {
					t.Errorf("action(%+v, %t, %t) error = %v, want %q", tc.probe, tc.clicked, tc.touch, err, tc.wantErr)
				}
			case err != nil:
				t.Errorf("action(%+v, %t, %t) error = %v, want none", tc.probe, tc.clicked, tc.touch, err)
			default:
				point := "-"
				if got.at != nil {
					point = fmt.Sprint(got.at(390))
				}
				if want := fmt.Sprintf("%s %q %s %v %t", kinds[got.kind], got.target, point, got.keys, got.first); want != tc.want {
					t.Errorf("action(%+v, %t, %t) = %s, want %s", tc.probe, tc.clicked, tc.touch, want, tc.want)
				}
			}
		})
	}
}
