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

// after a resize Safari keeps a scroll container's offset and snaps it (scroll-snap-type) where it will, not at once
// and not to its start (a strip of thumbnails' detail read 4px, -176px and -338px at 390px across rounds, after a frame
// wait and a half-second one alike), where Chromium's page is back at its start: every scroller is parked before a read
const safariScrollParked = `Promise.resolve([...document.querySelectorAll("*")].forEach((e) => { if (e.scrollLeft) e.scrollLeft = 0; if (e.scrollTop) e.scrollTop = 0; }))`

const safariRootLight = "\n@layer base{:where(:root){color-scheme:light}}"

// Safari knows user-select as -webkit-user-select (reference/select: CSS.supports("user-select") is false there);
// it is reported under the references' name
var safariPrefixed = map[string]string{"user-select": "-webkit-user-select"}

// Safari prints a color function's parts to six decimals where Chromium prints the shortest
// (oklch(0.542 0.162 251.899994) for oklch(0.542 0.162 251.9)), and every reference is Chromium's: what is read and
// what is wanted are each rounded to three before they are compared; a record keeps what was read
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

type safariPage struct {
	page   probe.Page
	height int
}

func (p *safariPage) Resize(width int) error {
	// the window is Safari's, a sidebar or a least width lays the page out at another width than the one set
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

// load sizes the window to the width before the page loads, as a page opened at it, and waits for its fonts
func (p *safariPage) load(url string, width int) error {
	if err := p.page.Size(width, p.height); err != nil {
		return err
	}
	if err := p.page.Go(url); err != nil {
		return err
	}
	faces, err := p.Evaluate(browser.FailedFaces, nil)
	if err != nil {
		return err
	}
	if err := browser.FacesLoaded(faces); err != nil {
		return err
	}
	return p.Resize(width)
}

// the session is the round's, closed with it: a case's document is left for the next to replace
func (p *safariPage) Close() error { return nil }

func (p *safariPage) Evaluate(script string, arg any) (any, error) {
	return probe.Evaluate(p.page, script, arg)
}

// a state is forced by the DevTools protocol, which Safari lacks: a read in one would read the element unforced
func (p *safariPage) Read(selector string, props []string, options browser.ReadOptions) (map[string]string, error) {
	if len(options.State) > 0 || options.On != "" {
		return nil, fmt.Errorf("safari: read %s: Safari forces no state", selector)
	}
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

func leftToChromium(testCase Case) string {
	switch {
	case testCase.Touch, testCase.ReducedMotion, testCase.ForcedColors:
		return "emulation"
	case len(testCase.Click) > 0 || len(testCase.Press) > 0 || testCase.FirstFrame:
		return "input"
	}
	return ""
}

func safariOpener(t *testing.T, repo kit.Repo, css string) opener {
	t.Helper()
	// the console page's sheet makes the root follow the system's appearance: Chromium's page is a light context, but
	// Safari's window is the Mac's, dark on a dark Mac (measured on the host: btn's disabled secondary read its dark
	// color). The root is held to light as Chromium's is; cui-dark and cui-light on <html> still win, their
	// specificity higher
	css += safariRootLight
	pages, origin := safariServe(t, repo)
	session, err := probe.Open("safari", "about:blank", &probe.Options{Safari: probe.ReuseSafari})
	must(t, err)
	t.Cleanup(func() {
		if closeErr := session.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	// with the Mac's screen locked Safari draws no frame, a transition stays at its first and nothing settles: the
	// round would hang, or read a value mid-motion (measured: no requestAnimationFrame in 3 s)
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
		page := &safariPage{page: session, height: height}
		if err := page.load(origin+"/"+path, widths[0]); err != nil {
			return nil, err
		}
		return page, nil
	}
}

func safariDrawn(t *testing.T, frames ojson.Value) {
	t.Helper()
	if drawn, _ := frames.(ojson.Bool); !drawn {
		t.Fatal("safari: the page draws no animation frame, its screen locked or asleep: unlock the Mac and run the round again (decision 66)")
	}
}

func safariServe(t *testing.T, repo kit.Repo) (dir, origin string) {
	t.Helper()
	dir = t.TempDir()
	must(t, os.Symlink(filepath.Join(repo.Root, "fonts"), filepath.Join(dir, "fonts")))
	server, origin, err := probe.Serve(dir)
	must(t, err)
	t.Cleanup(func() {
		if err := server.Close(); err != nil {
			t.Error(err)
		}
	})
	return dir, origin
}
