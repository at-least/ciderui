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
	"github.com/at-least/ciderui/internal/reference"
)

// @external: panicOf returns what fn panicked with, nil when it did not.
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

// @external: writeExample sets the working directory to one holding examples/name.html.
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

// @invariant: a case that skips is one that ran and did not fail, as the Safari round's cases left to Chromium are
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

// @invariant: what becomes of a run's record for its cases: written from those that ran unless one failed, when it
// is held back; read for values no check read by a verification alone; -run matching no case refused, recording or not
func TestPlanRecordDecidesTheRecordsFateFromTheCounts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		ran       int
		failed    int
		runFilter string
		update    bool
		want      recordPlan
	}{
		{name: "-run matching no case", ran: 0, runFilter: "Btn/click", want: refusedRun},
		{name: "-run matching no case, recording", ran: 0, runFilter: "Btn/click", update: true, want: refusedRun},
		{name: "every case passed, recording", ran: 3, update: true, want: writeRecord},
		{name: "a case failed, recording", ran: 3, failed: 1, update: true, want: holdRecord},
		{name: "no case ran, recording", update: true, want: writeRecord},
		{name: "whole verification", ran: 3, want: readStale},
		{name: "whole verification, a case failed", ran: 3, failed: 1, want: readStale},
		{name: "verification under -run", ran: 2, runFilter: "Btn/click", want: leaveRecord},
	} {
		if got := planRecord(tc.ran, tc.failed, tc.runFilter, tc.update); got != tc.want {
			t.Errorf("planRecord(%s) = %d, want %d", tc.name, got, tc.want)
		}
	}
}

// @external: fakeReader is a page as a check reads it: Read gives what the test set for each prop, Evaluate what it
// set once, as the tokens' values
type fakeReader struct {
	read      map[string]string
	evaluated any
}

func (r fakeReader) Read(string, []string, browser.ReadOptions) (map[string]string, error) {
	return r.read, nil
}

func (r fakeReader) Evaluate(string, any) (any, error) { return r.evaluated, nil }

// @invariant: a check that fails fails t itself, as the browser suite's cases do: a host test holds that each source
// passes a read equal to its want, with a record holding no golden value for it, so a branch that compares another
// source's value fails here
func TestCheckPassesAGoldenReadEqualToItsRecord(t *testing.T) {
	t.Parallel()
	chk := Check{Target: ".cui-btn", Props: []string{"color", "display"}, Golden: "kit layout"}
	rec := newRecord(false, "btn", map[string]string{
		"default | .cui-btn | 1200 | color":   "red",
		"default | .cui-btn | 1200 | display": "flex",
	}, chromiumGolden, "record it again")
	(&caseRunner{part: "btn", record: rec}).check(t, fakeReader{read: map[string]string{"color": "red", "display": "flex"}}, Case{Name: "default"}, chk, 1200)
}

func TestCheckPassesATBReadEqualToItsTokens(t *testing.T) {
	t.Parallel()
	chk := Check{Target: ".cui-console-btn", Props: []string{"outline-width", "box-height"}, TB: []string{"border-focus-brand-width", "border-rule-width"}}
	(&caseRunner{part: "console-btn", record: newRecord(false, "console-btn", nil, chromiumGolden, "record it again")}).check(
		t,
		fakeReader{read: map[string]string{"outline-width": "3px", "box-height": "0.5px"}, evaluated: []string{"3px", "0.5px"}},
		Case{Name: "default"},
		chk,
		1200,
	)
}

func TestCheckPassesAnAppleReadEqualToTheProbes(t *testing.T) {
	t.Parallel()
	chk := Check{Target: ".cui-btn", Props: []string{"font-size"}, Apple: &Apple{Page: appleHome(), Probe: "cta"}}
	(&caseRunner{part: "btn", record: newRecord(false, "btn", nil, chromiumGolden, "record it again")}).check(
		t,
		fakeReader{read: map[string]string{"font-size": "17px"}},
		Case{Name: "default"},
		chk,
		1200,
	)
}

func TestCheckPassesAnASCReadEqualToTheProbes(t *testing.T) {
	t.Parallel()
	chk := Check{Target: ".cui-console-menu-item", Props: []string{"color", "box-height"}, ASC: &ASC{Page: ascMenu(), Probe: "menu.item"}}
	(&caseRunner{part: "console-menu", record: newRecord(false, "console-menu", nil, chromiumGolden, "record it again")}).check(
		t,
		fakeReader{read: map[string]string{"color": "rgb(0, 0, 0)", "box-height": "36px"}},
		Case{Name: "default"},
		chk,
		1200,
	)
}

// @invariant: what is read and what is wanted are each mapped through the runner's value before they are compared,
// as Safari's round rounds both a color's parts
func TestCheckMapsWhatItReadsThroughTheRunnersValue(t *testing.T) {
	t.Parallel()
	chk := Check{Target: ".cui-x", Props: []string{"color"}, Golden: "safari's printing"}
	rec := newRecord(false, "btn", map[string]string{"default | .cui-x | 1200 | color": "oklch(0.542 0.162 251.9)"}, chromiumGolden, "record it again")
	(&caseRunner{part: "btn", record: rec, value: safariValue}).check(
		t,
		fakeReader{read: map[string]string{"color": "oklch(0.542 0.162 251.899994)"}},
		Case{Name: "default"},
		chk,
		1200,
	)
}

// @invariant: every check of a case is read at the width it is given, by the key its record holds
func TestCheckAtWidthReadsEveryCheckAtTheWidth(t *testing.T) {
	t.Parallel()
	testCase := Case{Name: "default", Checks: []Check{
		{Target: ".cui-btn", Props: []string{"color"}, Golden: "kit layout"},
		{Target: ".cui-console-btn", Props: []string{"outline-width"}, TB: []string{"border-focus-brand-width"}},
	}}
	rec := newRecord(false, "btn", map[string]string{"default | .cui-btn | 1200 | color": "red"}, chromiumGolden, "record it again")
	(&caseRunner{part: "btn", record: rec}).checkAtWidth(t, fakeReader{read: map[string]string{"color": "red", "outline-width": "3px"}, evaluated: []string{"3px"}}, testCase, 1200)
	if !rec.verifier.used["default | .cui-btn | 1200 | color"] {
		t.Errorf("checkAtWidth: the record's %q was not read at 1200px", "default | .cui-btn | 1200 | color")
	}
}
