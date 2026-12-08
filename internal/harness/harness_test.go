package harness

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/reference"
)

func panicOf(fn func()) (recovered any) {
	defer func() { recovered = recover() }()
	fn()
	return nil
}

func TestAppleProbeTakesTheProbeAndOneState(t *testing.T) {
	t.Parallel()
	home := reference.Page{Name: "home"}
	for _, tc := range []struct {
		name  string
		state []string
		want  string
	}{
		{name: "no state", want: ""},
		{name: "one state", state: []string{"hover"}, want: "hover"},
	} {
		got := AppleProbe(home, "cta", tc.state...)
		if got.Page.Name != "home" || got.Probe != "cta" || got.State != tc.want || got.At != nil || got.As != nil {
			t.Errorf("AppleProbe(home, cta, %v) = %+v, want home's cta in state %q with no maps", tc.state, got, tc.want)
		}
	}
}

func TestAppleProbePanicsInTwoStates(t *testing.T) {
	t.Parallel()
	got := panicOf(func() { AppleProbe(reference.Page{Name: "home"}, "cta", "hover", "focus") })
	want := "harness: home:cta in 2 states: a probe was read in one"
	if fmt.Sprint(got) != want {
		t.Errorf("AppleProbe(home, cta, hover, focus) panicked with %v, want %q", got, want)
	}
}

func TestASCProbeNamesThePageAndItsProbe(t *testing.T) {
	t.Parallel()
	got := ASCProbe(reference.SignedInPage{Name: "hover-menu"}, "menu.item")
	if got.Page.Name != "hover-menu" || got.Probe != "menu.item" {
		t.Errorf("ASCProbe(hover-menu, menu.item) = %+v, want hover-menu's menu.item", got)
	}
}

func TestWith1600IsTheReferenceWidthsAfter1600(t *testing.T) {
	t.Parallel()
	if got, want := With1600, []int{1600, 1200, 900, 390}; !slices.Equal(got, want) {
		t.Errorf("With1600 = %v, want %v", got, want)
	}
}

// writeExample sets the working directory to one holding examples/name.html.
func writeExample(t *testing.T, name, markup string) {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.MkdirAll(filepath.Join(dir, "examples"), 0o755); err != nil {
		t.Fatalf("mkdir examples: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "examples", name+".html"), []byte(markup), 0o644); err != nil {
		t.Fatalf("write examples/%s.html: %v", name, err)
	}
}

func TestExampleReadsTheMarkupTrimmed(t *testing.T) {
	writeExample(t, "primary", "\n  <button class=\"cui-btn\">Save</button>\t\n")
	got, want := Example("primary"), `<button class="cui-btn">Save</button>`
	if got != want {
		t.Errorf(`Example("primary") = %q, want %q`, got, want)
	}
}

func TestExamplePanicsWithoutTheFile(t *testing.T) {
	writeExample(t, "primary", "<p>kept</p>")
	got := fmt.Sprint(panicOf(func() { Example("missing") }))
	if !strings.HasPrefix(got, "harness: ") || !strings.Contains(got, "examples/missing.html") {
		t.Errorf(`Example("missing") panicked with %q, want "harness: " and the file's path`, got)
	}
}

func TestReplaceReplacesTheFirstOldAlone(t *testing.T) {
	t.Parallel()
	const markup = `<input value="a"><input value="a">`
	got, want := Replace(markup, `value="a"`, `value="a" disabled`), `<input value="a" disabled><input value="a">`
	if got != want {
		t.Errorf("Replace(%q, value=\"a\", value=\"a\" disabled) = %q, want %q", markup, got, want)
	}
}

func TestReplacePanicsWhenTheMarkupHoldsNoOld(t *testing.T) {
	t.Parallel()
	got := panicOf(func() { Replace(`<input value="a">`, ` checked`, ` checked disabled`) })
	want := `harness: nothing to replace: the markup holds no " checked"`
	if fmt.Sprint(got) != want {
		t.Errorf(`Replace(<input value="a">, " checked", " checked disabled") panicked with %v, want %q`, got, want)
	}
}

func TestKitSheetImportsTheFontsTheIndexThenEveryPart(t *testing.T) {
	t.Parallel()
	parts := []kit.Part{
		{Set: "site", Name: "accordion", Dir: "components/site/accordion"},
		{Set: "console", Name: "console-btn", Dir: "components/console/console-btn"},
	}
	got := kitSheet(parts)
	wantCSS := strings.Join([]string{
		`@import "fonts.css";`,
		`@import "index.css";`,
		`@import "components/site/accordion/accordion.css";`,
		`@import "components/console/console-btn/console-btn.css";`,
	}, "\n")
	if got.CSS != wantCSS || got.Classes != "" || !slices.Equal(got.Sources, []string{"components"}) {
		t.Errorf("kitSheet(accordion, console-btn) = %+v, want CSS %q, no Classes and Sources [components]", got, wantCSS)
	}
}

// a case that skips is one that ran and did not fail, as the Safari round's cases left to Chromium are
func TestRunCasesCountsACaseThatSkipsAsRun(t *testing.T) {
	var ran []string
	ranCount, failed := runCases(t, []Case{{Name: "passes"}, {Name: "skips"}}, func(t *testing.T, testCase Case) {
		ran = append(ran, testCase.Name)
		if testCase.Name == "skips" {
			t.Skip("left to Chromium (input)")
		}
	})
	if want := []string{"passes", "skips"}; ranCount != 2 || failed != 0 || !slices.Equal(ran, want) {
		t.Errorf("runCases(passes, skips) = (%d ran, %d failed) after running %q, want (2, 0) after running %q", ranCount, failed, ran, want)
	}
}

// what becomes of a run's record for its cases: written from those that ran unless one failed, when it
// is held back; read for values no check read by a verification alone; -run matching no case refused, recording or not
func TestPlanRecordDecidesTheRecordsFateFromTheCounts(t *testing.T) {
	t.Parallel()
	plans := map[recordPlan]string{refusedRun: "refusedRun", holdRecord: "holdRecord", writeRecord: "writeRecord", readStale: "readStale", leaveRecord: "leaveRecord"}
	for _, tc := range []struct {
		name      string
		ran       int
		failed    int
		runFilter string
		recording bool
		want      recordPlan
	}{
		{name: "-run matching no case", ran: 0, runFilter: "Btn/click", want: refusedRun},
		{name: "-run matching no case, recording", ran: 0, runFilter: "Btn/click", recording: true, want: refusedRun},
		{name: "every case passed, recording", ran: 3, recording: true, want: writeRecord},
		{name: "a case failed, recording", ran: 3, failed: 1, recording: true, want: holdRecord},
		{name: "no case ran, recording", recording: true, want: writeRecord},
		{name: "whole verification", ran: 3, want: readStale},
		{name: "whole verification, a case failed", ran: 3, failed: 1, want: readStale},
		{name: "verification under -run", ran: 2, runFilter: "Btn/click", want: leaveRecord},
	} {
		if got := planRecord(tc.ran, tc.failed, tc.runFilter, tc.recording); got != tc.want {
			t.Errorf("planRecord(%s) = %s, want %s", tc.name, plans[got], plans[tc.want])
		}
	}
}

// fakePage is a case's page: Read gives what the test set for each prop, or readErr; Evaluate what it set
// once, as the tokens' values, or evalErr; calls holds what runCase and check asked of it, in order: a read
// by its selector, pseudo element, state and the element the state is forced on, an evaluation by its argument
type fakePage struct {
	read        map[string]string
	readErr     error
	evaluated   any
	evalErr     error
	closeErr    error
	calls       []string
	evaluations []string
}

func (p *fakePage) Resize(width int) error {
	p.calls = append(p.calls, fmt.Sprintf("resize %d", width))
	return nil
}

func (p *fakePage) Inputs(Case) error {
	p.calls = append(p.calls, "inputs")
	return nil
}

func (p *fakePage) Read(selector string, _ []string, options browser.ReadOptions) (map[string]string, error) {
	read := "read " + selector + options.Pseudo + stateSuffix(options.State)
	if options.On != "" {
		read += " on " + options.On
	}
	p.calls = append(p.calls, read)
	return p.read, p.readErr
}

func (p *fakePage) Evaluate(_ string, arg any) (any, error) {
	p.evaluations = append(p.evaluations, fmt.Sprintf("evaluate %v", arg))
	return p.evaluated, p.evalErr
}

func (p *fakePage) Close() error {
	p.calls = append(p.calls, "close")
	return p.closeErr
}

// failures is a testing.TB that keeps each failure's line, a Fatal stopping its caller as it would a test
type failures struct {
	testing.TB
	lines []string
}

// halted is what a Fatal panics with in failures, ending its caller as a Fatal ends a test.
var halted = new(int)

func (f *failures) Helper()           {}
func (f *failures) Error(args ...any) { f.lines = append(f.lines, fmt.Sprint(args...)) }
func (f *failures) Errorf(format string, args ...any) {
	f.lines = append(f.lines, fmt.Sprintf(format, args...))
}

func (f *failures) Fatal(args ...any) {
	f.lines = append(f.lines, fmt.Sprint(args...))
	panic(halted)
}

func (f *failures) Fatalf(format string, args ...any) {
	f.lines = append(f.lines, fmt.Sprintf(format, args...))
	panic(halted)
}

// hoverCase is a case of two widths whose second check forces a state, with the record of all it reads
func hoverCase() (Case, map[string]string) {
	testCase := Case{Name: "default", Widths: []int{1200, 390}, Checks: []Check{
		{Target: ".cui-btn", Props: []string{"color"}, Golden: "kit color"},
		{Target: ".cui-row", Props: []string{"color"}, State: []string{"hover"}, Golden: "kit color"},
	}}
	return testCase, map[string]string{
		"default | .cui-btn | 1200 | color":       "red",
		"default | .cui-row:hover | 1200 | color": "red",
		"default | .cui-btn | 390 | color":        "red",
		"default | .cui-row:hover | 390 | color":  "red",
	}
}

func keysOf(read ojson.Object) []string {
	keys := make([]string, len(read))
	for i, member := range read {
		keys[i] = member.Key
	}
	return keys
}

// the order a record's values depend on: each width in turn, the inputs once after the first resize, every
// check read at every width in the order written, and the page closed last
func TestRunCaseResizesTakesTheInputsOnceAndReadsEveryCheckAtEachWidth(t *testing.T) {
	testCase, recorded := hoverCase()
	page := &fakePage{read: map[string]string{"color": "red"}}
	current := &run{part: "btn", recorded: recorded, file: chromiumGolden, left: map[string]int{}, open: func(Case) (casePage, error) { return page, nil }}
	current.runCase(t, testCase)
	wantCalls := []string{"resize 1200", "inputs", "read .cui-btn", "read .cui-row:hover", "resize 390", "read .cui-btn", "read .cui-row:hover", "close"}
	if !slices.Equal(page.calls, wantCalls) {
		t.Errorf("runCase(two widths, two checks) asked its page %q, want %q", page.calls, wantCalls)
	}
	wantRead := []string{
		"default | .cui-btn | 1200 | color",
		"default | .cui-row:hover | 1200 | color",
		"default | .cui-btn | 390 | color",
		"default | .cui-row:hover | 390 | color",
	}
	if got := keysOf(current.read); !slices.Equal(got, wantRead) {
		t.Errorf("runCase(two widths, two checks) read the keys %q, want %q", got, wantRead)
	}
}

// Safari's round passes over a check that forces a state, which the DevTools protocol does, and counts
// it once for each width it would have been read at
func TestRunCaseUnderSafariPassesOverACheckThatForcesAStateAndCountsIt(t *testing.T) {
	testCase, recorded := hoverCase()
	page := &fakePage{read: map[string]string{"color": "red"}}
	current := &run{part: "btn", safari: true, recorded: recorded, file: safariGolden, left: map[string]int{}, open: func(Case) (casePage, error) { return page, nil }}
	current.runCase(t, testCase)
	wantCalls := []string{"resize 1200", "inputs", "read .cui-btn", "resize 390", "read .cui-btn", "close"}
	if !slices.Equal(page.calls, wantCalls) {
		t.Errorf("runCase under Safari asked its page %q, want %q", page.calls, wantCalls)
	}
	if got := current.left["state"]; got != 2 || len(current.left) != 1 {
		t.Errorf("runCase under Safari left %v to Chromium, want 2 state alone", current.left)
	}
}

// a case Safari's round cannot drive is skipped before any page is opened and counted under its reason;
// Chromium's run opens it
func TestRunCaseSkipsACaseLeftToChromiumUnderSafariAlone(t *testing.T) {
	for _, tc := range []struct {
		name       string
		safari     bool
		wantOpened int
		wantLeft   int
	}{
		{name: "chromium", safari: false, wantOpened: 1, wantLeft: 0},
		{name: "safari", safari: true, wantOpened: 0, wantLeft: 1},
	} {
		opened := 0
		current := &run{part: "btn", safari: tc.safari, left: map[string]int{}, open: func(Case) (casePage, error) {
			opened++
			return &fakePage{}, nil
		}}
		t.Run(tc.name, func(t *testing.T) { current.runCase(t, Case{Name: "touch", Touch: true, Widths: []int{390}}) })
		if opened != tc.wantOpened || current.left["emulation"] != tc.wantLeft {
			t.Errorf("runCase(a touch case) in %s opened %d pages and left %v to Chromium, want %d pages and %d emulation", tc.name, opened, current.left, tc.wantOpened, tc.wantLeft)
		}
	}
}

// a recording keeps each prop a golden check read under its key and holds none to the record it will
// replace: this test's own t would fail on the differing display
func TestRunCaseRecordingKeepsEachReadAndComparesNothing(t *testing.T) {
	testCase := Case{Name: "default", Widths: []int{1200}, Checks: []Check{{Target: ".cui-btn", Props: []string{"color", "display"}, Golden: "kit layout"}}}
	page := &fakePage{read: map[string]string{"color": "red", "display": "flex", "gap": "8px"}}
	current := &run{
		part: "btn", recording: true, file: chromiumGolden, hint: btnHint,
		recorded: map[string]string{"default | .cui-btn | 1200 | display": "inline-flex"},
		open:     func(Case) (casePage, error) { return page, nil },
	}
	current.runCase(t, testCase)
	want := ojson.Object{
		{Key: "default | .cui-btn | 1200 | color", Value: ojson.String("red")},
		{Key: "default | .cui-btn | 1200 | display", Value: ojson.String("flex")},
	}
	if !slices.Equal(current.read, want) {
		t.Errorf("runCase(recording) kept %+v, want %+v", current.read, want)
	}
}

// a check that fails fails t itself, as the browser suite's cases do: a host test holds that each source
// passes a read equal to its want, with a record holding no golden value for it, so a branch that compares another
// source's value fails here
func TestCheckPassesAGoldenReadEqualToItsRecord(t *testing.T) {
	t.Parallel()
	chk := Check{Target: ".cui-btn", Props: []string{"color", "display"}, Golden: "kit layout"}
	current := &run{part: "btn", file: chromiumGolden, recorded: map[string]string{
		"default | .cui-btn | 1200 | color":   "red",
		"default | .cui-btn | 1200 | display": "flex",
	}}
	current.check(t, &fakePage{read: map[string]string{"color": "red", "display": "flex"}}, Case{Name: "default"}, chk, 1200)
}

// a tb check holds each prop read to its token's value on a block probe beside the target, and fails a
// read unlike it naming the token
func TestCheckHoldsATBReadToItsTokensValue(t *testing.T) {
	t.Parallel()
	chk := Check{Target: ".cui-console-btn", Props: []string{"outline-width", "box-height"}, TB: []string{"border-focus-brand-width", "border-rule-width"}}
	page := &fakePage{read: map[string]string{"outline-width": "3px", "box-height": "0.5px"}, evaluated: []string{"3px", "0.5px"}}
	(&run{part: "console-btn", file: chromiumGolden}).check(t, page, Case{Name: "default"}, chk, 1200)
	if want := []string{"evaluate [.cui-console-btn [map[cssProp:outline-width value:3px] map[cssProp:height value:0.5px]]]"}; !slices.Equal(page.evaluations, want) {
		t.Errorf("check(a tb check) asked its page %q, want %q: each token's value read as its css prop, a box as a length", page.evaluations, want)
	}
	heard := &failures{}
	(&run{part: "console-btn", file: chromiumGolden}).check(heard, &fakePage{read: map[string]string{"outline-width": "3px", "box-height": "36px"}, evaluated: []string{"3px", "0.5px"}}, Case{Name: "default"}, chk, 1200)
	want := []string{"console-btn default: .cui-console-btn at 1200px box-height is App Store Connect's --tb-border-rule-width: 36px (want 0.5px)"}
	if !slices.Equal(heard.lines, want) {
		t.Errorf("check(a tb check whose box-height differs from its token's) told the test %q, want %q", heard.lines, want)
	}
}

// an apple.com check holds each prop read to the probe's value at the width, and fails a read unlike it
// naming apple.com's probe
func TestCheckHoldsAnAppleReadToTheProbesValue(t *testing.T) {
	t.Parallel()
	chk := Check{Target: ".cui-btn", Props: []string{"font-size"}, Apple: &Apple{Page: appleHome(), Probe: "cta"}}
	(&run{part: "btn", file: chromiumGolden}).check(t, &fakePage{read: map[string]string{"font-size": "17px"}}, Case{Name: "default"}, chk, 1200)
	heard := &failures{}
	(&run{part: "btn", file: chromiumGolden}).check(heard, &fakePage{read: map[string]string{"font-size": "16px"}}, Case{Name: "default"}, chk, 1200)
	want := []string{"btn default: .cui-btn at 1200px font-size is apple.com's home:cta font-size at 1200px: 16px (want 17px)"}
	if !slices.Equal(heard.lines, want) {
		t.Errorf("check(an apple.com check whose font-size differs from the probe's) told the test %q, want %q", heard.lines, want)
	}
}

// an asc check holds each prop read to the probe's value, and fails a read unlike it naming the probe
func TestCheckHoldsAnASCReadToTheProbesValue(t *testing.T) {
	t.Parallel()
	chk := Check{Target: ".cui-console-menu-item", Props: []string{"color", "box-height"}, ASC: &ASC{Page: ascMenu(), Probe: "menu.item"}}
	(&run{part: "console-menu", file: chromiumGolden}).check(t, &fakePage{read: map[string]string{"color": "rgb(0, 0, 0)", "box-height": "36px"}}, Case{Name: "default"}, chk, 1200)
	heard := &failures{}
	(&run{part: "console-menu", file: chromiumGolden}).check(heard, &fakePage{read: map[string]string{"color": "rgb(0, 0, 0)", "box-height": "36.5px"}}, Case{Name: "default"}, chk, 1200)
	want := []string{"console-menu default: .cui-console-menu-item at 1200px box-height is App Store Connect's hover-menu:menu.item box-height: 36.5px (want 36px)"}
	if !slices.Equal(heard.lines, want) {
		t.Errorf("check(an asc check whose box-height differs from the probe's) told the test %q, want %q", heard.lines, want)
	}
}

// a read that fails fails the check before anything is held or kept: a recording would otherwise keep an
// empty value for the prop
func TestCheckFailsTheTestWhenTheReadFails(t *testing.T) {
	t.Parallel()
	chk := Check{Target: ".cui-btn", Props: []string{"color"}, Golden: "kit layout"}
	heard := &failures{}
	current := &run{part: "btn", recording: true, file: chromiumGolden, recorded: map[string]string{}}
	halt := panicOf(func() {
		current.check(heard, &fakePage{readErr: errors.New("no element for .cui-btn")}, Case{Name: "default"}, chk, 1200)
	})
	want := []string{"no element for .cui-btn"}
	if stopped := halt == any(halted); !slices.Equal(heard.lines, want) || !stopped || len(current.read) != 0 {
		t.Errorf("check(a read that fails) told the test %q (stopped it: %t) and kept %+v, want %q alone, the test stopped and nothing kept", heard.lines, stopped, current.read, want)
	}
}

// a check whose source gives no wants fails the check with the source's error, before a page is asked
// for tokens
func TestCheckFailsTheTestWhenItsSourceResolvesToNothing(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		part string
		chk  Check
		want string
	}{
		{name: "an apple.com check reading a width", part: "btn", chk: Check{Target: ".cui-btn", Props: []string{"width"}, Apple: &Apple{Page: appleHome(), Probe: "cta"}}, want: "btn default: .cui-btn at 1200px: an apple.com check reads no width (width)"},
		{name: "an asc check reading a width", part: "console-menu", chk: Check{Target: ".cui-btn", Props: []string{"box-width"}, ASC: &ASC{Page: ascMenu(), Probe: "menu.item"}}, want: "console-menu default: .cui-btn at 1200px: an asc check reads no width (box-width)"},
	} {
		heard := &failures{}
		page := &fakePage{}
		halt := panicOf(func() {
			(&run{part: tc.part, file: chromiumGolden}).check(heard, page, Case{Name: "default"}, tc.chk, 1200)
		})
		if stopped := halt == any(halted); !slices.Equal(heard.lines, []string{tc.want}) || !stopped || len(page.evaluations) != 0 {
			t.Errorf("check(%s) told the test %q (stopped it: %t) and asked its page %q, want %q alone, the test stopped and no evaluation", tc.name, heard.lines, stopped, page.evaluations, tc.want)
		}
	}
}

// a tb check whose tokens cannot be read on the page fails the check with that failure
func TestCheckFailsTheTestWhenTheTokensCannotBeRead(t *testing.T) {
	t.Parallel()
	chk := Check{Target: ".cui-console-btn", Props: []string{"outline-width"}, TB: []string{"border-focus-brand-width"}}
	for _, tc := range []struct {
		name string
		page *fakePage
	}{
		{name: "the page fails the evaluation", page: &fakePage{evalErr: errors.New("execution context was destroyed")}},
		{name: "the evaluation gives no list of strings", page: &fakePage{evaluated: "3px"}},
	} {
		heard := &failures{}
		halt := panicOf(func() {
			(&run{part: "console-btn", file: chromiumGolden}).check(heard, tc.page, Case{Name: "default"}, chk, 1200)
		})
		if stopped := halt == any(halted); len(heard.lines) != 1 || !strings.HasPrefix(heard.lines[0], "harness: tokens: ") || !stopped {
			t.Errorf("check(a tb check, %s) told the test %q (stopped it: %t), want one line starting %q and the test stopped", tc.name, heard.lines, stopped, "harness: tokens: ")
		}
	}
}

// each check reaches the page with its pseudo element, its state and the element the state is forced on
func TestRunCaseReadsEachCheckWithItsPseudoElementStateAndOn(t *testing.T) {
	current := &run{part: "tip", recording: true, file: chromiumGolden, recorded: map[string]string{}, left: map[string]int{}}
	page := &fakePage{read: map[string]string{"color": "red"}}
	current.open = func(Case) (casePage, error) { return page, nil }
	current.runCase(t, Case{Name: "strip", Widths: []int{390}, Checks: []Check{
		{Target: ".cui-tip", Props: []string{"color"}, Pseudo: "::before", State: []string{"focus-visible"}, On: ".cui-item", Golden: "kit"},
	}})
	want := []string{"resize 390", "inputs", "read .cui-tip::before:focus-visible on .cui-item", "close"}
	if !slices.Equal(page.calls, want) {
		t.Errorf("runCase(a check with a pseudo element, a state and an On) asked its page %q, want %q", page.calls, want)
	}
}

// under Safari what is read and what is wanted are each rounded, a color's parts to three decimals,
// before they are compared; Chromium's run compares them as they are, and fails on the same pair
func TestCheckRoundsAColorsPartsUnderSafariAlone(t *testing.T) {
	t.Parallel()
	chk := Check{Target: ".cui-x", Props: []string{"color"}, Golden: "safari's printing"}
	recorded := map[string]string{"default | .cui-x | 1200 | color": "oklch(0.542 0.162 251.9)"}
	read := map[string]string{"color": "oklch(0.542 0.162 251.899994)"}
	(&run{part: "btn", safari: true, file: safariGolden, recorded: recorded}).check(t, &fakePage{read: read}, Case{Name: "default"}, chk, 1200)
	heard := &failures{}
	(&run{part: "btn", file: chromiumGolden, recorded: recorded}).check(heard, &fakePage{read: read}, Case{Name: "default"}, chk, 1200)
	want := []string{"btn default: .cui-x at 1200px color is held to its recorded value in golden.json (safari's printing): oklch(0.542 0.162 251.899994) (want oklch(0.542 0.162 251.9))"}
	if !slices.Equal(heard.lines, want) {
		t.Errorf("check(Safari's printing of a color) in Chromium failed with %q, want %q", heard.lines, want)
	}
}
