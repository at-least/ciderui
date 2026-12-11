package browser

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/at-least/ciderui/internal/records"
	"github.com/mxschmitt/playwright-go"
)

const (
	defaultWidth  = 1200
	DefaultHeight = 800
)

type Browser struct {
	browser playwright.Browser
}

func Launch(tb testing.TB, inImage bool) *Browser {
	tb.Helper()
	launched, err := launch(tb, inImage)
	if err != nil {
		tb.Fatalf("browser: %v", err)
	}
	return launched
}

// Launch's refusal outside the image as an error, which the package's test reads
func launch(tb testing.TB, inImage bool) (*Browser, error) {
	tb.Helper()
	if !inImage {
		return nil, errors.New("the browser runs only in test/Dockerfile's image: " + records.ImageTest + " <package>")
	}
	driver, err := playwright.Run(&playwright.RunOptions{SkipInstallBrowsers: true})
	if err != nil {
		return nil, fmt.Errorf("browser: playwright: %w", err)
	}
	// without it Chromium on Linux rounds each glyph's advance to a whole pixel
	launched, err := driver.Chromium.Launch(playwright.BrowserTypeLaunchOptions{Args: []string{"--font-render-hinting=none"}})
	if err != nil {
		return nil, errors.Join(fmt.Errorf("browser: launch chromium: %w", err), driver.Stop())
	}
	tb.Cleanup(func() {
		if err := launched.Close(); err != nil {
			tb.Errorf("browser: close: %v", err)
		}
		if err := driver.Stop(); err != nil {
			tb.Errorf("browser: stop: %v", err)
		}
	})
	return &Browser{browser: launched}, nil
}

type Options struct {
	Width, Height int
}

type Page struct {
	page     playwright.Page
	context  playwright.BrowserContext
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
	return playwright.BrowserNewContextOptions{Viewport: &playwright.Size{Width: options.Width, Height: options.Height}}, nil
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
	return &Page{page: page, context: context}, nil
}

func (p *Page) Close() error { return p.withUnserved(p.context.Close()) }

func (p *Page) Evaluate(script string, arg any) (any, error) {
	value, err := p.page.Evaluate(script, arg)
	return value, p.withUnserved(err)
}

func (p *Page) Go(url string) error {
	if _, err := p.page.Goto(url); err != nil {
		return p.withUnserved(fmt.Errorf("browser: go %s: %w", url, err))
	}
	return p.withUnserved(nil)
}

// CSS.supports(name, 'initial') holds every property and every custom property and refuses a misspelt one,
// measured in the image's Chromium and in Safari 27.2
const readValues = `([selector, props, pseudo]) => {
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

func (p *Page) Read(selector string, props []string) (map[string]string, error) {
	values, err := p.read(selector, props)
	if err = p.withUnserved(err); err != nil {
		return nil, err
	}
	return values, nil
}

func (p *Page) read(selector string, props []string) (map[string]string, error) {
	raw, err := p.page.Evaluate(readValues, []any{selector, props, nil})
	if err != nil {
		return nil, fmt.Errorf("browser: read %s: %w", selector, err)
	}
	return decodeReadValues(selector, raw)
}

func decodeReadValues(selector string, raw any) (map[string]string, error) {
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
