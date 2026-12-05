// Package browser opens the tests' pages in Playwright's Chromium: a stylesheet
// and markup on a page of their own, read through the DevTools protocol.
package browser

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/mxschmitt/playwright-go"
)

const (
	DefaultWidth  = 1200
	DefaultHeight = 800
)

// @invariant: ImageTest is the one spelling of the command that runs a package's browser tests in the image, a
// package named after it. -count=1: go test's cache knows nothing of the browser
const ImageTest = "go run ./scripts/docker go test -count=1 -tags browser"

type Browser struct {
	owner   testing.TB
	pw      *playwright.Playwright
	browser playwright.Browser
}

// Launch starts Chromium for tb's test; only test/Dockerfile's image guarantees matching Chromium and fallback fonts.
func Launch(tb testing.TB) *Browser {
	tb.Helper()
	launched, err := launch(tb)
	if err != nil {
		tb.Fatalf("browser: %v", err)
	}
	return launched
}

// @invariant: a browser is stopped by the test that owns it (tb), where an
// error to start one is the caller's to report, from its own goroutine
func launch(tb testing.TB) (*Browser, error) {
	tb.Helper()
	if os.Getenv("CIDERUI_CONTAINER") != "1" {
		return nil, errors.New("the browser runs only in test/Dockerfile's image: " + ImageTest + " <package>")
	}
	driver, err := playwright.Run(&playwright.RunOptions{SkipInstallBrowsers: true})
	if err != nil {
		return nil, fmt.Errorf("playwright: %w", err)
	}
	// @external: on Linux Chromium hints every glyph to a whole-pixel advance without
	// --font-render-hinting=none (reference/tracking/)
	launched, err := driver.Chromium.Launch(playwright.BrowserTypeLaunchOptions{Args: []string{"--font-render-hinting=none"}})
	if err != nil {
		if stopErr := driver.Stop(); stopErr != nil {
			return nil, fmt.Errorf("launch: %w (stop driver: %w)", err, stopErr)
		}
		return nil, fmt.Errorf("launch: %w", err)
	}
	tb.Cleanup(func() {
		if err := launched.Close(); err != nil {
			tb.Errorf("browser: close: %v", err)
		}
		if err := driver.Stop(); err != nil {
			tb.Errorf("browser: stop: %v", err)
		}
	})
	return &Browser{owner: tb, pw: driver, browser: launched}, nil
}

// Pool manages up to limit browsers, each with a playwright-go pipe of its own.
// @trap: playwright-go's pipe Send holds no lock, so concurrent messages over 4 KiB on one pipe interleave.
type Pool struct {
	owner testing.TB
	limit int
	mu    sync.Mutex
	live  int
	free  chan *Browser
}

func NewPool(tb testing.TB, limit int) *Pool {
	tb.Helper()
	if limit <= 0 {
		tb.Fatalf("browser: pool limit %d must be positive", limit)
	}
	return &Pool{owner: tb, limit: limit, free: make(chan *Browser, limit)}
}

func (p *Pool) Take() (*Browser, error) {
	select {
	case idle := <-p.free:
		return idle, nil
	default:
	}
	p.mu.Lock()
	grow := p.live < p.limit
	if grow {
		p.live++
	}
	p.mu.Unlock()
	if !grow {
		return <-p.free, nil
	}
	launched, err := launch(p.owner)
	if err != nil {
		p.mu.Lock()
		p.live--
		p.mu.Unlock()
		return nil, err
	}
	return launched, nil
}

func (p *Pool) Give(inst *Browser) { p.free <- inst }

// Options configures a page's viewport and media; Open refuses a Width or Height that is not positive.
type Options struct {
	Width, Height int
	Touch         bool
	ReducedMotion bool
	ForcedColors  bool
	Dark          bool
}

type Page struct {
	Page    playwright.Page
	cdp     playwright.CDPSession
	context playwright.BrowserContext
	height  int
}

// @trap: fonts are served from an in-memory origin while the page stays about:blank so (0, 0) never hovers content and #fragment links stay local.
const fontsOrigin = "http://ciderui.test/fonts/"

var unrewrittenFont = regexp.MustCompile(`url\(["']?(\.\./)*fonts/`)

func validateViewport(width, height int) error {
	if width <= 0 || height <= 0 {
		return fmt.Errorf("browser: viewport %dx%d must be positive", width, height)
	}
	return nil
}

func buildContextOptions(options Options) (playwright.BrowserNewContextOptions, error) {
	if err := validateViewport(options.Width, options.Height); err != nil {
		return playwright.BrowserNewContextOptions{}, err
	}
	ctxOptions := playwright.BrowserNewContextOptions{Viewport: &playwright.Size{Width: options.Width, Height: options.Height}}
	if options.ReducedMotion {
		ctxOptions.ReducedMotion = playwright.ReducedMotionReduce
	}
	if options.ForcedColors {
		ctxOptions.ForcedColors = playwright.ForcedColorsActive
	}
	if options.Dark {
		ctxOptions.ColorScheme = playwright.ColorSchemeDark
	}
	return ctxOptions, nil
}

func rewriteFontURLs(css string) (string, error) {
	served := strings.ReplaceAll(css, "url(fonts/", "url("+fontsOrigin)
	// @trap: a form not rewritten would load from about:blank, which fails silently: its
	// text in a fallback face, every check read off that
	if unrewrittenFont.MatchString(served) {
		return "", errors.New("browser: the stylesheet names its fonts in a form not rewritten here")
	}
	return served, nil
}

// Open opens a page of css and html in a new BrowserContext; call Page.Close to close it.
func (b *Browser) Open(css, html string, options Options) (*Page, error) {
	ctxOptions, err := buildContextOptions(options)
	if err != nil {
		return nil, err
	}
	context, err := b.browser.NewContext(ctxOptions)
	if err != nil {
		return nil, fmt.Errorf("browser: context: %w", err)
	}
	opened, err := b.open(context, css, html, options)
	if err != nil {
		context.Close()
		return nil, err
	}
	return opened, nil
}

var siteTypes = map[string]string{".html": "text/html", ".css": "text/css", ".woff2": "font/woff2", ".png": "image/png", ".svg": "image/svg+xml"}

func siteRouteTarget(origin, rawURL string) (string, string, error) {
	withoutQuery, _, _ := strings.Cut(rawURL, "?")
	relPath, ok := strings.CutPrefix(withoutQuery, origin)
	if !ok {
		return "", "", fmt.Errorf("browser: site %s: outside origin %s", rawURL, origin)
	}
	if relPath == "" || strings.HasSuffix(relPath, "/") {
		relPath += "index.html"
	}
	contentType, ok := siteTypes[filepath.Ext(relPath)]
	if !ok {
		return "", "", fmt.Errorf("browser: site %s: no content type for its extension", relPath)
	}
	return relPath, contentType, nil
}

func (b *Browser) abortRoute(route playwright.Route, format string, args ...any) {
	b.owner.Errorf(format, args...)
	if err := route.Abort(); err != nil && !errors.Is(err, playwright.ErrTargetClosed) {
		b.owner.Errorf("browser: abort %s: %v", route.Request().URL(), err)
	}
}

// OpenSite opens a blank page at width by height whose context serves the built
// site in dir at origin (its base_url, ending in /), a directory's path its
// index.html, for the caller to Goto; closing its context closes it.
func (b *Browser) OpenSite(origin, dir string, width, height int) (playwright.Page, error) {
	if err := validateViewport(width, height); err != nil {
		return nil, err
	}
	context, err := b.browser.NewContext(playwright.BrowserNewContextOptions{Viewport: &playwright.Size{Width: width, Height: height}})
	if err != nil {
		return nil, fmt.Errorf("browser: context: %w", err)
	}
	err = context.Route(origin+"**", func(route playwright.Route) {
		relPath, contentType, targetErr := siteRouteTarget(origin, route.Request().URL())
		if targetErr != nil {
			b.abortRoute(route, "%v", targetErr)
			return
		}
		body, readErr := os.ReadFile(filepath.Join(dir, relPath))
		if readErr != nil {
			b.abortRoute(route, "browser: site %s: %v", relPath, readErr)
			return
		}
		// @trap: a page or context closed while an async font or asset fetch is in flight
		// returns ErrTargetClosed, which is the caller's close, not a broken route
		if fulfillErr := route.Fulfill(playwright.RouteFulfillOptions{ContentType: playwright.String(contentType), Body: body}); fulfillErr != nil && !errors.Is(fulfillErr, playwright.ErrTargetClosed) {
			b.owner.Errorf("browser: site %s: %v", relPath, fulfillErr)
		}
	})
	if err != nil {
		context.Close()
		return nil, fmt.Errorf("browser: route: %w", err)
	}
	page, err := context.NewPage()
	if err != nil {
		context.Close()
		return nil, fmt.Errorf("browser: page: %w", err)
	}
	return page, nil
}

func (b *Browser) open(context playwright.BrowserContext, css, html string, options Options) (*Page, error) {
	page, err := context.NewPage()
	if err != nil {
		return nil, fmt.Errorf("browser: page: %w", err)
	}
	cdp, err := context.NewCDPSession(page)
	if err != nil {
		return nil, fmt.Errorf("browser: cdp: %w", err)
	}
	// @external: the DevTools protocol's touch emulation is what makes (hover: none)
	// match: Chromium ignores an emulated hover media feature
	if options.Touch {
		if _, err = cdp.Send("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5}); err != nil {
			return nil, fmt.Errorf("browser: touch: %w", err)
		}
	}
	// @external: about:blank's origin is opaque: a font from another needs CORS
	err = context.Route(fontsOrigin+"*", func(route playwright.Route) {
		name := strings.TrimPrefix(route.Request().URL(), fontsOrigin)
		body, readErr := os.ReadFile(filepath.Join(kit.Root, "fonts", name))
		if readErr != nil {
			b.abortRoute(route, "browser: font %s: %v", name, readErr)
			return
		}
		if fulfillErr := route.Fulfill(playwright.RouteFulfillOptions{ContentType: playwright.String("font/woff2"), Headers: map[string]string{"access-control-allow-origin": "*"}, Body: body}); fulfillErr != nil && !errors.Is(fulfillErr, playwright.ErrTargetClosed) {
			b.owner.Errorf("browser: font %s: %v", name, fulfillErr)
		}
	})
	if err != nil {
		return nil, fmt.Errorf("browser: route: %w", err)
	}
	served, err := rewriteFontURLs(css)
	if err != nil {
		return nil, err
	}
	if err := page.SetContent(`<!doctype html><html lang="en"><head><meta charset="utf-8"><style>` + served + `</style></head><body>` + html + `</body></html>`); err != nil {
		return nil, fmt.Errorf("browser: content: %w", err)
	}
	opened := &Page{Page: page, cdp: cdp, context: context, height: options.Height}
	if _, err := page.Evaluate(`() => document.fonts.ready`); err != nil {
		return nil, fmt.Errorf("browser: fonts: %w", err)
	}
	for _, media := range []struct {
		query string
		want  bool
	}{
		{"(hover: hover)", !options.Touch},
		{"(forced-colors: active)", options.ForcedColors},
	} {
		got, err := opened.Matches(media.query)
		if err != nil {
			return nil, err
		}
		if got != media.want {
			return nil, fmt.Errorf("browser: %s is %v on a page of %+v", media.query, got, options)
		}
	}
	for _, domain := range []string{"DOM.enable", "CSS.enable"} {
		if _, err := cdp.Send(domain, nil); err != nil {
			return nil, fmt.Errorf("browser: %s: %w", domain, err)
		}
	}
	return opened, nil
}

func (p *Page) Matches(query string) (bool, error) {
	raw, err := p.Page.Evaluate(`(q) => matchMedia(q).matches`, query)
	if err != nil {
		return false, fmt.Errorf("browser: matchMedia %s: %w", query, err)
	}
	matches, ok := raw.(bool)
	if !ok {
		return false, fmt.Errorf("browser: matchMedia %s gave %v", query, raw)
	}
	return matches, nil
}

func (p *Page) Close() error { return p.context.Close() }

// @external: Evaluate runs script with arg, as Playwright's page does, for the harness's reader
func (p *Page) Evaluate(script string, arg any) (any, error) {
	return p.Page.Evaluate(script, arg)
}

// Click clicks the first element selector names.
func (p *Page) Click(selector string) error { return p.Page.Click(selector) }

// Press presses a key, or keys held together as Playwright writes them (Alt+Tab).
func (p *Page) Press(key string) error { return p.Page.Keyboard().Press(key) }

// Move moves the pointer to (x, y) in steps moves on the way: one is a jump.
func (p *Page) Move(x, y float64, steps int) error {
	return p.Page.Mouse().Move(x, y, playwright.MouseMoveOptions{Steps: playwright.Int(steps)})
}

func (p *Page) Wait(d time.Duration) { time.Sleep(d) }

// BoundingBox is the box of the first element selector names; nil where it matches none.
func (p *Page) BoundingBox(selector string) (*playwright.Rect, error) {
	return p.Page.Locator(selector).BoundingBox()
}

type ReadOptions struct {
	State  []string
	On     string
	Pseudo string
}

// ReadValues is the page script Read runs: props of the element selector names, as strings.
const ReadValues = `([selector, props, pseudo]) => {
  const el = document.querySelector(selector);
  if (!el) throw new Error('no element for ' + selector);
  const cs = getComputedStyle(el, pseudo || null);
  const box = el.getBoundingClientRect();
  const parent = () => el.parentElement.getBoundingClientRect();
  const BOX = { 'box-height': () => box.height, 'box-width': () => box.width, 'box-top': () => box.top, 'box-left': () => box.left, 'box-right': () => box.right,
    'box-x': () => box.left - parent().left, 'box-y': () => box.top - parent().top };
  const hit = () => [[0.1, 0.1], [0.9, 0.1], [0.1, 0.9], [0.9, 0.9], [0.5, 0.5]].map(([x, y]) => {
    const e = document.elementFromPoint(box.left + box.width * x, box.top + box.height * y);
    return e ? [e.tagName.toLowerCase(), ...e.classList].join('.') : 'none';
  }).join(' ');
  return Object.fromEntries(props.map(p => [p, p in BOX ? BOX[p]() + 'px' : p === 'focused' ? String(document.activeElement === el) : p === 'hit' ? hit() : cs.getPropertyValue(p)]));
}`

// Read reads props of the element selector names: a computed property; the box,
// box-height, box-width, box-top, box-left, box-right, box-x, box-y (from its
// parent's); `focused`; or `hit`, what the pointer finds at five points of it.
func (p *Page) Read(selector string, props []string, options ReadOptions) (map[string]string, error) {
	var node any
	if len(options.State) > 0 {
		stateTarget := selector
		if options.On != "" {
			stateTarget = options.On
		}
		doc, err := p.cdp.Send("DOM.getDocument", map[string]any{"depth": 0})
		if err != nil {
			return nil, fmt.Errorf("browser: DOM.getDocument: %w", err)
		}
		docFields, ok := doc.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("browser: DOM.getDocument gave %v", doc)
		}
		rootFields, ok := docFields["root"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("browser: DOM.getDocument root gave %v", docFields["root"])
		}
		root := rootFields["nodeId"]
		found, err := p.cdp.Send("DOM.querySelector", map[string]any{"nodeId": root, "selector": stateTarget})
		if err != nil {
			return nil, fmt.Errorf("browser: DOM.querySelector %s: %w", stateTarget, err)
		}
		foundFields, ok := found.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("browser: DOM.querySelector %s gave %v", stateTarget, found)
		}
		node = foundFields["nodeId"]
		if node == float64(0) {
			return nil, fmt.Errorf("browser: no element for %s", stateTarget)
		}
		// @invariant: transitions off until styles are flushed after the forced state is
		// dropped: a state's last change must land while they are off (reference/apple.com/)
		still, err := p.Page.AddStyleTag(playwright.PageAddStyleTagOptions{Content: playwright.String("*, *::before, *::after { transition: none !important; animation: none !important; }")})
		if err != nil {
			return nil, fmt.Errorf("browser: still: %w", err)
		}
		if _, err := still.Evaluate(`e => e.setAttribute('data-cui-still', '')`); err != nil {
			return nil, fmt.Errorf("browser: still: %w", err)
		}
		if _, err := p.cdp.Send("CSS.forcePseudoState", map[string]any{"nodeId": node, "forcedPseudoClasses": options.State}); err != nil {
			return nil, fmt.Errorf("browser: force %v: %w", options.State, err)
		}
	}
	raw, err := p.Page.Evaluate(ReadValues, []any{selector, props, options.Pseudo})
	if err != nil {
		return nil, fmt.Errorf("browser: read %s: %w", selector, err)
	}
	if len(options.State) > 0 {
		if _, err := p.cdp.Send("CSS.forcePseudoState", map[string]any{"nodeId": node, "forcedPseudoClasses": []string{}}); err != nil {
			return nil, fmt.Errorf("browser: unforce %v: %w", options.State, err)
		}
		if _, err := p.Page.Evaluate(`() => { void document.body.offsetHeight; document.querySelector('[data-cui-still]').remove(); }`); err != nil {
			return nil, fmt.Errorf("browser: still: %w", err)
		}
	}
	return DecodeReadValues(selector, raw)
}

// DecodeReadValues reads what ReadValues gave, through Playwright's Evaluate or another browser's.
func DecodeReadValues(selector string, raw any) (map[string]string, error) {
	fields, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("browser: read %s gave %v", selector, raw)
	}
	values := make(map[string]string, len(fields))
	for prop, val := range fields {
		str, isString := val.(string)
		if !isString {
			return nil, fmt.Errorf("browser: read %s %s gave %v", selector, prop, val)
		}
		values[prop] = str
	}
	return values, nil
}

// @external: SettleScript waits two frames, then every animation that ends, then two frames: a page's
// transitions are done when it resolves. Safari's round runs it too (internal/harness)
const SettleScript = `async () => {
  const frames = () => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
  await frames();
  const running = document.getAnimations().filter((a) => a.playState === 'running' && a.effect.getComputedTiming().endTime !== Infinity);
  await Promise.all(running.map((a) => a.finished.catch((e) => { if (e.name !== 'AbortError') throw e; })));
  await frames();
}`

func (p *Page) Settle() error {
	_, err := p.Page.Evaluate(SettleScript)
	if err != nil {
		return fmt.Errorf("browser: settle: %w", err)
	}
	return nil
}

// Resize waits for width-driven transitions (such as field label max-width) to settle before returning.
func (p *Page) Resize(width int) error {
	if width <= 0 {
		return fmt.Errorf("browser: resize width %d must be positive", width)
	}
	if err := p.Page.SetViewportSize(width, p.height); err != nil {
		return fmt.Errorf("browser: resize %d: %w", width, err)
	}
	return p.Settle()
}

func Decode(value any, into any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("browser: decode: %w", err)
	}
	if err := json.Unmarshal(encoded, into); err != nil {
		return fmt.Errorf("browser: decode: %w", err)
	}
	return nil
}
