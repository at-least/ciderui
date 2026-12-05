package harness

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"testing"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
)

const safariGolden = "golden.safari.json"

// @trap: after a resize Safari keeps a scroll container's offset and snaps it (scroll-snap-type) where it will, not at
// once and not to its start (a strip of thumbnails' detail read 4px, -176px and -338px at 390px across rounds, 2026-12-03 and
// 2026-12-04, after a frame wait and a half-second one alike), where Chromium's page is back at its start. A check
// reads what a resize left, not where a scroller landed: every scroller is parked at its start before the read
const safariScrollParked = `Promise.resolve([...document.querySelectorAll("*")].forEach((e) => { if (e.scrollLeft) e.scrollLeft = 0; if (e.scrollTop) e.scrollTop = 0; }))`

const safariRootLight = "\n@layer base{:where(:root){color-scheme:light}}"

// @external: Safari knows user-select as -webkit-user-select (reference/select: CSS.supports("user-select") is
// false there), so it is read under that name and reported under the references'
var safariPrefixed = map[string]string{"user-select": "-webkit-user-select"}

// @external: Safari prints a color function's parts to six decimals where Chromium prints the shortest
// (oklch(0.542 0.162 251.899994) for oklch(0.542 0.162 251.9), 2026-12-03), and every reference is Chromium's: what is
// read and what is wanted are each rounded to three before they are compared; a record keeps what was read, Safari's printing
var (
	colorFunction = regexp.MustCompile(`^(oklch|oklab|lab|lch|color)\(([^)]*)\)$`)
	colorPart     = regexp.MustCompile(`-?[0-9]+\.[0-9]{3,}[0-9]*`)
)

func safariValue(value string) string {
	match := colorFunction.FindStringSubmatch(value)
	if len(match) == 0 {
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

// @invariant: safariPage is a case's document in the round's one Safari session, its window height high
type safariPage struct {
	page   probe.Page
	height int
}

func (p *safariPage) Resize(width int) error {
	// @trap: the window is Safari's, a sidebar or a least width lays the page out at another width than the one set
	// (decision 66 measured innerWidth the size set): every width is read back
	if err := p.page.Size(width, p.height); err != nil {
		return err
	}
	inner, err := p.page.Run("Promise.resolve(innerWidth)")
	if err != nil {
		return err
	}
	if inner != ojson.Number(strconv.Itoa(width)) {
		return fmt.Errorf("safari: the page is %s wide at the %dpx width: Safari's window laid it out at another width (a sidebar open, or the Mac's least window width, decision 66); quit Safari and run the round again", inner, width)
	}
	if _, err = p.page.Run(safariScrollParked); err != nil {
		return err
	}
	_, err = p.page.Run("(" + browser.SettleScript + ")()")
	return err
}

// @trap: the round drives no input, and a case read without its input would pass or be recorded as if it had run
func (p *safariPage) Inputs(testCase Case) error {
	if reason := leftToChromium(testCase); reason != "" {
		return fmt.Errorf("safari: %s is left to Chromium (%s): Safari's page runs no such case", testCase.Name, reason)
	}
	return nil
}

// @invariant: the session is the round's, closed with it: a case's document is left for the next to replace
func (p *safariPage) Close() error { return nil }

func (p *safariPage) Evaluate(script string, arg any) (any, error) {
	return probe.Evaluate(p.page, script, arg)
}

func (p *safariPage) Read(selector string, props []string, options browser.ReadOptions) (map[string]string, error) {
	read := slices.Clone(props)
	for i, prop := range props {
		if prefixed, ok := safariPrefixed[prop]; ok {
			read[i] = prefixed
		}
	}
	raw, err := p.Evaluate(browser.ReadValues, []any{selector, read, options.Pseudo})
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

// @invariant: leftToChromium says why the round skips a case, "" when it runs it: what safaridriver emulates not, and
// what the round drives not, a click, a key or a first frame held
func leftToChromium(testCase Case) string {
	switch {
	case testCase.Touch, testCase.ReducedMotion, testCase.ForcedColors:
		return "emulation"
	case len(testCase.Click) > 0 || len(testCase.Press) > 0 || testCase.FirstFrame:
		return "input"
	}
	return ""
}

// @invariant: safariOpener starts the round's one session for t's test and gives each case its document in it,
// served beside the kit's fonts and loaded at the case's first width
func safariOpener(t *testing.T, css string) func(Case) (casePage, error) {
	t.Helper()
	// @trap: the harness's sheet holds every part, and the console page's makes the root follow the system's
	// appearance (console-page.css, in base after base.css's light): Chromium's page is a light context, where
	// light-dark() resolves light either way, but Safari's window is the Mac's, dark on a dark Mac (measured
	// 2026-12-03 on the mini: btn's disabled secondary read its dark color). The root is held to light as
	// Chromium's is; cui-dark and cui-light on <html> still win, their specificity higher
	css += safariRootLight
	pages, origin := safariServe(t)
	session, err := probe.Open("safari", "about:blank", &probe.Options{SafariStays: true})
	must(t, err)
	t.Cleanup(func() {
		if closeErr := session.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	// @trap: with the Mac's screen locked Safari draws no frame, a transition stays at its first and nothing settles: the
	// round would hang, or read a value mid-motion. Measured 2026-12-03 on the mini: no requestAnimationFrame in 3 s
	frames, err := session.Run("new Promise((r) => { const t = setTimeout(() => r(false), 1000); requestAnimationFrame(() => { clearTimeout(t); r(true); }); })")
	must(t, err)
	safariDrawn(t, frames)
	opened := 0
	return func(testCase Case) (casePage, error) {
		widths, height := caseViewport(testCase)
		opened++
		path := fmt.Sprintf("case-%d.html", opened)
		if err := os.WriteFile(filepath.Join(pages, path), []byte(browser.Document(css, testCase.HTML)), 0o644); err != nil {
			return nil, err
		}
		if err := session.Size(widths[0], height); err != nil {
			return nil, err
		}
		if err := session.Go(origin + "/" + path); err != nil {
			return nil, err
		}
		if _, err := session.Run("document.fonts.ready.then(() => true)"); err != nil {
			return nil, err
		}
		return &safariPage{page: session, height: height}, nil
	}
}

func safariDrawn(t *testing.T, frames ojson.Value) {
	t.Helper()
	if drawn, _ := frames.(ojson.Bool); !drawn {
		t.Fatal("safari: the page draws no animation frame, its screen locked or asleep: unlock the Mac and run the round again (decision 66)")
	}
}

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
