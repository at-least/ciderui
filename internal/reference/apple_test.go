package reference

import (
	"strings"
	"testing"
)

func TestPageValueReadsMeasuredStyle(t *testing.T) {
	page := Page{
		Name: "home",
		Widths: []Width{
			{
				Width: 390,
				Probes: []Probe{
					{
						Name:   "hero",
						Styles: []Style{{Name: "color", Text: "rgb(0, 0, 0)"}},
					},
				},
			},
			{
				Width: 1200,
				Probes: []Probe{
					{
						Name:   "hero",
						Styles: []Style{{Name: "color", Text: "rgb(29, 29, 31)"}},
					},
				},
			},
		},
	}

	got, err := page.Value("hero", 1200, "color", "")
	if err != nil {
		t.Fatalf("Page.Value(hero, 1200, color) failed: %v", err)
	}
	want := "rgb(29, 29, 31)"
	if got != want {
		t.Errorf("Page.Value(hero, 1200, color) = %q, want %q", got, want)
	}

	if _, err := page.Value("hero", 900, "color", ""); err == nil || !strings.Contains(err.Error(), "no width 900") {
		t.Errorf("Page.Value missing width error = %v, want missing width 900", err)
	}
	if _, err := page.Value("footer", 1200, "color", ""); err == nil || !strings.Contains(err.Error(), "has nothing at 1200px") {
		t.Errorf("Page.Value missing probe error = %v, want missing probe", err)
	}
	if _, err := page.Value("hero", 1200, "font-size", ""); err == nil || !strings.Contains(err.Error(), "has no font-size") {
		t.Errorf("Page.Value missing property error = %v, want missing font-size", err)
	}
}

func TestPageValueReadsForcedStateStyle(t *testing.T) {
	page := Page{
		Name: "home",
		Widths: []Width{
			{
				Width: 1200,
				Probes: []Probe{
					{
						Name:   "cta",
						Styles: []Style{{Name: "color", Text: "rgb(0, 113, 227)"}},
						States: []State{
							{
								Name:   "hover",
								Styles: []Style{{Name: "color", Text: "rgb(0, 119, 237)"}},
							},
						},
					},
				},
			},
		},
	}

	got, err := page.Value("cta", 1200, "color", "hover")
	if err != nil {
		t.Fatalf("Page.Value(cta, 1200, color, hover) failed: %v", err)
	}
	want := "rgb(0, 119, 237)"
	if got != want {
		t.Errorf("Page.Value(cta, 1200, color, hover) = %q, want %q", got, want)
	}

	if _, err := page.Value("cta", 1200, "color", "focus"); err == nil || !strings.Contains(err.Error(), ":focus has no color") {
		t.Errorf("Page.Value missing state error = %v, want missing :focus color", err)
	}
}

func TestPageValueRejectsImageStyleAsText(t *testing.T) {
	page := Page{
		Name: "home",
		Widths: []Width{
			{
				Width: 1200,
				Probes: []Probe{
					{
						Name: "icon",
						Styles: []Style{
							{
								Name:  "background-image",
								Image: &Image{ViewBox: "0 0 10 10"},
							},
						},
					},
				},
			},
		},
	}

	if _, err := page.Value("icon", 1200, "background-image", ""); err == nil || !strings.Contains(err.Error(), "is a picture, not text") {
		t.Errorf("Page.Value on image style = %v, want picture-not-text error", err)
	}
}

func TestPageValueReadsBoxGeometry(t *testing.T) {
	page := Page{
		Name: "home",
		Widths: []Width{
			{
				Width: 1200,
				Probes: []Probe{
					{
						Name: "card",
						Box: &Box{
							Width:  200,
							Height: 44,
							At:     &Position{Top: 12, Left: 30},
						},
					},
				},
			},
		},
	}

	cases := []struct {
		prop string
		want string
	}{
		{prop: "box-width", want: "200px"},
		{prop: "box-height", want: "44px"},
		{prop: "box-top", want: "12px"},
		{prop: "box-left", want: "30px"},
		{prop: "box-right", want: "230px"},
	}
	for _, entry := range cases {
		got, err := page.Value("card", 1200, entry.prop, "")
		if err != nil {
			t.Errorf("Page.Value(card, 1200, %s) failed: %v", entry.prop, err)
			continue
		}
		if got != entry.want {
			t.Errorf("Page.Value(card, 1200, %s) = %q, want %q", entry.prop, got, entry.want)
		}
	}
}

func TestPageValueRejectsUnavailableBoxGeometry(t *testing.T) {
	page := Page{
		Name: "home",
		Widths: []Width{
			{
				Width: 1200,
				Probes: []Probe{
					{
						Name: "no-box",
					},
					{
						Name: "no-position",
						Box:  &Box{Width: 100, Height: 40},
					},
					{
						Name: "with-box",
						Box:  &Box{Width: 100, Height: 40, At: &Position{Top: 10, Left: 20}},
					},
				},
			},
		},
	}

	if _, err := page.Value("no-box", 1200, "box-width", ""); err == nil || !strings.Contains(err.Error(), "has no box-width") {
		t.Errorf("Page.Value nil box = %v, want missing box-width error", err)
	}
	if _, err := page.Value("no-position", 1200, "box-top", ""); err == nil || !strings.Contains(err.Error(), "has no box-top") {
		t.Errorf("Page.Value nil box position = %v, want missing box-top error", err)
	}
	if _, err := page.Value("with-box", 1200, "box-width", "hover"); err == nil || !strings.Contains(err.Error(), "has no hover box-width") {
		t.Errorf("Page.Value box in forced state = %v, want missing hover box-width error", err)
	}
}
