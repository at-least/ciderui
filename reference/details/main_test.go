package main

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
)

func passingDetailsRun() ojson.Object {
	closed := ojson.Object{
		{Key: "open", Value: ojson.Bool(false)},
		{Key: "item", Value: ojson.Float(60)},
		{Key: "answer", Value: ojson.Float(0)},
		{Key: "chevron", Value: ojson.String("none")},
	}
	opened := ojson.Object{
		{Key: "open", Value: ojson.Bool(true)},
		{Key: "item", Value: ojson.Float(140)},
		{Key: "answer", Value: ojson.Float(80)},
		{Key: "chevron", Value: ojson.String("matrix(1, 0, 0, -1, 0, 0)")},
	}
	ringOK := ojson.Object{
		{Key: "focused", Value: ojson.Bool(true)},
		{Key: "visible", Value: ojson.Bool(true)},
		{Key: "height", Value: ojson.Float(40)},
		{Key: "scale", Value: ojson.Float(2)},
		{Key: "left", Value: ojson.Float(80)},
		{Key: "right", Value: ojson.Float(80)},
	}
	ringLinkOK := ojson.Object{
		{Key: "focused", Value: ojson.Bool(true)},
		{Key: "visible", Value: ojson.Bool(true)},
		{Key: "height", Value: ojson.Float(20)},
		{Key: "scale", Value: ojson.Float(2)},
		{Key: "left", Value: ojson.Float(40)},
		{Key: "right", Value: ojson.Float(0)},
	}
	return ojson.Object{
		{Key: "closed", Value: closed},
		{Key: "opening", Value: opened},
		{Key: "opened", Value: opened},
		{Key: "rings", Value: ojson.Object{
			{Key: "question at 1200", Value: ringOK},
			{Key: "link at 1200", Value: ringLinkOK},
			{Key: "question at 390", Value: ringOK},
			{Key: "link at 390", Value: ringLinkOK},
		}},
	}
}

func TestBuildPages(t *testing.T) {
	example := "\n<div class=\"cui-accordion\">\n" +
		"<details class=\"cui-accordion-item\"><summary>Q1</summary><div class=\"cui-accordion-answer\"><p>Add your address at checkout to see a delivery date.</p></div></details>\n" +
		"<details class=\"cui-accordion-item\"><summary>Q2</summary><div class=\"cui-accordion-answer\"><p>Second.</p></div></details>\n" +
		"</div>\n"
	css := ".cui-accordion{display:block}"

	pageHTML, ringHTML, err := buildPages(css, example)
	if err != nil {
		t.Fatalf("buildPages() error = %v, want nil", err)
	}
	pageText := string(pageHTML)
	if !strings.HasPrefix(pageText, "<!doctype html>") {
		t.Errorf("pageHTML prefix = %q, want <!doctype html>", pageText)
	}
	if !strings.Contains(pageText, "<style>"+css+"</style>") {
		t.Errorf("pageHTML missing compiled style %q", css)
	}
	if !strings.Contains(pageText, "<body>"+strings.TrimSpace(example)+"</body>") {
		t.Errorf("pageHTML missing trimmed example body")
	}

	ringText := string(ringHTML)
	if !strings.Contains(ringText, `<main style="padding: 24px"><div id="nested">`) {
		t.Errorf("ringHTML missing nested wrapper")
	}
	if !strings.Contains(ringText, `<details class="cui-accordion-item" open>`) {
		t.Errorf("ringHTML did not open first item")
	}
	if !strings.Contains(ringText, `<div id="linked">`) || !strings.Contains(ringText, `<a href="#store">Visit a store</a>`) {
		t.Errorf("ringHTML missing linked answer")
	}
}

func TestBuildPagesErrors(t *testing.T) {
	cases := []struct {
		name    string
		example string
	}{
		{
			name:    "missing accordion item",
			example: `<div><p>Add your address at checkout to see a delivery date.</p></div>`,
		},
		{
			name:    "missing first answer paragraph",
			example: `<details class="cui-accordion-item"><summary>Q1</summary><p>Different text.</p></details>`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pageHTML, ringHTML, err := buildPages("body{}", tc.example)
			if err == nil {
				t.Fatalf("buildPages() error = nil, want non-nil")
			}
			if pageHTML != nil || ringHTML != nil {
				t.Errorf("buildPages() returned (%d, %d) bytes on error, want (nil, nil)", len(pageHTML), len(ringHTML))
			}
		})
	}
}

func TestClaimsOfDesktopPass(t *testing.T) {
	got := claimsOf(passingDetailsRun())
	want := []claim{
		{text: "it opens with no script, its answer shown", ok: true},
		{text: "its chevron turned up", ok: true},
		{text: "it opens at once (its full height 120ms on)", ok: true},
		{text: "the question in an answer, focused by the keyboard at 1200px: its ring's left side shown, and its right", ok: true},
		{text: "the link beginning an answer, focused by the keyboard at 1200px: its ring's left side shown", ok: true},
		{text: "the question in an answer, focused by the keyboard at 390px: its ring's left side shown, and its right", ok: true},
		{text: "the link beginning an answer, focused by the keyboard at 390px: its ring's left side shown", ok: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("claimsOf() = %+v, want %+v", got, want)
	}
}

func TestClaimsOfIOSOmitsRings(t *testing.T) {
	input := passingDetailsRun().With(ojson.Member{Key: "rings", Value: nil})
	got := claimsOf(input)
	want := []claim{
		{text: "it opens with no script, its answer shown", ok: true},
		{text: "its chevron turned up", ok: true},
		{text: "it opens at once (its full height 120ms on)", ok: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("claimsOf(ios) = %+v, want %+v", got, want)
	}
}

func TestClaimsOfDetailsFailures(t *testing.T) {
	cases := []struct {
		name     string
		override ojson.Member
		wantIdx  int
	}{
		{
			name: "already open initially",
			override: ojson.Member{Key: "closed", Value: ojson.Object{
				{Key: "open", Value: ojson.Bool(true)},
				{Key: "item", Value: ojson.Float(60)},
			}},
			wantIdx: 0,
		},
		{
			name: "item growth not above 30px",
			override: ojson.Member{Key: "closed", Value: ojson.Object{
				{Key: "open", Value: ojson.Bool(false)},
				{Key: "item", Value: ojson.Float(110)},
			}},
			wantIdx: 0,
		},
		{
			name: "answer height not above 30px",
			override: ojson.Member{Key: "opened", Value: ojson.Object{
				{Key: "open", Value: ojson.Bool(true)},
				{Key: "item", Value: ojson.Float(140)},
				{Key: "answer", Value: ojson.Float(30)},
				{Key: "chevron", Value: ojson.String("matrix(1, 0, 0, -1, 0, 0)")},
			}},
			wantIdx: 0,
		},
		{
			name: "chevron not inverted",
			override: ojson.Member{Key: "opened", Value: ojson.Object{
				{Key: "open", Value: ojson.Bool(true)},
				{Key: "item", Value: ojson.Float(140)},
				{Key: "answer", Value: ojson.Float(80)},
				{Key: "chevron", Value: ojson.String("none")},
			}},
			wantIdx: 1,
		},
		{
			name: "still animating at 120ms",
			override: ojson.Member{Key: "opening", Value: ojson.Object{
				{Key: "item", Value: ojson.Float(100)},
			}},
			wantIdx: 2,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := passingDetailsRun().With(ojson.Member{Key: "rings", Value: nil}, tc.override)
			got := claimsOf(input)
			if got[tc.wantIdx].ok {
				t.Errorf("claims[%d] (%q).ok = true, want false", tc.wantIdx, got[tc.wantIdx].text)
			}
		})
	}
}

func TestClaimsOfRingFailures(t *testing.T) {
	cases := []struct {
		name string
		key  string
		ring ojson.Object
		want bool
	}{
		{
			name: "question missing right side pixels",
			key:  "question at 1200",
			ring: ojson.Object{
				{Key: "focused", Value: ojson.Bool(true)},
				{Key: "visible", Value: ojson.Bool(true)},
				{Key: "height", Value: ojson.Float(40)},
				{Key: "scale", Value: ojson.Float(2)},
				{Key: "left", Value: ojson.Float(80)},
				{Key: "right", Value: ojson.Float(79)},
			},
			want: false,
		},
		{
			name: "link below threshold on left",
			key:  "link at 390",
			ring: ojson.Object{
				{Key: "focused", Value: ojson.Bool(true)},
				{Key: "visible", Value: ojson.Bool(true)},
				{Key: "height", Value: ojson.Float(20)},
				{Key: "scale", Value: ojson.Float(2)},
				{Key: "left", Value: ojson.Float(39)},
			},
			want: false,
		},
		{
			name: "not focused",
			key:  "link at 1200",
			ring: ojson.Object{
				{Key: "focused", Value: ojson.Bool(false)},
				{Key: "visible", Value: ojson.Bool(true)},
				{Key: "height", Value: ojson.Float(20)},
				{Key: "scale", Value: ojson.Float(2)},
				{Key: "left", Value: ojson.Float(100)},
			},
			want: false,
		},
		{
			name: "focus-visible false",
			key:  "question at 390",
			ring: ojson.Object{
				{Key: "focused", Value: ojson.Bool(true)},
				{Key: "visible", Value: ojson.Bool(false)},
				{Key: "height", Value: ojson.Float(40)},
				{Key: "scale", Value: ojson.Float(2)},
				{Key: "left", Value: ojson.Float(100)},
				{Key: "right", Value: ojson.Float(100)},
			},
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := passingDetailsRun().With(ojson.Member{
				Key:   "rings",
				Value: ojson.Object{{Key: tc.key, Value: tc.ring}},
			})
			got := claimsOf(input)
			ringClaim := got[len(got)-1]
			if ringClaim.ok != tc.want {
				t.Errorf("ring claim %q ok = %v, want %v", ringClaim.text, ringClaim.ok, tc.want)
			}
		})
	}
}

func TestJSONHelpers(t *testing.T) {
	if got := get(ojson.String("not-an-object"), "key"); got != nil {
		t.Errorf("get(non-object) = %v, want nil", got)
	}
	if got := number(ojson.String("123")); !math.IsNaN(got) {
		t.Errorf("number(string) = %v, want NaN", got)
	}
	if got := number(ojson.Number("bad")); !math.IsNaN(got) {
		t.Errorf("number(invalid) = %v, want NaN", got)
	}
	if got := is(ojson.Bool(true), "true"); got {
		t.Errorf("is(bool, \"true\") = true, want false")
	}

	truthyCases := []struct {
		name  string
		value ojson.Value
		want  bool
	}{
		{name: "nil", value: nil, want: false},
		{name: "false", value: ojson.Bool(false), want: false},
		{name: "true", value: ojson.Bool(true), want: true},
		{name: "zero", value: ojson.Float(0), want: false},
		{name: "non-zero", value: ojson.Float(2), want: true},
		{name: "empty string", value: ojson.String(""), want: false},
		{name: "non-empty string", value: ojson.String("x"), want: true},
		{name: "empty object", value: ojson.Object{}, want: true},
		{name: "empty array", value: ojson.Array{}, want: true},
	}
	for _, tc := range truthyCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := truthy(tc.value); got != tc.want {
				t.Errorf("truthy(%v) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

// the simulator's page is driven by script, Safari's by its keyboard, the others' by the pointer
func TestDriveOf(t *testing.T) {
	for _, tc := range []struct {
		browser string
		want    drive
	}{{"ios", script}, {"safari", keyboard}, {"chrome", pointer}, {"chromium", pointer}, {"firefox", pointer}} {
		if got := driveOf(tc.browser); got != tc.want {
			t.Errorf("driveOf(%q) = %d, want %d", tc.browser, got, tc.want)
		}
	}
}
