package harness

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"testing"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/check"
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
)

// @invariant: with CIDERUI_SAFARI=1 Run drives Safari, on the Mac's host, in place of the image's Chromium (decision 66)
const (
	safariEnv    = "CIDERUI_SAFARI"
	safariGolden = "golden.safari.json"
	safariHint   = "UPDATE_GOLDEN=1 go run ./scripts/safari"
)

// @trap: after a resize Safari keeps a scroll container's offset and snaps it (scroll-snap-type) at a time of its
// own (a strip's detail read -176px and -338px in two rounds, 2026-12-03), where Chromium's page is back at its
// start: safariScrollStill waits until no element's scroll position has moved for three frames, or a second has passed
const safariScrollStill = `(async () => {
  const frame = () => new Promise((r) => { const t = setTimeout(() => r(false), 1000); requestAnimationFrame(() => { clearTimeout(t); r(true); }); });
  const offsets = () => [...document.querySelectorAll('*')].map((e) => e.scrollLeft + ',' + e.scrollTop).join(';');
  let last = offsets(), still = 0;
  while (still < 3) {
    if (!(await frame())) return false;
    const now = offsets();
    still = now === last ? still + 1 : 0;
    last = now;
  }
  return true;
})()`

// @external: safariRootLight is appended to the sheet in base, after the console page's root rule.
const safariRootLight = "\n@layer base{:where(:root){color-scheme:light}}"

// @external: Safari knows user-select as -webkit-user-select (reference/select: CSS.supports("user-select") is
// false there), so it is read under that name and reported under the references'
var safariPrefixed = map[string]string{"user-select": "-webkit-user-select"}

// @external: Safari prints a color function's parts to six decimals where Chromium prints the shortest
// (oklch(0.542 0.162 251.899994) for oklch(0.542 0.162 251.9), 2026-12-03), and every reference is Chromium's: what is
// read and what is wanted are each
// rounded to three before they are compared; a record keeps what was read, Safari's printing
var (
	colorFunction = regexp.MustCompile(`^(oklch|oklab|lab|lch|color)\(([^)]*)\)$`)
	colorPart     = regexp.MustCompile(`-?[0-9]+\.[0-9]{3,}[0-9]*`)
)

// @invariant: safariValue is a value with its color function's parts rounded to three.
func safariValue(value string) string {
	match := colorFunction.FindStringSubmatch(value)
	if match == nil {
		return value
	}
	return match[1] + "(" + colorPart.ReplaceAllStringFunc(match[2], round3) + ")"
}

func round3(part string) string {
	n, err := strconv.ParseFloat(part, 64)
	if err != nil {
		return part
	}
	return strconv.FormatFloat(math.Round(n*1000)/1000, 'f', -1, 64)
}

// @external: safariReader reads through internal/probe's Safari page.
type safariReader struct {
	page probe.Page
}

// @external: probe.Page's Run appends ".then(…)" to its expression, so a script runs inside a promise, where a
// throw is a rejection, and its result crosses as JSON
func (r *safariReader) Evaluate(script string, arg any) (any, error) {
	encoded, err := json.Marshal([]any{arg})
	if err != nil {
		return nil, err
	}
	value, err := r.page.Run(fmt.Sprintf("Promise.resolve().then(() => JSON.stringify((%s)(...%s)))", script, encoded))
	if err != nil {
		return nil, fmt.Errorf("safari: %w", err)
	}
	return decodeEvaluated(value)
}

// @external: decodeEvaluated reads the JSON a script's result came as; a script's undefined is nil.
func decodeEvaluated(value ojson.Value) (any, error) {
	if value == nil {
		return nil, nil
	}
	text, ok := value.(ojson.String)
	if !ok {
		return nil, fmt.Errorf("safari: the script gave %v, want a string", value)
	}
	var out any
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		return nil, fmt.Errorf("safari: %w", err)
	}
	return out, nil
}

func (r *safariReader) Read(selector string, props []string, options browser.ReadOptions) (map[string]string, error) {
	read := slices.Clone(props)
	for i, prop := range props {
		if prefixed, ok := safariPrefixed[prop]; ok {
			read[i] = prefixed
		}
	}
	raw, err := r.Evaluate(browser.ReadValues, []any{selector, read, options.Pseudo})
	if err != nil {
		return nil, fmt.Errorf("safari: read %s: %w", selector, err)
	}
	values, err := browser.DecodeReadValues(selector, raw)
	if err != nil {
		return nil, err
	}
	for i, prop := range props {
		if values[prop] = values[read[i]]; read[i] != prop {
			delete(values, read[i])
		}
	}
	return values, nil
}

// @invariant: safariKnown lists the checks Safari reads otherwise than Chromium's reference, each with what was measured: the
// round sets them aside and counts them, and what to do about each is the owner's to decide.
var safariKnown = map[string]string{
	"console-strip strip: .cui-console-strip-group:nth-child(1) > .cui-console-strip-item:nth-of-type(1) > img cursor": "Safari's own style sheet gives a link's image cursor: auto, Chromium's pointer, and the kit sets none on a strip item (2026-12-03)",
}

// @external: knownKey names a check's prop as safariKnown does.
func knownKey(part string, testCase Case, chk Check, prop string) string {
	return fmt.Sprintf("%s %s: %s%s %s", part, testCase.Name, chk.Target, chk.Pseudo, prop)
}

// @invariant: withoutKnown returns chk without the props safariKnown lists for it, and those props.
func withoutKnown(part string, testCase Case, chk Check) (Check, []string) {
	var known []string
	for _, prop := range chk.Props {
		if _, ok := safariKnown[knownKey(part, testCase, chk, prop)]; ok {
			known = append(known, prop)
		}
	}
	chk.Props = slices.DeleteFunc(slices.Clone(chk.Props), func(prop string) bool { return slices.Contains(known, prop) })
	return chk, known
}

// @invariant: leftToChromium says why the round skips a case, "" when it runs it: what safaridriver emulates not, and what the
// round drives not, a click, a key, a hover, a scroll, a wait or a first frame held.
func leftToChromium(testCase Case) string {
	switch {
	case testCase.Touch, testCase.ReducedMotion, testCase.ForcedColors:
		return "emulation"
	case len(testCase.Click) > 0 || len(testCase.Press) > 0 || len(testCase.Hover) > 0 || testCase.FirstFrame || testCase.Wait != 0 || testCase.Scroll != nil:
		return "input"
	}
	return ""
}

// @invariant: runSafari runs the cases in Safari as Chromium's Run does, and what it leaves to Chromium is skipped
// and counted: a case that emulates, one that takes input, a check that forces a state
func runSafari(t *testing.T, part string, cases []Case, update bool, runFilter string) {
	t.Helper()
	css, err := sheet()
	must(t, err)
	// @trap: the harness's sheet holds every part, and the console page's makes the root follow the system's
	// appearance (console-page.css, in base after base.css's light): Chromium's page is a light context, where
	// light-dark() resolves light either way, but Safari's window is the Mac's, dark on a dark Mac (measured
	// 2026-12-03 on the mini: btn's disabled secondary read its dark color). The root is held to light as
	// Chromium's is; cui-dark and cui-light on <html> still win, their specificity higher
	css += safariRootLight
	dir, err := os.Getwd()
	must(t, err)
	goldenValues, err := loadGolden(filepath.Join(dir, safariGolden))
	must(t, err)
	pages, origin := safariServe(t)
	runner := &safariRunner{left: map[string]int{}, setAside: map[string]string{}, css: css, origin: origin, pages: pages}
	runner.caseRunner = &caseRunner{part: part, value: safariValue}
	runner.page, err = probe.Open("safari", "about:blank", &probe.Options{SafariStays: true})
	must(t, err)
	t.Cleanup(func() {
		if closeErr := runner.page.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	// @trap: with the Mac's screen locked Safari draws no frame, a transition stays at its first and nothing settles: the
	// round would hang, or read a value mid-motion. Measured 2026-12-03 on the mini: no requestAnimationFrame in 3 s
	frames, err := runner.page.Run("new Promise((r) => { const t = setTimeout(() => r(false), 1000); requestAnimationFrame(() => { clearTimeout(t); r(true); }); })")
	must(t, err)
	safariDrawn(t, frames)
	if update {
		runner.recorder = &goldenRecorder{entries: nil}
	} else {
		runner.verifier = newGoldenVerifier(part, goldenValues, safariGolden, safariHint)
	}
	ran := 0
	for _, testCase := range cases {
		t.Run(testCase.Name, func(t *testing.T) {
			ran++
			runner.runCase(t, testCase)
		})
	}
	if runFilter != "" && ran == 0 {
		t.Fatalf("components: -run %s matches no case's name", runFilter)
	}
	switch {
	case update:
		must(t, os.WriteFile(filepath.Join(dir, safariGolden), runner.recorder.bytes(), 0o644))
	case runFilter == "":
		for _, item := range runner.verifier.unused() {
			check.Equal(t, item.name, item.got, item.want)
		}
	}
	// @external: one line per part after its subtests, and the round runs go test -v: a passed package's output is dropped without it
	for _, reason := range []string{"emulation", "input", "state"} {
		if runner.left[reason] > 0 {
			fmt.Printf("safari: %s: %d %s left to Chromium\n", part, runner.left[reason], reason)
		}
	}
	for key, measured := range runner.setAside {
		fmt.Printf("safari: %s: set aside: %s\n", key, measured)
	}
}

// @trap: safariDrawn fails the part when the page drew no frame: its screen locked or asleep, or none showing it.
func safariDrawn(t *testing.T, frames ojson.Value) {
	t.Helper()
	if drawn, _ := frames.(ojson.Bool); !drawn {
		t.Fatal("safari: the page draws no animation frame, its screen locked or asleep: unlock the Mac and run the round again (decision 66)")
	}
}

// @external: safariServe serves a directory of the cases' pages over 127.0.0.1, the kit's fonts under its fonts link, and
// closes with the test
func safariServe(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	must(t, os.Symlink(filepath.Join(kit.Root, "fonts"), filepath.Join(dir, "fonts")))
	server, origin, err := probe.Serve(dir, 0)
	must(t, err)
	t.Cleanup(func() {
		if err := server.Close(); err != nil {
			t.Error(err)
		}
	})
	return dir, origin
}

type safariRunner struct {
	*caseRunner
	page   probe.Page
	origin string
	pages  string
	css    string
	n      int
	left   map[string]int
	// @external: setAside holds the checks safariKnown listed, read in this part
	setAside map[string]string
}

func (r *safariRunner) runCase(t *testing.T, testCase Case) {
	t.Helper()
	if reason := leftToChromium(testCase); reason != "" {
		r.left[reason]++
		t.Skipf("left to Chromium (%s)", reason)
	}
	widths, height := caseViewport(testCase)
	r.n++
	path := fmt.Sprintf("case-%d.html", r.n)
	html := `<!doctype html><html lang="en"><head><meta charset="utf-8"><style>` + r.css + `</style></head><body>` + testCase.HTML + `</body></html>`
	must(t, os.WriteFile(filepath.Join(r.pages, path), []byte(html), 0o644))
	must(t, r.page.Size(widths[0], height))
	must(t, r.page.Go(r.origin+"/"+path))
	_, err := r.page.Run("document.fonts.ready.then(() => true)")
	must(t, err)
	reader := &safariReader{page: r.page}
	for _, width := range widths {
		// @trap: the window is Safari's, a sidebar or a least width lays the page out at another width than the one set
		// (decision 66 measured innerWidth the size set): every width is read back
		must(t, r.page.Size(width, height))
		inner, err := r.page.Run("Promise.resolve(innerWidth)")
		must(t, err)
		if inner != ojson.Number(strconv.Itoa(width)) {
			t.Fatalf("safari: the page is %s wide at the %dpx width", inner, width)
		}
		still, err := r.page.Run(safariScrollStill)
		must(t, err)
		safariDrawn(t, still)
		_, err = r.page.Run("(" + browser.SettleScript + ")()")
		must(t, err)
		for _, chk := range testCase.Checks {
			if len(chk.State) > 0 {
				r.left["state"]++
				continue
			}
			rest, known := withoutKnown(r.part, testCase, chk)
			for _, prop := range known {
				key := knownKey(r.part, testCase, chk, prop)
				r.setAside[key] = safariKnown[key]
			}
			if len(rest.Props) > 0 {
				r.check(t, reader, testCase, rest, width)
			}
		}
	}
}
