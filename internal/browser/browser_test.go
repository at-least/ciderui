package browser

import (
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/records"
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

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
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
		got, err := decodeReadValues("#hero", tc.raw)
		if !maps.Equal(got, tc.want) || errString(err) != tc.wantErr {
			t.Errorf("decodeReadValues(%s) = (%v, %q), want (%v, %q)", tc.name, got, errString(err), tc.want, tc.wantErr)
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
		if got != tc.want || (err != nil) != tc.wantErr || (err != nil && !strings.HasPrefix(err.Error(), "browser: decode: ")) {
			t.Errorf("Decode(%s) = (%+v, %v), want (%+v, an error starting %q)", tc.name, got, err, tc.want, "browser: decode: ")
		}
	}
}

func TestPageReturnsAnUnservedRequestOnceWithTheNextCallsOwnError(t *testing.T) {
	t.Parallel()
	page := &Page{}
	if err := page.withUnserved(nil); err != nil {
		t.Errorf("withUnserved(nil) on a page that served every request = %v, want nil", err)
	}
	page.noteUnserved(errors.New("browser: font inter.woff2: no such file"))
	page.noteUnserved(errors.New("browser: site app.js: no content type for its extension"))
	own := errors.New("browser: read p: no element")
	if got, want := errString(page.withUnserved(own)), "browser: font inter.woff2: no such file\nbrowser: site app.js: no content type for its extension\n"+own.Error(); got != want {
		t.Errorf("the next call's error after two requests went unanswered = %q, want %q", got, want)
	}
	if got := errString(page.withUnserved(own)); got != own.Error() {
		t.Errorf("the call after = %q, want %q alone", got, own.Error())
	}
	if err := page.withUnserved(nil); err != nil {
		t.Errorf("withUnserved(nil) after the unanswered requests were returned = %v, want nil", err)
	}
}

func TestLaunchOutsideTheImageNamesTheCommandThatRunsOnce(t *testing.T) {
	_, err := launch(t, false)
	want := "the browser runs only in test/Dockerfile's image: " + records.ImageTest + " <package>"
	if got := errString(err); got != want {
		t.Errorf("launch outside the image = %q, want %q", got, want)
	}
}
