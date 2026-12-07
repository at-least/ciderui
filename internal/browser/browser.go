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

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/records"
	"github.com/mxschmitt/playwright-go"
)

const (
	DefaultWidth  = 1200
	DefaultHeight = 800
)

type Browser struct {
	browser playwright.Browser
	fonts   string
}

// Launch starts Chromium for tb's test, serving it the repository's fonts; only test/Dockerfile's image
// guarantees matching Chromium and fallback fonts.
func Launch(tb testing.TB) *Browser {
	tb.Helper()
	launched, err := launch(tb, fontsDir())
	if err != nil {
		tb.Fatalf("browser: %v", err)
	}
	return launched
}

// fontsDir is the repository's fonts, which Launch and NewPool give the browsers they start
func fontsDir() string { return filepath.Join(kit.Root, "fonts") }

// a browser is stopped by tb's test, where an error to start one
// is the caller's to report, from its own goroutine. It serves fonts, a directory
func launch(tb testing.TB, fonts string) (*Browser, error) {
	tb.Helper()
	if os.Getenv("CIDERUI_CONTAINER") != "1" {
		return nil, errors.New("the browser runs only in test/Dockerfile's image: " + records.ImageTest + " <package>")
	}
	driver, err := playwright.Run(&playwright.RunOptions{SkipInstallBrowsers: true})
	if err != nil {
		return nil, fmt.Errorf("playwright: %w", err)
	}
	// on Linux Chromium hints every glyph to a whole-pixel advance without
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
	return &Browser{browser: launched, fonts: fonts}, nil
}

// Pool lends up to limit browsers, each with a playwright-go pipe of its own.
// playwright-go's pipe Send holds no lock, so concurrent messages over 4 KiB on one pipe interleave.
type Pool struct {
	idle     chan *Browser
	launches chan struct{}
	launch   func() (*Browser, error)
}

func NewPool(tb testing.TB, limit int) *Pool {
	tb.Helper()
	if limit <= 0 {
		tb.Fatalf("browser: pool limit %d must be positive", limit)
	}
	return newPool(limit, func() (*Browser, error) { return launch(tb, fontsDir()) })
}

// launches holds one right for each browser not yet launched, and nothing counts the live ones: a
// launch that fails puts its right back, so a caller waiting behind it launches in its turn and hears why
func newPool(limit int, launch func() (*Browser, error)) *Pool {
	pool := &Pool{idle: make(chan *Browser, limit), launches: make(chan struct{}, limit), launch: launch}
	for range limit {
		pool.launches <- struct{}{}
	}
	return pool
}

// Use lends use a browser no other caller holds, an idle one before a new one, waiting while limit are lent; it
// returns use's error, or the launch's.
func (p *Pool) Use(use func(*Browser) error) error {
	lent, err := p.take()
	if err != nil {
		return err
	}
	defer func() { p.idle <- lent }()
	return use(lent)
}

func (p *Pool) take() (*Browser, error) {
	select {
	case idle := <-p.idle:
		return idle, nil
	default:
	}
	select {
	case idle := <-p.idle:
		return idle, nil
	case <-p.launches:
	}
	launched, err := p.launch()
	if err != nil {
		p.launches <- struct{}{}
		return nil, err
	}
	return launched, nil
}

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
	// unserved is why each request of the page that got no answer got none. Playwright's goroutine
	// writes it, and the next call on the page takes it off and returns it, once, to the page's user: a page that
	// drew without a file it asked for is not one to read
	fonts    string
	mu       sync.Mutex
	unserved []error
}

func (p *Page) noteUnserved(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.unserved = append(p.unserved, err)
}

func (p *Page) withUnserved(err error) error {
	p.mu.Lock()
	unserved := p.unserved
	p.unserved = nil
	p.mu.Unlock()
	return errors.Join(errors.Join(unserved...), err)
}

// fonts are served from an in-memory origin while the page stays about:blank so (0, 0) never hovers content and #fragment links stay local.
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
	// a form not rewritten would load from about:blank, which fails silently: its
	// text in a fallback face, every check read off that
	if unrewrittenFont.MatchString(served) {
		return "", errors.New("browser: the stylesheet names its fonts in a form not rewritten here")
	}
	return served, nil
}

// Document is the page of a stylesheet and a body's markup, as Open sets it and Safari's round serves it.
func Document(css, body string) string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><style>` + css + `</style></head><body>` + body + `</body></html>`
}

// Open opens a page of css and html in a new BrowserContext; call Page.Close to close it.
func (b *Browser) Open(css, html string, options Options) (*Page, error) {
	opened, err := b.newPage(options)
	if err != nil {
		return nil, err
	}
	if err := opened.load(css, html, options); err != nil {
		opened.context.Close()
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

func (p *Page) abort(route playwright.Route, err error) {
	p.noteUnserved(err)
	if abortErr := route.Abort(); abortErr != nil && !errors.Is(abortErr, playwright.ErrTargetClosed) {
		p.noteUnserved(fmt.Errorf("browser: abort %s: %w", route.Request().URL(), abortErr))
	}
}

func (p *Page) serve(route playwright.Route, what, path string, answer playwright.RouteFulfillOptions) {
	body, err := os.ReadFile(path)
	if err != nil {
		p.abort(route, fmt.Errorf("browser: %s: %w", what, err))
		return
	}
	answer.Body = body
	// a page or context closed while an async font or asset fetch is in flight
	// returns ErrTargetClosed, which is the caller's close, not a broken route
	if err := route.Fulfill(answer); err != nil && !errors.Is(err, playwright.ErrTargetClosed) {
		p.noteUnserved(fmt.Errorf("browser: %s: %w", what, err))
	}
}

// OpenSite opens a blank page at width by height whose context serves the built
// site in dir at origin (its base_url, ending in /), a directory's path its
// index.html, for the caller to Goto with Playwright's page, whose calls return
// none of the page's unserved requests: call Page.Close to close it and to hear them.
func (b *Browser) OpenSite(origin, dir string, width, height int) (*Page, error) {
	opened, err := b.newPage(Options{Width: width, Height: height})
	if err != nil {
		return nil, err
	}
	err = opened.context.Route(origin+"**", func(route playwright.Route) {
		relPath, contentType, targetErr := siteRouteTarget(origin, route.Request().URL())
		if targetErr != nil {
			opened.abort(route, targetErr)
			return
		}
		opened.serve(route, "site "+relPath, filepath.Join(dir, relPath), playwright.RouteFulfillOptions{ContentType: playwright.String(contentType)})
	})
	if err != nil {
		opened.context.Close()
		return nil, fmt.Errorf("browser: route: %w", err)
	}
	return opened, nil
}

func (b *Browser) newPage(options Options) (*Page, error) {
	ctxOptions, err := buildContextOptions(options)
	if err != nil {
		return nil, err
	}
	context, err := b.browser.NewContext(ctxOptions)
	if err != nil {
		return nil, fmt.Errorf("browser: context: %w", err)
	}
	page, err := context.NewPage()
	if err != nil {
		context.Close()
		return nil, fmt.Errorf("browser: page: %w", err)
	}
	cdp, err := context.NewCDPSession(page)
	if err != nil {
		context.Close()
		return nil, fmt.Errorf("browser: cdp: %w", err)
	}
	for _, domain := range []string{"DOM.enable", "CSS.enable"} {
		if _, err := cdp.Send(domain, nil); err != nil {
			context.Close()
			return nil, fmt.Errorf("browser: %s: %w", domain, err)
		}
	}
	return &Page{Page: page, cdp: cdp, context: context, height: options.Height, fonts: b.fonts}, nil
}

const failedFaces = `() => document.fonts.ready.then((faces) => [...faces].filter((face) => face.status === 'error').map((face) => [face.family, face.style, face.weight, face.unicodeRange].join(' ')))`

func (p *Page) load(css, html string, options Options) error {
	// the DevTools protocol's touch emulation is what makes (hover: none)
	// match: Chromium ignores an emulated hover media feature
	if options.Touch {
		if _, err := p.cdp.Send("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5}); err != nil {
			return fmt.Errorf("browser: touch: %w", err)
		}
	}
	// about:blank's origin is opaque: a font from another needs CORS
	err := p.context.Route(fontsOrigin+"*", func(route playwright.Route) {
		name := strings.TrimPrefix(route.Request().URL(), fontsOrigin)
		p.serve(route, "font "+name, filepath.Join(p.fonts, name), playwright.RouteFulfillOptions{ContentType: playwright.String("font/woff2"), Headers: map[string]string{"access-control-allow-origin": "*"}})
	})
	if err != nil {
		return fmt.Errorf("browser: route: %w", err)
	}
	served, err := rewriteFontURLs(css)
	if err != nil {
		return err
	}
	if err = p.Page.SetContent(Document(served, html)); err != nil {
		return fmt.Errorf("browser: content: %w", err)
	}
	// document.fonts.ready resolves when a face failed too, its text then drawn in a fallback face: a file
	// served whole that is no font leaves no unserved request, only its face's status
	raw, err := p.Page.Evaluate(failedFaces)
	if err != nil {
		return fmt.Errorf("browser: fonts: %w", err)
	}
	var failed []string
	if err = Decode(raw, &failed); err != nil {
		return err
	}
	faces := make([]error, len(failed))
	for i, face := range failed {
		faces[i] = fmt.Errorf("browser: font face %s did not load", face)
	}
	if err = p.withUnserved(errors.Join(faces...)); err != nil {
		return err
	}
	for _, media := range []struct {
		query string
		want  bool
	}{
		{"(hover: hover)", !options.Touch},
		{"(forced-colors: active)", options.ForcedColors},
	} {
		got, err := p.Matches(media.query)
		if err != nil {
			return err
		}
		if got != media.want {
			return fmt.Errorf("browser: %s is %v on a page of %+v", media.query, got, options)
		}
	}
	return nil
}

func (p *Page) Matches(query string) (bool, error) {
	raw, err := p.Page.Evaluate(`(q) => matchMedia(q).matches`, query)
	if err != nil {
		return false, p.withUnserved(fmt.Errorf("browser: matchMedia %s: %w", query, err))
	}
	matches, ok := raw.(bool)
	if !ok {
		return false, p.withUnserved(fmt.Errorf("browser: matchMedia %s gave %v", query, raw))
	}
	return matches, p.withUnserved(nil)
}

func (p *Page) Close() error { return p.withUnserved(p.context.Close()) }

// Evaluate runs script with arg, as Playwright's page does, for the harness's case page
func (p *Page) Evaluate(script string, arg any) (any, error) {
	value, err := p.Page.Evaluate(script, arg)
	return value, p.withUnserved(err)
}

// Click clicks the first element selector names.
func (p *Page) Click(selector string) error { return p.withUnserved(p.Page.Click(selector)) }

// Press presses a key, or keys held together as Playwright writes them (Alt+Tab).
func (p *Page) Press(key string) error { return p.withUnserved(p.Page.Keyboard().Press(key)) }

// Move jumps the pointer to (x, y).
func (p *Page) Move(x, y float64) error { return p.withUnserved(p.Page.Mouse().Move(x, y)) }

type ReadOptions struct {
	State  []string
	On     string
	Pseudo string
}

// ReadValues is the page script Read runs: props of the element selector names, as strings, failing for a
// name that is none of them. CSS.supports(name, 'initial') holds every property and every custom property
// and refuses a misspelt one in the image's Chromium and in Safari 27.2 (measured 2026-12-07).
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
  const read = (p) => {
    if (p in BOX) return BOX[p]() + 'px';
    if (p === 'focused') return String(document.activeElement === el);
    if (p === 'hit') return hit();
    if (!CSS.supports(p, 'initial')) throw new Error('unknown property ' + p);
    return cs.getPropertyValue(p);
  };
  return Object.fromEntries(props.map(p => [p, read(p)]));
}`

// Read reads props of the element selector names: a computed property; the box,
// box-height, box-width, box-top, box-left, box-right, box-x, box-y (from its
// parent's); `focused`; or `hit`, what the pointer finds at five points of it. A name
// that is none of them fails the read, as does an On with no State to force there.
func (p *Page) Read(selector string, props []string, options ReadOptions) (map[string]string, error) {
	values, err := p.read(selector, props, options)
	if err = p.withUnserved(err); err != nil {
		return nil, err
	}
	return values, nil
}

// ErrOnNeedsState refuses an On with no State to force on it.
var ErrOnNeedsState = errors.New("on needs a state (on is where the state is forced)")

// forcedOn is the element a read forces its state on: On's, else the one read. On names
// nothing where no state is forced on it.
func forcedOn(selector string, options ReadOptions) (string, error) {
	if options.On == "" {
		return selector, nil
	}
	if len(options.State) == 0 {
		return "", ErrOnNeedsState
	}
	return options.On, nil
}

func (p *Page) read(selector string, props []string, options ReadOptions) (values map[string]string, err error) {
	target, err := forcedOn(selector, options)
	if err != nil {
		return nil, fmt.Errorf("browser: read %s: %w", selector, err)
	}
	if len(options.State) > 0 {
		node, forceErr := p.forceState(target, options.State)
		if forceErr != nil {
			return nil, forceErr
		}
		defer func() { err = errors.Join(err, p.releaseState(node, options.State)) }()
	}
	raw, err := p.Page.Evaluate(ReadValues, []any{selector, props, options.Pseudo})
	if err != nil {
		return nil, fmt.Errorf("browser: read %s: %w", selector, err)
	}
	return DecodeReadValues(selector, raw)
}

func (p *Page) forceState(selector string, state []string) (any, error) {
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
	found, err := p.cdp.Send("DOM.querySelector", map[string]any{"nodeId": root, "selector": selector})
	if err != nil {
		return nil, fmt.Errorf("browser: DOM.querySelector %s: %w", selector, err)
	}
	foundFields, ok := found.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("browser: DOM.querySelector %s gave %v", selector, found)
	}
	node := foundFields["nodeId"]
	if node == float64(0) {
		return nil, fmt.Errorf("browser: no element for %s", selector)
	}
	// transitions off until styles are flushed after the forced state is
	// dropped: a state's last change must land while they are off (reference/apple.com/)
	still, err := p.Page.AddStyleTag(playwright.PageAddStyleTagOptions{Content: playwright.String("*, *::before, *::after { transition: none !important; animation: none !important; }")})
	if err != nil {
		return nil, fmt.Errorf("browser: still: %w", err)
	}
	if _, err := still.Evaluate(`e => e.setAttribute('data-cui-still', '')`); err != nil {
		return nil, errors.Join(fmt.Errorf("browser: still: %w", err), dropStill(still))
	}
	if _, err := p.cdp.Send("CSS.forcePseudoState", map[string]any{"nodeId": node, "forcedPseudoClasses": state}); err != nil {
		return nil, errors.Join(fmt.Errorf("browser: force %v: %w", state, err), dropStill(still))
	}
	return node, nil
}

// dropStill takes the still tag out of a page whose read will not reach releaseState
func dropStill(still playwright.ElementHandle) error {
	if _, err := still.Evaluate(`e => e.remove()`); err != nil {
		return fmt.Errorf("browser: still: %w", err)
	}
	return nil
}

// releaseState drops the forced state, then the still tag once styles are flushed
func (p *Page) releaseState(node any, state []string) error {
	if _, err := p.cdp.Send("CSS.forcePseudoState", map[string]any{"nodeId": node, "forcedPseudoClasses": []string{}}); err != nil {
		return fmt.Errorf("browser: unforce %v: %w", state, err)
	}
	if _, err := p.Page.Evaluate(`() => { void document.body.offsetHeight; document.querySelector('[data-cui-still]').remove(); }`); err != nil {
		return fmt.Errorf("browser: still: %w", err)
	}
	return nil
}

// DecodeReadValues reads what ReadValues gave, through Playwright's Evaluate or another browser's.
func DecodeReadValues(selector string, raw any) (map[string]string, error) {
	fields, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("browser: read %s gave %v", selector, raw)
	}
	values := make(map[string]string, len(fields))
	for prop, value := range fields {
		text, isString := value.(string)
		if !isString {
			return nil, fmt.Errorf("browser: read %s %s gave %v", selector, prop, value)
		}
		values[prop] = text
	}
	return values, nil
}

// SettleScript waits two frames, then every animation that ends, then two frames: a page's
// transitions are done when it resolves. Safari's round runs it too (internal/harness)
const SettleScript = `async () => {
  const frames = () => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
  await frames();
  const running = document.getAnimations().filter((a) => a.playState === 'running' && a.effect.getComputedTiming().endTime !== Infinity);
  await Promise.all(running.map((a) => a.finished.catch((e) => { if (e.name !== 'AbortError') throw e; })));
  await frames();
}`

func (p *Page) Settle() error {
	if _, err := p.Page.Evaluate(SettleScript); err != nil {
		return p.withUnserved(fmt.Errorf("browser: settle: %w", err))
	}
	return p.withUnserved(nil)
}

// Resize waits for width-driven transitions (such as field label max-width) to settle before returning.
func (p *Page) Resize(width int) error {
	if width <= 0 {
		return p.withUnserved(fmt.Errorf("browser: resize width %d must be positive", width))
	}
	if err := p.Page.SetViewportSize(width, p.height); err != nil {
		return p.withUnserved(fmt.Errorf("browser: resize %d: %w", width, err))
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
