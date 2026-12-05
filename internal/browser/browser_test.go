package browser

import (
	"fmt"
	"maps"
	"slices"
	"testing"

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

// @external: the context's media as Playwright takes it: unset unless the page asks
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

// @external: errString is err's text, "" when there is none.
func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// @trap: a form not rewritten would load from about:blank, which fails silently: its text in a fallback face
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
		if got != tc.want || (err != nil) != tc.wantErr {
			t.Errorf("Decode(%s) = (%+v, %v), want (%+v, error %v)", tc.name, got, err, tc.want, tc.wantErr)
		}
	}
}

// @external: panicOf returns what fn panicked with, nil when it did not.
func panicOf(fn func()) (recovered any) {
	defer func() { recovered = recover() }()
	fn()
	return nil
}

// @external: failRecorder is a testing.TB that keeps what it is told, a Fatal stopping its caller as it would a test
type failRecorder struct {
	testing.TB
	failures []string
}

// @external: halted is what a Fatal panics with in the recorder, ending its caller as a Fatal ends a test.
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

// @invariant: a browser given back to the pool is taken again before one is launched
func TestPoolTakeTakesABrowserGivenBack(t *testing.T) {
	t.Parallel()
	pool := &Pool{limit: 1, free: make(chan *Browser, 1)}
	given := &Browser{}
	pool.Give(given)
	got, err := pool.Take()
	if err != nil || got != given {
		t.Errorf("Pool.Take() after Give = (%p, %v), want the browser given back (%p, nil)", got, err, given)
	}
}

// @invariant: outside the image no browser starts, and the refusal is the command to paste: with -count=1, as
// scripts/gate's and internal/harness's messages spell it, so no cached pass stands in for the run
func TestLaunchOutsideTheImageNamesTheCommandThatRunsOnce(t *testing.T) {
	t.Setenv("CIDERUI_CONTAINER", "")
	_, err := launch(t)
	want := "the browser runs only in test/Dockerfile's image: go run ./scripts/docker go test -count=1 -tags browser <package>"
	if got := errString(err); got != want {
		t.Errorf("launch outside the image = %q, want %q", got, want)
	}
}
