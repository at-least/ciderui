package main

import (
	"errors"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
)

func TestIOUIsAPairsShareAndNaNWhereItHasNone(t *testing.T) {
	t.Parallel()

	entry := ojson.Object{{Key: "iou", Value: ojson.Number("0.88")}}
	if got := iou(entry); got != 0.88 {
		t.Errorf("iou(entry) = %v, want 0.88", got)
	}
	if got := iou(ojson.Object{}); !math.IsNaN(got) {
		t.Errorf("iou(empty) = %v, want NaN", got)
	}
	if got := iou(ojson.String("not an object")); !math.IsNaN(got) {
		t.Errorf("iou(string) = %v, want NaN", got)
	}
}

func TestQuoteStringWritesTextAsAJavaScriptStringLiteral(t *testing.T) {
	t.Parallel()

	if got, want := quoteString(`<svg viewBox="0 0 21 21"/>`), `"<svg viewBox=\"0 0 21 21\"/>"`; got != want {
		t.Errorf("quoteString(an svg) = %s, want %s", got, want)
	}
}

func TestObjectGivesAnObjectAndFailsNamingWhatGaveAnotherType(t *testing.T) {
	t.Parallel()

	gotObj, err := object(ojson.Object{{Key: "a", Value: ojson.Number("1")}}, "the rasters")
	if err != nil {
		t.Fatalf("object(an object): %v", err)
	}
	if len(gotObj) != 1 || gotObj[0].Key != "a" || gotObj[0].Value != ojson.Number("1") {
		t.Errorf("object(an object) = %v, want {a: 1}", gotObj)
	}
	gotObj, err = object(ojson.Array{}, "the rasters")
	if want := "the rasters gave ojson.Array"; err == nil || err.Error() != want {
		t.Errorf("object(an array): error %v, want %s", err, want)
	}
	if gotObj != nil {
		t.Errorf("object(an array) = %v, want nil", gotObj)
	}
}

func TestSVGPairGivesTheTwoDrawingsInOrder(t *testing.T) {
	t.Parallel()

	first, second, err := svgPair(ojson.Array{ojson.String("<svg>1</svg>"), ojson.String("<svg>2</svg>")}, "chevrons")
	if err != nil {
		t.Fatalf("svgPair(two drawings): %v", err)
	}
	if first != ojson.String("<svg>1</svg>") || second != ojson.String("<svg>2</svg>") {
		t.Errorf("svgPair(two drawings) = (%v, %v), want (<svg>1</svg>, <svg>2</svg>)", first, second)
	}
}

func TestSVGPairFailsShowingWhatIsNoPair(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		value ojson.Value
		want  string
	}{
		{name: "none", value: ojson.Array{}, want: "chevrons gave []"},
		{name: "one", value: ojson.Array{ojson.String("only-one")}, want: "chevrons gave [only-one]"},
		{name: "three", value: ojson.Array{ojson.String("1"), ojson.String("2"), ojson.String("3")}, want: "chevrons gave [1 2 3]"},
		{name: "no array", value: ojson.String("not-an-array"), want: "chevrons gave not-an-array"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			first, second, err := svgPair(tc.value, "chevrons")
			if err == nil || err.Error() != tc.want {
				t.Errorf("svgPair(%v): error %v, want %s", tc.value, err, tc.want)
			}
			if first != nil || second != nil {
				t.Errorf("svgPair(%v) = (%v, %v), want (nil, nil)", tc.value, first, second)
			}
		})
	}
}

const (
	chevronSVG   = `<svg viewBox="0 0 17 8.85"><path d="M15 1.13 8.5 7.72 2 1.13" fill="none" stroke="#000" stroke-width="2.25"/></svg>`
	chevronInner = `<path d="M15 1.13 8.5 7.72 2 1.13" fill="none" stroke="currentColor" stroke-width="2.25"/>`
)

func TestInnerIsADrawingsPathsInCurrentColor(t *testing.T) {
	t.Parallel()

	if got := inner(chevronSVG); got != chevronInner {
		t.Errorf("inner(svg) = %q, want %q", got, chevronInner)
	}
}

func TestExampleContainsIconFindsADrawingsPathsInAnExample(t *testing.T) {
	t.Parallel()

	example := `<button><svg class="icon">` + chevronInner + `</svg></button>`
	if got := exampleContainsIcon(example, ojson.String(chevronSVG)); !got {
		t.Errorf("exampleContainsIcon(matching) = %v, want true", got)
	}
	if got := exampleContainsIcon(example, ojson.String(`<svg><path d="M0 0"/></svg>`)); got {
		t.Errorf("exampleContainsIcon(different) = %v, want false", got)
	}
	if got := exampleContainsIcon(example, ojson.Number("1")); got {
		t.Errorf("exampleContainsIcon(non-string) = %v, want false", got)
	}
}

func TestExampleContainsAlertFindsTheAlertInCurrentColor(t *testing.T) {
	t.Parallel()

	const black = `<circle r="50" fill="#000"/><path d="M0 0V9" stroke="#000"/>`
	const current = `<circle r="50" fill="currentColor"></circle><path d="M0 0V9" stroke="currentColor"></path>`
	if got := exampleContainsAlert(`<svg viewBox="0 0 1171 995">`+current+`</svg>`, black); !got {
		t.Errorf("exampleContainsAlert(the mark in currentColor) = %v, want true", got)
	}
	if got := exampleContainsAlert(`<svg><circle r="50" fill="#000"></circle><path d="M0 0V9" stroke="#000"></path></svg>`, black); got {
		t.Errorf("exampleContainsAlert(the mark in black) = %v, want false", got)
	}
}

func TestTheFieldsErrorExampleDrawsTheAlert(t *testing.T) {
	t.Parallel()

	example, err := readExample(thisRepo(t), "components/site/field/examples/error.html")
	if err != nil {
		t.Fatalf("readExample(the field's error example): %v", err)
	}
	if !exampleContainsAlert(example, alert) {
		t.Errorf("exampleContainsAlert(the field's error example, alert) = false, want true; the example is\n%s", example)
	}
}

func TestReadExampleFailsOnAFileThatIsNotThere(t *testing.T) {
	t.Parallel()

	got, err := readExample(thisRepo(t), t.Name()+".html")
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("readExample(a file that is not there): error %v, want os.ErrNotExist", err)
	}
	if got != "" {
		t.Errorf("readExample(a file that is not there) = %q, want nothing", got)
	}
}

func TestSvgJSDefinesTheFunctionsTheProbesCall(t *testing.T) {
	t.Parallel()

	src, err := svgJS(thisRepo(t))
	if err != nil {
		t.Fatalf("svgJS(): %v", err)
	}
	for _, name := range []string{"raster", "compare"} {
		if !strings.Contains(src, name) {
			t.Errorf("svgJS() has no %s; it is\n%s", name, src)
		}
	}
}

func pairs(menu, menuOpen float64) ojson.Object {
	return ojson.Object{
		{Key: "menu", Value: ojson.Object{{Key: "iou", Value: ojson.Float(menu)}}},
		{Key: "menu-open", Value: ojson.Object{{Key: "iou", Value: ojson.Float(menuOpen)}}},
	}
}

func TestAllAtOrAboveMarkHoldsEveryDrawingOfOursToTheMark(t *testing.T) {
	t.Parallel()

	ours := ojson.Object{
		{Key: "menu", Value: ojson.String("<svg/>")},
		{Key: "menu-open", Value: ojson.String("<svg/>")},
	}
	cases := []struct {
		name   string
		result ojson.Object
		want   bool
	}{
		{name: "one at the mark, one over", result: pairs(0.85, 0.92), want: true},
		{name: "the last under", result: pairs(0.91, 0.84), want: false},
		{name: "the first under", result: pairs(0.84, 0.91), want: false},
		{name: "one with no share", result: ojson.Object{{Key: "menu", Value: ojson.Object{{Key: "iou", Value: ojson.Float(0.9)}}}}, want: false},
	}
	for _, tc := range cases {
		if got := allAtOrAboveMark(ours, tc.result); got != tc.want {
			t.Errorf("allAtOrAboveMark(ours, %s) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestFirstUnderMarkNamesTheFirstPairUnderTheMarkAndItsShare(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		result     ojson.Object
		whose      string
		want       string
		wantFailed bool
	}{
		{name: "one at the mark, one over", result: pairs(0.85, 0.92), whose: "apple.com's", want: "", wantFailed: false},
		{
			name:       "the last under",
			result:     pairs(0.91, 0.84),
			whose:      "apple.com's",
			want:       "menu-open shares 0.84 of its ink with apple.com's, under 0.85",
			wantFailed: true,
		},
		{
			name: "the first with no share",
			result: ojson.Object{
				{Key: "left", Value: ojson.Object{}},
				{Key: "right", Value: ojson.Object{{Key: "iou", Value: ojson.Float(0.5)}}},
			},
			whose:      "Apple's",
			want:       "left shares NaN of its ink with Apple's, under 0.85",
			wantFailed: true,
		},
	}
	for _, tc := range cases {
		if got, failed := firstUnderMark(tc.result, tc.whose); got != tc.want || failed != tc.wantFailed {
			t.Errorf("firstUnderMark(%s, %q) = (%q, %v), want (%q, %v)", tc.name, tc.whose, got, failed, tc.want, tc.wantFailed)
		}
	}
}

func TestUnderMarkSaysWhetherAPairIsUnderTheMark(t *testing.T) {
	t.Parallel()

	if underMark(pairs(0.85, 0.92), "apple.com's") {
		t.Errorf("underMark(pairs at 0.85 and 0.92) = true, want false")
	}
	if !underMark(pairs(0.91, 0.84), "apple.com's") {
		t.Errorf("underMark(pairs at 0.91 and 0.84) = false, want true")
	}
}

func TestOpenPointsSummaryJoinsThePointsThatAreStrings(t *testing.T) {
	t.Parallel()

	apple := ojson.Object{
		{Key: "openPoints", Value: ojson.Array{
			ojson.String("top: 3.5 3.5, 15 15 in 0.24s"),
			ojson.Number("99"),
			ojson.String("bottom: 3.5 15, 15 3.5 in 0.24s"),
		}},
	}
	want := "top: 3.5 3.5, 15 15 in 0.24s; bottom: 3.5 15, 15 3.5 in 0.24s"
	if got := openPointsSummary(apple); got != want {
		t.Errorf("openPointsSummary(apple) = %q, want %q", got, want)
	}
	if got := openPointsSummary(ojson.Object{}); got != "" {
		t.Errorf("openPointsSummary(empty) = %q, want \"\"", got)
	}
}

func TestPassedSaysTheMark(t *testing.T) {
	for _, tc := range []struct {
		what string
		want string
	}{
		{what: "each", want: "PASS: each shares at least 0.85 of its ink with apple.com's"},
		{what: "the alert", want: "PASS: the alert shares at least 0.85 of its ink with apple.com's"},
	} {
		if got := passed(tc.what); got != tc.want {
			t.Errorf("passed(%q) = %q, want %q", tc.what, got, tc.want)
		}
	}
}

func thisRepo(t *testing.T) kit.Repo {
	t.Helper()
	repo, err := kit.FindRepo(".")
	if err != nil {
		t.Fatalf("kit.FindRepo(.): %v", err)
	}
	return repo
}
