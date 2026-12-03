package reference

import (
	"strings"
	"testing"
)

func TestSignedInPageValueReadsStyleAndBox(t *testing.T) {
	page := SignedInPage{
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

	cases := []struct {
		probe string
		prop  string
		want  string
	}{
		{probe: "menu.item", prop: "color", want: "rgb(0, 0, 0)"},
		{probe: "menu.item", prop: "box-width", want: "225.5px"},
		{probe: "menu.item", prop: "box-height", want: "36px"},
	}
	for _, entry := range cases {
		got, err := page.Value(entry.probe, entry.prop)
		if err != nil {
			t.Errorf("SignedInPage.Value(%s, %s) failed: %v", entry.probe, entry.prop, err)
			continue
		}
		if got != entry.want {
			t.Errorf("SignedInPage.Value(%s, %s) = %q, want %q", entry.probe, entry.prop, got, entry.want)
		}
	}

	if _, err := page.Value("menu.label", "box-height"); err == nil || !strings.Contains(err.Error(), "has no box") {
		t.Errorf("SignedInPage.Value nil box = %v, want missing box error", err)
	}
	if _, err := page.Value("menu.item", "font-size"); err == nil || !strings.Contains(err.Error(), "has no font-size") {
		t.Errorf("SignedInPage.Value missing property = %v, want missing font-size error", err)
	}
	if _, err := page.Value("missing", "color"); err == nil || !strings.Contains(err.Error(), "has no probe missing") {
		t.Errorf("SignedInPage.Value missing probe = %v, want missing probe error", err)
	}
}

func TestSignedInPageTokenReadsPrefixedToken(t *testing.T) {
	page := SignedInPage{
		Name: "tokens",
		Tokens: []Token{
			{Name: "--tb-accent", Value: "rgb(0, 113, 227)"},
		},
	}

	got, err := page.Token("accent")
	if err != nil {
		t.Fatalf("SignedInPage.Token(accent) failed: %v", err)
	}
	want := "rgb(0, 113, 227)"
	if got != want {
		t.Errorf("SignedInPage.Token(accent) = %q, want %q", got, want)
	}

	if _, err := page.Token("missing"); err == nil || !strings.Contains(err.Error(), "has no --tb-missing") {
		t.Errorf("SignedInPage.Token(missing) = %v, want missing --tb-missing error", err)
	}
}
