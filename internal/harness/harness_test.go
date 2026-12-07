package harness

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/pinned"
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

// Run fails where the package's test file has no TestMain running Main, naming it
func TestToolsBuiltNamesTheTestMainWhenTheToolsAreNotBuilt(t *testing.T) {
	built := pinned.Tools
	pinned.Tools = nil
	t.Cleanup(func() { pinned.Tools = built })
	want := "pinned.Tools is not built: the package's TestMain runs Main"
	if got := toolsBuilt(); got == nil || got.Error() != want {
		t.Errorf("toolsBuilt() with the tools not built = %v, want %q", got, want)
	}
	pinned.Tools = pinned.New(t.TempDir(), nil, nil)
	if got := toolsBuilt(); got != nil {
		t.Errorf("toolsBuilt() with the tools built = %v, want nil", got)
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
	if ranCount != len(ran) || failed != 0 {
		t.Errorf("runCases(passes, skips) = (%d ran, %d failed), want (%d, 0)", ranCount, failed, len(ran))
	}
}

// what becomes of a run's record for its cases: written from those that ran unless one failed, when it
// is held back; read for values no check read by a verification alone; -run matching no case refused, recording or not
func TestPlanRecordDecidesTheRecordsFateFromTheCounts(t *testing.T) {
	t.Parallel()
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
			t.Errorf("planRecord(%s) = %d, want %d", tc.name, got, tc.want)
		}
	}
}

// fakePage is a case's page: Read gives what the test set for each prop, Evaluate what it set once, as the
// tokens' values, and calls holds what runCase asked of it, in order
type fakePage struct {
	read      map[string]string
	evaluated any
	calls     []string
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
	p.calls = append(p.calls, "read "+selector+stateSuffix(options.State))
	return p.read, nil
}

func (p *fakePage) Evaluate(string, any) (any, error) { return p.evaluated, nil }

func (p *fakePage) Close() error {
	p.calls = append(p.calls, "close")
	return nil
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

func TestCheckPassesATBReadEqualToItsTokens(t *testing.T) {
	t.Parallel()
	chk := Check{Target: ".cui-console-btn", Props: []string{"outline-width", "box-height"}, TB: []string{"border-focus-brand-width", "border-rule-width"}}
	(&run{part: "console-btn", file: chromiumGolden}).check(
		t,
		&fakePage{read: map[string]string{"outline-width": "3px", "box-height": "0.5px"}, evaluated: []string{"3px", "0.5px"}},
		Case{Name: "default"},
		chk,
		1200,
	)
}

func TestCheckPassesAnAppleReadEqualToTheProbes(t *testing.T) {
	t.Parallel()
	chk := Check{Target: ".cui-btn", Props: []string{"font-size"}, Apple: &Apple{Page: appleHome(), Probe: "cta"}}
	(&run{part: "btn", file: chromiumGolden}).check(
		t,
		&fakePage{read: map[string]string{"font-size": "17px"}},
		Case{Name: "default"},
		chk,
		1200,
	)
}

func TestCheckPassesAnASCReadEqualToTheProbes(t *testing.T) {
	t.Parallel()
	chk := Check{Target: ".cui-console-menu-item", Props: []string{"color", "box-height"}, ASC: &ASC{Page: ascMenu(), Probe: "menu.item"}}
	(&run{part: "console-menu", file: chromiumGolden}).check(
		t,
		&fakePage{read: map[string]string{"color": "rgb(0, 0, 0)", "box-height": "36px"}},
		Case{Name: "default"},
		chk,
		1200,
	)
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
