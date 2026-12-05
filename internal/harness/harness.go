// Package harness runs a component's cases: its test file
// (components/<set>/<name>/<name>_test.go, build tag browser) lists them and calls
// Run, which opens each case's markup with every part's stylesheet, reads its
// checks at each width and holds each value to its source.
package harness

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/check"
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/reference"
)

const (
	hoverSteps   = 8
	scrollSettle = 100 * time.Millisecond
)

// @invariant: reader is a page the checks read: Chromium's, or Safari's (safari.go)
type reader interface {
	Read(selector string, props []string, options browser.ReadOptions) (map[string]string, error)
	Evaluate(script string, arg any) (any, error)
}

type Case struct {
	Name string
	HTML string
	// Widths defaults to reference.Widths; Height defaults to 800.
	Widths        []int
	Height        int
	Touch         bool
	ReducedMotion bool
	ForcedColors  bool
	// Click runs once at the first width, followed by Press, then settles unless Wait or FirstFrame is set.
	Click []string
	Press []string
	// Wait overrides Settle after clicks, presses, and hovers.
	Wait       time.Duration
	FirstFrame bool
	Scroll     *Scroll
	Hover      []string
	Checks     []Check
}

type Scroll struct {
	Selector string
	X        int
}

type Check struct {
	Target string
	Props  []string
	Pseudo string
	State  []string
	On     string
	Apple  *Apple
	// ASC compares against 1920px App Store Connect measurements; never check width (SF vs Inter).
	ASC *ASC
	// TB names --tb-* tokens (without prefix) matching Props in order, computed beside the target.
	TB     []string
	Golden string
}

// Apple compares against apple.com probes (At remaps widths, As remaps property names); never check width (SF vs Inter).
type Apple struct {
	Page         reference.Page
	Probe, State string
	At           map[int]int
	As           map[string]string
}

type ASC struct {
	Page  reference.SignedInPage
	Probe string
}

func AppleProbe(page reference.Page, probe string, state ...string) *Apple {
	if len(state) > 1 {
		panic(fmt.Sprintf("harness: %s:%s in %d states: a probe was read in one", page.Name, probe, len(state)))
	}
	return &Apple{Page: page, Probe: probe, State: strings.Join(state, ""), At: nil, As: nil}
}

func ASCProbe(page reference.SignedInPage, probe string) *ASC {
	return &ASC{Page: page, Probe: probe}
}

var (
	Padding  = []string{"padding-top", "padding-right", "padding-bottom", "padding-left"}
	Border   = []string{"border-top-width", "border-top-style", "border-bottom-width", "border-bottom-style"}
	Colors   = []string{"color", "background-color", "border-top-color", "border-bottom-color"}
	Size     = []string{"font-size", "line-height", "font-weight"}
	Radius   = []string{"border-top-left-radius"}
	Text     = []string{"display", "text-align", "white-space", "text-decoration-line", "cursor", "vertical-align", "opacity"}
	Outline  = []string{"outline-style", "outline-color", "outline-width", "outline-offset"}
	Motion   = []string{"transition-property", "transition-duration", "transition-timing-function"}
	With1600 = append([]int{1600}, reference.Widths...)
)

func Example(id string) string {
	raw, err := os.ReadFile(filepath.Join("examples", id+".html"))
	if err != nil {
		panic(fmt.Sprintf("harness: %v", err))
	}
	return strings.TrimSpace(string(raw))
}

const chromiumGolden = "golden.json"

// @external: the commands that re-record a part, in the image's Chromium and in the round's Safari (scripts/safari)
const chromiumRecord = "UPDATE_GOLDEN=1 go run ./scripts/docker go test -count=1 -tags browser ./"

// @invariant: recordHint is the whole command that re-records a part, with its package as the script takes it,
// relative to the repository's root where the command runs: a missing record's failure is read inside that
// package's own test output, where the reader may know neither the script nor the package
func recordHint(command, dir string) string {
	rel, err := filepath.Rel(kit.Root, dir)
	if err != nil {
		panic(fmt.Sprintf("harness: %s is under no repository root: %v", dir, err))
	}
	return command + filepath.ToSlash(rel)
}

var sheet = sync.OnceValues(func() (string, error) {
	parts, err := kit.Parts()
	if err != nil {
		return "", err
	}
	return kit.Compile(kitSheet(parts))
})

func loadGolden(path string) (map[string]string, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	return parseGolden(path, raw)
}

func Run(t *testing.T, cases []Case) {
	t.Helper()
	dir, err := os.Getwd()
	must(t, err)
	part := filepath.Base(dir)
	goldenPath := filepath.Join(dir, "golden.json")
	update := os.Getenv("UPDATE_GOLDEN") == "1"
	runFilter := flag.Lookup("test.run").Value.String()
	must(t, validateRun(part, cases, update, runFilter))
	if os.Getenv(safariEnv) == "1" {
		runSafari(t, part, dir, cases, update, runFilter)
		return
	}
	css, err := sheet()
	must(t, err)
	goldenValues, err := loadGolden(goldenPath)
	must(t, err)
	runner := caseRunner{
		browser: browser.Launch(t),
		css:     css,
		part:    part,
		record:  newRecord(update, part, goldenValues, chromiumGolden, recordHint(chromiumRecord, dir)),
	}
	ran, failed := runCases(t, cases, runner.runCase)
	runner.record.endRun(t, ran, failed, runFilter, goldenPath)
}

// @invariant: runCases runs each case as a subtest of t, as -run lets them, and counts those that ran and those that
// failed: a case that skipped is one that ran and did not
func runCases(t *testing.T, cases []Case, run func(t *testing.T, testCase Case)) (ran, failed int) {
	t.Helper()
	for _, testCase := range cases {
		passed := t.Run(testCase.Name, func(t *testing.T) {
			ran++
			run(t, testCase)
		})
		if !passed {
			failed++
		}
	}
	return ran, failed
}

// @invariant: recordPlan is what a run does with its record once its cases ran: refuse -run matching no case's
// name (refusedRun), hold a record back for a case that failed (holdRecord), write it from the cases that ran
// (writeRecord), read a whole verification's for values no check read (readStale), or touch none, a verification
// under -run (leaveRecord)
type recordPlan int

const (
	refusedRun recordPlan = iota
	holdRecord
	writeRecord
	readStale
	leaveRecord
)

// @invariant: planRecord decides from its cases' counts what becomes of a record: one written from fewer cases
// than it has drops the others' values, so a recording that lost a case is held, its file left as it was
func planRecord(ran, failed int, filtering string, update bool) recordPlan {
	switch {
	case filtering != "" && ran == 0:
		return refusedRun
	case !update:
		if filtering == "" {
			return readStale
		}
		return leaveRecord
	case failed > 0:
		return holdRecord
	}
	return writeRecord
}

type caseRunner struct {
	browser *browser.Browser
	css     string
	part    string
	record  record
	// @external: value maps what is read and what is wanted before they are compared; nil compares as they are
	value func(string) string
}

func (r *caseRunner) norm(s string) string {
	if r.value != nil {
		return r.value(s)
	}
	return s
}

func (r *caseRunner) runCase(t *testing.T, testCase Case) {
	t.Helper()
	widths, height := caseViewport(testCase)
	page, err := r.browser.Open(r.css, testCase.HTML, browser.Options{
		Width:         defaultWidth,
		Height:        height,
		Touch:         testCase.Touch,
		ReducedMotion: testCase.ReducedMotion,
		ForcedColors:  testCase.ForcedColors,
		Dark:          false,
	})
	must(t, err)
	defer func() {
		if closeErr := page.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	}()
	for i, width := range widths {
		must(t, page.Resize(width))
		// @invariant: clicks run once at the first width, then the pointer moves off so hovered state is only active when forced.
		if i == 0 && (len(testCase.Click) > 0 || len(testCase.Press) > 0 || testCase.Wait != 0 || testCase.FirstFrame) {
			for _, selector := range testCase.Click {
				must(t, page.Click(selector))
			}
			if len(testCase.Click) > 0 {
				must(t, page.Move(0, float64(height-1), 1))
			}
			for _, key := range testCase.Press {
				must(t, page.Press(key))
			}
			// @trap: wait one animation frame instead of setTimeout(0) so click round-trips cannot advance transitions before reading.
			if testCase.FirstFrame {
				_, evalErr := page.Evaluate(`() => { for (const a of document.getAnimations()) { a.pause(); a.currentTime = 0; } }`, nil)
				must(t, evalErr)
			} else {
				waitSettled(t, page, testCase.Wait)
			}
		}
		// @external: at every width: what the pointer shows a resize may hide. In steps,
		// as a hand moves it.
		if len(testCase.Hover) > 0 {
			must(t, page.Move(0, float64(height-1), 1))
			must(t, page.Settle())
			for _, target := range testCase.Hover {
				box, boxErr := page.BoundingBox(target)
				must(t, boxErr)
				if box == nil {
					t.Fatalf("%s %s: %s has no box to hover", r.part, testCase.Name, target)
				}
				must(t, page.Move(box.X+box.Width/2, box.Y+box.Height/2, hoverSteps))
				waitSettled(t, page, testCase.Wait)
			}
		}
		if testCase.Scroll != nil {
			_, scrollErr := page.Evaluate(`([selector, x]) => { document.querySelector(selector).scrollLeft = x; }`, []any{testCase.Scroll.Selector, testCase.Scroll.X})
			must(t, scrollErr)
			page.Wait(scrollSettle)
		}
		r.checkAtWidth(t, page, testCase, width)
	}
}

func waitSettled(t *testing.T, page *browser.Page, wait time.Duration) {
	t.Helper()
	if wait != 0 {
		page.Wait(wait)
		return
	}
	must(t, page.Settle())
}

func (r *caseRunner) checkAtWidth(t *testing.T, page reader, testCase Case, width int) {
	t.Helper()
	for _, chk := range testCase.Checks {
		r.check(t, page, testCase, chk, width)
	}
}

func (r *caseRunner) check(t *testing.T, page reader, testCase Case, chk Check, width int) {
	t.Helper()
	label := checkLabel(r.part, testCase.Name, chk, width)
	got, err := page.Read(chk.Target, chk.Props, browser.ReadOptions{
		State:  chk.State,
		On:     chk.On,
		Pseudo: chk.Pseudo,
	})
	must(t, err)
	assertWants := func(wants []propWant, resolveErr error) {
		must(t, resolveErr)
		for _, item := range wants {
			check.Equal(t, item.name, r.norm(got[item.prop]), r.norm(item.want))
		}
	}
	switch {
	case chk.Apple != nil:
		assertWants(resolveApple(label, chk, width))
	case chk.ASC != nil:
		assertWants(resolveASC(label, chk))
	case len(chk.TB) > 0:
		queries, planErr := planTB(label, chk)
		must(t, planErr)
		wants, evalErr := evalTokens(page, chk.Target, queries)
		must(t, evalErr)
		for i, query := range queries {
			check.Equal(t, query.name, r.norm(got[query.prop]), r.norm(wants[i]))
		}
	default:
		for _, item := range r.record.take(testCase.Name, chk, width, got) {
			check.Equal(t, item.name, r.norm(item.got), r.norm(item.want))
		}
	}
}

// @trap: probe tokens on a sibling custom element <cui-tb-probe> (not <div>, which matches > div rules) so em inherits from the target's parent.
func evalTokens(page reader, target string, queries []tbQuery) ([]string, error) {
	pairs := make([]map[string]any, len(queries))
	for i, query := range queries {
		pairs[i] = map[string]any{"cssProp": query.cssProp, "value": query.value}
	}
	raw, err := page.Evaluate(`([selector, pairs]) => {
  const el = document.querySelector(selector);
  const probe = document.createElement('cui-tb-probe');
  try {
    el.parentElement.append(probe);
    return pairs.map(({ cssProp, value }) => {
      probe.style.cssText = 'display: block';
      probe.style.setProperty(cssProp, value);
      return getComputedStyle(probe).getPropertyValue(cssProp);
    });
  } finally {
    probe.remove();
  }
}`, []any{target, pairs})
	if err != nil {
		return nil, fmt.Errorf("harness: tokens: %w", err)
	}
	var out []string
	if err := browser.Decode(raw, &out); err != nil {
		return nil, fmt.Errorf("harness: tokens: %w", err)
	}
	return out, nil
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
