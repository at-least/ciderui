package browser

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/at-least/ciderui/internal/records"
	"github.com/mxschmitt/playwright-go"
)

func TestValidateViewportRefusesASizeThatIsNotPositive(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		width   int
		height  int
		wantErr string
	}{
		{name: "1200 by 800", width: 1200, height: 800},
		{name: "zero width", width: 0, height: 800, wantErr: "browser: viewport 0x800 must be positive"},
		{name: "zero height", width: 1200, height: 0, wantErr: "browser: viewport 1200x0 must be positive"},
		{name: "negative width", width: -10, height: 800, wantErr: "browser: viewport -10x800 must be positive"},
		{name: "negative height", width: 1200, height: -10, wantErr: "browser: viewport 1200x-10 must be positive"},
	} {
		err := validateViewport(tc.width, tc.height)
		if got, want := errString(err), tc.wantErr; got != want {
			t.Errorf("validateViewport(%d, %d) = %q, want %q", tc.width, tc.height, got, want)
		}
	}
}

func TestBuildContextOptionsRefusesASizeThatIsNotPositive(t *testing.T) {
	t.Parallel()
	_, err := buildContextOptions(Options{Width: 390, Height: 0})
	want := "browser: viewport 390x0 must be positive"
	if got := errString(err); got != want {
		t.Errorf("buildContextOptions(390 by 0) = %q, want %q", got, want)
	}
}

// the context's media as Playwright takes it: unset unless the page asks
func TestBuildContextOptionsMapsEachFlagToItsMedia(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		options Options
		want    playwright.BrowserNewContextOptions
	}{
		{name: "no flag", options: Options{Width: 1200, Height: 800}},
		{name: "reduced motion", options: Options{Width: 390, Height: 844, ReducedMotion: true}, want: playwright.BrowserNewContextOptions{ReducedMotion: playwright.ReducedMotionReduce}},
		{name: "forced colors", options: Options{Width: 390, Height: 844, ForcedColors: true}, want: playwright.BrowserNewContextOptions{ForcedColors: playwright.ForcedColorsActive}},
		{name: "dark", options: Options{Width: 390, Height: 844, Dark: true}, want: playwright.BrowserNewContextOptions{ColorScheme: playwright.ColorSchemeDark}},
	} {
		got, err := buildContextOptions(tc.options)
		if err != nil {
			t.Fatalf("buildContextOptions(%+v): %v", tc.options, err)
		}
		if got.ReducedMotion != tc.want.ReducedMotion || got.ForcedColors != tc.want.ForcedColors || got.ColorScheme != tc.want.ColorScheme || got.Viewport == nil || got.Viewport.Width != tc.options.Width || got.Viewport.Height != tc.options.Height {
			t.Errorf("buildContextOptions(%s) = %+v, want its media as %+v and a viewport of %d by %d", tc.name, got, tc.want, tc.options.Width, tc.options.Height)
		}
	}
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// a form not rewritten would load from about:blank, which fails silently: its text in a fallback face
func TestRewriteFontURLsServesTheUnquotedFontsPath(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		css     string
		want    string
		wantErr string
	}{
		{
			name: "two unquoted fonts",
			css:  `@font-face{src:url(fonts/inter.woff2) format("woff2"),url(fonts/mono.woff2)}`,
			want: `@font-face{src:url(` + fontsOrigin + `inter.woff2) format("woff2"),url(` + fontsOrigin + `mono.woff2)}`,
		},
		{
			name: "no font",
			css:  `body{color:#000}`,
			want: `body{color:#000}`,
		},
		{
			name:    "a double-quoted font",
			css:     `@font-face{src:url("fonts/inter.woff2")}`,
			wantErr: "browser: the stylesheet names its fonts in a form not rewritten here",
		},
		{
			name:    "a single-quoted font",
			css:     `@font-face{src:url('fonts/inter.woff2')}`,
			wantErr: "browser: the stylesheet names its fonts in a form not rewritten here",
		},
		{
			name:    "a parent-relative font",
			css:     `@font-face{src:url(../../fonts/inter.woff2)}`,
			wantErr: "browser: the stylesheet names its fonts in a form not rewritten here",
		},
	} {
		got, err := rewriteFontURLs(tc.css)
		if errString(err) != tc.wantErr || (tc.wantErr == "" && got != tc.want) {
			t.Errorf("rewriteFontURLs(%s) = (%q, %q), want (%q, %q)", tc.name, got, errString(err), tc.want, tc.wantErr)
		}
	}
}

func TestSiteRouteTargetServesTheSiteAtItsOrigin(t *testing.T) {
	t.Parallel()
	const origin = "https://check.test/"
	for _, tc := range []struct {
		name     string
		rawURL   string
		wantPath string
		wantType string
		wantErr  string
	}{
		{name: "the root", rawURL: origin, wantPath: "index.html", wantType: "text/html"},
		{name: "a directory", rawURL: origin + "docs/", wantPath: "docs/index.html", wantType: "text/html"},
		{name: "a stylesheet with a query", rawURL: origin + "site.css?v=2", wantPath: "site.css", wantType: "text/css"},
		{name: "a font", rawURL: origin + "fonts/inter.woff2", wantPath: "fonts/inter.woff2", wantType: "font/woff2"},
		{name: "a png", rawURL: origin + "img/a.png", wantPath: "img/a.png", wantType: "image/png"},
		{name: "an svg", rawURL: origin + "img/a.svg", wantPath: "img/a.svg", wantType: "image/svg+xml"},
		{name: "another origin", rawURL: "https://other.test/index.html", wantErr: "browser: site https://other.test/index.html: outside origin " + origin},
		{name: "a script", rawURL: origin + "app.js", wantErr: "browser: site app.js: no content type for its extension"},
	} {
		gotPath, gotType, err := siteRouteTarget(origin, tc.rawURL)
		if gotPath != tc.wantPath || gotType != tc.wantType || errString(err) != tc.wantErr {
			t.Errorf("siteRouteTarget(%s) = (%q, %q, %q), want (%q, %q, %q)", tc.name, gotPath, gotType, errString(err), tc.wantPath, tc.wantType, tc.wantErr)
		}
	}
}

func TestDecodeReadValuesTakesAnObjectOfStrings(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		raw     any
		want    map[string]string
		wantErr string
	}{
		{name: "two strings", raw: map[string]any{"color": "rgb(0, 0, 0)", "font-size": "17px"}, want: map[string]string{"color": "rgb(0, 0, 0)", "font-size": "17px"}},
		{name: "a string", raw: "not-a-map", wantErr: "browser: read #hero gave not-a-map"},
		{name: "a number", raw: map[string]any{"width": 42}, wantErr: "browser: read #hero width gave 42"},
	} {
		got, err := DecodeReadValues("#hero", tc.raw)
		if !maps.Equal(got, tc.want) || errString(err) != tc.wantErr {
			t.Errorf("DecodeReadValues(%s) = (%v, %q), want (%v, %q)", tc.name, got, errString(err), tc.want, tc.wantErr)
		}
	}
}

// On names where a state is forced: with none to force it names nothing, and the read says so before it
// touches the page
func TestReadRefusesAnOnWithNoState(t *testing.T) {
	t.Parallel()
	const refused = "on needs a state (on is where the state is forced)"
	for _, tc := range []struct {
		name    string
		options ReadOptions
		target  string
		wantErr string
	}{
		{name: "neither", options: ReadOptions{}, target: ".cui-btn"},
		{name: "a state alone", options: ReadOptions{State: []string{"hover"}}, target: ".cui-btn"},
		{name: "a state on another element", options: ReadOptions{State: []string{"hover"}, On: ".cui-row"}, target: ".cui-row"},
		{name: "another element and no state", options: ReadOptions{On: ".cui-row"}, wantErr: refused},
	} {
		got, err := forcedOn(".cui-btn", tc.options)
		if got != tc.target || errString(err) != tc.wantErr || errors.Is(err, ErrOnNeedsState) != (tc.wantErr != "") {
			t.Errorf("forcedOn(.cui-btn, %s) = (%q, %q), want (%q, %q, which is ErrOnNeedsState)", tc.name, got, errString(err), tc.target, tc.wantErr)
		}
	}
	_, err := (&Page{}).read(".cui-btn", []string{"color"}, ReadOptions{On: ".cui-row"})
	if got, want := errString(err), "browser: read .cui-btn: "+refused; got != want || !errors.Is(err, ErrOnNeedsState) {
		t.Errorf("read(.cui-btn, color, On .cui-row) = %q, want %q wrapping ErrOnNeedsState", got, want)
	}
}

func TestDecodeReadsAnAnswerIntoTheGivenValue(t *testing.T) {
	t.Parallel()
	type sample struct {
		Sheets int `json:"sheets"`
		Scroll int `json:"scroll"`
	}
	for _, tc := range []struct {
		name    string
		value   any
		want    sample
		wantErr bool
	}{
		{name: "an object", value: map[string]any{"sheets": 2, "scroll": 390}, want: sample{Sheets: 2, Scroll: 390}},
		{name: "a function", value: func() {}, wantErr: true},
		{name: "a string for an int", value: map[string]any{"sheets": "two"}, wantErr: true},
	} {
		var got sample
		err := Decode(tc.value, &got)
		if got != tc.want || (err != nil) != tc.wantErr || (err != nil && !strings.HasPrefix(err.Error(), "browser: decode: ")) {
			t.Errorf("Decode(%s) = (%+v, %v), want (%+v, an error starting %q)", tc.name, got, err, tc.want, "browser: decode: ")
		}
	}
}

func panicOf(fn func()) (recovered any) {
	defer func() { recovered = recover() }()
	fn()
	return nil
}

// failRecorder is a testing.TB that keeps what it is told, a Fatal stopping its caller as it would a test
type failRecorder struct {
	testing.TB
	failures []string
}

// halted is what a Fatal panics with in the recorder, ending its caller as a Fatal ends a test.
var halted = new(int)

func (r *failRecorder) Helper() {}
func (r *failRecorder) Fatalf(format string, args ...any) {
	r.failures = append(r.failures, fmt.Sprintf(format, args...))
	panic(halted)
}

func TestNewPoolRefusesALimitThatIsNotPositive(t *testing.T) {
	t.Parallel()
	recorder := &failRecorder{}
	if got := panicOf(func() { NewPool(recorder, 0) }); got != any(halted) {
		t.Errorf("NewPool(limit 0) went on (panicked with %v), want it to stop the test", got)
	}
	want := []string{"browser: pool limit 0 must be positive"}
	if !slices.Equal(recorder.failures, want) {
		t.Errorf("NewPool(limit 0) told the test %q, want %q", recorder.failures, want)
	}
}

// Document is one page: the doctype, the document's language and charset, the stylesheet in its head and
// the markup in its body
func TestDocumentSetsAStylesheetAndAMarkupInOnePage(t *testing.T) {
	t.Parallel()
	want := `<!doctype html><html lang="en"><head><meta charset="utf-8"><style>p{color:red}</style></head><body><p>text</p></body></html>`
	if got := Document(`p{color:red}`, `<p>text</p>`); got != want {
		t.Errorf("Document(a stylesheet, a paragraph) = %q, want %q", got, want)
	}
}

// holdUntil is a pool use that holds its browser until hold is closed, then says it is done
func holdUntil(pool *Pool, hold chan struct{}, done chan<- error) {
	done <- pool.Use(func(*Browser) error {
		<-hold
		return nil
	})
}

// the pool lends as many browsers as its limit, no more: a taker beyond them waits for one given back
func TestPoolUseLendsUpToItsLimitBrowsersAndNoMore(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		launched := 0
		pool := newPool(2, func() (*Browser, error) {
			launched++
			return &Browser{}, nil
		})
		hold, done := make(chan struct{}), make(chan error, 3)
		go holdUntil(pool, hold, done)
		go holdUntil(pool, hold, done)
		synctest.Wait()
		if launched != 2 {
			t.Errorf("two uses of a pool of 2 launched %d browsers, want 2", launched)
		}
		go holdUntil(pool, hold, done)
		synctest.Wait()
		select {
		case err := <-done:
			t.Fatalf("a third use of a pool of 2 whose two browsers are held ended with %v, want it still waiting", err)
		default:
		}
		close(hold)
		for waiting := 3; waiting > 0; waiting-- {
			select {
			case err := <-done:
				if err != nil {
					t.Errorf("a use of a pool of 2 = %v, want nil", err)
				}
			case <-time.After(time.Minute):
				t.Fatalf("after every holder gave its browser back %d of 3 uses are still waiting, want none", waiting)
			}
		}
		if launched != 2 {
			t.Errorf("three uses of a pool of 2, two at a time, launched %d browsers, want 2", launched)
		}
	})
}

// every browser given back is kept for the next taker: two given back with nobody waiting leave two
// to lend, and a later use launches none
func TestPoolUseKeepsEveryBrowserGivenBackForTheNextTaker(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		launched := 0
		pool := newPool(2, func() (*Browser, error) {
			launched++
			return &Browser{}, nil
		})
		hold, done := make(chan struct{}), make(chan error, 2)
		go holdUntil(pool, hold, done)
		go holdUntil(pool, hold, done)
		synctest.Wait()
		close(hold)
		for given := 2; given > 0; given-- {
			select {
			case err := <-done:
				if err != nil {
					t.Errorf("a use of a pool of 2 = %v, want nil", err)
				}
			case <-time.After(time.Minute):
				t.Fatalf("after hold closed %d of 2 uses still hold their browser, want both given back with nobody waiting", given)
			}
		}
		for range 2 {
			if err := pool.Use(func(*Browser) error { return nil }); err != nil {
				t.Fatalf("a use after two browsers were given back = %v, want nil", err)
			}
		}
		if launched != 2 {
			t.Errorf("two uses after two browsers were given back launched %d in all, want the 2 already launched", launched)
		}
	})
}

// a browser given back goes to the taker waiting for it, which launches none: a select between an idle
// browser and a right to launch takes either
func TestPoolUseGivesABrowserReturnedToTheTakerWaitingForIt(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		launched := 0
		pool := newPool(1, func() (*Browser, error) {
			launched++
			return &Browser{}, nil
		})
		lent, hold, done := make(chan *Browser, 2), make(chan struct{}), make(chan error, 2)
		use := func() {
			done <- pool.Use(func(browser *Browser) error {
				lent <- browser
				<-hold
				return nil
			})
		}
		go use()
		first := <-lent
		go use()
		synctest.Wait()
		close(hold)
		synctest.Wait()
		select {
		case second := <-lent:
			if second != first {
				t.Errorf("the taker that waited was lent %p, want the browser given back %p", second, first)
			}
		default:
			t.Fatal("the taker that waited behind a use of a pool of 1 is still waiting after the browser was given back, want it lent that browser")
		}
		for waiting := 2; waiting > 0; waiting-- {
			select {
			case err := <-done:
				if err != nil {
					t.Errorf("a use of a pool of 1 = %v, want nil", err)
				}
			case <-time.After(time.Minute):
				t.Fatalf("%d of 2 uses of a pool of 1 are still waiting, want none", waiting)
			}
		}
		if launched != 1 {
			t.Errorf("two uses of a pool of 1, one behind the other, launched %d browsers, want 1", launched)
		}
	})
}

// a taker waiting behind a launch that fails is not left waiting for a browser nobody gives back: the
// right to launch comes back to it, and it returns its own launch's error
func TestPoolUseReturnsTheLaunchErrorToATakerWaitingBehindIt(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		noBrowser := errors.New("launch: no browser")
		release := make(chan struct{})
		pool := newPool(1, func() (*Browser, error) {
			<-release
			return nil, noBrowser
		})
		results := make(chan error, 2)
		for range 2 {
			go func() { results <- pool.Use(func(*Browser) error { return nil }) }()
		}
		synctest.Wait()
		close(release)
		for returned := range 2 {
			select {
			case err := <-results:
				if !errors.Is(err, noBrowser) {
					t.Errorf("Use on a pool of 1 whose launch fails = %v, want %v", err, noBrowser)
				}
			case <-time.After(time.Minute):
				t.Fatalf("Use on a pool of 1 whose launch fails: %d of 2 takers returned a minute after it failed, want both with %v", returned, noBrowser)
			}
		}
	})
}

// a browser given back is lent again while the pool could still launch another: a select between an
// idle browser and a right to launch takes either, so twenty-one uses of the one browser are not luck
func TestPoolUseLendsABrowserGivenBackBeforeItLaunchesAnother(t *testing.T) {
	t.Parallel()
	launched := 0
	pool := newPool(2, func() (*Browser, error) {
		launched++
		return &Browser{}, nil
	})
	for range 21 {
		if err := pool.Use(func(*Browser) error { return nil }); err != nil {
			t.Fatalf("Use on a pool of 2 whose launch succeeds = %v, want nil", err)
		}
	}
	if launched != 1 {
		t.Errorf("21 uses in turn of a pool of 2 launched %d browsers, want 1", launched)
	}
}

// a user that fails still gives its browser back: the next use of a pool of 1 gets it
func TestPoolUseReturnsItsUsersErrorAndTakesTheBrowserBack(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		pool := newPool(1, func() (*Browser, error) { return &Browser{}, nil })
		spoilt := errors.New("the page was spoilt")
		if err := pool.Use(func(*Browser) error { return spoilt }); !errors.Is(err, spoilt) {
			t.Errorf("Use(a user that fails) = %v, want %v", err, spoilt)
		}
		if err := pool.Use(func(*Browser) error { return nil }); err != nil {
			t.Errorf("Use after a user that failed = %v, want nil", err)
		}
	})
}

// why a request went unanswered comes back once, from the next call on its page and before that call's
// own error: the call after it returns its own alone, so one failure is one line of a test's output
func TestPageReturnsAnUnservedRequestOnceWithTheNextCallsOwnError(t *testing.T) {
	t.Parallel()
	page := &Page{}
	if err := page.withUnserved(nil); err != nil {
		t.Errorf("withUnserved(nil) on a page that served every request = %v, want nil", err)
	}
	page.noteUnserved(errors.New("browser: font inter.woff2: no such file"))
	page.noteUnserved(errors.New("browser: site app.js: no content type for its extension"))
	const refused = "browser: resize width 0 must be positive"
	if got, want := errString(page.Resize(0)), "browser: font inter.woff2: no such file\nbrowser: site app.js: no content type for its extension\n"+refused; got != want {
		t.Errorf("Resize(0) after two requests went unanswered = %q, want %q", got, want)
	}
	if got := errString(page.Resize(0)); got != refused {
		t.Errorf("Resize(0) again = %q, want %q alone", got, refused)
	}
	if err := page.withUnserved(nil); err != nil {
		t.Errorf("withUnserved(nil) after the unanswered requests were returned = %v, want nil", err)
	}
}

// outside the image no browser starts, and the refusal is the command to paste: with -count=1, as
// scripts/gate's and internal/harness's messages spell it, so no cached pass stands in for the run
func TestLaunchOutsideTheImageNamesTheCommandThatRunsOnce(t *testing.T) {
	t.Setenv("CIDERUI_CONTAINER", "")
	_, err := launch(t, "fonts")
	want := "the browser runs only in test/Dockerfile's image: " + records.ImageTest + " <package>"
	if got := errString(err); got != want {
		t.Errorf("launch outside the image = %q, want %q", got, want)
	}
}
