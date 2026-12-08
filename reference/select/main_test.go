package main

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
)

func passingIOSRecord() map[string]any {
	return map[string]any{
		"opened": map[string]any{
			"open":  true,
			"focus": "input",
		},
		"typed": map[string]any{
			"value": "mac",
		},
		"plainMore": map[string]any{
			"open":     false,
			"moreOpen": true,
			"focus":    "BODY",
		},
		"more": map[string]any{
			"open":     false,
			"moreOpen": true,
			"focus":    "BODY",
		},
		"plainExplore": map[string]any{
			"selection": " Explore\n",
		},
		"explore": map[string]any{
			"selection": "",
		},
	}
}

func passingDesktopRecord() map[string]any {
	return map[string]any{
		"rest": map[string]any{
			"userSelect": map[string]any{
				"bar": []any{"none", "none"},
			},
		},
		"plainAll": map[string]any{
			"selection": "Store\nMore\nSelectable",
		},
		"all": map[string]any{
			"selection": "Selectable",
		},
		"plainExplore": map[string]any{
			"selection": " Explore ",
		},
		"more": map[string]any{
			"moreOpen": true,
		},
		"explore": map[string]any{
			"selection": "",
		},
		"opened": map[string]any{
			"open":     true,
			"moreOpen": false,
			"focus":    "input",
		},
		"plainHeading": map[string]any{
			"selection": "\nShortcuts\t",
		},
		"heading": map[string]any{
			"selection": "",
		},
		"focused": map[string]any{
			"focus": "input",
		},
		"typed": map[string]any{
			"value": "mac",
		},
		"selectedAll": map[string]any{
			"fieldSelection": []any{float64(0), float64(3)},
		},
	}
}

func TestClaimsOfOnTheSimulatorFailsTheOneClaimAReportBreaks(t *testing.T) {
	claims := claimsOf(probe.Simulator, passingIOSRecord())
	if got, want := len(claims), 5; got != want {
		t.Fatalf("len(claimsOf(probe.Simulator, ...)) = %d, want %d", got, want)
	}
	wantNames := []string{
		"the search button, tapped, opens its flyout, the focus on its field",
		"XCUITest's keyboard types into the field (\"mac\"), the bar's user-select: none over it",
		"the link's flyout's button, tapped, closes the search and opens its flyout, the field left",
		"where the bar can be selected, a long press on the flyout's heading selects its text",
		"where it cannot, the same long press selects nothing",
	}
	for i, item := range claims {
		if !item.ok {
			t.Errorf("claim[%d] (%s) = false, want true", i, item.name)
		}
		if item.name != wantNames[i] {
			t.Errorf("claim[%d].name = %q, want %q", i, item.name, wantNames[i])
		}
	}

	cases := []struct {
		name      string
		mutate    func(rec map[string]any)
		failIndex int
	}{
		{
			name: "search flyout not open",
			mutate: func(rec map[string]any) {
				rec["opened"] = map[string]any{"open": false, "focus": "input"}
			},
			failIndex: 0,
		},
		{
			name: "more leaves the search open",
			mutate: func(rec map[string]any) {
				rec["more"] = map[string]any{"open": true, "moreOpen": true, "focus": "BODY"}
			},
			failIndex: 2,
		},
		{
			name: "more does not open its flyout",
			mutate: func(rec map[string]any) {
				rec["more"] = map[string]any{"open": false, "moreOpen": false, "focus": "BODY"}
			},
			failIndex: 2,
		},
		{
			name: "explore reported no selection at all",
			mutate: func(rec map[string]any) {
				rec["explore"] = map[string]any{}
			},
			failIndex: 4,
		},
		{
			name: "search flyout does not focus input",
			mutate: func(rec map[string]any) {
				rec["opened"] = map[string]any{"open": true, "focus": "BODY"}
			},
			failIndex: 0,
		},
		{
			name: "typed value mismatch",
			mutate: func(rec map[string]any) {
				rec["typed"] = map[string]any{"value": ""}
			},
			failIndex: 1,
		},
		{
			name: "plainMore keeps focus on input",
			mutate: func(rec map[string]any) {
				rec["plainMore"] = map[string]any{"open": false, "moreOpen": true, "focus": "input"}
			},
			failIndex: 2,
		},
		{
			name: "plainExplore did not select Explore",
			mutate: func(rec map[string]any) {
				rec["plainExplore"] = map[string]any{"selection": ""}
			},
			failIndex: 3,
		},
		{
			name: "explore leaked selection",
			mutate: func(rec map[string]any) {
				rec["explore"] = map[string]any{"selection": "Explore"}
			},
			failIndex: 4,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := passingIOSRecord()
			tc.mutate(rec)
			got := claimsOf(probe.Simulator, rec)
			for i, item := range got {
				want := i != tc.failIndex
				if item.ok != want {
					t.Errorf("claim[%d] (%s) = %v, want %v", i, item.name, item.ok, want)
				}
			}
		})
	}
}

func TestClaimsOfByThePointerFailsTheOneClaimAStateBreaks(t *testing.T) {
	claims := claimsOf(probe.Playwright, passingDesktopRecord())
	if got, want := len(claims), 10; got != want {
		t.Fatalf("len(claimsOf(probe.Playwright, ...)) = %d, want %d", got, want)
	}
	wantNames := []string{
		"the bar computes user-select: none (-webkit-user-select where the browser has no other)",
		"where the bar can be selected, Select All on the page takes the bar's text with the page's",
		"where it cannot, Select All takes the page's text alone",
		"where the bar can be selected, a double-click on a link's flyout's heading selects its text",
		"where it cannot, the same double-click selects nothing",
		"the search button opens its flyout, the focus on its field",
		"where the bar can be selected, a double-click on the search's heading selects its text",
		"where it cannot, the same double-click selects nothing",
		"the field clicked, keys typed go into it (\"mac\")",
		"Select All (the command key and A) in the field selects its text whole",
	}
	for i, item := range claims {
		if !item.ok {
			t.Errorf("claim[%d] (%s) = false, want true", i, item.name)
		}
		if item.name != wantNames[i] {
			t.Errorf("claim[%d].name = %q, want %q", i, item.name, wantNames[i])
		}
	}

	t.Run("webkit-user-select fallback when unprefixed is empty", func(t *testing.T) {
		rec := passingDesktopRecord()
		rec["rest"] = map[string]any{
			"userSelect": map[string]any{
				"bar": []any{"", "none"},
			},
		}
		got := claimsOf(probe.Playwright, rec)
		if !got[0].ok {
			t.Errorf("claim[0] (%s) = false, want true", got[0].name)
		}
	})

	cases := []struct {
		name      string
		mutate    func(rec map[string]any)
		failIndex int
	}{
		{
			name: "plainAll omits the page's text",
			mutate: func(rec map[string]any) {
				rec["plainAll"] = map[string]any{"selection": "Store\nMore"}
			},
			failIndex: 1,
		},
		{
			name: "all selects nothing",
			mutate: func(rec map[string]any) {
				rec["all"] = map[string]any{"selection": ""}
			},
			failIndex: 2,
		},
		{
			name: "more did not open its flyout",
			mutate: func(rec map[string]any) {
				rec["more"] = map[string]any{"moreOpen": false}
			},
			failIndex: 4,
		},
		{
			name: "search flyout not open",
			mutate: func(rec map[string]any) {
				rec["opened"] = map[string]any{"open": false, "moreOpen": false, "focus": "input"}
			},
			failIndex: 5,
		},
		{
			name: "search flyout does not focus input",
			mutate: func(rec map[string]any) {
				rec["opened"] = map[string]any{"open": true, "moreOpen": false, "focus": "BODY"}
			},
			failIndex: 5,
		},
		{
			name: "plainHeading selected other text",
			mutate: func(rec map[string]any) {
				rec["plainHeading"] = map[string]any{"selection": "Other"}
			},
			failIndex: 6,
		},
		{
			name: "heading reported no selection at all",
			mutate: func(rec map[string]any) {
				rec["heading"] = map[string]any{}
			},
			failIndex: 7,
		},
		{
			name: "field clicked but not focused",
			mutate: func(rec map[string]any) {
				rec["focused"] = map[string]any{"focus": "BODY"}
			},
			failIndex: 8,
		},
		{
			name: "selectedAll starts after the first character",
			mutate: func(rec map[string]any) {
				rec["selectedAll"] = map[string]any{"fieldSelection": []any{float64(1), float64(3)}}
			},
			failIndex: 9,
		},
		{
			name: "bar user-select is auto",
			mutate: func(rec map[string]any) {
				rec["rest"] = map[string]any{"userSelect": map[string]any{"bar": []any{"auto", "auto"}}}
			},
			failIndex: 0,
		},
		{
			name: "plainAll omits bar text",
			mutate: func(rec map[string]any) {
				rec["plainAll"] = map[string]any{"selection": "Selectable"}
			},
			failIndex: 1,
		},
		{
			name: "all includes bar text",
			mutate: func(rec map[string]any) {
				rec["all"] = map[string]any{"selection": "Store\nSelectable"}
			},
			failIndex: 2,
		},
		{
			name: "plainExplore did not select Explore",
			mutate: func(rec map[string]any) {
				rec["plainExplore"] = map[string]any{"selection": "Other"}
			},
			failIndex: 3,
		},
		{
			name: "explore selected text",
			mutate: func(rec map[string]any) {
				rec["explore"] = map[string]any{"selection": "Explore"}
			},
			failIndex: 4,
		},
		{
			name: "opened left moreOpen true",
			mutate: func(rec map[string]any) {
				rec["opened"] = map[string]any{"open": true, "moreOpen": true, "focus": "input"}
			},
			failIndex: 5,
		},
		{
			name: "plainHeading missing Shortcuts",
			mutate: func(rec map[string]any) {
				rec["plainHeading"] = map[string]any{"selection": nil}
			},
			failIndex: 6,
		},
		{
			name: "heading selected text",
			mutate: func(rec map[string]any) {
				rec["heading"] = map[string]any{"selection": "Shortcuts"}
			},
			failIndex: 7,
		},
		{
			name: "typed value mismatch",
			mutate: func(rec map[string]any) {
				rec["typed"] = map[string]any{"value": "ma"}
			},
			failIndex: 8,
		},
		{
			name: "selectedAll partial field selection",
			mutate: func(rec map[string]any) {
				rec["selectedAll"] = map[string]any{"fieldSelection": []any{float64(0), float64(2)}}
			},
			failIndex: 9,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := passingDesktopRecord()
			tc.mutate(rec)
			got := claimsOf(probe.Playwright, rec)
			for i, item := range got {
				want := i != tc.failIndex
				if item.ok != want {
					t.Errorf("claim[%d] (%s) = %v, want %v", i, item.name, item.ok, want)
				}
			}
		})
	}
}

func TestPutAddsEachValueUnderItsKeyAndLeavesTheObjectGiven(t *testing.T) {
	base := ojson.Object{{Key: "existing", Value: ojson.String("keep")}}
	got, err := put(base, []string{"first", "second"}, ojson.Array{ojson.Number("1"), ojson.Bool(true)})
	if err != nil {
		t.Fatalf("put() error = %v, want nil", err)
	}
	if gotJSON, wantJSON := string(ojson.MarshalCompact(got)), `{"existing":"keep","first":1,"second":true}`; gotJSON != wantJSON {
		t.Errorf("put() = %s, want %s", gotJSON, wantJSON)
	}
	if gotLen, wantLen := len(base), 1; gotLen != wantLen {
		t.Errorf("len(base) after put = %d, want %d", gotLen, wantLen)
	}
}

func TestPutFailsNamingTheKeysWhenTheValuesAreNotAsMany(t *testing.T) {
	base := ojson.Object{{Key: "existing", Value: ojson.String("keep")}}
	cases := []struct {
		name   string
		keys   []string
		values ojson.Array
		want   string
	}{
		{name: "fewer values", keys: []string{"a", "b"}, values: ojson.Array{ojson.Number("1")}, want: "reported 1 values for 2 keys (a, b)"},
		{name: "more values", keys: []string{"a"}, values: ojson.Array{ojson.Number("1"), ojson.Number("2")}, want: "reported 2 values for 1 keys (a)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := put(base, tc.keys, tc.values)
			if err == nil || err.Error() != tc.want {
				t.Errorf("put(base, %v, %d values): error %v, want %s", tc.keys, len(tc.values), err, tc.want)
			}
			if got != nil {
				t.Errorf("put(base, %v, %d values) = %v, want nil", tc.keys, len(tc.values), got)
			}
		})
	}
}

func TestTrimTrimsAStringAndIsNilForWhatIsNone(t *testing.T) {
	if got := trim("  Explore \n"); got != "Explore" {
		t.Errorf("trim(string) = %v, want %q", got, "Explore")
	}
	if got := trim(nil); got != nil {
		t.Errorf("trim(nil) = %v, want nil", got)
	}
}

func TestNumberIsNaNForWhatIsNoNumber(t *testing.T) {
	if got := number(float64(3)); got != 3 {
		t.Errorf("number(3) = %v, want 3", got)
	}
	if got := number("3"); !math.IsNaN(got) {
		t.Errorf("number(string) = %v, want NaN", got)
	}
}

func TestAtFollowsAPathAndIsNilOutsideAList(t *testing.T) {
	nested := map[string]any{"items": []any{"zero", "one"}}
	if got := at(nested, "items", 1); got != "one" {
		t.Errorf("at(nested, items, 1) = %v, want %q", got, "one")
	}
	if got := at(nested, "items", -1); got != nil {
		t.Errorf("at(nested, items, -1) = %v, want nil", got)
	}
	if got := at(nested, "items", 2); got != nil {
		t.Errorf("at(nested, items, 2) = %v, want nil", got)
	}
	if got := at(nested, "missing"); got != nil {
		t.Errorf("at(nested, missing) = %v, want nil", got)
	}
}

func TestJSOfNothingIsNothing(t *testing.T) {
	decoded, err := js(nil)
	if err != nil {
		t.Fatalf("js(nil) error = %v, want nil", err)
	}
	if decoded != nil {
		t.Errorf("js(nil) = %v, want nil", decoded)
	}
}

// stepPage records each call made on it, in order, and fails the call numbered failAt.
type stepPage struct {
	probe.Page

	log    []string
	failAt int
	err    error
}

func (p *stepPage) note(line string) error {
	p.log = append(p.log, line)
	if len(p.log) == p.failAt {
		return p.err
	}
	return nil
}

func (p *stepPage) Size(width, height int) error {
	return p.note(fmt.Sprintf("size %dx%d", width, height))
}
func (p *stepPage) Click(selector string) error    { return p.note("click " + selector) }
func (p *stepPage) Dblclick(selector string) error { return p.note("dblclick " + selector) }
func (p *stepPage) Press(key string) error         { return p.note("press " + key) }
func (p *stepPage) Type(text string) error         { return p.note("type " + text) }
func (p *stepPage) Go(url string) error            { return p.note("go " + url) }
func (p *stepPage) Run(expr string) (ojson.Value, error) {
	return ojson.String(expr), p.note("run " + expr)
}

const (
	stateScript = "Promise.resolve(window.cuiState())"
	clearScript = "Promise.resolve((getSelection().removeAllRanges(), true))"
)

func pointerCalls() []string {
	return []string{
		"size 1440x900",
		"run " + probe.Wait(500),
		"press ControlOrMeta+a", "run " + probe.Wait(300), "run " + stateScript,
		"run " + clearScript,
		"click #more", "run " + probe.Wait(600),
		"dblclick #explore", "run " + probe.Wait(300), "run " + stateScript,
		"click #search", "run " + probe.Wait(600),
		"dblclick #heading", "run " + probe.Wait(300), "run " + stateScript,
		"go http://127.0.0.1:1/",
		"run " + probe.Wait(500),
		"run " + stateScript,
		"press ControlOrMeta+a", "run " + probe.Wait(300), "run " + stateScript,
		"run " + clearScript,
		"click #more", "run " + probe.Wait(600), "run " + stateScript,
		"dblclick #explore", "run " + probe.Wait(300), "run " + stateScript,
		"click #search", "run " + probe.Wait(600), "run " + stateScript,
		"dblclick #heading", "run " + probe.Wait(300), "run " + stateScript,
		"click #input", "run " + probe.Wait(300), "run " + stateScript,
		"type mac", "run " + probe.Wait(300), "run " + stateScript,
		"press ControlOrMeta+a", "run " + probe.Wait(300), "run " + stateScript,
	}
}

func TestInBrowserDrivesBothPagesAndKeepsEachStateUnderItsKey(t *testing.T) {
	page := &stepPage{Page: nil, log: nil, failAt: 0, err: nil}
	got := ojson.Object{}
	if err := inBrowser(page, probe.Playwright, "http://127.0.0.1:1", &got); err != nil {
		t.Fatalf("inBrowser(page, Playwright): %v", err)
	}
	if want := pointerCalls(); !slices.Equal(page.log, want) {
		t.Errorf("inBrowser(page, Playwright) made the calls\n%s\nwant\n%s", strings.Join(page.log, "\n"), strings.Join(want, "\n"))
	}
	keys := make([]string, 0, len(got))
	for _, member := range got {
		keys = append(keys, member.Key)
		if member.Value != ojson.String(stateScript) {
			t.Errorf("inBrowser(page, Playwright) kept %v under %s, want the state script's answer", member.Value, member.Key)
		}
	}
	wantKeys := []string{"plainAll", "plainExplore", "plainHeading", "rest", "all", "more", "explore", "opened", "heading", "focused", "typed", "selectedAll"}
	if !slices.Equal(keys, wantKeys) {
		t.Errorf("inBrowser(page, Playwright) keys = %v, want %v", keys, wantKeys)
	}
}

func TestInBrowserStopsAtTheCallThatFails(t *testing.T) {
	errCall := errors.New("the page is gone")
	for failAt, line := range pointerCalls() {
		t.Run(fmt.Sprintf("call %d %s", failAt+1, line), func(t *testing.T) {
			page := &stepPage{Page: nil, log: nil, failAt: failAt + 1, err: errCall}
			got := ojson.Object{}
			if err := inBrowser(page, probe.Playwright, "http://127.0.0.1:1", &got); !errors.Is(err, errCall) {
				t.Errorf("inBrowser(page failing call %d): error %v, want %v", failAt+1, err, errCall)
			}
			if len(page.log) != failAt+1 {
				t.Errorf("inBrowser(page failing call %d) made %d calls, want %d", failAt+1, len(page.log), failAt+1)
			}
		})
	}
}

func TestRecordStepKeepsNoStateItCouldNotRead(t *testing.T) {
	errRead := errors.New("no state")
	page := &stepPage{Page: nil, log: nil, failAt: 2, err: errRead}
	got := ojson.Object{}
	err := recordStep(page, &got, step{key: "opened", act: func() error { return nil }, ms: 300})
	if !errors.Is(err, errRead) {
		t.Errorf("recordStep(page failing the state's read): error %v, want %v", err, errRead)
	}
	if len(got) != 0 {
		t.Errorf("recordStep(page failing the state's read) kept %v, want nothing", got)
	}
}

func TestRunRefusesToStartWithNoBrowserNamed(t *testing.T) {
	t.Setenv("BROWSER", "")
	passed, err := run()
	if !errors.Is(err, probe.ErrNoBrowser) {
		t.Errorf("run() with BROWSER empty: error %v, want probe.ErrNoBrowser", err)
	}
	if passed {
		t.Errorf("run() with BROWSER empty = true, want false")
	}
}
