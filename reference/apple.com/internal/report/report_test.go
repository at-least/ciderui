package report

import (
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/reference"
)

func TestLinesReportsEachProbesValuesAcrossTheWidthsAndOnlyThoseUnderAPrefix(t *testing.T) {
	demo := reference.Page{
		Name:     "demo",
		URL:      "https://www.apple.com/",
		FinalURL: "https://www.apple.com/",
		Browser:  "chromium 130",
		Date:     "2026-11-01",
		Widths: []reference.Width{
			{
				Width: 1600,
				Probes: []reference.Probe{
					{
						Name: "nav.link",
						HTML: "<a\tclass=\"link\">\u00a0</a>",
						Styles: []reference.Style{
							{Name: "color", Text: "rgb(0, 0, 0)"},
							{Name: "font-size", Text: "17px"},
							{Name: "background-image", Image: &reference.Image{
								ViewBox: "0 0 10 10",
								Shapes:  []reference.Shape{{Shape: "rect", Fill: "#000"}},
							}},
						},
						Box: &reference.Box{Width: 120.1235, Height: 44},
						States: []reference.State{
							{
								Name: "hover",
								Styles: []reference.Style{
									{Name: "color", Text: "rgb(0, 102, 204)"},
									{Name: "font-size", Text: "17px"},
									{Name: "transition-duration", Text: "0.2s"},
								},
							},
						},
					},
					{
						Name: "type.none",
						HTML: "<p></p>",
						Styles: []reference.Style{
							{Name: "font-size", Text: "17px"},
						},
					},
					{
						Name: "type.unused",
						HTML: "<p class=\"unused\"></p>",
						Styles: []reference.Style{
							{Name: "font-size", Text: "17px"},
						},
					},
				},
			},
			{
				Width: 390,
				Probes: []reference.Probe{
					{
						Name: "nav.link",
						HTML: "<a class=\"link\"></a>",
						Styles: []reference.Style{
							{Name: "color", Text: "rgb(0, 0, 0)"},
							{Name: "font-size", Text: "14px"},
							{Name: "background-image", Image: &reference.Image{
								ViewBox: "0 0 10 10",
								Shapes:  []reference.Shape{{Shape: "rect", Fill: "#000"}},
							}},
						},
						Box: &reference.Box{Width: 80, Height: 44},
						States: []reference.State{
							{
								Name: "hover",
								Styles: []reference.Style{
									{Name: "font-size", Text: "14px"},
								},
							},
						},
					},
					{
						Name: "type.none",
						HTML: "<p></p>",
						Styles: []reference.Style{
							{Name: "font-size", Text: "17px"},
						},
					},
					{
						Name: "type.unused",
						HTML: "<p class=\"unused\"></p>",
						Styles: []reference.Style{
							{Name: "font-size", Text: "17px"},
						},
					},
				},
			},
		},
	}

	all, err := Lines(demo, "")
	if err != nil {
		t.Fatalf("Lines(demo, \"\") error = %v, want nil", err)
	}
	wantAll := strings.Join([]string{
		"demo: https://www.apple.com/ chromium 130 2026-11-01",
		"",
		"nav.link  <a class=\"link\"> </a>",
		"  color                        all rgb(0, 0, 0)",
		"  font-size                    1600:17px  390:14px",
		`  background-image             all {"viewBox":"0 0 10 10","shapes":[{"shape":"rect","fill":"#000","stroke":""}]}`,
		"  box.width                    1600:120.124  390:80",
		"  box.height                   all 44",
		"  :hover color                 1600:rgb(0, 102, 204)  390:-",
		"",
		"type.none  <p></p>",
		"  font-size                    all 17px",
		"",
		"type.unused  NOT DEFINED HERE: reads as type.none at every width",
		"",
	}, "\n")
	if got := strings.Join(all, "\n") + "\n"; got != wantAll {
		t.Errorf("Lines(demo, \"\") =\n%s\nwant:\n%s", got, wantAll)
	}

	typed, err := Lines(demo, "type.")
	if err != nil {
		t.Fatalf("Lines(demo, \"type.\") error = %v, want nil", err)
	}
	wantPrefix := strings.Join([]string{
		"demo: https://www.apple.com/ chromium 130 2026-11-01",
		"",
		"type.none  <p></p>",
		"  font-size                    all 17px",
		"",
		"type.unused  NOT DEFINED HERE: reads as type.none at every width",
		"",
	}, "\n")
	if got := strings.Join(typed, "\n") + "\n"; got != wantPrefix {
		t.Errorf("Lines(demo, \"type.\") =\n%s\nwant:\n%s", got, wantPrefix)
	}
}

func TestLinesWritesNullForAWidthWhoseProbeReadNothing(t *testing.T) {
	partial := reference.Page{
		Name:     "partial",
		FinalURL: "https://www.apple.com/",
		Browser:  "chromium",
		Date:     "2026-11-01",
		Widths: []reference.Width{
			{
				Width: 1600,
				Probes: []reference.Probe{
					{
						Name:   "hero",
						HTML:   "<section></section>",
						Styles: []reference.Style{{Name: "display", Text: "block"}},
					},
				},
			},
			{
				Width: 390,
				Probes: []reference.Probe{
					{
						Name:    "hero",
						Missing: true,
					},
				},
			},
		},
	}

	got, err := Lines(partial, "")
	if err != nil {
		t.Fatalf("Lines(partial, \"\") error = %v, want nil", err)
	}
	want := strings.Join([]string{
		"partial: https://www.apple.com/ chromium 2026-11-01",
		"",
		"hero  <section></section>",
		"  display                      1600:block  390:null",
		"",
	}, "\n")
	if got := strings.Join(got, "\n") + "\n"; got != want {
		t.Errorf("Lines(partial, \"\") =\n%s\nwant:\n%s", got, want)
	}
}

func TestStyleValueIsAStylesTextOrWhatItsImageDraws(t *testing.T) {
	cases := []struct {
		name  string
		style reference.Style
		want  string
	}{
		{name: "text", style: reference.Style{Name: "color", Text: "rgb(0, 0, 0)"}, want: "rgb(0, 0, 0)"},
		{name: "empty text", style: reference.Style{Name: "color", Text: ""}, want: ""},
		{name: "image", style: reference.Style{Name: "background-image", Image: &reference.Image{
			ViewBox: "0 0 10 10",
			Shapes:  []reference.Shape{{Shape: "rect", Fill: "#000", Stroke: ""}},
		}}, want: `{"viewBox":"0 0 10 10","shapes":[{"shape":"rect","fill":"#000","stroke":""}]}`},
		{name: "image of no shape", style: reference.Style{Image: &reference.Image{ViewBox: "0 0 1 1"}}, want: `{"viewBox":"0 0 1 1","shapes":[]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := styleValue(tc.style); got != tc.want {
				t.Errorf("styleValue(%+v) = %q, want %q", tc.style, got, tc.want)
			}
		})
	}
}

func TestStyleOrGivesTheFirstStyleNamedOrTheAbsentValue(t *testing.T) {
	styles := []reference.Style{{Name: "color", Text: "rgb(0, 0, 0)"}, {Name: "font-size", Text: "17px"}}
	cases := []struct {
		name   string
		styles []reference.Style
		prop   string
		want   string
	}{
		{name: "held", styles: styles, prop: "font-size", want: "17px"},
		{name: "the first of two named alike", styles: append(slices.Clone(styles), reference.Style{Name: "color", Text: "red"}), prop: "color", want: "rgb(0, 0, 0)"},
		{name: "no style named", styles: styles, prop: "margin-top", want: "undefined"},
		{name: "no styles", styles: nil, prop: "color", want: "undefined"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := styleOr(tc.styles, tc.prop, "undefined"); got != tc.want {
				t.Errorf("styleOr(%v, %q, %q) = %q, want %q", tc.styles, tc.prop, "undefined", got, tc.want)
			}
		})
	}
	if got := styleOr(nil, "color", "-"); got != "-" {
		t.Errorf("styleOr(nil, %q, %q) = %q, want %q", "color", "-", got, "-")
	}
}

// a state's value is one the report reads where it differs from rest at any width: an image always does, two
// absent values never do, two texts by theirs
func TestDiffersIsJavaScriptsStrictInequalityOfTwoStylesValues(t *testing.T) {
	text := func(name, value string) []reference.Style { return []reference.Style{{Name: name, Text: value}} }
	image := []reference.Style{{Name: "mask", Image: &reference.Image{ViewBox: "0 0 1 1"}}}
	cases := []struct {
		name        string
		left, right []reference.Style
		prop        string
		want        bool
	}{
		{name: "both absent", left: nil, right: nil, prop: "color", want: false},
		{name: "absent against a text", left: nil, right: text("color", "red"), prop: "color", want: true},
		{name: "a text against absent", left: text("color", "red"), right: nil, prop: "color", want: true},
		{name: "equal texts", left: text("color", "red"), right: text("color", "red"), prop: "color", want: false},
		{name: "different texts", left: text("color", "red"), right: text("color", "blue"), prop: "color", want: true},
		{name: "an empty text is a value", left: text("color", ""), right: nil, prop: "color", want: true},
		{name: "the same image twice", left: image, right: []reference.Style{{Name: "mask", Image: &reference.Image{ViewBox: "0 0 1 1"}}}, prop: "mask", want: true},
		{name: "an image against a text", left: image, right: text("mask", "none"), prop: "mask", want: true},
		{name: "a text against an image", left: text("mask", "none"), right: image, prop: "mask", want: true},
		{name: "a style of another name beside it is no difference", left: []reference.Style{{Name: "color", Text: "red"}, {Name: "font-size", Text: "17px"}}, right: text("font-size", "17px"), prop: "font-size", want: false},
		{name: "an image against an empty text", left: image, right: text("mask", ""), prop: "mask", want: true},
		{name: "an empty text against an image", left: text("mask", ""), right: image, prop: "mask", want: true},
		{name: "the first of two named alike is the one compared", left: []reference.Style{{Name: "color", Text: "red"}, {Name: "color", Text: "blue"}}, right: text("color", "red"), prop: "color", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := differs(tc.left, tc.right, tc.prop); got != tc.want {
				t.Errorf("differs(%v, %v, %q) = %t, want %t", tc.left, tc.right, tc.prop, got, tc.want)
			}
		})
	}
}

func TestToFixed3RoundsATieAwayFromZeroAndWritesTheShortestNumber(t *testing.T) {
	cases := []struct {
		x    float64
		want string
	}{
		{x: 0, want: "0"},
		{x: 44, want: "44"},
		{x: 120.1234, want: "120.123"},
		{x: 120.1235, want: "120.124"},
		{x: 120.1225, want: "120.123"},
		{x: -0.0005, want: "-0.001"},
		{x: 1.2000, want: "1.2"},
	}
	for _, tc := range cases {
		if got := toFixed3(tc.x); got != tc.want {
			t.Errorf("toFixed3(%v) = %q, want %q", tc.x, got, tc.want)
		}
	}
}

func TestUTF16PrefixCutsAtUTF16CodeUnitsAndNeverInsideACharacter(t *testing.T) {
	cases := []struct {
		text     string
		maxUnits int
		want     string
	}{
		{text: "hello", maxUnits: 10, want: "hello"},
		{text: "hello", maxUnits: 3, want: "hel"},
		{text: "a😀b", maxUnits: 1, want: "a"},
		{text: "a😀b", maxUnits: 2, want: "a"},
		{text: "a😀b", maxUnits: 3, want: "a😀"},
		{text: "a😀b", maxUnits: 4, want: "a😀b"},
	}
	for _, tc := range cases {
		if got := utf16Prefix(tc.text, tc.maxUnits); got != tc.want {
			t.Errorf("utf16Prefix(%q, %d) = %q, want %q", tc.text, tc.maxUnits, got, tc.want)
		}
	}
}

func TestLinesRefusesAPrefixNoProbesNameBeginsWith(t *testing.T) {
	page := reference.Page{Name: "home", Widths: []reference.Width{{Width: 390, Probes: []reference.Probe{{Name: "nav.link", HTML: "<a>"}}}}}
	got, err := Lines(page, "type.")
	if err == nil || err.Error() != `home: no probe's name begins with "type."` {
		t.Errorf("Lines(home, %q) error = %v, want %q", "type.", err, `home: no probe's name begins with "type."`)
	}
	if len(got) != 0 {
		t.Errorf("Lines(home, %q) = %q, want no lines", "type.", got)
	}
}

// the same image at two widths is one value, read alike; a probe that read nothing at a width is null there,
// as is one the width does not read
func TestLinesReadsAlikeImagesAndWhatAWidthDidNotRead(t *testing.T) {
	image := func() *reference.Image {
		return &reference.Image{ViewBox: "0 0 1 1", Shapes: []reference.Shape{{Shape: "path", Fill: "", Stroke: "#000"}}}
	}
	page := reference.Page{
		Name:     "icons",
		FinalURL: "https://www.apple.com/",
		Browser:  "chromium 130",
		Date:     "2026-11-01",
		Widths: []reference.Width{
			{Width: 1600, Probes: []reference.Probe{
				{Name: "a", HTML: "<svg>", Styles: []reference.Style{{Name: "mask", Image: image()}, {Name: "color", Text: ""}}},
				{Name: "b", HTML: "<svg>", Styles: []reference.Style{{Name: "color", Text: "red"}}},
			}},
			{Width: 390, Probes: []reference.Probe{
				{Name: "a", HTML: "<svg>", Styles: []reference.Style{{Name: "mask", Image: image()}, {Name: "color", Text: "blue"}}},
				{Name: "b", Missing: true},
			}},
		},
	}
	got, err := Lines(page, "")
	if err != nil {
		t.Fatalf("Lines(icons, \"\") error = %v, want nil", err)
	}
	want := strings.Join([]string{
		"icons: https://www.apple.com/ chromium 130 2026-11-01",
		"",
		"a  <svg>",
		`  mask                         all {"viewBox":"0 0 1 1","shapes":[{"shape":"path","fill":"","stroke":"#000"}]}`,
		"  color                        1600:  390:blue",
		"",
		"b  <svg>",
		"  color                        1600:red  390:null",
		"",
	}, "\n")
	if got := strings.Join(got, "\n") + "\n"; got != want {
		t.Errorf("Lines(icons, \"\") =\n%s\nwant:\n%s", got, want)
	}
}

// an image under a state is reported by its own JSON, as the image at rest is: a state's image never equals
// another's, so its line is one where the state's image differs from rest, per width, `-` where a width's
// state holds none, and `all` where each width's state holds the same image
func TestLinesReportsAnImageUnderAStateByItsJSON(t *testing.T) {
	atRest := func() *reference.Image {
		return &reference.Image{ViewBox: "0 0 1 1", Shapes: []reference.Shape{{Shape: "path", Fill: "", Stroke: "#000"}}}
	}
	hovered := func() *reference.Image {
		return &reference.Image{ViewBox: "0 0 2 2", Shapes: []reference.Shape{{Shape: "circle", Fill: "#fff"}}}
	}
	for _, tc := range []struct {
		name      string
		hover390  []reference.Style
		stateLine string
	}{
		{
			name:      "a width's state holds no image",
			hover390:  nil,
			stateLine: `  :hover mask                  1600:{"viewBox":"0 0 2 2","shapes":[{"shape":"circle","fill":"#fff","stroke":""}]}  390:-`,
		},
		{
			name:      "each width's state holds the same image",
			hover390:  []reference.Style{{Name: "mask", Image: hovered()}},
			stateLine: `  :hover mask                  all {"viewBox":"0 0 2 2","shapes":[{"shape":"circle","fill":"#fff","stroke":""}]}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := reference.Page{Name: "home", Widths: []reference.Width{
				{Width: 1600, Probes: []reference.Probe{{
					Name: "a", HTML: "<svg>",
					Styles: []reference.Style{{Name: "mask", Image: atRest()}},
					States: []reference.State{{Name: "hover", Styles: []reference.Style{{Name: "mask", Image: hovered()}}}},
				}}},
				{Width: 390, Probes: []reference.Probe{{
					Name: "a", HTML: "<svg>",
					Styles: []reference.Style{{Name: "mask", Image: atRest()}},
					States: []reference.State{{Name: "hover", Styles: tc.hover390}},
				}}},
			}}
			got, err := Lines(page, "")
			if err != nil {
				t.Fatalf("Lines(home, \"\") error = %v, want nil", err)
			}
			want := []string{
				"home:   ",
				"",
				"a  <svg>",
				`  mask                         all {"viewBox":"0 0 1 1","shapes":[{"shape":"path","fill":"","stroke":"#000"}]}`,
				tc.stateLine,
			}
			if !slices.Equal(got, want) {
				t.Errorf("Lines(home, \"\") = %q, want %q", got, want)
			}
		})
	}
}

// a probe is reported whose name begins with the prefix, not one that holds it further in
func TestLinesReportsTheProbesWhoseNamesBeginWithThePrefix(t *testing.T) {
	page := reference.Page{Name: "home", Widths: []reference.Width{{Width: 390, Probes: []reference.Probe{
		{Name: "nav.link", HTML: "<a>"},
		{Name: "localnav.link", HTML: "<nav>"},
		{Name: "link.nav", HTML: "<a>"},
	}}}}
	got, err := Lines(page, "nav.")
	if err != nil {
		t.Fatalf("Lines(home, %q) error = %v, want nil", "nav.", err)
	}
	want := []string{
		"home:   ",
		"",
		"nav.link  <a>",
	}
	if !slices.Equal(got, want) {
		t.Errorf("Lines(home, %q) = %q, want %q", "nav.", got, want)
	}
}

// a typography class is one the page does not define only where it reads as type.none at every width: one that
// differs at a width is reported by its values
func TestLinesReportsATypographyClassThatDiffersFromTypeNoneAtOneWidth(t *testing.T) {
	typeNone := reference.Probe{Name: "type.none", HTML: "<p>", Styles: []reference.Style{{Name: "font-size", Text: "17px"}}}
	page := reference.Page{Name: "home", Widths: []reference.Width{
		{Width: 1600, Probes: []reference.Probe{typeNone, {Name: "type.used", HTML: "<p>", Styles: []reference.Style{{Name: "font-size", Text: "17px"}}}}},
		{Width: 390, Probes: []reference.Probe{typeNone, {Name: "type.used", HTML: "<p>", Styles: []reference.Style{{Name: "font-size", Text: "14px"}}}}},
	}}
	got, err := Lines(page, "type.")
	if err != nil {
		t.Fatalf("Lines(home, %q) error = %v, want nil", "type.", err)
	}
	want := []string{
		"home:   ",
		"",
		"type.none  <p>",
		"  font-size                    all 17px",
		"",
		"type.used  <p>",
		"  font-size                    1600:17px  390:14px",
	}
	if !slices.Equal(got, want) {
		t.Errorf("Lines(home, %q) = %q, want %q", "type.", got, want)
	}
}

// a typography class of no values, read as type.none at one width, is not held to it at a width that reads
// neither: their lack of values is no likeness, whether the width reads the class or type.none
func TestLinesReportsATypographyClassAWidthDoesNotReadByItsValues(t *testing.T) {
	typeNone := reference.Probe{Name: "type.none", HTML: "<p>"}
	alike := reference.Probe{Name: "type.alike", HTML: "<p>"}
	cases := []struct {
		name   string
		widths []reference.Width
	}{
		{name: "a width reads type.none alone", widths: []reference.Width{
			{Width: 1600, Probes: []reference.Probe{typeNone, alike}},
			{Width: 390, Probes: []reference.Probe{typeNone}},
		}},
		{name: "a width reads the class alone", widths: []reference.Width{
			{Width: 1600, Probes: []reference.Probe{typeNone, alike}},
			{Width: 390, Probes: []reference.Probe{alike}},
		}},
	}
	want := []string{
		"home:   ",
		"",
		"type.alike  <p>",
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Lines(reference.Page{Name: "home", Widths: tc.widths}, "type.a")
			if err != nil {
				t.Fatalf("Lines(home, %q) error = %v, want nil", "type.a", err)
			}
			if !slices.Equal(got, want) {
				t.Errorf("Lines(home, %q) = %q, want %q", "type.a", got, want)
			}
		})
	}
}

// the head is the first width's markup, each run of white space one space, cut at 150 UTF-16 code units; null
// where the first width read nothing
func TestLinesHeadsAProbeWithItsFirstWidthsMarkupInOneLineOf150Units(t *testing.T) {
	cases := []struct {
		name   string
		first  reference.Probe
		second reference.Probe
		want   string
	}{
		{
			name:   "a run of white space",
			first:  reference.Probe{Name: "a", HTML: "<a \t\n  href>"},
			second: reference.Probe{Name: "a", HTML: "<b>"},
			want:   "a  <a href>",
		},
		{
			name:   "markup of 151 units",
			first:  reference.Probe{Name: "a", HTML: "<" + strings.Repeat("x", 150)},
			second: reference.Probe{Name: "a", HTML: "<b>"},
			want:   "a  <" + strings.Repeat("x", 149),
		},
		{
			name:   "the first width read nothing",
			first:  reference.Probe{Name: "a", Missing: true},
			second: reference.Probe{Name: "a", HTML: "<b>"},
			want:   "a  null",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			page := reference.Page{Name: "home", Widths: []reference.Width{
				{Width: 1600, Probes: []reference.Probe{tc.first}},
				{Width: 390, Probes: []reference.Probe{tc.second}},
			}}
			got, err := Lines(page, "")
			if err != nil {
				t.Fatalf("Lines(home, \"\"): %v", err)
			}
			if want := []string{"home:   ", "", tc.want}; !slices.Equal(got, want) {
				t.Errorf("Lines(home, \"\") = %q, want %q", got, want)
			}
		})
	}
}

// a width that read nothing does not end the values: those the next width names are read, null at the first
func TestLinesReadsTheValuesOfAWidthAfterOneThatReadNothing(t *testing.T) {
	page := reference.Page{Name: "home", Widths: []reference.Width{
		{Width: 1600, Probes: []reference.Probe{{Name: "a", Missing: true}}},
		{Width: 390, Probes: []reference.Probe{{Name: "a", HTML: "<a>", Styles: []reference.Style{{Name: "color", Text: "red"}}}}},
	}}
	got, err := Lines(page, "")
	if err != nil {
		t.Fatalf("Lines(home, \"\"): %v", err)
	}
	want := []string{"home:   ", "", "a  null", "  color                        1600:null  390:red"}
	if !slices.Equal(got, want) {
		t.Errorf("Lines(home, \"\") = %q, want %q", got, want)
	}
}

func TestLinesFailsNamingTheWidthWhoseProbeHasNoBoxWhereAnotherHas(t *testing.T) {
	page := reference.Page{Name: "home", Widths: []reference.Width{
		{Width: 1600, Probes: []reference.Probe{{Name: "a", HTML: "<a>", Box: &reference.Box{Width: 10, Height: 20}}}},
		{Width: 390, Probes: []reference.Probe{{Name: "a", HTML: "<a>"}}},
	}}
	got, err := Lines(page, "")
	if want := "a at 390: no box to read box.width"; err == nil || err.Error() != want {
		t.Errorf("Lines(home, \"\"): error %v, want %s", err, want)
	}
	if got != nil {
		t.Errorf("Lines(home, \"\") = %q, want no lines", got)
	}
}

// a value three widths read is `all` only where each read the same, and a width whose probe has no such style
// reads undefined
func TestLinesWritesAValuePerWidthUnlessEveryWidthReadTheSame(t *testing.T) {
	probe := func(styles ...reference.Style) []reference.Probe {
		return []reference.Probe{{Name: "a", HTML: "<a>", Styles: styles}}
	}
	page := reference.Page{Name: "home", Widths: []reference.Width{
		{Width: 1600, Probes: probe(reference.Style{Name: "color", Text: "red"}, reference.Style{Name: "margin", Text: "0px"})},
		{Width: 800, Probes: probe(reference.Style{Name: "color", Text: "blue"})},
		{Width: 390, Probes: probe(reference.Style{Name: "color", Text: "red"})},
	}}
	got, err := Lines(page, "")
	if err != nil {
		t.Fatalf("Lines(home, \"\"): %v", err)
	}
	want := []string{
		"home:   ",
		"",
		"a  <a>",
		"  color                        1600:red  800:blue  390:red",
		"  margin                       1600:0px  800:undefined  390:undefined",
	}
	if !slices.Equal(got, want) {
		t.Errorf("Lines(home, \"\") = %q, want %q", got, want)
	}
}

// a state's value is read at every width once it differs from rest at one: here 390's hover names no color
// while its rest does, and 1600's hover names the color it has at rest
func TestLinesReadsAStatesValueThatDiffersFromRestAtAnotherWidthAlone(t *testing.T) {
	page := reference.Page{Name: "home", Widths: []reference.Width{
		{Width: 1600, Probes: []reference.Probe{{
			Name: "a", HTML: "<a>",
			Styles: []reference.Style{{Name: "color", Text: "red"}},
			States: []reference.State{
				{Name: "focus", Styles: []reference.Style{{Name: "color", Text: "green"}}},
				{Name: "hover", Styles: []reference.Style{{Name: "color", Text: "red"}}},
			},
		}}},
		{Width: 390, Probes: []reference.Probe{{
			Name: "a", HTML: "<a>",
			Styles: []reference.Style{{Name: "color", Text: "red"}},
			States: []reference.State{
				{Name: "focus", Styles: []reference.Style{{Name: "color", Text: "green"}}},
				{Name: "hover", Styles: nil},
			},
		}}},
	}}
	got, err := Lines(page, "")
	if err != nil {
		t.Fatalf("Lines(home, \"\"): %v", err)
	}
	want := []string{
		"home:   ",
		"",
		"a  <a>",
		"  color                        all red",
		"  :focus color                 all green",
		"  :hover color                 1600:red  390:-",
	}
	if !slices.Equal(got, want) {
		t.Errorf("Lines(home, \"\") = %q, want %q", got, want)
	}
}

// a class is not defined here only under type.: another probe that reads as type.none is reported by its
// values, and so is one whose styles have type.none's values under other names
func TestLinesHoldsOnlyATypographyClassOfTheSameStylesAsNotDefined(t *testing.T) {
	typeNone := reference.Probe{Name: "type.none", HTML: "<p>", Styles: []reference.Style{{Name: "font-size", Text: "17px"}}}
	page := reference.Page{Name: "home", Widths: []reference.Width{{Width: 390, Probes: []reference.Probe{
		typeNone,
		{Name: "nav.link", HTML: "<a>", Styles: []reference.Style{{Name: "font-size", Text: "17px"}}},
		{Name: "type.renamed", HTML: "<p>", Styles: []reference.Style{{Name: "line-height", Text: "17px"}}},
	}}}}
	got, err := Lines(page, "")
	if err != nil {
		t.Fatalf("Lines(home, \"\"): %v", err)
	}
	want := []string{
		"home:   ",
		"",
		"type.none  <p>",
		"  font-size                    all 17px",
		"",
		"nav.link  <a>",
		"  font-size                    all 17px",
		"",
		"type.renamed  <p>",
		"  line-height                  all 17px",
	}
	if !slices.Equal(got, want) {
		t.Errorf("Lines(home, \"\") = %q, want %q", got, want)
	}
}
