package report

import (
	"bytes"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/reference"
)

func TestReportUnknownPage(t *testing.T) {
	var out bytes.Buffer
	err := Run(&out, map[string]reference.Page{}, "missing", "")
	if err == nil {
		t.Fatal("report(missing) = nil, want error")
	}
	if !strings.Contains(err.Error(), "results/ holds no record missing") {
		t.Errorf("report(missing) error = %q, want substring %q", err.Error(), "results/ holds no record missing")
	}
	if out.Len() != 0 {
		t.Errorf("report(missing) wrote %q, want empty output", out.String())
	}
}

func TestReportProbeDumpAndPrefix(t *testing.T) {
	pages := map[string]reference.Page{
		"demo": {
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
		},
	}

	var allOut bytes.Buffer
	if err := Run(&allOut, pages, "demo", ""); err != nil {
		t.Fatalf("report(demo, \"\") = %v, want nil", err)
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
	if got := allOut.String(); got != wantAll {
		t.Errorf("report(demo, \"\") =\n%s\nwant:\n%s", got, wantAll)
	}

	var prefixOut bytes.Buffer
	if err := Run(&prefixOut, pages, "demo", "type."); err != nil {
		t.Fatalf("report(demo, \"type.\") = %v, want nil", err)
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
	if got := prefixOut.String(); got != wantPrefix {
		t.Errorf("report(demo, \"type.\") =\n%s\nwant:\n%s", got, wantPrefix)
	}
}

func TestReportMissingProbeAtWidth(t *testing.T) {
	pages := map[string]reference.Page{
		"partial": {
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
		},
	}

	var out bytes.Buffer
	if err := Run(&out, pages, "partial", ""); err != nil {
		t.Fatalf("report(partial) = %v, want nil", err)
	}
	want := strings.Join([]string{
		"partial: https://www.apple.com/ chromium 2026-11-01",
		"",
		"hero  <section></section>",
		"  display                      1600:block  390:null",
		"",
	}, "\n")
	if got := out.String(); got != want {
		t.Errorf("report(partial) =\n%s\nwant:\n%s", got, want)
	}
}

func TestTemplatedAndTemplatedOr(t *testing.T) {
	cases := []struct {
		name     string
		input    ojson.Value
		want     shown
		wantOr   shown
		fallback string
	}{
		{
			name:     "nil",
			input:    nil,
			want:     shown{text: "undefined", object: false},
			fallback: "-",
			wantOr:   shown{text: "-", object: false},
		},
		{
			name:     "null",
			input:    ojson.Null{},
			want:     shown{text: "null", object: false},
			fallback: "-",
			wantOr:   shown{text: "-", object: false},
		},
		{
			name:     "null with empty fallback",
			input:    ojson.Null{},
			want:     shown{text: "null", object: false},
			fallback: "",
			wantOr:   shown{text: "", object: false},
		},
		{
			name:     "string",
			input:    ojson.String("17px"),
			want:     shown{text: "17px", object: false},
			fallback: "-",
			wantOr:   shown{text: "17px", object: false},
		},
		{
			name:     "number",
			input:    ojson.Number("42.5"),
			want:     shown{text: "42.5", object: false},
			fallback: "-",
			wantOr:   shown{text: "42.5", object: false},
		},
		{
			name:     "bool",
			input:    ojson.Bool(true),
			want:     shown{text: "true", object: false},
			fallback: "-",
			wantOr:   shown{text: "true", object: false},
		},
		{
			name:     "object",
			input:    ojson.Object{{Key: "a", Value: ojson.Number("1")}},
			want:     shown{text: "[object Object]", object: true},
			fallback: "-",
			wantOr:   shown{text: "[object Object]", object: true},
		},
	}
	for _, tc := range cases {
		if got := templated(tc.input); got != tc.want {
			t.Errorf("%s: templated(%#v) = %#v, want %#v", tc.name, tc.input, got, tc.want)
		}
		if got := templatedOr(tc.input, tc.fallback); got != tc.wantOr {
			t.Errorf("%s: templatedOr(%#v, %q) = %#v, want %#v", tc.name, tc.input, tc.fallback, got, tc.wantOr)
		}
	}
}

func TestStrictlyDiffer(t *testing.T) {
	cases := []struct {
		name        string
		left, right ojson.Value
		want        bool
	}{
		{name: "nil vs nil", left: nil, right: nil, want: false},
		{name: "nil vs null", left: nil, right: ojson.Null{}, want: true},
		{name: "null vs null", left: ojson.Null{}, right: ojson.Null{}, want: false},
		{name: "null vs string", left: ojson.Null{}, right: ojson.String("null"), want: true},
		{name: "equal strings", left: ojson.String("17px"), right: ojson.String("17px"), want: false},
		{name: "different strings", left: ojson.String("17px"), right: ojson.String("14px"), want: true},
		{name: "equal bools", left: ojson.Bool(false), right: ojson.Bool(false), want: false},
		{name: "different bools", left: ojson.Bool(false), right: ojson.Bool(true), want: true},
		{name: "numerically equal numbers", left: ojson.Number("1.0"), right: ojson.Number("1"), want: false},
		{name: "different numbers", left: ojson.Number("1"), right: ojson.Number("2"), want: true},
		{name: "number vs string", left: ojson.Number("1"), right: ojson.String("1"), want: true},
		{name: "identical objects always differ", left: ojson.Object{{Key: "a", Value: ojson.Number("1")}}, right: ojson.Object{{Key: "a", Value: ojson.Number("1")}}, want: true},
		{name: "identical arrays always differ", left: ojson.Array{ojson.Number("1")}, right: ojson.Array{ojson.Number("1")}, want: true},
	}
	for _, tc := range cases {
		if got := strictlyDiffer(tc.left, tc.right); got != tc.want {
			t.Errorf("%s: strictlyDiffer(%#v, %#v) = %v, want %v", tc.name, tc.left, tc.right, got, tc.want)
		}
	}
}

func TestToFixed3(t *testing.T) {
	cases := []struct {
		literal string
		want    string
	}{
		{literal: "0", want: "0"},
		{literal: "44", want: "44"},
		{literal: "120.1234", want: "120.123"},
		{literal: "120.1235", want: "120.124"},
		{literal: "120.1225", want: "120.123"},
		{literal: "-0.0005", want: "-0.001"},
		{literal: "1.2000", want: "1.2"},
	}
	for _, tc := range cases {
		got, err := toFixed3(tc.literal)
		if err != nil {
			t.Errorf("toFixed3(%q) error = %v, want nil", tc.literal, err)
			continue
		}
		if got != tc.want {
			t.Errorf("toFixed3(%q) = %q, want %q", tc.literal, got, tc.want)
		}
	}
	if _, err := toFixed3("not-a-number"); err == nil {
		t.Errorf("toFixed3(%q) = nil error, want error", "not-a-number")
	}
}

func TestUTF16Prefix(t *testing.T) {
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

func TestCompact(t *testing.T) {
	cases := []struct {
		name  string
		input ojson.Value
		want  string
	}{
		{name: "nil", input: nil, want: "undefined"},
		{name: "null", input: ojson.Null{}, want: "null"},
		{name: "object omits nil member", input: ojson.Object{{Key: "a", Value: nil}, {Key: "b", Value: ojson.String("x")}}, want: `{"b":"x"}`},
		{name: "array writes nil as null", input: ojson.Array{nil, ojson.Number("1")}, want: `[null,1]`},
	}
	for _, tc := range cases {
		if got := compact(tc.input); got != tc.want {
			t.Errorf("%s: compact(%#v) = %q, want %q", tc.name, tc.input, got, tc.want)
		}
	}
}
