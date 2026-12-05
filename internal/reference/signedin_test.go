package reference

import (
	"strings"
	"testing"
)

// @external: a signed-in page's hover menu as its record holds it: one probe with a style and a box, one with neither
var hoverMenu = SignedInPage{
	Name: "hover-menu",
	Probes: []SignedInProbe{
		{
			Name:   "menu.item",
			Styles: []Style{{Name: "color", Text: "rgb(0, 0, 0)"}},
			Box:    &Box{Width: 225.5, Height: 36},
		},
		{
			Name: "menu.label",
		},
	},
}

// @invariant: a signed-in page's value is the probe's measured text, or its box's side in px
func TestSignedInPageValueReadsAStyleOrABoxSide(t *testing.T) {
	cases := []struct {
		probe, prop, want string
	}{
		{probe: "menu.item", prop: "color", want: "rgb(0, 0, 0)"},
		{probe: "menu.item", prop: "box-width", want: "225.5px"},
		{probe: "menu.item", prop: "box-height", want: "36px"},
	}
	for _, entry := range cases {
		got, err := hoverMenu.Value(entry.probe, entry.prop)
		if err != nil {
			t.Errorf("SignedInPage.Value(%s, %s) failed: %v", entry.probe, entry.prop, err)
			continue
		}
		if got != entry.want {
			t.Errorf("SignedInPage.Value(%s, %s) = %q, want %q", entry.probe, entry.prop, got, entry.want)
		}
	}
}

// @invariant: what the record lacks is an error naming it: a box, a property, a probe
func TestSignedInPageValueRefusesWhatTheRecordLacks(t *testing.T) {
	cases := []struct {
		probe, prop, wantErr string
	}{
		{probe: "menu.label", prop: "box-height", wantErr: "has no box"},
		{probe: "menu.item", prop: "font-size", wantErr: "has no font-size"},
		{probe: "missing", prop: "color", wantErr: "has no probe missing"},
	}
	for _, entry := range cases {
		if got, err := hoverMenu.Value(entry.probe, entry.prop); err == nil || !strings.Contains(err.Error(), entry.wantErr) {
			t.Errorf("SignedInPage.Value(%s, %s) = (%q, %v), want an error saying %q", entry.probe, entry.prop, got, err, entry.wantErr)
		}
	}
}

// @invariant: a token is read by its name without the --tb- prefix
func TestSignedInPageTokenReadsTheTokenByItsBareName(t *testing.T) {
	page := SignedInPage{Name: "tokens", Tokens: []Token{{Name: "--tb-accent", Value: "rgb(0, 113, 227)"}}}
	if got, err := page.Token("accent"); err != nil || got != "rgb(0, 113, 227)" {
		t.Errorf("SignedInPage.Token(accent) = (%q, %v), want (\"rgb(0, 113, 227)\", nil)", got, err)
	}
}

// @invariant: a token the record lacks is an error naming the prefixed name
func TestSignedInPageTokenRefusesATokenTheRecordLacks(t *testing.T) {
	page := SignedInPage{Name: "tokens"}
	if got, err := page.Token("missing"); err == nil || !strings.Contains(err.Error(), "has no --tb-missing") {
		t.Errorf("SignedInPage.Token(missing) = (%q, %v), want an error saying it has no --tb-missing", got, err)
	}
}

// @invariant: a measured length is written as JavaScript prints it, every digit: a check compares text with text
func TestPxWritesALengthWithEveryDigit(t *testing.T) {
	cases := []struct {
		value float64
		want  string
	}{
		{value: 24, want: "24px"},
		{value: 225.5, want: "225.5px"},
	}
	for _, tc := range cases {
		if got := px(tc.value); got != tc.want {
			t.Errorf("px(%v) = %q, want %q", tc.value, got, tc.want)
		}
	}
	sum := 0.1
	sum += 0.2
	if got := px(sum); got != "0.30000000000000004px" {
		t.Errorf("px(0.1 + 0.2) = %q, want 0.30000000000000004px: every digit of what was measured", got)
	}
}
