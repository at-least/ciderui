package main

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
)

func compact(value ojson.Value) string { return string(ojson.MarshalCompact(value)) }

// the tabs' row as measure's read gives it
type rowRead struct {
	wrap, scrollHeight, clientHeight, offsetHeight, scrollWidth, clientWidth string
}

func (read rowRead) object() ojson.Object {
	return ojson.Object{
		{Key: "wrap", Value: ojson.String(read.wrap)},
		{Key: "scrollHeight", Value: ojson.Number(read.scrollHeight)},
		{Key: "clientHeight", Value: ojson.Number(read.clientHeight)},
		{Key: "offsetHeight", Value: ojson.Number(read.offsetHeight)},
		{Key: "scrollWidth", Value: ojson.Number(read.scrollWidth)},
		{Key: "clientWidth", Value: ojson.Number(read.clientWidth)},
	}
}

func TestEvaluateTabsRowHoldsOneRowThatScrollsSidewaysWithNoScrollbar(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		row  ojson.Object
		want bool
	}{
		{name: "single overflowing row without scrollbar height", row: rowRead{wrap: "nowrap", scrollHeight: "30", clientHeight: "30", offsetHeight: "31", scrollWidth: "372", clientWidth: "320"}.object(), want: true},
		{name: "wrapped row fails", row: rowRead{wrap: "wrap", scrollHeight: "30", clientHeight: "30", offsetHeight: "30", scrollWidth: "372", clientWidth: "320"}.object(), want: false},
		{name: "scrollbar height exceeds 1px border", row: rowRead{wrap: "nowrap", scrollHeight: "30", clientHeight: "30", offsetHeight: "45", scrollWidth: "372", clientWidth: "320"}.object(), want: false},
		{name: "vertical overflow fails", row: rowRead{wrap: "nowrap", scrollHeight: "60", clientHeight: "30", offsetHeight: "30", scrollWidth: "372", clientWidth: "320"}.object(), want: false},
		{name: "no horizontal overflow fails", row: rowRead{wrap: "nowrap", scrollHeight: "30", clientHeight: "30", offsetHeight: "30", scrollWidth: "320", clientWidth: "320"}.object(), want: false},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := evaluateTabsRow(testCase.row)
			if got.ok != testCase.want {
				t.Errorf("evaluateTabsRow(%s).ok = %v, want %v", testCase.name, got.ok, testCase.want)
			}
			if want := "1 tabs one row, scrolling sideways"; got.name != want {
				t.Errorf("evaluateTabsRow(%s).name = %q, want %q", testCase.name, got.name, want)
			}
			if have, want := compact(got.value), compact(testCase.row); have != want {
				t.Errorf("evaluateTabsRow(%s).value = %s, want the read %s", testCase.name, have, want)
			}
		})
	}
}

// the focused tab as measure's read gives it, in a row 320px wide
type focusRead struct {
	focused, focusVisible           bool
	outlineOffset, tabStart, tabEnd string
}

func (read focusRead) object() ojson.Object {
	return ojson.Object{
		{Key: "focused", Value: ojson.Bool(read.focused)},
		{Key: "focusVisible", Value: ojson.Bool(read.focusVisible)},
		{Key: "outlineOffset", Value: ojson.String(read.outlineOffset)},
		{Key: "tab", Value: ojson.Array{ojson.Number(read.tabStart), ojson.Number(read.tabEnd)}},
		{Key: "row", Value: ojson.Number("320")},
	}
}

func TestEvaluateFocusHoldsATabBroughtInWholeWithItsRingInside(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		focus     ojson.Object
		wantOK    bool
		wantShown ojson.Value
	}{
		{
			name:      "focused in full with focus-visible ring inside",
			focus:     focusRead{focused: true, focusVisible: true, outlineOffset: "-2px", tabStart: "265", tabEnd: "320"}.object(),
			wantOK:    true,
			wantShown: ojson.Number("55"),
		},
		{
			name:      "focus-visible false allows any outline offset",
			focus:     focusRead{focused: true, focusVisible: false, outlineOffset: "0px", tabStart: "265", tabEnd: "320"}.object(),
			wantOK:    true,
			wantShown: ojson.Number("55"),
		},
		{
			name:      "focus-visible true with wrong outline offset fails",
			focus:     focusRead{focused: true, focusVisible: true, outlineOffset: "0px", tabStart: "265", tabEnd: "320"}.object(),
			wantOK:    false,
			wantShown: ojson.Number("55"),
		},
		{
			name:      "tab clipped by 1px at the row's end passes",
			focus:     focusRead{focused: true, focusVisible: true, outlineOffset: "-2px", tabStart: "266", tabEnd: "321"}.object(),
			wantOK:    true,
			wantShown: ojson.Number("54"),
		},
		{
			name:      "tab clipped by 2px at the row's end fails",
			focus:     focusRead{focused: true, focusVisible: true, outlineOffset: "-2px", tabStart: "267", tabEnd: "322"}.object(),
			wantOK:    false,
			wantShown: ojson.Number("53"),
		},
		{
			name:      "clipped tab beyond 1px tolerance fails",
			focus:     focusRead{focused: true, focusVisible: true, outlineOffset: "-2px", tabStart: "317", tabEnd: "372"}.object(),
			wantOK:    false,
			wantShown: ojson.Number("3"),
		},
		{
			name:      "tab starting before the row fails",
			focus:     focusRead{focused: true, focusVisible: true, outlineOffset: "-2px", tabStart: "-5", tabEnd: "50"}.object(),
			wantOK:    false,
			wantShown: ojson.Number("50"),
		},
		{
			name:      "not focused fails",
			focus:     focusRead{focused: false, focusVisible: false, outlineOffset: "-2px", tabStart: "265", tabEnd: "320"}.object(),
			wantOK:    false,
			wantShown: ojson.Number("55"),
		},
		{
			name:      "missing geometry produces null shown and fails without panicking",
			focus:     ojson.Object{{Key: "focused", Value: ojson.Bool(true)}},
			wantOK:    false,
			wantShown: ojson.Null{},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := evaluateFocus(testCase.focus)
			if err != nil {
				t.Fatalf("evaluateFocus(%s): %v", testCase.name, err)
			}
			if got.ok != testCase.wantOK {
				t.Errorf("evaluateFocus(%s).ok = %v, want %v", testCase.name, got.ok, testCase.wantOK)
			}
			if want := "3 a tab focused by script: brought in whole, its ring inside where :focus-visible matches"; got.name != want {
				t.Errorf("evaluateFocus(%s).name = %q, want %q", testCase.name, got.name, want)
			}
			wantValue := compact(testCase.focus.With(ojson.Member{Key: "shown", Value: testCase.wantShown}))
			if have := compact(got.value); have != wantValue {
				t.Errorf("evaluateFocus(%s).value = %s, want the read with the width shown, %s", testCase.name, have, wantValue)
			}
		})
	}
}

func TestEvaluateFocusFailsOnAReadThatIsNoObject(t *testing.T) {
	t.Parallel()

	_, err := evaluateFocus(ojson.String("not-an-object"))
	if want := "the focus read gave ojson.String"; err == nil || err.Error() != want {
		t.Errorf("evaluateFocus(a string): error %v, want %s", err, want)
	}
}

func TestEvaluateContent900HoldsAnythingButAGrid(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		display string
		want    bool
	}{
		{display: "block", want: true},
		{display: "grid", want: false},
	} {
		read := ojson.Object{{Key: "display", Value: ojson.String(tc.display)}}
		got := evaluateContent900(read)
		if got.ok != tc.want {
			t.Errorf("evaluateContent900(display %s).ok = %v, want %v", tc.display, got.ok, tc.want)
		}
		if want := "4 page column at 900: one column"; got.name != want {
			t.Errorf("evaluateContent900(display %s).name = %q, want %q", tc.display, got.name, want)
		}
		if have, want := compact(got.value), compact(read); have != want {
			t.Errorf("evaluateContent900(display %s).value = %s, want the read %s", tc.display, have, want)
		}
	}
}

func column1200() ojson.Object {
	return ojson.Object{
		{Key: "display", Value: ojson.String("grid")},
		{Key: "sidebarLeft", Value: ojson.Number("40")},
		{Key: "sidebarWidth", Value: ojson.Number("225")},
		{Key: "mainLeft", Value: ojson.Number("295")},
		{Key: "header", Value: ojson.String("0px")},
		{Key: "body", Value: ojson.String("0px")},
	}
}

func TestEvaluateContent1200HoldsTheSidebarAndThePagePastIt(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		change ojson.Member
		want   bool
	}{
		{name: "as measured", change: ojson.Member{Key: "display", Value: ojson.String("grid")}, want: true},
		{name: "no grid", change: ojson.Member{Key: "display", Value: ojson.String("block")}, want: false},
		{name: "sidebar not 40px in", change: ojson.Member{Key: "sidebarLeft", Value: ojson.Number("24")}, want: false},
		{name: "sidebar not 225px wide", change: ojson.Member{Key: "sidebarWidth", Value: ojson.Number("240")}, want: false},
		{name: "page 32px past the sidebar", change: ojson.Member{Key: "mainLeft", Value: ojson.Number("297")}, want: false},
		{name: "padded header", change: ojson.Member{Key: "header", Value: ojson.String("16px")}, want: false},
		{name: "padded body", change: ojson.Member{Key: "body", Value: ojson.String("16px")}, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			read := column1200().With(tc.change)
			got := evaluateContent1200(read)
			if got.ok != tc.want {
				t.Errorf("evaluateContent1200(%s).ok = %v, want %v", compact(read), got.ok, tc.want)
			}
			if want := "4 page column at 1200: the sidebar 225px, 40px in, the page 30px past it, no room at its sides"; got.name != want {
				t.Errorf("evaluateContent1200(%s).name = %q, want %q", compact(read), got.name, want)
			}
			if have, want := compact(got.value), compact(read); have != want {
				t.Errorf("evaluateContent1200(%s).value = %s, want the read", want, have)
			}
		})
	}
}

func column1920() ojson.Object {
	return ojson.Object{
		{Key: "contentLeft", Value: ojson.Number("240")},
		{Key: "contentWidth", Value: ojson.Number("1440")},
		{Key: "sidebarLeft", Value: ojson.Number("280")},
	}
}

func TestEvaluateContent1920HoldsTheColumnCentered(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		change ojson.Member
		want   bool
	}{
		{name: "as measured", change: ojson.Member{Key: "contentLeft", Value: ojson.Number("240")}, want: true},
		{name: "column not centered", change: ojson.Member{Key: "contentLeft", Value: ojson.Number("0")}, want: false},
		{name: "column not 1440px wide", change: ojson.Member{Key: "contentWidth", Value: ojson.Number("1920")}, want: false},
		{name: "shifted sidebar", change: ojson.Member{Key: "sidebarLeft", Value: ojson.Number("240")}, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			read := column1920().With(tc.change)
			got := evaluateContent1920(read)
			if got.ok != tc.want {
				t.Errorf("evaluateContent1920(%s).ok = %v, want %v", compact(read), got.ok, tc.want)
			}
			if want := "4 page column at 1920: 1440px, centered, the sidebar 240px in"; got.name != want {
				t.Errorf("evaluateContent1920(%s).name = %q, want %q", compact(read), got.name, want)
			}
			if have, want := compact(got.value), compact(read); have != want {
				t.Errorf("evaluateContent1920(%s).value = %s, want the read", want, have)
			}
		})
	}
}

func heldMeasurements() measurements {
	return measurements{
		tabsRow:     rowRead{wrap: "nowrap", scrollHeight: "30", clientHeight: "30", offsetHeight: "31", scrollWidth: "372", clientWidth: "320"}.object(),
		focus:       focusRead{focused: true, focusVisible: true, outlineOffset: "-2px", tabStart: "265", tabEnd: "320"}.object(),
		content900:  ojson.Object{{Key: "display", Value: ojson.String("block")}},
		content1200: column1200(),
		content1920: column1920(),
	}
}

func TestEvaluateClaimsGivesTheFiveClaimsInTheirOrder(t *testing.T) {
	t.Parallel()

	results, err := evaluateClaims(heldMeasurements())
	if err != nil {
		t.Fatalf("evaluateClaims(held measurements): %v", err)
	}
	wantNames := []string{
		"1 tabs one row, scrolling sideways",
		"3 a tab focused by script: brought in whole, its ring inside where :focus-visible matches",
		"4 page column at 900: one column",
		"4 page column at 1200: the sidebar 225px, 40px in, the page 30px past it, no room at its sides",
		"4 page column at 1920: 1440px, centered, the sidebar 240px in",
	}
	if len(results) != len(wantNames) {
		t.Fatalf("len(evaluateClaims(held measurements)) = %d, want %d", len(results), len(wantNames))
	}
	for i, result := range results {
		if result.name != wantNames[i] {
			t.Errorf("evaluateClaims(held measurements)[%d].name = %q, want %q", i, result.name, wantNames[i])
		}
		if !result.ok {
			t.Errorf("evaluateClaims(held measurements)[%d] (%s).ok = false, want true", i, result.name)
		}
	}
}

func TestEvaluateClaimsFailsOnAFocusReadThatIsNoObject(t *testing.T) {
	t.Parallel()

	measured := heldMeasurements()
	measured.focus = ojson.Null{}
	results, err := evaluateClaims(measured)
	if want := "the focus read gave ojson.Null"; err == nil || err.Error() != want {
		t.Errorf("evaluateClaims(null focus): error %v, want %s", err, want)
	}
	if results != nil {
		t.Errorf("evaluateClaims(null focus) = %d claims, want none", len(results))
	}
}

func TestGetFollowsAPathAndIsNilOutsideWhatItReads(t *testing.T) {
	t.Parallel()

	nested := ojson.Object{
		{Key: "arr", Value: ojson.Array{ojson.Number("10"), ojson.String("hi")}},
	}
	cases := []struct {
		name string
		path []any
		want ojson.Value
	}{
		{name: "an array's item", path: []any{"arr", 1}, want: ojson.String("hi")},
		{name: "before the array", path: []any{"arr", -1}, want: nil},
		{name: "one past the array's end", path: []any{"arr", 2}, want: nil},
		{name: "far past the array's end", path: []any{"arr", 5}, want: nil},
		{name: "a key of a missing member", path: []any{"missing", "x"}, want: nil},
	}
	for _, tc := range cases {
		if got := get(nested, tc.path...); got != tc.want {
			t.Errorf("get(nested, %v) = %#v, want %#v", tc.path, got, tc.want)
		}
	}
}

func TestNumberValueIsNaNForWhatIsNoNumber(t *testing.T) {
	t.Parallel()

	if got := numberValue(ojson.Number("42.5")); got != 42.5 {
		t.Errorf("numberValue(42.5) = %v, want 42.5", got)
	}
	if got := numberValue(ojson.String("42")); !math.IsNaN(got) {
		t.Errorf("numberValue(String) = %v, want NaN", got)
	}
	if got := numberValue(ojson.Number("nope")); !math.IsNaN(got) {
		t.Errorf("numberValue(bad Number) = %v, want NaN", got)
	}
}

func TestTruthyIsJavaScriptsTruthiness(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		value ojson.Value
		want  bool
	}{
		{name: "undefined", value: nil, want: false},
		{name: "null", value: ojson.Null{}, want: false},
		{name: "false", value: ojson.Bool(false), want: false},
		{name: "zero", value: ojson.Number("0"), want: false},
		{name: "the empty string", value: ojson.String(""), want: false},
		{name: "true", value: ojson.Bool(true), want: true},
		{name: "a number", value: ojson.Number("1"), want: true},
		{name: "a string", value: ojson.String("x"), want: true},
		{name: "an empty object", value: ojson.Object{}, want: true},
		{name: "an empty array", value: ojson.Array{}, want: true},
	}
	for _, tc := range cases {
		if got := truthy(tc.value); got != tc.want {
			t.Errorf("truthy(%s) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestFrameIDIsItsPageThenItsWidth(t *testing.T) {
	if got := frames[0].id(); got != "tabs-320" {
		t.Errorf("the first frame's id = %q, want %q", got, "tabs-320")
	}
	if got := frames[len(frames)-1].id(); got != "content-1920" {
		t.Errorf("the last frame's id = %q, want %q", got, "content-1920")
	}
}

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

func TestContentWindowNamesAFramesWindowByItsQuotedId(t *testing.T) {
	if got, want := contentWindow("tabs-320"), `document.getElementById("tabs-320").contentWindow`; got != want {
		t.Errorf("contentWindow(%q) = %s, want %s", "tabs-320", got, want)
	}
}

type readPage struct {
	probe.Page

	ran    []string
	failAt int
	err    error
	closed int
}

func (p *readPage) Run(expr string) (ojson.Value, error) {
	p.ran = append(p.ran, expr)
	if len(p.ran) == p.failAt {
		return nil, p.err
	}
	return ojson.Float(float64(len(p.ran))), nil
}

func (p *readPage) Close() error {
	p.closed++
	return p.err
}

func TestMeasureReadsTheRowTheFocusAndEachColumnInItsOwnFrame(t *testing.T) {
	page := &readPage{Page: nil, ran: nil, failAt: 0, err: nil, closed: 0}
	got, err := measure(page)
	if err != nil {
		t.Fatalf("measure(page): %v", err)
	}
	// the first script waits for the frames; the next five read, each in the frame named
	wantFrames := []string{"", "tabs-320", "tabs-320", "content-900", "content-1200", "content-1920"}
	if len(page.ran) != len(wantFrames) {
		t.Fatalf("measure(page) ran %d scripts, want %d", len(page.ran), len(wantFrames))
	}
	if !strings.Contains(page.ran[0], "f.contentDocument.fonts.ready") {
		t.Errorf("measure(page) ran first\n%s\nwant the wait for each frame's fonts", page.ran[0])
	}
	for i, id := range wantFrames[1:] {
		if window := `document.getElementById("` + id + `").contentWindow`; !strings.Contains(page.ran[i+1], window) {
			t.Errorf("measure(page) script %d is\n%s\nwant one reading %s", i+2, page.ran[i+1], window)
		}
	}
	reads := []struct {
		name string
		got  ojson.Value
		want ojson.Value
	}{
		{name: "tabsRow", got: got.tabsRow, want: ojson.Float(2)},
		{name: "focus", got: got.focus, want: ojson.Float(3)},
		{name: "content900", got: got.content900, want: ojson.Float(4)},
		{name: "content1200", got: got.content1200, want: ojson.Float(5)},
		{name: "content1920", got: got.content1920, want: ojson.Float(6)},
	}
	for _, read := range reads {
		if read.got != read.want {
			t.Errorf("measure(page).%s = %v, want script %v's answer", read.name, read.got, read.want)
		}
	}
}

func TestMeasureStopsAtTheScriptThatFails(t *testing.T) {
	errRead := errors.New("the frame is gone")
	for failAt := 1; failAt <= 6; failAt++ {
		page := &readPage{Page: nil, ran: nil, failAt: failAt, err: errRead, closed: 0}
		got, err := measure(page)
		if !errors.Is(err, errRead) {
			t.Errorf("measure(page failing script %d): error %v, want %v", failAt, err, errRead)
		}
		if len(page.ran) != failAt {
			t.Errorf("measure(page failing script %d) ran %d scripts, want %d", failAt, len(page.ran), failAt)
		}
		if got.tabsRow != nil || got.focus != nil || got.content900 != nil || got.content1200 != nil || got.content1920 != nil {
			t.Errorf("measure(page failing script %d) = %+v, want no measurement", failAt, got)
		}
	}
}

func TestCloseAfterClosesThePageAndKeepsTheFirstError(t *testing.T) {
	errRun := errors.New("run failed")
	errClose := errors.New("close failed")
	cases := []struct {
		name     string
		runErr   error
		closeErr error
		want     error
	}{
		{name: "neither fails", runErr: nil, closeErr: nil, want: nil},
		{name: "the close fails", runErr: nil, closeErr: errClose, want: errClose},
		{name: "the run fails", runErr: errRun, closeErr: nil, want: errRun},
		{name: "both fail", runErr: errRun, closeErr: errClose, want: errRun},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			page := &readPage{Page: nil, ran: nil, failAt: 0, err: tc.closeErr, closed: 0}
			if got := closeAfter(page, tc.runErr); !errors.Is(got, tc.want) {
				t.Errorf("closeAfter(page, %v) = %v, want %v", tc.runErr, got, tc.want)
			}
			if page.closed != 1 {
				t.Errorf("closeAfter(page, %v) closed the page %d times, want 1", tc.runErr, page.closed)
			}
		})
	}
}

func TestCopyDirCopiesATreeOverWhatIsThere(t *testing.T) {
	src, dst := filepath.Join(t.TempDir(), "fonts"), filepath.Join(t.TempDir(), "site", "fonts")
	files := map[string]string{
		"inter.woff2":        "roman",
		"italic/inter.woff2": "italic",
	}
	for name, content := range files {
		path := filepath.Join(src, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("make %s: %v", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatalf("make %s: %v", dst, err)
	}
	if err := os.WriteFile(filepath.Join(dst, "inter.woff2"), []byte("an older face"), 0o644); err != nil {
		t.Fatalf("write the file already there: %v", err)
	}

	if err := copyDir(src, dst); err != nil {
		t.Fatalf("copyDir(src, dst): %v", err)
	}
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(dst, name))
		if err != nil {
			t.Errorf("copyDir(src, dst) left no %s: %v", name, err)
			continue
		}
		if string(got) != want {
			t.Errorf("copyDir(src, dst) %s = %q, want %q", name, got, want)
		}
	}
}

func TestCopyDirFailsOnATreeThatIsNotThere(t *testing.T) {
	dir := t.TempDir()
	err := copyDir(filepath.Join(dir, "missing"), filepath.Join(dir, "site"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("copyDir(a directory that is not there, dst) = %v, want os.ErrNotExist", err)
	}
}

func TestRunRefusesToStartWithNoBrowserNamed(t *testing.T) {
	t.Setenv("BROWSER", "")
	// no tools: the browser is refused before a tool is reached
	held, err := run(nil)
	if !errors.Is(err, probe.ErrNoBrowser) {
		t.Errorf("run() with BROWSER empty: error %v, want probe.ErrNoBrowser", err)
	}
	if held {
		t.Errorf("run() with BROWSER empty = true, want false")
	}
}

func TestInOwnDirGivesEachUseANewEmptyDirectoryAndRemovesItWithWhatWasLeftInIt(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	var dirs []string
	for range 2 {
		held, err := inOwnDir(func(dir string) (bool, error) {
			dirs = append(dirs, dir)
			entries, readErr := os.ReadDir(dir)
			if readErr != nil || len(entries) != 0 {
				t.Errorf("inOwnDir gave %s: entries %v, error %v, want an empty directory", dir, entries, readErr)
			}
			return true, os.WriteFile(filepath.Join(dir, "index.html"), []byte("a page"), 0o644)
		})
		if !held || err != nil {
			t.Errorf("inOwnDir(a use that holds) = (%t, %v), want (true, nil)", held, err)
		}
	}
	if len(dirs) != 2 || dirs[0] == dirs[1] {
		t.Fatalf("inOwnDir gave two uses %q, want two directories that differ", dirs)
	}
	for _, dir := range dirs {
		if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("after inOwnDir returned, os.Stat(%s) = %v, want os.ErrNotExist", dir, err)
		}
	}
}

func TestInOwnDirRemovesItsDirectoryAndKeepsTheErrorOfAUseThatFails(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	failure := errors.New("no browser answered")
	var given string
	held, err := inOwnDir(func(dir string) (bool, error) {
		given = dir
		return false, failure
	})
	if held || !errors.Is(err, failure) {
		t.Errorf("inOwnDir(a use that fails) = (%t, %v), want (false, %v)", held, err, failure)
	}
	if _, statErr := os.Stat(given); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("after inOwnDir returned its use's error, os.Stat(%s) = %v, want os.ErrNotExist", given, statErr)
	}
}

func TestInOwnDirFailsWhereNoDirectoryCanBeMade(t *testing.T) {
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	called := false
	held, err := inOwnDir(func(string) (bool, error) {
		called = true
		return true, nil
	})
	if held || !errors.Is(err, os.ErrNotExist) || called {
		t.Errorf("inOwnDir under a TMPDIR that is not there = (%t, %v), use called %t, want (false, os.ErrNotExist), not called", held, err, called)
	}
}

func TestRecordOfHoldsTheBrowserTheDateEachClaimAndTheLabelAndFailedNamesTheClaimsThatFailed(t *testing.T) {
	results := []claimResult{
		{name: "1 one row", ok: true, value: ojson.Number("30")},
		{name: "3 focus", ok: false, value: ojson.String("3.4px")},
	}
	record, fails := recordOf("chromium", "chromium 151 on linux", ojson.String("2026-12-09T00:00:00.000Z"), results), failed(results)
	const want = `{"browser":"chromium","date":"2026-12-09T00:00:00.000Z","claims":{"1 one row":{"ok":true,"value":30},"3 focus":{"ok":false,"value":"3.4px"}},"label":"chromium 151 on linux"}`
	if got := compact(record); got != want || !slices.Equal(fails, []string{"3 focus"}) {
		t.Errorf("recordOf, failed(one claim held, one failed) = (%s, %q), want (%s, [\"3 focus\"])", got, fails, want)
	}
}
