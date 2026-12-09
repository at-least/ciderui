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
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/pinned"
	"github.com/at-least/ciderui/internal/records"
	"github.com/at-least/ciderui/internal/reference"
)

// the opener leaves a page at the case's first width, its inputs taken, settled or at its first frame; Resize leaves
// it settled at the width
type casePage interface {
	Resize(width int) error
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

func ReadExample(id string) string {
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
func recordHint(command, root, dir string) string {
	rel, err := filepath.Rel(root, dir)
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

// Repo is the checkout holding the test's working directory, failing the test where there is none
func Repo(tb testing.TB) kit.Repo {
	tb.Helper()
	repo, err := kit.FindRepo(".")
	must(tb, err)
	return repo
}

// InImage is whether the test binary runs in test/Dockerfile's image, where browser.Launch starts Chromium; a value
// of records.ContainerEnv but empty and 1 fails the test
func InImage(tb testing.TB) bool {
	tb.Helper()
	inImage, err := records.InImage(os.Getenv(records.ContainerEnv))
	must(tb, err)
	return inImage
}

// Tools is NewTools for a test, which it fails where there are none
func Tools(tb testing.TB) *pinned.Cache {
	tb.Helper()
	tools, err := NewTools()
	must(tb, err)
	return tools
}

// one run of a part's cases: what it takes from its environment, the test.run flag and its package's directory, and
// the record it reads (recorded, read from path once readRound has named it)
type partRound struct {
	part       string
	safari     bool
	recording  bool
	runFilter  string
	file, hint string
	path       string
	recorded   map[string]string
}

// rewriting a record from some cases would drop the others' values
func readRound(getenv func(string) string, runFilter string, repo kit.Repo, dir string) (partRound, error) {
	safari, err := records.Switch(records.SafariEnv, getenv(records.SafariEnv), "the Safari round sets it, run by go run ./scripts/safari")
	if err != nil {
		return partRound{}, err
	}
	file, command := chromiumGolden, records.ChromiumRecord
	if safari {
		file, command = safariGolden, records.SafariRecord
	}
	hint := recordHint(command, repo.Root, dir)
	recording, err := records.Recording(getenv(records.UpdateEnv), hint)
	if err != nil {
		return partRound{}, err
	}
	if recording && runFilter != "" {
		return partRound{}, errors.New("UPDATE_GOLDEN=1 runs every case: drop -run")
	}
	return partRound{part: filepath.Base(dir), safari: safari, recording: recording, runFilter: runFilter, file: file, hint: hint, path: filepath.Join(dir, file), recorded: nil}, nil
}

func Run(t *testing.T, cases []Case) {
	t.Helper()
	dir, err := os.Getwd()
	must(t, err)
	repo, err := kit.FindRepo(dir)
	must(t, err)
	round, err := readRound(os.Getenv, flag.Lookup("test.run").Value.String(), repo, dir)
	must(t, err)
	plans, err := planCases(round.part, cases, round.safari)
	must(t, err)
	round.recorded, err = loadGolden(round.path)
	must(t, err)
	parts, err := repo.Parts()
	must(t, err)
	css, err := repo.Compile(Tools(t), kitSheet(parts))
	must(t, err)
	var open opener
	if round.safari {
		open = safariOpener(t, repo, css)
	} else {
		open = chromiumOpener(browser.Launch(t, repo, InImage(t)), css)
	}
	ran, failed, readings := runCases(t, plans, func(t *testing.T, plan casePlan) []reading {
		t.Helper()
		return round.takeCase(t, open, plan)
	})
	round.end(t, ran, failed, readings)
	// one line per part after its subtests: scripts/safari prints a passed package's lines that open with "safari: "
	for _, line := range leftLines(round.part, ran) {
		fmt.Println(line)
	}
}

// ran is every plan whose subtest ran, skipped or not; readings are what they read, in order
func runCases(t *testing.T, plans []casePlan, take func(t *testing.T, plan casePlan) []reading) (ran []casePlan, failed int, readings []reading) {
	t.Helper()
	for _, plan := range plans {
		passed := t.Run(plan.testCase.Name, func(t *testing.T) {
			ran = append(ran, plan)
			readings = append(readings, take(t, plan)...)
		})
		if !passed {
			failed++
		}
	}
	return ran, failed, readings
}

func leftLines(part string, ran []casePlan) []string {
	left := map[string]int{}
	for _, plan := range ran {
		if plan.skip != "" {
			left[plan.skip]++
		}
		left["state"] += plan.forced
	}
	var lines []string
	for _, reason := range []string{"emulation", "input", "state"} {
		if left[reason] > 0 {
			lines = append(lines, fmt.Sprintf("safari: %s: %d %s left to Chromium", part, left[reason], reason))
		}
	}
	return lines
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

type opener func(testCase Case) (casePage, error)

// a first frame is held by pausing every animation at its start, so the round trips after a click cannot advance a
// transition before the read
const firstFrame = `() => { for (const a of document.getAnimations()) { a.pause(); a.currentTime = 0; } }`

func chromiumOpener(launched *browser.Browser, css string) opener {
	return func(testCase Case) (casePage, error) {
		widths, height := caseViewport(testCase)
		page, err := launched.Open(css, testCase.HTML, browser.Options{
			Width:         widths[0],
			Height:        height,
			Touch:         testCase.Touch,
			ReducedMotion: testCase.ReducedMotion,
			ForcedColors:  testCase.ForcedColors,
			Dark:          false,
		})
		if err != nil {
			return nil, err
		}
		if err := takeInputs(page, testCase, height); err != nil {
			return nil, errors.Join(err, page.Close())
		}
		return page, nil
	}
}

type inputPage interface {
	Settle() error
	Click(selector string) error
	Move(x, y float64) error
	Press(key string) error
	Evaluate(script string, arg any) (any, error)
}

// an input lands on the page settled, as it is drawn
func takeInputs(page inputPage, testCase Case, height int) error {
	if err := page.Settle(); err != nil {
		return err
	}
	for _, selector := range testCase.Click {
		if err := page.Click(selector); err != nil {
			return err
		}
	}
	// the pointer moves off after the last click, so a hover is drawn only where a check forces it
	if len(testCase.Click) > 0 {
		if err := page.Move(0, float64(height-1)); err != nil {
			return err
		}
	}
	for _, key := range testCase.Press {
		if err := page.Press(key); err != nil {
			return err
		}
	}
	if testCase.FirstFrame {
		_, err := page.Evaluate(firstFrame, nil)
		return err
	}
	return page.Settle()
}

// a value read, with what it is held to: a reference's value, a token's as the page computed it, or (key set) the
// record's value under key
type reading struct {
	propWant
	got string
}

// takeCase is a case's subtest: what a read that failed leaves unread is lost, what it read before is held and kept
func (r partRound) takeCase(tb testing.TB, open opener, plan casePlan) []reading {
	tb.Helper()
	if plan.skip != "" {
		tb.Skipf("left to Chromium (%s)", plan.skip)
	}
	readings, err := runCase(open, plan)
	r.judge(tb, readings)
	if err != nil {
		tb.Error(err)
	}
	return readings
}

func runCase(open opener, plan casePlan) (readings []reading, err error) {
	page, err := open(plan.testCase)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, page.Close()) }()
	for i, at := range plan.steps {
		// the opener left the page at the first width
		if i > 0 {
			if err := page.Resize(at.width); err != nil {
				return readings, err
			}
		}
		for _, planned := range at.checks {
			taken, err := planned.take(page)
			if err != nil {
				return readings, err
			}
			readings = append(readings, taken...)
		}
	}
	return readings, nil
}

func (c checkAt) take(page casePage) ([]reading, error) {
	got, err := page.Read(c.chk.Target, c.chk.Props, browser.ReadOptions{
		State:  c.chk.State,
		On:     c.chk.On,
		Pseudo: c.chk.Pseudo,
	})
	if err != nil {
		return nil, err
	}
	readings := make([]reading, 0, len(c.chk.Props))
	for _, want := range c.wants {
		readings = append(readings, reading{propWant: want, got: got[want.prop]})
	}
	if len(c.tokens) == 0 {
		return readings, nil
	}
	values, err := evalTokens(page, c.chk.Target, c.tokens)
	if err != nil {
		return nil, err
	}
	for i, query := range c.tokens {
		readings = append(readings, reading{propWant: propWant{prop: query.prop, name: query.name, want: values[i]}, got: got[query.prop]})
	}
	return readings, nil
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

func (r partRound) compared(value string) string {
	if r.safari {
		return safariValue(value)
	}
	return value
}

func must(tb testing.TB, err error) {
	tb.Helper()
	if err != nil {
		tb.Fatal(err)
	}
}
