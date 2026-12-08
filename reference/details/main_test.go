package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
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

func TestBuildPagesWrapsTheExampleAndNestsAndLinksItsFirstAnswerOpened(t *testing.T) {
	accordion := func(open, answer string) string {
		return "<div class=\"cui-accordion\">\n" +
			"<details class=\"cui-accordion-item\"" + open + "><summary>Q1</summary><div class=\"cui-accordion-answer\">" + answer + "</div></details>\n" +
			"<details class=\"cui-accordion-item\"><summary>Q2</summary><div class=\"cui-accordion-answer\"><p>Second.</p></div></details>\n" +
			"</div>"
	}
	example := accordion("", "<p>Add your address at checkout to see a delivery date.</p>")
	const head = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><style>.cui-accordion{display:block}</style></head><body>`
	const tail = "</body></html>\n"

	pageHTML, ringHTML, err := buildPages(".cui-accordion{display:block}", "\n"+example+"\n")
	if err != nil {
		t.Fatalf("buildPages(css, example): %v", err)
	}
	if want := head + example + tail; string(pageHTML) != want {
		t.Errorf("buildPages(css, example) page.html =\n%s\nwant\n%s", pageHTML, want)
	}
	wantRing := head + `<main style="padding: 24px"><div id="nested">` + accordion(" open", example) +
		`</div><div id="linked">` + accordion(" open", `<p><a href="#store">Visit a store</a> to collect your order.</p>`) + `</div></main>` + tail
	if string(ringHTML) != wantRing {
		t.Errorf("buildPages(css, example) ring.html =\n%s\nwant\n%s", ringHTML, wantRing)
	}
}

func TestBuildPagesRefusesAnExampleItCannotNestOrLink(t *testing.T) {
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
			if want := "the examples changed: ring.html is not what it says"; err == nil || err.Error() != want {
				t.Errorf("buildPages(css, %s): error %v, want %s", tc.example, err, want)
			}
			if pageHTML != nil || ringHTML != nil {
				t.Errorf("buildPages() returned (%d, %d) bytes on error, want (nil, nil)", len(pageHTML), len(ringHTML))
			}
		})
	}
}

func TestClaimsOfHoldsAnOpenedItemAndEachRingToItsClaim(t *testing.T) {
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

func TestClaimsOfWithNoRingsMakesNoRingClaim(t *testing.T) {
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

func TestClaimsOfFailsTheOneClaimAStateBreaks(t *testing.T) {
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
			name: "not open after the click",
			override: ojson.Member{Key: "opened", Value: ojson.Object{
				{Key: "open", Value: ojson.Bool(false)},
				{Key: "item", Value: ojson.Float(140)},
				{Key: "answer", Value: ojson.Float(80)},
				{Key: "chevron", Value: ojson.String("matrix(1, 0, 0, -1, 0, 0)")},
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
			for i, entry := range got {
				if want := i != tc.wantIdx; entry.ok != want {
					t.Errorf("claims[%d] (%q).ok = %v, want %v", i, entry.text, entry.ok, want)
				}
			}
		})
	}
}

func TestClaimsOfFailsARingWhoseSideIsNotShown(t *testing.T) {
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

func TestQuotedWritesTextAsAJavaScriptStringLiteral(t *testing.T) {
	if got, want := quoted(`a[href="#x"]`), `"a[href=\"#x\"]"`; got != want {
		t.Errorf("quoted(%s) = %s, want %s", `a[href="#x"]`, got, want)
	}
}

func TestGetIsNilOnWhatIsNoObject(t *testing.T) {
	if got := get(ojson.String("not-an-object"), "key"); got != nil {
		t.Errorf("get(non-object) = %v, want nil", got)
	}
}

func TestNumberIsNaNForWhatIsNoNumber(t *testing.T) {
	if got := number(ojson.String("123")); !math.IsNaN(got) {
		t.Errorf("number(string) = %v, want NaN", got)
	}
	if got := number(ojson.Number("bad")); !math.IsNaN(got) {
		t.Errorf("number(invalid) = %v, want NaN", got)
	}
}

func TestIsHoldsOnlyForTheStringWanted(t *testing.T) {
	cases := []struct {
		value ojson.Value
		want  bool
	}{
		{value: ojson.String("true"), want: true},
		{value: ojson.String("false"), want: false},
		{value: ojson.Bool(true), want: false},
		{value: nil, want: false},
	}
	for _, tc := range cases {
		if got := is(tc.value, "true"); got != tc.want {
			t.Errorf("is(%#v, %q) = %v, want %v", tc.value, "true", got, tc.want)
		}
	}
}

func TestTruthyIsJavaScriptsTruthiness(t *testing.T) {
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

const (
	focusScript = "Promise.resolve(document.hasFocus())"
	summary     = ".cui-accordion-item:nth-child(2) > summary"
	question    = "#nested .cui-accordion-answer > .cui-accordion-item:first-child > .cui-accordion-question"
	link        = "#linked .cui-accordion-answer a"
)

// ringPage answers as a page with the accordion would, and records each call in order. The window
// is behind for the first `behind` looks, a ring's target takes the focus at the Tab numbered
// tabsToFocus after the page is opened (0: never), and the first ringBehind ring reads say the
// window was behind. The call numbered failAt fails.
type ringPage struct {
	probe.Page

	behind      int
	tabsToFocus int
	ringBehind  int
	failAt      int
	err         error

	log       []string
	looks     int
	reads     int
	tabs      int
	ringReads int
	closed    int
}

func (p *ringPage) note(line string) error {
	p.log = append(p.log, line)
	if len(p.log) == p.failAt {
		return p.err
	}
	return nil
}

func (p *ringPage) Size(width, height int) error {
	return p.note(fmt.Sprintf("size %dx%d", width, height))
}
func (p *ringPage) Click(selector string) error { return p.note("click " + selector) }
func (p *ringPage) Shot() (string, error)       { return "PNG", p.note("shot") }

func (p *ringPage) Go(url string) error {
	p.tabs = 0
	return p.note("go " + url)
}

func (p *ringPage) Press(key string) error {
	p.tabs++
	return p.note("press " + key)
}

func (p *ringPage) Close() error {
	p.closed++
	return p.err
}

func (p *ringPage) Run(expr string) (ojson.Value, error) {
	err := p.note("run " + expr)
	switch {
	case expr == focusScript:
		p.looks++
		return ojson.Bool(p.looks > p.behind), err
	case expr == read:
		p.reads++
		return ojson.Float(float64(p.reads)), err
	case strings.HasPrefix(expr, "Promise.resolve(document.activeElement === "):
		return ojson.Bool(p.tabsToFocus > 0 && p.tabs >= p.tabsToFocus), err
	case strings.HasPrefix(expr, "(async () => {"):
		p.ringReads++
		return ojson.Object{{Key: "hasFocus", Value: ojson.Bool(p.ringReads > p.ringBehind)}}, err
	}
	return ojson.Bool(true), err
}

func frontPage() *ringPage {
	return &ringPage{Page: nil, behind: 0, tabsToFocus: 1, ringBehind: 0, failAt: 0, err: nil, log: nil, looks: 0, reads: 0, tabs: 0, ringReads: 0, closed: 0}
}

func target(drive probe.Drive) runTarget {
	return runTarget{drive: drive, origin: "http://127.0.0.1:1", ringJS: "SRC"}
}

func ringCalls(selector string) []string {
	quotedSelector := `"` + selector + `"`
	return []string{
		"go http://127.0.0.1:1/ring.html",
		"run " + probe.Wait(300),
		"press Tab",
		"run Promise.resolve(document.activeElement === document.querySelector(" + quotedSelector + "))",
		"run " + probe.Wait(300),
		"run " + focusScript,
		"shot",
		"run (async () => {\nSRC\nreturn ring(" + quotedSelector + ", \"PNG\");\n})()",
	}
}

func pointerCalls() []string {
	return slices.Concat(
		[]string{
			"run " + read,
			"run " + focusScript,
			"click " + summary,
			"run " + probe.Wait(120),
			"run " + read,
			"run " + probe.Wait(580),
			"run " + read,
			"size 1200x900",
		},
		ringCalls(question), ringCalls(link),
		[]string{"size 390x900"},
		ringCalls(question), ringCalls(link),
	)
}

func TestStepsOpensTheItemThenReadsEachRingAtBothWidths(t *testing.T) {
	page := frontPage()
	got, err := steps(page, target(probe.Playwright))
	if err != nil {
		t.Fatalf("steps(page, Playwright): %v", err)
	}
	if want := pointerCalls(); !slices.Equal(page.log, want) {
		t.Errorf("steps(page, Playwright) made the calls\n%s\nwant\n%s", strings.Join(page.log, "\n"), strings.Join(want, "\n"))
	}
	want := `{"waited":{"click":0,"question at 1200, 1":0,"link at 1200, 1":0,"question at 390, 1":0,"link at 390, 1":0},` +
		`"closed":1,"opening":2,"opened":3,` +
		`"rings":{"question at 1200":{"hasFocus":true},"link at 1200":{"hasFocus":true},"question at 390":{"hasFocus":true},"link at 390":{"hasFocus":true}}}`
	if have := string(ojson.MarshalCompact(got)); have != want {
		t.Errorf("steps(page, Playwright) =\n%s\nwant\n%s", have, want)
	}
}

func TestStepsOnTheSimulatorClicksByScriptAndReadsNoRing(t *testing.T) {
	page := frontPage()
	got, err := steps(page, target(probe.Simulator))
	if err != nil {
		t.Fatalf("steps(page, Simulator): %v", err)
	}
	// probe.Script writes its selector as encoding/json does
	selector, err := json.Marshal(summary)
	if err != nil {
		t.Fatalf("json.Marshal(%q): %v", summary, err)
	}
	wantLog := []string{
		"run " + read,
		"run " + focusScript,
		"run Promise.resolve((document.querySelector(" + string(selector) + ").click(), true))",
		"run " + probe.Wait(120),
		"run " + read,
		"run " + probe.Wait(580),
		"run " + read,
	}
	if !slices.Equal(page.log, wantLog) {
		t.Errorf("steps(page, Simulator) made the calls\n%s\nwant\n%s", strings.Join(page.log, "\n"), strings.Join(wantLog, "\n"))
	}
	want := `{"waited":{"click":0},"closed":1,"opening":2,"opened":3}`
	if have := string(ojson.MarshalCompact(got)); have != want {
		t.Errorf("steps(page, Simulator) = %s, want %s", have, want)
	}
	if rings := got.Get("rings"); rings != nil {
		t.Errorf("steps(page, Simulator) rings = %v, want none", rings)
	}
}

func TestStepsInSafariClicksTheQuestionByThePointerAndTabsWithOption(t *testing.T) {
	page := frontPage()
	if _, err := steps(page, target(probe.Safari)); err != nil {
		t.Fatalf("steps(page, Safari): %v", err)
	}
	var acted []string
	for _, line := range page.log {
		if strings.HasPrefix(line, "click ") || strings.HasPrefix(line, "press ") {
			acted = append(acted, line)
		}
	}
	want := []string{"click " + summary, "press Alt+Tab", "press Alt+Tab", "press Alt+Tab", "press Alt+Tab"}
	if !slices.Equal(acted, want) {
		t.Errorf("steps(page, Safari) clicked and pressed %q, want %q", acted, want)
	}
}

func TestStepsWaitsForTheWindowToComeToTheFrontAndNamesHowLong(t *testing.T) {
	cases := []struct {
		name      string
		behind    int
		wantClick string
		wantLooks int
	}{
		{name: "in front at once", behind: 0, wantClick: "0", wantLooks: 1},
		{name: "behind for two looks", behind: 2, wantClick: "500", wantLooks: 3},
		{name: "in front at the last look", behind: 39, wantClick: "9750", wantLooks: 40},
		{name: "never in front", behind: 1000, wantClick: "null", wantLooks: 40},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			page := frontPage()
			page.behind = tc.behind
			got, err := steps(page, target(probe.Simulator))
			if err != nil {
				t.Fatalf("steps(page behind for %d looks): %v", tc.behind, err)
			}
			if have := string(ojson.MarshalCompact(get(got.Get("waited"), "click"))); have != tc.wantClick {
				t.Errorf("steps(page behind for %d looks) waited %s for the click, want %s", tc.behind, have, tc.wantClick)
			}
			if page.looks != tc.wantLooks {
				t.Errorf("steps(page behind for %d looks) looked %d times, want %d", tc.behind, page.looks, tc.wantLooks)
			}
			waits := 0
			for _, line := range page.log {
				if line == "run "+probe.Wait(250) {
					waits++
				}
			}
			if want := min(tc.behind, 40); waits != want {
				t.Errorf("steps(page behind for %d looks) waited 250ms %d times, want %d", tc.behind, waits, want)
			}
		})
	}
}

func TestStepsGivesUpATargetTwelveTabsDoNotReachAndTakesNoPictureOfIt(t *testing.T) {
	page := frontPage()
	page.tabsToFocus = 0
	got, err := steps(page, target(probe.Playwright))
	if err != nil {
		t.Fatalf("steps(page whose targets never take the focus): %v", err)
	}
	presses, shots := 0, 0
	for _, line := range page.log {
		switch line {
		case "press Tab":
			presses++
		case "shot":
			shots++
		}
	}
	if presses != 48 || shots != 0 {
		t.Errorf("steps(page whose targets never take the focus) pressed Tab %d times and took %d pictures, want 48 and 0", presses, shots)
	}
	want := `{"question at 1200":{"focused":false},"link at 1200":{"focused":false},"question at 390":{"focused":false},"link at 390":{"focused":false}}`
	if have := string(ojson.MarshalCompact(got.Get("rings"))); have != want {
		t.Errorf("steps(page whose targets never take the focus) rings = %s, want %s", have, want)
	}
}

func TestStepsStopsTabbingAtTheTabThatReachesTheTarget(t *testing.T) {
	page := frontPage()
	page.tabsToFocus = 12
	got, err := steps(page, target(probe.Playwright))
	if err != nil {
		t.Fatalf("steps(page whose targets take the focus at the twelfth Tab): %v", err)
	}
	presses := 0
	for _, line := range page.log {
		if line == "press Tab" {
			presses++
		}
	}
	if presses != 48 {
		t.Errorf("steps(page whose targets take the focus at the twelfth Tab) pressed Tab %d times, want 48", presses)
	}
	if have, want := string(ojson.MarshalCompact(get(got.Get("rings"), "link at 390"))), `{"hasFocus":true}`; have != want {
		t.Errorf("steps(page whose targets take the focus at the twelfth Tab) link at 390 = %s, want %s", have, want)
	}
}

func TestStepsReadsARingAgainUpToThreeTimesWhileTheWindowWasBehind(t *testing.T) {
	page := frontPage()
	page.ringBehind = 5
	got, err := steps(page, target(probe.Playwright))
	if err != nil {
		t.Fatalf("steps(page whose first five ring reads were behind): %v", err)
	}
	waited, _ := got.Get("waited").(ojson.Object)
	keys := make([]string, 0, len(waited))
	for _, member := range waited {
		keys = append(keys, member.Key)
	}
	wantKeys := []string{
		"click",
		"question at 1200, 1", "question at 1200, 2", "question at 1200, 3",
		"link at 1200, 1", "link at 1200, 2", "link at 1200, 3",
		"question at 390, 1",
		"link at 390, 1",
	}
	if !slices.Equal(keys, wantKeys) {
		t.Errorf("steps(page whose first five ring reads were behind) waited for %q, want %q", keys, wantKeys)
	}
	want := `{"question at 1200":{"hasFocus":false},"link at 1200":{"hasFocus":true},"question at 390":{"hasFocus":true},"link at 390":{"hasFocus":true}}`
	if have := string(ojson.MarshalCompact(got.Get("rings"))); have != want {
		t.Errorf("steps(page whose first five ring reads were behind) rings = %s, want %s", have, want)
	}
}

func TestStepsStopsAtTheCallThatFails(t *testing.T) {
	errCall := errors.New("the page is gone")
	for failAt, line := range pointerCalls() {
		t.Run(fmt.Sprintf("call %d %s", failAt+1, strings.SplitN(line, "\n", 2)[0]), func(t *testing.T) {
			page := frontPage()
			page.failAt, page.err = failAt+1, errCall
			got, err := steps(page, target(probe.Playwright))
			if !errors.Is(err, errCall) {
				t.Errorf("steps(page failing call %d): error %v, want %v", failAt+1, err, errCall)
			}
			if got != nil {
				t.Errorf("steps(page failing call %d) = %v, want nil", failAt+1, got)
			}
			if len(page.log) != failAt+1 {
				t.Errorf("steps(page failing call %d) made %d calls, want %d", failAt+1, len(page.log), failAt+1)
			}
		})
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
			page := frontPage()
			page.err = tc.closeErr
			if got := closeAfter(page, tc.runErr); !errors.Is(got, tc.want) {
				t.Errorf("closeAfter(page, %v) = %v, want %v", tc.runErr, got, tc.want)
			}
			if page.closed != 1 {
				t.Errorf("closeAfter(page, %v) closed the page %d times, want 1", tc.runErr, page.closed)
			}
		})
	}
}

func TestRunRefusesToStartWithNoBrowserNamed(t *testing.T) {
	t.Setenv("BROWSER", "")
	held, err := run(nil, nil)
	if !errors.Is(err, probe.ErrNoBrowser) {
		t.Errorf("run() with BROWSER empty: error %v, want probe.ErrNoBrowser", err)
	}
	if held {
		t.Errorf("run() with BROWSER empty = true, want false")
	}
}
