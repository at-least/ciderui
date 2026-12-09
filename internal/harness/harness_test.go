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
	"github.com/at-least/ciderui/internal/records"
)

func panicOf(fn func()) (recovered any) {
	defer func() { recovered = recover() }()
	fn()
	return nil
}

func TestWith1600IsTheReferenceWidthsAfter1600(t *testing.T) {
	t.Parallel()
	if got, want := With1600, []int{1600, 1200, 900, 390}; !slices.Equal(got, want) {
		t.Errorf("With1600 = %v, want %v", got, want)
	}
}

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

func TestReadExampleReadsTheMarkupTrimmed(t *testing.T) {
	writeExample(t, "primary", "\n  <button class=\"cui-btn\">Save</button>\t\n")
	got, want := ReadExample("primary"), `<button class="cui-btn">Save</button>`
	if got != want {
		t.Errorf(`ReadExample("primary") = %q, want %q`, got, want)
	}
}

func TestReadExamplePanicsWithoutTheFile(t *testing.T) {
	writeExample(t, "primary", "<p>kept</p>")
	got := fmt.Sprint(panicOf(func() { ReadExample("missing") }))
	if !strings.HasPrefix(got, "harness: ") || !strings.Contains(got, "examples/missing.html") {
		t.Errorf(`ReadExample("missing") panicked with %q, want "harness: " and the file's path`, got)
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

func TestReadSetupNamesTheRecordAndItsCommandForEachRound(t *testing.T) {
	t.Parallel()
	repo := kit.Repo{Root: filepath.FromSlash("/a/checkout")}
	dir := filepath.Join(repo.Root, "components", "console", "btn")
	for _, tc := range []struct {
		name      string
		env       map[string]string
		runFilter string
		want      partRound
	}{
		{
			name: "verifying in Chromium",
			want: partRound{part: "btn", file: "golden.json", hint: btnHint, path: filepath.Join(dir, "golden.json")},
		},
		{
			name:      "verifying in Chromium under -run",
			runFilter: "TestCases/default",
			want:      partRound{part: "btn", runFilter: "TestCases/default", file: "golden.json", hint: btnHint, path: filepath.Join(dir, "golden.json")},
		},
		{
			name: "recording in Safari",
			env:  map[string]string{records.SafariEnv: "1", records.UpdateEnv: "1"},
			want: partRound{part: "btn", safari: true, recording: true, file: "golden.safari.json", hint: records.SafariRecord + " ./components/console/btn", path: filepath.Join(dir, "golden.safari.json")},
		},
	} {
		got, err := readRound(func(name string) string { return tc.env[name] }, tc.runFilter, repo, dir)
		// a round holds the record it reads, a map, so the two are compared as printed: readRound reads none
		if err != nil || fmt.Sprintf("%+v", got) != fmt.Sprintf("%+v", tc.want) {
			t.Errorf("readRound(%s) = (%+v, %v), want (%+v, nil)", tc.name, got, err, tc.want)
		}
	}
}

func TestReadSetupRefusesWhatWouldSpoilTheRun(t *testing.T) {
	t.Parallel()
	repo := kit.Repo{Root: filepath.FromSlash("/a/checkout")}
	dir := filepath.Join(repo.Root, "components", "console", "btn")
	for _, tc := range []struct {
		name      string
		env       map[string]string
		runFilter string
		want      string
	}{
		{
			name: "CIDERUI_SAFARI=true",
			env:  map[string]string{records.SafariEnv: "true"},
			want: "CIDERUI_SAFARI=true is refused: the Safari round sets it, run by go run ./scripts/safari",
		},
		{
			name: "UPDATE_GOLDEN=true",
			env:  map[string]string{records.UpdateEnv: "true"},
			want: "UPDATE_GOLDEN=true is refused: a record is re-recorded by " + btnHint,
		},
		{
			name:      "recording under -run",
			env:       map[string]string{records.UpdateEnv: "1"},
			runFilter: "TestCases/default",
			want:      "UPDATE_GOLDEN=1 runs every case: drop -run",
		},
	} {
		_, err := readRound(func(name string) string { return tc.env[name] }, tc.runFilter, repo, dir)
		if err == nil || err.Error() != tc.want {
			t.Errorf("readRound(%s) = %v, want %q", tc.name, err, tc.want)
		}
	}
}

func TestRunCasesCountsACaseThatSkipsAsRun(t *testing.T) {
	plans := []casePlan{{testCase: Case{Name: "passes"}}, {testCase: Case{Name: "skips"}}}
	ran, failed, readings := runCases(t, plans, func(t *testing.T, plan casePlan) []reading {
		if plan.testCase.Name == "skips" {
			t.Skip("left to Chromium (input)")
		}
		return []reading{{propWant: propWant{name: plan.testCase.Name}}}
	})
	var names []string
	for _, plan := range ran {
		names = append(names, plan.testCase.Name)
	}
	if want := []string{"passes", "skips"}; failed != 0 || !slices.Equal(names, want) || len(readings) != 1 || readings[0].name != "passes" {
		t.Errorf("runCases(passes, skips) ran %q, %d failed, and read %+v, want %q, 0 failed and the one reading of passes", names, failed, readings, want)
	}
}

func TestLeftLinesCountACaseLeftWholeAndEachStateReadOfTheOthers(t *testing.T) {
	t.Parallel()
	ran := []casePlan{
		{skip: "emulation"},
		{skip: "input"},
		{skip: "input"},
		{forced: 2},
		{forced: 4},
	}
	want := []string{
		"safari: btn: 1 emulation left to Chromium",
		"safari: btn: 2 input left to Chromium",
		"safari: btn: 6 state left to Chromium",
	}
	if got := leftLines("btn", ran); !slices.Equal(got, want) {
		t.Errorf("leftLines(a touch case, two input cases, cases forcing 2 and 4) = %q, want %q", got, want)
	}
	if got := leftLines("btn", []casePlan{{}}); len(got) != 0 {
		t.Errorf("leftLines(a case Chromium and Safari both read whole) = %q, want none", got)
	}
}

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

func (p *fakePage) Settle() error {
	p.calls = append(p.calls, "settle")
	return nil
}

func (p *fakePage) Click(selector string) error {
	p.calls = append(p.calls, "click "+selector)
	return nil
}

func (p *fakePage) Move(x, y float64) error {
	p.calls = append(p.calls, fmt.Sprintf("move %g %g", x, y))
	return nil
}

func (p *fakePage) Press(key string) error {
	p.calls = append(p.calls, "press "+key)
	return nil
}

func (p *fakePage) Close() error {
	p.calls = append(p.calls, "close")
	return p.closeErr
}

// opening opens page for every case, noting each it opens in the page's calls
func opening(page *fakePage) opener {
	return func(testCase Case) (casePage, error) {
		page.calls = append(page.calls, "open "+testCase.Name)
		return page, nil
	}
}

type failures struct {
	testing.TB
	lines []string
}

func (f *failures) Helper()           {}
func (f *failures) Error(args ...any) { f.lines = append(f.lines, fmt.Sprint(args...)) }
func (f *failures) Errorf(format string, args ...any) {
	f.lines = append(f.lines, fmt.Sprintf(format, args...))
}

var halted = new(int)

func (f *failures) Fatalf(format string, args ...any) {
	f.lines = append(f.lines, fmt.Sprintf(format, args...))
	panic(halted)
}

// takeOn plans the case, runs it on page and tells what it read and what its test was told
func takeOn(t *testing.T, round partRound, testCase Case, page *fakePage) ([]reading, []string) {
	t.Helper()
	plan, err := planCase(round.part, testCase, round.safari)
	if err != nil {
		t.Fatalf("planCase(%s): %v", testCase.Name, err)
	}
	heard := &failures{}
	readings := round.takeCase(heard, opening(page), plan)
	return readings, heard.lines
}

func hoverCase() Case {
	return Case{Name: "default", Widths: []int{1200, 390}, Checks: []Check{
		{Target: ".cui-btn", Props: []string{"color"}, Golden: "kit color"},
		{Target: ".cui-row", Props: []string{"color"}, State: []string{"hover"}, Golden: "kit color"},
	}}
}

func keysOf(readings []reading) []string {
	keys := make([]string, len(readings))
	for i, read := range readings {
		keys[i] = read.key
	}
	return keys
}

func TestRunCaseOpensAtTheFirstWidthResizesToEachOtherAndReadsEveryCheckAtEach(t *testing.T) {
	page := &fakePage{read: map[string]string{"color": "red"}}
	readings, heard := takeOn(t, partRound{part: "btn", recording: true, file: chromiumGolden}, hoverCase(), page)
	wantCalls := []string{"open default", "read .cui-btn", "read .cui-row:hover", "resize 390", "read .cui-btn", "read .cui-row:hover", "close"}
	if !slices.Equal(page.calls, wantCalls) || len(heard) != 0 {
		t.Errorf("takeCase(two widths, two checks) asked its page %q and told the test %q, want %q and nothing told", page.calls, heard, wantCalls)
	}
	wantRead := []string{
		"default | .cui-btn | 1200 | color",
		"default | .cui-row:hover | 1200 | color",
		"default | .cui-btn | 390 | color",
		"default | .cui-row:hover | 390 | color",
	}
	if got := keysOf(readings); !slices.Equal(got, wantRead) {
		t.Errorf("takeCase(two widths, two checks) read the keys %q, want %q", got, wantRead)
	}
}

func TestRunCaseUnderSafariReadsNoCheckThatForcesAState(t *testing.T) {
	page := &fakePage{read: map[string]string{"color": "red"}}
	takeOn(t, partRound{part: "btn", safari: true, recording: true, file: safariGolden}, hoverCase(), page)
	wantCalls := []string{"open default", "read .cui-btn", "resize 390", "read .cui-btn", "close"}
	if !slices.Equal(page.calls, wantCalls) {
		t.Errorf("takeCase under Safari asked its page %q, want %q", page.calls, wantCalls)
	}
}

func TestTakeCaseSkipsACaseLeftToChromiumUnderSafariAlone(t *testing.T) {
	for _, tc := range []struct {
		name       string
		safari     bool
		wantOpened int
	}{
		{name: "chromium", safari: false, wantOpened: 1},
		{name: "safari", safari: true, wantOpened: 0},
	} {
		touch := Case{Name: "touch", Touch: true, Widths: []int{390}}
		plan, err := planCase("btn", touch, tc.safari)
		if err != nil {
			t.Fatalf("planCase(a touch case): %v", err)
		}
		page := &fakePage{}
		t.Run(tc.name, func(t *testing.T) {
			partRound{part: "btn", safari: tc.safari}.takeCase(t, opening(page), plan)
		})
		if opened := slices.Index(page.calls, "open touch") + 1; opened != tc.wantOpened {
			t.Errorf("takeCase(a touch case) in %s opened %d pages, want %d", tc.name, opened, tc.wantOpened)
		}
	}
}

// a recording holds no read to the record it will replace
func TestTakeCaseRecordingKeepsEachReadAndComparesNothing(t *testing.T) {
	testCase := Case{Name: "default", Widths: []int{1200}, Checks: []Check{{Target: ".cui-btn", Props: []string{"color", "display"}, Golden: "kit layout"}}}
	page := &fakePage{read: map[string]string{"color": "red", "display": "flex", "gap": "8px"}}
	recorded := map[string]string{"default | .cui-btn | 1200 | display": "inline-flex"}
	readings, heard := takeOn(t, partRound{part: "btn", recording: true, file: chromiumGolden, hint: btnHint, recorded: recorded}, testCase, page)
	want := ojson.Object{
		{Key: "default | .cui-btn | 1200 | color", Value: ojson.String("red")},
		{Key: "default | .cui-btn | 1200 | display", Value: ojson.String("flex")},
	}
	if got := recordOf(readings); !slices.Equal(got, want) || len(heard) != 0 {
		t.Errorf("takeCase(recording) kept %+v and told the test %q, want %+v and nothing told", got, heard, want)
	}
}

// each source passes a read equal to its want, with a record holding no golden value for it, so a branch that
// compares another source's value fails here
func TestTakeCasePassesEachSourcesReadEqualToItsWant(t *testing.T) {
	t.Parallel()
	recorded := map[string]string{"default | .cui-btn | 1200 | display": "flex"}
	testCase := Case{Name: "default", Widths: []int{1200}, Checks: []Check{
		{Target: ".cui-btn", Props: []string{"display"}, Golden: "kit layout"},
		{Target: ".cui-btn", Props: []string{"font-size"}, Apple: &Apple{Page: appleHome(), Probe: "cta"}},
		{Target: ".cui-btn", Props: []string{"color", "box-height"}, ASC: &ASC{Page: ascMenu(), Probe: "menu.item"}},
		{Target: ".cui-btn", Props: []string{"outline-width"}, TB: []string{"border-focus-brand-width"}},
	}}
	page := &fakePage{read: map[string]string{"display": "flex", "font-size": "17px", "color": "rgb(0, 0, 0)", "box-height": "36px", "outline-width": "3px"}, evaluated: []string{"3px"}}
	readings, heard := takeOn(t, partRound{part: "btn", file: chromiumGolden, hint: btnHint, recorded: recorded}, testCase, page)
	if len(readings) != 5 || len(heard) != 0 {
		t.Errorf("takeCase(a check of each source, each read as wanted) read %+v and told the test %q, want 5 readings and nothing told", readings, heard)
	}
}

func TestTakeCaseHoldsATBReadToItsTokensValue(t *testing.T) {
	t.Parallel()
	testCase := Case{Name: "default", Widths: []int{1200}, Checks: []Check{{Target: ".cui-console-btn", Props: []string{"outline-width", "box-height"}, TB: []string{"border-focus-brand-width", "border-rule-width"}}}}
	page := &fakePage{read: map[string]string{"outline-width": "3px", "box-height": "36px"}, evaluated: []string{"3px", "0.5px"}}
	_, heard := takeOn(t, partRound{part: "console-btn", file: chromiumGolden}, testCase, page)
	if want := []string{"evaluate [.cui-console-btn [map[cssProp:outline-width value:3px] map[cssProp:height value:0.5px]]]"}; !slices.Equal(page.evaluations, want) {
		t.Errorf("takeCase(a tb check) asked its page %q, want %q: each token's value read as its css prop, a box as a length", page.evaluations, want)
	}
	want := []string{"console-btn default: .cui-console-btn at 1200px box-height is App Store Connect's --tb-border-rule-width: 36px (want 0.5px)"}
	if !slices.Equal(heard, want) {
		t.Errorf("takeCase(a tb check whose box-height differs from its token's) told the test %q, want %q", heard, want)
	}
}

func TestTakeCaseHoldsAReferencesReadToTheProbesValue(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		part string
		chk  Check
		read map[string]string
		want string
	}{
		{
			name: "apple.com's",
			part: "btn",
			chk:  Check{Target: ".cui-btn", Props: []string{"font-size"}, Apple: &Apple{Page: appleHome(), Probe: "cta"}},
			read: map[string]string{"font-size": "16px"},
			want: "btn default: .cui-btn at 1200px font-size is apple.com's home:cta font-size at 1200px: 16px (want 17px)",
		},
		{
			name: "App Store Connect's",
			part: "console-menu",
			chk:  Check{Target: ".cui-console-menu-item", Props: []string{"color", "box-height"}, ASC: &ASC{Page: ascMenu(), Probe: "menu.item"}},
			read: map[string]string{"color": "rgb(0, 0, 0)", "box-height": "36.5px"},
			want: "console-menu default: .cui-console-menu-item at 1200px box-height is App Store Connect's hover-menu:menu.item box-height: 36.5px (want 36px)",
		},
	} {
		testCase := Case{Name: "default", Widths: []int{1200}, Checks: []Check{tc.chk}}
		_, heard := takeOn(t, partRound{part: tc.part, file: chromiumGolden}, testCase, &fakePage{read: tc.read})
		if !slices.Equal(heard, []string{tc.want}) {
			t.Errorf("takeCase(an %s check whose value differs from the probe's) told the test %q, want %q", tc.name, heard, tc.want)
		}
	}
}

func TestTakeCaseFailsTheTestWhenTheReadFailsAndKeepsWhatWasReadBefore(t *testing.T) {
	t.Parallel()
	testCase := Case{Name: "default", Widths: []int{1200, 390}, Checks: []Check{{Target: ".cui-btn", Props: []string{"color"}, Golden: "kit layout"}}}
	page := &fakePage{read: map[string]string{"color": "red"}}
	plan, err := planCase("btn", testCase, false)
	if err != nil {
		t.Fatalf("planCase(default): %v", err)
	}
	recorded := map[string]string{"default | .cui-btn | 1200 | color": "blue"}
	// the read at the second width fails
	open := func(Case) (casePage, error) {
		return &failingAfter{fakePage: page, reads: 1, err: errors.New("no element for .cui-btn")}, nil
	}
	heard := &failures{}
	readings := partRound{part: "btn", file: chromiumGolden, recorded: recorded}.takeCase(heard, open, plan)
	want := []string{
		"btn default: .cui-btn at 1200px color is held to its recorded value in golden.json (kit layout): red (want blue)",
		"no element for .cui-btn",
	}
	if got := keysOf(readings); !slices.Equal(heard.lines, want) || !slices.Equal(got, []string{"default | .cui-btn | 1200 | color"}) {
		t.Errorf("takeCase(a read unlike its record at 1200px, then one that fails at 390px) told the test %q and kept %q, want %q in that order and the 1200px read alone", heard.lines, got, want)
	}
}

// failingAfter is a page whose reads fail after the first few
type failingAfter struct {
	*fakePage
	reads int
	err   error
}

func (p *failingAfter) Read(selector string, props []string, options browser.ReadOptions) (map[string]string, error) {
	if p.reads == 0 {
		return nil, p.err
	}
	p.reads--
	return p.fakePage.Read(selector, props, options)
}

func TestTakeCaseFailsTheTestWhenThePageCannotCloseOrTheTokensCannotBeRead(t *testing.T) {
	t.Parallel()
	tb := Check{Target: ".cui-console-btn", Props: []string{"outline-width"}, TB: []string{"border-focus-brand-width"}}
	for _, tc := range []struct {
		name string
		page *fakePage
		want string
	}{
		{name: "the page fails the evaluation", page: &fakePage{evalErr: errors.New("execution context was destroyed")}, want: "harness: tokens: "},
		{name: "the evaluation gives no list of strings", page: &fakePage{evaluated: "3px"}, want: "harness: tokens: "},
		{name: "the page fails to close", page: &fakePage{evaluated: []string{"3px"}, read: map[string]string{"outline-width": "3px"}, closeErr: errors.New("browser: context closed")}, want: "browser: context closed"},
	} {
		_, heard := takeOn(t, partRound{part: "console-btn", file: chromiumGolden}, Case{Name: "default", Widths: []int{1200}, Checks: []Check{tb}}, tc.page)
		if len(heard) != 1 || !strings.HasPrefix(heard[0], tc.want) {
			t.Errorf("takeCase(a tb check, %s) told the test %q, want one line starting %q", tc.name, heard, tc.want)
		}
	}
}

func TestTakeCaseReadsEachCheckWithItsPseudoElementStateAndOn(t *testing.T) {
	page := &fakePage{read: map[string]string{"color": "red"}}
	takeOn(t, partRound{part: "tip", recording: true, file: chromiumGolden}, Case{Name: "tip", Widths: []int{390}, Checks: []Check{
		{Target: ".cui-tip", Props: []string{"color"}, Pseudo: "::before", State: []string{"focus-visible"}, On: ".cui-item", Golden: "kit"},
	}}, page)
	want := []string{"open tip", "read .cui-tip::before:focus-visible on .cui-item", "close"}
	if !slices.Equal(page.calls, want) {
		t.Errorf("takeCase(a check with a pseudo element, a state and an On) asked its page %q, want %q", page.calls, want)
	}
}

func TestJudgeRoundsAColorsPartsUnderSafariAlone(t *testing.T) {
	t.Parallel()
	recorded := map[string]string{"default | .cui-x | 1200 | color": "oklch(0.542 0.162 251.9)"}
	readings := []reading{{propWant: propWant{name: "btn default: .cui-x at 1200px color", key: "default | .cui-x | 1200 | color", reason: "safari's printing"}, got: "oklch(0.542 0.162 251.899994)"}}
	partRound{part: "btn", safari: true, file: safariGolden, recorded: recorded}.judge(t, readings)
	heard := &failures{}
	partRound{part: "btn", file: chromiumGolden, recorded: recorded}.judge(heard, readings)
	want := []string{"btn default: .cui-x at 1200px color is held to its recorded value in golden.json (safari's printing): oklch(0.542 0.162 251.899994) (want oklch(0.542 0.162 251.9))"}
	if !slices.Equal(heard.lines, want) {
		t.Errorf("judge(Safari's printing of a color) in Chromium failed with %q, want %q", heard.lines, want)
	}
}

// the page settles before its inputs and after them, or holds its first frame in place of the last settle
func TestTakeInputsSettlesTakesEachInputThenSettlesOrFreezes(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		testCase   Case
		wantCalls  []string
		wantFrozen bool
	}{
		{name: "no input", testCase: Case{Name: "plain"}, wantCalls: []string{"settle", "settle"}},
		{
			name:      "clicks and a key",
			testCase:  Case{Name: "menu", Click: []string{"button", ".cui-item"}, Press: []string{"Tab"}},
			wantCalls: []string{"settle", "click button", "click .cui-item", "move 0 799", "press Tab", "settle"},
		},
		{
			name:       "a click held at its first frame",
			testCase:   Case{Name: "opening", Click: []string{"button"}, FirstFrame: true},
			wantCalls:  []string{"settle", "click button", "move 0 799"},
			wantFrozen: true,
		},
	} {
		page := &fakePage{}
		if err := takeInputs(page, tc.testCase, 800); err != nil {
			t.Fatalf("takeInputs(%s): %v", tc.name, err)
		}
		if frozen := len(page.evaluations) == 1; !slices.Equal(page.calls, tc.wantCalls) || frozen != tc.wantFrozen {
			t.Errorf("takeInputs(%s) asked its page %q (frozen: %t), want %q (frozen: %t)", tc.name, page.calls, frozen, tc.wantCalls, tc.wantFrozen)
		}
	}
}
