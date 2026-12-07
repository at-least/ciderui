package main

import (
	"math"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
)

func TestEvaluateTabsRow(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		row  ojson.Value
		want bool
	}{
		{
			name: "single overflowing row without scrollbar height",
			row: ojson.Object{
				{Key: "wrap", Value: ojson.String("nowrap")},
				{Key: "scrollHeight", Value: ojson.Number("30")},
				{Key: "clientHeight", Value: ojson.Number("30")},
				{Key: "offsetHeight", Value: ojson.Number("31")},
				{Key: "scrollWidth", Value: ojson.Number("372")},
				{Key: "clientWidth", Value: ojson.Number("320")},
			},
			want: true,
		},
		{
			name: "wrapped row fails",
			row: ojson.Object{
				{Key: "wrap", Value: ojson.String("wrap")},
				{Key: "scrollHeight", Value: ojson.Number("30")},
				{Key: "clientHeight", Value: ojson.Number("30")},
				{Key: "offsetHeight", Value: ojson.Number("30")},
				{Key: "scrollWidth", Value: ojson.Number("372")},
				{Key: "clientWidth", Value: ojson.Number("320")},
			},
			want: false,
		},
		{
			name: "scrollbar height exceeds 1px border",
			row: ojson.Object{
				{Key: "wrap", Value: ojson.String("nowrap")},
				{Key: "scrollHeight", Value: ojson.Number("30")},
				{Key: "clientHeight", Value: ojson.Number("30")},
				{Key: "offsetHeight", Value: ojson.Number("45")},
				{Key: "scrollWidth", Value: ojson.Number("372")},
				{Key: "clientWidth", Value: ojson.Number("320")},
			},
			want: false,
		},
		{
			name: "vertical overflow fails",
			row: ojson.Object{
				{Key: "wrap", Value: ojson.String("nowrap")},
				{Key: "scrollHeight", Value: ojson.Number("60")},
				{Key: "clientHeight", Value: ojson.Number("30")},
				{Key: "offsetHeight", Value: ojson.Number("30")},
				{Key: "scrollWidth", Value: ojson.Number("372")},
				{Key: "clientWidth", Value: ojson.Number("320")},
			},
			want: false,
		},
		{
			name: "no horizontal overflow fails",
			row: ojson.Object{
				{Key: "wrap", Value: ojson.String("nowrap")},
				{Key: "scrollHeight", Value: ojson.Number("30")},
				{Key: "clientHeight", Value: ojson.Number("30")},
				{Key: "offsetHeight", Value: ojson.Number("30")},
				{Key: "scrollWidth", Value: ojson.Number("320")},
				{Key: "clientWidth", Value: ojson.Number("320")},
			},
			want: false,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := evaluateTabsRow(testCase.row)
			if got.ok != testCase.want {
				t.Errorf("evaluateTabsRow(%s).ok = %v, want %v", testCase.name, got.ok, testCase.want)
			}
		})
	}
}

func TestEvaluateFocus(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		focus     ojson.Object
		wantOK    bool
		wantShown ojson.Value
	}{
		{
			name: "focused in full with focus-visible ring inside",
			focus: ojson.Object{
				{Key: "focused", Value: ojson.Bool(true)},
				{Key: "focusVisible", Value: ojson.Bool(true)},
				{Key: "outlineOffset", Value: ojson.String("-2px")},
				{Key: "tab", Value: ojson.Array{ojson.Number("265"), ojson.Number("320")}},
				{Key: "row", Value: ojson.Number("320")},
			},
			wantOK:    true,
			wantShown: ojson.Number("55"),
		},
		{
			name: "focus-visible false allows any outline offset",
			focus: ojson.Object{
				{Key: "focused", Value: ojson.Bool(true)},
				{Key: "focusVisible", Value: ojson.Bool(false)},
				{Key: "outlineOffset", Value: ojson.String("0px")},
				{Key: "tab", Value: ojson.Array{ojson.Number("265"), ojson.Number("320")}},
				{Key: "row", Value: ojson.Number("320")},
			},
			wantOK:    true,
			wantShown: ojson.Number("55"),
		},
		{
			name: "focus-visible true with wrong outline offset fails",
			focus: ojson.Object{
				{Key: "focused", Value: ojson.Bool(true)},
				{Key: "focusVisible", Value: ojson.Bool(true)},
				{Key: "outlineOffset", Value: ojson.String("0px")},
				{Key: "tab", Value: ojson.Array{ojson.Number("265"), ojson.Number("320")}},
				{Key: "row", Value: ojson.Number("320")},
			},
			wantOK:    false,
			wantShown: ojson.Number("55"),
		},
		{
			name: "clipped tab beyond 1px tolerance fails",
			focus: ojson.Object{
				{Key: "focused", Value: ojson.Bool(true)},
				{Key: "focusVisible", Value: ojson.Bool(true)},
				{Key: "outlineOffset", Value: ojson.String("-2px")},
				{Key: "tab", Value: ojson.Array{ojson.Number("317"), ojson.Number("372")}},
				{Key: "row", Value: ojson.Number("320")},
			},
			wantOK:    false,
			wantShown: ojson.Number("3"),
		},
		{
			name: "not focused fails",
			focus: ojson.Object{
				{Key: "focused", Value: ojson.Bool(false)},
				{Key: "focusVisible", Value: ojson.Bool(false)},
				{Key: "tab", Value: ojson.Array{ojson.Number("265"), ojson.Number("320")}},
				{Key: "row", Value: ojson.Number("320")},
			},
			wantOK:    false,
			wantShown: ojson.Number("55"),
		},
		{
			name: "missing geometry produces null shown and fails without panicking",
			focus: ojson.Object{
				{Key: "focused", Value: ojson.Bool(true)},
			},
			wantOK:    false,
			wantShown: ojson.Null{},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := evaluateFocus(testCase.focus)
			if err != nil {
				t.Fatalf("evaluateFocus(%s) error = %v, want nil", testCase.name, err)
			}
			if got.ok != testCase.wantOK {
				t.Errorf("evaluateFocus(%s).ok = %v, want %v", testCase.name, got.ok, testCase.wantOK)
			}
			gotShown := get(got.value, "shown")
			if gotShown != testCase.wantShown {
				t.Errorf("evaluateFocus(%s).value.shown = %#v, want %#v", testCase.name, gotShown, testCase.wantShown)
			}
		})
	}

	if _, err := evaluateFocus(ojson.String("not-an-object")); err == nil {
		t.Errorf("evaluateFocus(String) error = nil, want non-nil")
	}
}

func TestEvaluateContentClaims(t *testing.T) {
	t.Parallel()

	if got := evaluateContent900(ojson.Object{{Key: "display", Value: ojson.String("block")}}); !got.ok {
		t.Errorf("evaluateContent900(block).ok = %v, want true", got.ok)
	}
	if got := evaluateContent900(ojson.Object{{Key: "display", Value: ojson.String("grid")}}); got.ok {
		t.Errorf("evaluateContent900(grid).ok = %v, want false", got.ok)
	}

	valid1200 := ojson.Object{
		{Key: "display", Value: ojson.String("grid")},
		{Key: "sidebarLeft", Value: ojson.Number("40")},
		{Key: "sidebarWidth", Value: ojson.Number("225")},
		{Key: "mainLeft", Value: ojson.Number("295")},
		{Key: "header", Value: ojson.String("0px")},
		{Key: "body", Value: ojson.String("0px")},
	}
	if got := evaluateContent1200(valid1200); !got.ok {
		t.Errorf("evaluateContent1200(valid).ok = %v, want true", got.ok)
	}
	if got := evaluateContent1200(valid1200.With(ojson.Member{Key: "header", Value: ojson.String("16px")})); got.ok {
		t.Errorf("evaluateContent1200(padded header).ok = %v, want false", got.ok)
	}

	valid1920 := ojson.Object{
		{Key: "contentLeft", Value: ojson.Number("240")},
		{Key: "contentWidth", Value: ojson.Number("1440")},
		{Key: "sidebarLeft", Value: ojson.Number("280")},
	}
	if got := evaluateContent1920(valid1920); !got.ok {
		t.Errorf("evaluateContent1920(valid).ok = %v, want true", got.ok)
	}
	if got := evaluateContent1920(valid1920.With(ojson.Member{Key: "sidebarLeft", Value: ojson.Number("240")})); got.ok {
		t.Errorf("evaluateContent1920(shifted sidebar).ok = %v, want false", got.ok)
	}
}

func TestEvaluateClaimsOrderAndError(t *testing.T) {
	t.Parallel()

	measured := measurements{
		tabsRow: ojson.Object{
			{Key: "wrap", Value: ojson.String("nowrap")},
			{Key: "scrollHeight", Value: ojson.Number("30")},
			{Key: "clientHeight", Value: ojson.Number("30")},
			{Key: "offsetHeight", Value: ojson.Number("31")},
			{Key: "scrollWidth", Value: ojson.Number("372")},
			{Key: "clientWidth", Value: ojson.Number("320")},
		},
		focus: ojson.Object{
			{Key: "focused", Value: ojson.Bool(true)},
			{Key: "focusVisible", Value: ojson.Bool(true)},
			{Key: "outlineOffset", Value: ojson.String("-2px")},
			{Key: "tab", Value: ojson.Array{ojson.Number("265"), ojson.Number("320")}},
			{Key: "row", Value: ojson.Number("320")},
		},
		content900: ojson.Object{{Key: "display", Value: ojson.String("block")}},
		content1200: ojson.Object{
			{Key: "display", Value: ojson.String("grid")},
			{Key: "sidebarLeft", Value: ojson.Number("40")},
			{Key: "sidebarWidth", Value: ojson.Number("225")},
			{Key: "mainLeft", Value: ojson.Number("295")},
			{Key: "header", Value: ojson.String("0px")},
			{Key: "body", Value: ojson.String("0px")},
		},
		content1920: ojson.Object{
			{Key: "contentLeft", Value: ojson.Number("240")},
			{Key: "contentWidth", Value: ojson.Number("1440")},
			{Key: "sidebarLeft", Value: ojson.Number("280")},
		},
	}

	results, err := evaluateClaims(measured)
	if err != nil {
		t.Fatalf("evaluateClaims(valid) error = %v, want nil", err)
	}
	if len(results) != 5 {
		t.Fatalf("len(evaluateClaims(valid)) = %d, want 5", len(results))
	}
	for _, result := range results {
		if !result.ok {
			t.Errorf("claim %q ok = false, want true", result.name)
		}
	}

	measured.focus = ojson.Null{}
	if _, err := evaluateClaims(measured); err == nil {
		t.Errorf("evaluateClaims(null focus) error = nil, want non-nil")
	}
}

func TestJSONHelpers(t *testing.T) {
	t.Parallel()

	nested := ojson.Object{
		{Key: "arr", Value: ojson.Array{ojson.Number("10"), ojson.String("hi")}},
	}
	if got := get(nested, "arr", 1); got != ojson.String("hi") {
		t.Errorf("get(arr, 1) = %#v, want %q", got, "hi")
	}
	if got := get(nested, "arr", -1); got != nil {
		t.Errorf("get(arr, -1) = %#v, want nil", got)
	}
	if got := get(nested, "arr", 5); got != nil {
		t.Errorf("get(arr, 5) = %#v, want nil", got)
	}
	if got := get(nested, "missing", "x"); got != nil {
		t.Errorf("get(missing, x) = %#v, want nil", got)
	}

	if got := numberValue(ojson.Number("42.5")); got != 42.5 {
		t.Errorf("numberValue(42.5) = %v, want 42.5", got)
	}
	if got := numberValue(ojson.String("42")); !math.IsNaN(got) {
		t.Errorf("numberValue(String) = %v, want NaN", got)
	}
	if got := numberValue(ojson.Number("nope")); !math.IsNaN(got) {
		t.Errorf("numberValue(bad Number) = %v, want NaN", got)
	}

	if truthy(ojson.Bool(false)) || truthy(ojson.Number("0")) || truthy(ojson.String("")) || truthy(ojson.Null{}) || truthy(nil) {
		t.Errorf("falsy values reported truthy")
	}
	if !truthy(ojson.Bool(true)) || !truthy(ojson.Number("1")) || !truthy(ojson.String("x")) || !truthy(ojson.Object{}) || !truthy(ojson.Array{}) {
		t.Errorf("truthy values reported falsy")
	}
}

// index.html names each frame as measure asks for it: the page, then its width
func TestFrameID(t *testing.T) {
	if got := frames[0].id(); got != "tabs-320" {
		t.Errorf("the first frame's id = %q, want %q", got, "tabs-320")
	}
	if got := frames[len(frames)-1].id(); got != "content-1920" {
		t.Errorf("the last frame's id = %q, want %q", got, "content-1920")
	}
}

// a frame is found by its page and width, not by where it stands in frames: measure reads each
// width's own frame when two are swapped, and finds none where a width has none
func TestFrameOfFindsAFrameByItsPageAndWidthWhereverItStands(t *testing.T) {
	swapped := []frame{frames[0], frames[2], frames[1], frames[3]}
	for _, tc := range []struct {
		page  string
		width int
		want  frame
	}{
		{page: "tabs", width: 320, want: frame{page: "tabs", width: 320, height: 60}},
		{page: "content", width: 900, want: frame{page: "content", width: 900, height: 200}},
		{page: "content", width: 1200, want: frame{page: "content", width: 1200, height: 200}},
		{page: "content", width: 1920, want: frame{page: "content", width: 1920, height: 200}},
	} {
		if got, ok := frameOf(swapped, tc.page, tc.width); !ok || got != tc.want {
			t.Errorf("frameOf(frames with 900 and 1200 swapped, %q, %d) = (%+v, %v), want (%+v, true)", tc.page, tc.width, got, ok, tc.want)
		}
	}
	wantNone := frame{page: "", width: 0, height: 0}
	if got, ok := frameOf(swapped, "content", 390); ok || got != wantNone {
		t.Errorf("frameOf(frames, %q, %d) = (%+v, %v), want (%+v, false)", "content", 390, got, ok, wantNone)
	}
}
