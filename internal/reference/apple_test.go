package reference

import "testing"

// a page's record as a test reads it: a style at two widths, a style under a state, a picture, and
// a probe with a box, with a box at no position and with no box
var home = Page{
	Name: "home",
	Widths: []Width{
		{
			Width: 390,
			Probes: []Probe{
				{Name: "hero", Styles: []Style{{Name: "color", Text: "rgb(0, 0, 0)"}}},
			},
		},
		{
			Width: 1200,
			Probes: []Probe{
				{Name: "hero", Styles: []Style{{Name: "color", Text: "rgb(29, 29, 31)"}}},
				{
					Name:   "cta",
					Styles: []Style{{Name: "color", Text: "rgb(0, 113, 227)"}},
					States: []State{{Name: "hover", Styles: []Style{{Name: "color", Text: "rgb(0, 119, 237)"}}}},
				},
				{Name: "icon", Styles: []Style{{Name: "background-image", Image: &Image{ViewBox: "0 0 10 10"}}}},
				{Name: "card", Box: &Box{Width: 200, Height: 44, At: &Position{Top: 12, Left: 30}}},
				{Name: "no-box"},
				{Name: "no-position", Box: &Box{Width: 100, Height: 40}},
				{Name: "with-box", Box: &Box{Width: 100, Height: 40, At: &Position{Top: 10, Left: 20}}},
			},
		},
	},
}

// Value gives the property the probe measured at that width, at rest
func TestPageValueReadsTheMeasuredStyleAtTheWidth(t *testing.T) {
	cases := []struct {
		width int
		want  string
	}{
		{width: 1200, want: "rgb(29, 29, 31)"},
		{width: 390, want: "rgb(0, 0, 0)"},
	}
	for _, tc := range cases {
		got, err := home.Value("hero", tc.width, "color")
		if err != nil {
			t.Errorf("Page.Value(hero, %d, color) = (%q, %v), want (%q, no error)", tc.width, got, err, tc.want)
			continue
		}
		if got != tc.want {
			t.Errorf("Page.Value(hero, %d, color) = %q, want %q", tc.width, got, tc.want)
		}
	}
}

// a width, a probe or a property the record lacks is an error naming the page, the probe and it
func TestPageValueRefusesWhatTheRecordLacksNamingIt(t *testing.T) {
	cases := []struct {
		width       int
		probe, prop string
		want        string
	}{
		{width: 900, probe: "hero", prop: "color", want: "reference home has no width 900"},
		{width: 1200, probe: "footer", prop: "color", want: "reference home:footer has nothing at 1200px"},
		{width: 1200, probe: "hero", prop: "font-size", want: "reference home:hero has no font-size at 1200px"},
	}
	for _, tc := range cases {
		got, err := home.Value(tc.probe, tc.width, tc.prop)
		if err == nil || err.Error() != tc.want {
			t.Errorf("Page.Value(%s, %d, %s) = (%q, %v), want the error %q", tc.probe, tc.width, tc.prop, got, err, tc.want)
		}
	}
}

// StateValue gives the property the probe measured with the state forced, and a state the record
// lacks is an error naming it
func TestPageStateValueReadsTheStyleOfTheStateItNames(t *testing.T) {
	got, err := home.StateValue("cta", 1200, "hover", "color")
	if err != nil || got != "rgb(0, 119, 237)" {
		t.Errorf("Page.StateValue(cta, 1200, hover, color) = (%q, %v), want (%q, no error)", got, err, "rgb(0, 119, 237)")
	}
	if got, err := home.StateValue("cta", 1200, "focus", "color"); err == nil || err.Error() != "reference home:cta:focus has no color at 1200px" {
		t.Errorf("Page.StateValue(cta, 1200, focus, color) = (%q, %v), want the error %q", got, err, "reference home:cta:focus has no color at 1200px")
	}
}

// a property recorded as a picture is an error saying so, not its empty text
func TestPageValueRefusesAPictureAsText(t *testing.T) {
	got, err := home.Value("icon", 1200, "background-image")
	if err == nil || err.Error() != "reference home:icon's background-image at 1200px is a picture, not text" {
		t.Errorf("Page.Value(icon, 1200, background-image) = (%q, %v), want the error %q", got, err, "reference home:icon's background-image at 1200px is a picture, not text")
	}
}

// Value gives the box's sides at rest in px, the right edge as left plus width
func TestPageValueReadsTheBoxAtRest(t *testing.T) {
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
	for _, tc := range cases {
		got, err := home.Value("card", 1200, tc.prop)
		if err != nil {
			t.Errorf("Page.Value(card, 1200, %s) = (%q, %v), want (%q, no error)", tc.prop, got, err, tc.want)
			continue
		}
		if got != tc.want {
			t.Errorf("Page.Value(card, 1200, %s) = %q, want %q", tc.prop, got, tc.want)
		}
	}
}

// a box property is an error where the probe has no box, no position, or is read with a state
// forced: the box was recorded at rest only
func TestPageValueRefusesABoxPropertyThatWasNotRecorded(t *testing.T) {
	got, err := home.Value("no-box", 1200, "box-width")
	if err == nil || err.Error() != "reference home:no-box has no box-width at 1200px" {
		t.Errorf("Page.Value(no-box, 1200, box-width) = (%q, %v), want the error %q", got, err, "reference home:no-box has no box-width at 1200px")
	}
	got, err = home.Value("no-position", 1200, "box-top")
	if err == nil || err.Error() != "reference home:no-position has no box-top at 1200px" {
		t.Errorf("Page.Value(no-position, 1200, box-top) = (%q, %v), want the error %q", got, err, "reference home:no-position has no box-top at 1200px")
	}
	got, err = home.StateValue("with-box", 1200, "hover", "box-width")
	if err == nil || err.Error() != "reference home:with-box has no hover box-width at 1200px" {
		t.Errorf("Page.StateValue(with-box, 1200, hover, box-width) = (%q, %v), want the error %q", got, err, "reference home:with-box has no hover box-width at 1200px")
	}
}
