package main

import (
	"math"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
)

func TestNumberAndIOU(t *testing.T) {
	t.Parallel()

	if got := number(ojson.Number("0.9125")); got != 0.9125 {
		t.Errorf("number(0.9125) = %v, want 0.9125", got)
	}
	if got := number(ojson.Number("bad")); !math.IsNaN(got) {
		t.Errorf("number(bad) = %v, want NaN", got)
	}
	if got := number(ojson.String("0.9")); !math.IsNaN(got) {
		t.Errorf("number(string) = %v, want NaN", got)
	}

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

func TestObjectAndSVGPair(t *testing.T) {
	t.Parallel()

	wantObj := ojson.Object{{Key: "a", Value: ojson.Number("1")}}
	gotObj, err := object(wantObj, "the rasters")
	if err != nil {
		t.Fatalf("object(valid) unexpected error: %v", err)
	}
	if len(gotObj) != 1 || gotObj[0].Key != "a" {
		t.Errorf("object(valid) = %v, want %v", gotObj, wantObj)
	}
	if _, objErr := object(ojson.Array{}, "the rasters"); objErr == nil || !strings.Contains(objErr.Error(), "the rasters gave") {
		t.Errorf("object(array) error = %v, want message naming the rasters", objErr)
	}

	first, second, err := svgPair(ojson.Array{ojson.String("<svg>1</svg>"), ojson.String("<svg>2</svg>")}, "chevrons")
	if err != nil {
		t.Fatalf("svgPair(2) unexpected error: %v", err)
	}
	if first != ojson.String("<svg>1</svg>") || second != ojson.String("<svg>2</svg>") {
		t.Errorf("svgPair(2) = (%v, %v), want (<svg>1</svg>, <svg>2</svg>)", first, second)
	}
	for _, bad := range []ojson.Value{
		ojson.Array{},
		ojson.Array{ojson.String("only-one")},
		ojson.Array{ojson.String("1"), ojson.String("2"), ojson.String("3")},
		ojson.String("not-an-array"),
	} {
		if _, _, pairErr := svgPair(bad, "chevrons"); pairErr == nil || !strings.Contains(pairErr.Error(), "chevrons gave") {
			t.Errorf("svgPair(%v) error = %v, want error naming chevrons", bad, pairErr)
		}
	}
}

func TestInnerAndExampleMatching(t *testing.T) {
	t.Parallel()

	svg := `<svg viewBox="0 0 17 8.85"><path d="M15 1.13 8.5 7.72 2 1.13" fill="none" stroke="#000" stroke-width="2.25"/></svg>`
	wantInner := `<path d="M15 1.13 8.5 7.72 2 1.13" fill="none" stroke="currentColor" stroke-width="2.25"/>`
	if got := inner(svg); got != wantInner {
		t.Errorf("inner(svg) = %q, want %q", got, wantInner)
	}

	example := `<button><svg class="icon">` + wantInner + `</svg></button>`
	if got := exampleContainsIcon(example, ojson.String(svg)); !got {
		t.Errorf("exampleContainsIcon(matching) = %v, want true", got)
	}
	if got := exampleContainsIcon(example, ojson.String(`<svg><path d="M0 0"/></svg>`)); got {
		t.Errorf("exampleContainsIcon(different) = %v, want false", got)
	}
	if got := exampleContainsIcon(example, ojson.Number("1")); got {
		t.Errorf("exampleContainsIcon(non-string) = %v, want false", got)
	}

	alertHTML := `<svg viewBox="0 0 1171 995">` + strings.ReplaceAll(alert, `"#000"`, `"currentColor"`) + `</svg>`
	if got := exampleContainsAlert(alertHTML, alert); !got {
		t.Errorf("exampleContainsAlert(matching) = %v, want true", got)
	}
	if got := exampleContainsAlert(`<svg>`+alert+`</svg>`, alert); got {
		t.Errorf("exampleContainsAlert(black) = %v, want false", got)
	}
}

func TestAllAtOrAboveMarkAndFirstUnderMark(t *testing.T) {
	t.Parallel()

	ours := ojson.Object{
		{Key: "menu", Value: ojson.String("<svg/>")},
		{Key: "menu-open", Value: ojson.String("<svg/>")},
	}
	passing := ojson.Object{
		{Key: "menu", Value: ojson.Object{{Key: "iou", Value: ojson.Float(mark)}}},
		{Key: "menu-open", Value: ojson.Object{{Key: "iou", Value: ojson.Float(0.92)}}},
	}
	if got := allAtOrAboveMark(ours, passing); !got {
		t.Errorf("allAtOrAboveMark(passing) = %v, want true", got)
	}
	if msg, failed := firstUnderMark(passing, "apple.com's"); failed || msg != "" {
		t.Errorf("firstUnderMark(passing) = (%q, %v), want (\"\", false)", msg, failed)
	}

	failing := ojson.Object{
		{Key: "menu", Value: ojson.Object{{Key: "iou", Value: ojson.Float(0.91)}}},
		{Key: "menu-open", Value: ojson.Object{{Key: "iou", Value: ojson.Float(0.84)}}},
	}
	if got := allAtOrAboveMark(ours, failing); got {
		t.Errorf("allAtOrAboveMark(failing) = %v, want false", got)
	}
	wantMsg := "menu-open shares 0.84 of its ink with apple.com's, under 0.85"
	if msg, failed := firstUnderMark(failing, "apple.com's"); !failed || msg != wantMsg {
		t.Errorf("firstUnderMark(failing) = (%q, %v), want (%q, true)", msg, failed, wantMsg)
	}

	missing := ojson.Object{
		{Key: "left", Value: ojson.Object{}},
		{Key: "right", Value: ojson.Object{{Key: "iou", Value: ojson.Float(0.5)}}},
	}
	wantNaN := "left shares NaN of its ink with Apple's, under 0.85"
	if msg, failed := firstUnderMark(missing, "Apple's"); !failed || msg != wantNaN {
		t.Errorf("firstUnderMark(missing) = (%q, %v), want (%q, true)", msg, failed, wantNaN)
	}
}

func TestOpenPointsSummary(t *testing.T) {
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

// a pass's line says the mark each pair is judged by: the one the judge holds, for each pair and
// for the alert alone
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
