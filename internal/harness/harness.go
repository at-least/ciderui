package harness

import (
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/check"
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/pinned"
	"github.com/at-least/ciderui/internal/records"
	"github.com/at-least/ciderui/internal/reference"
)

// Resize returns with the page settled at the width; Inputs leaves it settled, or at its first frame
type casePage interface {
	Resize(width int) error
	Inputs(testCase Case) error
	Read(selector string, props []string, options browser.ReadOptions) (map[string]string, error)
	Evaluate(script string, arg any) (any, error)
	Close() error
}

type Case struct {
	Name          string
	HTML          string
	Widths        []int
	Height        int
	Touch         bool
	ReducedMotion bool
	ForcedColors  bool
	Click         []string
	Press         []string
	FirstFrame    bool
	Checks        []Check
}

type Check struct {
	Target string
	Props  []string
	Pseudo string
	State  []string
	On     string
	Apple  *Apple
	ASC    *ASC
	TB     []string
	Golden string
}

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

// Replace panics where markup holds no old: the case would be read off the example as it is and pass
func Replace(markup, old, replacement string) string {
	if !strings.Contains(markup, old) {
		panic(fmt.Sprintf("harness: nothing to replace: the markup holds no %q", old))
	}
	return strings.Replace(markup, old, replacement, 1)
}

const chromiumGolden = "golden.json"

// the whole command, its package relative to the repository's root: a missing record's failure is read in that
// package's test output, where the reader may know neither the script nor the package
func recordHint(command, dir string) string {
	rel, err := filepath.Rel(kit.Root, dir)
	if err != nil {
		panic(fmt.Sprintf("harness: %s is under no repository root: %v", dir, err))
	}
	return command + " ./" + filepath.ToSlash(rel)
}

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

// NewTools is the pinned tools under the user's cache directory, as a main builds them
func NewTools() (*pinned.Cache, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil, fmt.Errorf("harness: %w", err)
	}
	return pinned.New(dir, os.Environ(), http.DefaultClient), nil
}

// Tools is NewTools for a test, which it fails where there are none
func Tools(tb testing.TB) *pinned.Cache {
	tb.Helper()
	tools, err := NewTools()
	must(tb, err)
	return tools
}

func Run(t *testing.T, cases []Case) {
	t.Helper()
	dir, err := os.Getwd()
	must(t, err)
	inSafari := os.Getenv(records.SafariEnv) == "1"
	update := os.Getenv(records.UpdateEnv)
	runFilter := flag.Lookup("test.run").Value.String()

	part := filepath.Base(dir)
	file, command := chromiumGolden, records.ChromiumRecord
	if inSafari {
		file, command = safariGolden, records.SafariRecord
	}
	hint := recordHint(command, dir)
	recording, err := records.Recording(update, hint)
	must(t, err)
	must(t, validateRun(part, cases, recording, runFilter))
	parts, err := kit.Parts()
	must(t, err)
	css, err := kit.Compile(Tools(t), kitSheet(parts))
	must(t, err)
	recorded, err := loadGolden(filepath.Join(dir, file))
	must(t, err)
	var open func(Case) (casePage, error)
	if inSafari {
		open = safariOpener(t, css)
	} else {
		open = chromiumOpener(browser.Launch(t), css)
	}
	current := &run{part: part, safari: inSafari, recording: recording, open: open, file: file, hint: hint, recorded: recorded, left: map[string]int{}}
	ran, failed := runCases(t, cases, current.runCase)
	current.end(t, ran, failed, runFilter, filepath.Join(dir, file))
	// one line per part after its subtests: scripts/safari prints a passed package's lines that open with "safari: "
	for _, reason := range []string{"emulation", "input", "state"} {
		if current.left[reason] > 0 {
			fmt.Printf("safari: %s: %d %s left to Chromium\n", current.part, current.left[reason], reason)
		}
	}
}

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

type recordPlan int

const (
	refusedRun recordPlan = iota
	holdRecord
	writeRecord
	readStale
	leaveRecord
)

// a record written from fewer cases than it has drops the others' values, so a recording that lost a case
// leaves its file as it was
func planRecord(ran, failed int, runFilter string, recording bool) recordPlan {
	switch {
	case runFilter != "" && ran == 0:
		return refusedRun
	case !recording:
		if runFilter == "" {
			return readStale
		}
		return leaveRecord
	case failed > 0:
		return holdRecord
	}
	return writeRecord
}

type run struct {
	part       string
	safari     bool
	recording  bool
	open       func(testCase Case) (casePage, error)
	file, hint string
	recorded   map[string]string
	read       ojson.Object
	left       map[string]int
}

type chromiumPage struct {
	*browser.Page
	height int
}

func chromiumOpener(launched *browser.Browser, css string) func(Case) (casePage, error) {
	return func(testCase Case) (casePage, error) {
		_, height := caseViewport(testCase)
		page, err := launched.Open(css, testCase.HTML, browser.Options{
			Width:         defaultWidth,
			Height:        height,
			Touch:         testCase.Touch,
			ReducedMotion: testCase.ReducedMotion,
			ForcedColors:  testCase.ForcedColors,
			Dark:          false,
		})
		if err != nil {
			return nil, err
		}
		return chromiumPage{Page: page, height: height}, nil
	}
}

func (p chromiumPage) Inputs(testCase Case) error {
	if len(testCase.Click) == 0 && len(testCase.Press) == 0 && !testCase.FirstFrame {
		return nil
	}
	for _, selector := range testCase.Click {
		if err := p.Click(selector); err != nil {
			return err
		}
	}
	// the pointer moves off after the last click, so a hover is drawn only where a check forces it.
	if len(testCase.Click) > 0 {
		if err := p.Move(0, float64(p.height-1)); err != nil {
			return err
		}
	}
	for _, key := range testCase.Press {
		if err := p.Press(key); err != nil {
			return err
		}
	}
	// a first frame is held by pausing every animation at its start, so the round trips after a click cannot advance a transition before the read.
	if testCase.FirstFrame {
		_, err := p.Evaluate(`() => { for (const a of document.getAnimations()) { a.pause(); a.currentTime = 0; } }`, nil)
		return err
	}
	return p.Settle()
}

func (r *run) runCase(t *testing.T, testCase Case) {
	t.Helper()
	if reason := leftToChromium(testCase); r.safari && reason != "" {
		r.left[reason]++
		t.Skipf("left to Chromium (%s)", reason)
	}
	widths, _ := caseViewport(testCase)
	page, err := r.open(testCase)
	must(t, err)
	defer func() {
		if closeErr := page.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	}()
	for i, width := range widths {
		must(t, page.Resize(width))
		if i == 0 {
			must(t, page.Inputs(testCase))
		}
		for _, chk := range testCase.Checks {
			if r.safari && len(chk.State) > 0 {
				r.left["state"]++
				continue
			}
			r.check(t, page, testCase, chk, width)
		}
	}
}

func (r *run) compared(value string) string {
	if r.safari {
		return safariValue(value)
	}
	return value
}

func (r *run) check(tb testing.TB, page casePage, testCase Case, chk Check, width int) {
	tb.Helper()
	label := checkLabel(r.part, testCase.Name, chk, width)
	got, err := page.Read(chk.Target, chk.Props, browser.ReadOptions{
		State:  chk.State,
		On:     chk.On,
		Pseudo: chk.Pseudo,
	})
	must(tb, err)
	assertWants := func(wants []propWant, resolveErr error) {
		must(tb, resolveErr)
		for _, item := range wants {
			check.Equal(tb, item.name, r.compared(got[item.prop]), r.compared(item.want))
		}
	}
	switch {
	case chk.Apple != nil:
		assertWants(resolveApple(label, chk, width))
	case chk.ASC != nil:
		assertWants(resolveASC(label, chk))
	case len(chk.TB) > 0:
		queries, planErr := planTB(label, chk)
		must(tb, planErr)
		wants, evalErr := evalTokens(page, chk.Target, queries)
		must(tb, evalErr)
		for i, query := range queries {
			check.Equal(tb, query.name, r.compared(got[query.prop]), r.compared(wants[i]))
		}
	default:
		r.holdToRecord(tb, label, testCase.Name, chk, width, got)
	}
}

// probe tokens on a sibling custom element <cui-tb-probe> (not <div>, which matches > div rules) so em inherits from the target's parent.
func evalTokens(page casePage, target string, queries []tbQuery) ([]string, error) {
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

func must(tb testing.TB, err error) {
	tb.Helper()
	if err != nil {
		tb.Fatal(err)
	}
}
