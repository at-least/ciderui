package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
	"github.com/at-least/ciderui/internal/probecmd"
)

func TestModesAreChromiumAndFirefoxUnforcedAndForced(t *testing.T) {
	want := []mode{
		{name: "chromium", browser: "chromium", options: probe.Options{}},
		{name: "chromium-forced", browser: "chromium", options: probe.Options{ForcedColors: true}},
		{name: "chromium-forced-dark", browser: "chromium", options: probe.Options{ForcedColors: true, Dark: true}},
		{name: "firefox", browser: "firefox", options: probe.Options{}},
		{name: "firefox-forced", browser: "firefox", options: probe.Options{ForcedColors: true}},
	}
	if !slices.Equal(modes, want) {
		t.Errorf("modes = %+v, want %+v", modes, want)
	}
}

func TestBuildPagePutsTheUncheckedOptionThenTheCheckedOneInOneRow(t *testing.T) {
	got := string(buildPage("body{color:red}", "  <span>off</span>\n", "\t<span>on</span> "))
	want := "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><style>body{color:red}</style></head><body>" +
		"<div style=\"padding: 24px\">\n" +
		"<div id=\"opt\" style=\"display: flex; gap: 16px; width: 700px\"><span>off</span><span>on</span></div>\n" +
		"</div></body></html>\n"
	if got != want {
		t.Errorf("buildPage() =\n%q\nwant:\n%q", got, want)
	}
}

func TestPicturePixelIsTheColorAtAColumnAndRow(t *testing.T) {
	pic := picture{
		Width:  2,
		Height: 2,
		Data: []int{
			10, 20, 30, 255, 40, 50, 60, 255,
			70, 80, 90, 255, 100, 110, 120, 255,
		},
	}
	cases := []struct {
		x, y int
		want string
	}{
		{x: 0, y: 0, want: "rgb(10,20,30)"},
		{x: 1, y: 0, want: "rgb(40,50,60)"},
		{x: 0, y: 1, want: "rgb(70,80,90)"},
		{x: 1, y: 1, want: "rgb(100,110,120)"},
	}
	for _, tc := range cases {
		if got := pic.pixel(tc.x, tc.y); got != tc.want {
			t.Errorf("pixel(%d, %d) = %q, want %q", tc.x, tc.y, got, tc.want)
		}
	}
}

func TestParseForcedAndBrowserReadsTheMatchAndTheBrowser(t *testing.T) {
	forced, browser, err := parseForcedAndBrowser(ojson.Object{
		{Key: "forced", Value: ojson.Bool(true)},
		{Key: "browser", Value: ojson.String("Chrome/151.0")},
	})
	if err != nil {
		t.Fatalf("parseForcedAndBrowser(forced, Chrome/151.0): %v", err)
	}
	if !forced {
		t.Errorf("parseForcedAndBrowser(forced, Chrome/151.0) forced = %v, want true", forced)
	}
	if browser != "Chrome/151.0" {
		t.Errorf("parseForcedAndBrowser(forced, Chrome/151.0) browser = %q, want %q", browser, "Chrome/151.0")
	}
}

func TestParseForcedAndBrowserFailsNamingWhatThePageDidNotGive(t *testing.T) {
	cases := []struct {
		name string
		raw  ojson.Value
		want string
	}{
		{name: "non-object", raw: ojson.String("bad"), want: "the page gave ojson.String"},
		{name: "missing forced", raw: ojson.Object{{Key: "browser", Value: ojson.String("Firefox/153.0")}}, want: "no forced-colors match"},
		{name: "missing browser", raw: ojson.Object{{Key: "forced", Value: ojson.Bool(false)}}, want: "no browser in the user agent"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := parseForcedAndBrowser(tc.raw)
			if err == nil || err.Error() != tc.want {
				t.Errorf("parseForcedAndBrowser(%#v): error %v, want %s", tc.raw, err, tc.want)
			}
		})
	}
}

func TestMeasurementRecordHoldsTheDateTheMatchTheBrowserAndBothOptions(t *testing.T) {
	meas := measurement{
		forced:  true,
		browser: "Firefox/153.0",
		options: [2]string{"rgb(0,0,0)", "rgb(255,255,255)"},
	}
	got := meas.record(ojson.String("2026-10-22"))
	if len(got) != 4 {
		t.Fatalf("len(record) = %d, want 4", len(got))
	}
	wantKeys := []string{"date", "forced", "browser", "options"}
	gotKeys := []string{got[0].Key, got[1].Key, got[2].Key, got[3].Key}
	if !slices.Equal(gotKeys, wantKeys) {
		t.Errorf("keys = %v, want %v", gotKeys, wantKeys)
	}
	if got.Get("date") != ojson.String("2026-10-22") {
		t.Errorf("date = %#v, want %q", got.Get("date"), "2026-10-22")
	}
	if got.Get("forced") != ojson.Bool(true) {
		t.Errorf("forced = %#v, want true", got.Get("forced"))
	}
	if got.Get("browser") != ojson.String("Firefox/153.0") {
		t.Errorf("browser = %#v, want %q", got.Get("browser"), "Firefox/153.0")
	}
	opts, ok := got.Get("options").(ojson.Array)
	if !ok {
		t.Fatalf("options type = %T, want ojson.Array", got.Get("options"))
	}
	wantOpts := ojson.Array{ojson.String("rgb(0,0,0)"), ojson.String("rgb(255,255,255)")}
	if !slices.Equal(opts, wantOpts) {
		t.Errorf("options = %#v, want %#v", opts, wantOpts)
	}
}

func TestEvaluateClaimsHoldsTheMatchToTheModeAndTheOptionsToDiffer(t *testing.T) {
	cases := []struct {
		name       string
		wantForced bool
		meas       measurement
		want       []probecmd.Claim
	}{
		{
			name:       "unforced passing",
			wantForced: false,
			meas: measurement{
				forced:  false,
				browser: "Chrome/151.0",
				options: [2]string{"rgb(200,200,200)", "rgb(0,113,227)"},
			},
			want: []probecmd.Claim{
				{Text: "forced colors not matched (the control)", OK: true},
				{Text: "the checked option drawn unlike the unchecked one (the control)", OK: true},
			},
		},
		{
			name:       "forced failing both",
			wantForced: true,
			meas: measurement{
				forced:  false,
				browser: "Firefox/153.0",
				options: [2]string{"rgb(0,0,0)", "rgb(0,0,0)"},
			},
			want: []probecmd.Claim{
				{Text: "forced colors matched (the control)", OK: false},
				{Text: "the checked option drawn unlike the unchecked one (the control)", OK: false},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := evaluateClaims(tc.wantForced, tc.meas)
			if !slices.Equal(got, tc.want) {
				t.Errorf("evaluateClaims() = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestFormatReportMarksEachClaimUnderTheModeAndItsBrowser(t *testing.T) {
	gotText, gotPass := formatReport("chromium-forced", "Chrome/151.0", []probecmd.Claim{
		{Text: "forced colors matched (the control)", OK: true},
		{Text: "the checked option drawn unlike the unchecked one (the control)", OK: false},
	})
	wantText := "chromium-forced: Chrome/151.0\n" +
		"  ok   forced colors matched (the control)\n" +
		"  FAIL the checked option drawn unlike the unchecked one (the control)\n"
	if gotText != wantText {
		t.Errorf("report =\n%q\nwant:\n%q", gotText, wantText)
	}
	if gotPass {
		t.Errorf("pass = %v, want false", gotPass)
	}
}

func TestFormatReportPassesOnlyWhenEveryClaimHolds(t *testing.T) {
	cases := []struct {
		name string
		oks  []bool
		want bool
	}{
		{name: "one claim that holds", oks: []bool{true}, want: true},
		{name: "every claim holds", oks: []bool{true, true}, want: true},
		{name: "the first claim fails", oks: []bool{false, true}, want: false},
		{name: "the last claim fails", oks: []bool{true, false}, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			claims := make([]probecmd.Claim, 0, len(tc.oks))
			for _, ok := range tc.oks {
				claims = append(claims, probecmd.Claim{Text: "a claim", OK: ok})
			}
			if _, got := formatReport("chromium", "Chrome/151.0", claims); got != tc.want {
				t.Errorf("formatReport(claims %v) pass = %v, want %v", tc.oks, got, tc.want)
			}
		})
	}
}

type runAnswer struct {
	value ojson.Value
	err   error
}

// readPage answers Size and Run and records what each was called with; read
// reaches Playwright's own page only after both, which no test here goes past.
type readPage struct {
	probe.Page

	sizeErr error
	answers []runAnswer
	sizes   [][2]int
	ran     []string
}

func (p *readPage) Size(width, height int) error {
	p.sizes = append(p.sizes, [2]int{width, height})
	return p.sizeErr
}

func (p *readPage) Run(expr string) (ojson.Value, error) {
	p.ran = append(p.ran, expr)
	if len(p.ran) > len(p.answers) {
		return nil, nil
	}
	answer := p.answers[len(p.ran)-1]
	return answer.value, answer.err
}

func TestReadSizesThePageWaitsForItsFontsAndStopsAtTheFirstFailure(t *testing.T) {
	errSize := errors.New("no window")
	errFonts := errors.New("fonts never ready")
	errInfo := errors.New("page gone")
	cases := []struct {
		name     string
		sizeErr  error
		answers  []runAnswer
		want     error
		wantRuns int
	}{
		{name: "the page cannot be sized", sizeErr: errSize, answers: nil, want: errSize, wantRuns: 0},
		{name: "the fonts never load", sizeErr: nil, answers: []runAnswer{{value: nil, err: errFonts}}, want: errFonts, wantRuns: 1},
		{name: "the page gives no answer", sizeErr: nil, answers: []runAnswer{{value: nil, err: nil}, {value: nil, err: errInfo}}, want: errInfo, wantRuns: 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			page := &readPage{Page: nil, sizeErr: tc.sizeErr, answers: tc.answers, sizes: nil, ran: nil}
			got, err := read(page, nil)
			if !errors.Is(err, tc.want) {
				t.Errorf("read(page): error %v, want %v", err, tc.want)
			}
			if got != (measurement{forced: false, browser: "", options: [2]string{"", ""}}) {
				t.Errorf("read(page) = %+v, want no measurement", got)
			}
			if want := [][2]int{{1200, 900}}; !slices.Equal(page.sizes, want) {
				t.Errorf("read(page) sized the page %v, want %v", page.sizes, want)
			}
			if len(page.ran) != tc.wantRuns {
				t.Errorf("read(page) ran %d scripts %q, want %d", len(page.ran), page.ran, tc.wantRuns)
			}
			if len(page.ran) > 0 && page.ran[0] != "document.fonts.ready" {
				t.Errorf("read(page) ran %q first, want document.fonts.ready", page.ran[0])
			}
		})
	}
}

func TestReadFailsOnAnAnswerThatIsNoObject(t *testing.T) {
	page := &readPage{Page: nil, sizeErr: nil, answers: []runAnswer{{value: nil, err: nil}, {value: ojson.String("bad"), err: nil}}, sizes: nil, ran: nil}
	got, err := read(page, nil)
	if err == nil || err.Error() != "the page gave ojson.String" {
		t.Errorf("read(page answering a string): error %v, want the page gave ojson.String", err)
	}
	if got != (measurement{forced: false, browser: "", options: [2]string{"", ""}}) {
		t.Errorf("read(page answering a string) = %+v, want no measurement", got)
	}
}

func TestPageHandlerServesThePageBuiltAndRefusesNone(t *testing.T) {
	page := []byte("<!doctype html><p>built</p>")
	served := httptest.NewRecorder()
	pageHandler(page).ServeHTTP(served, httptest.NewRequest(http.MethodGet, "/", nil))
	if served.Code != http.StatusOK || served.Header().Get("content-type") != "text/html; charset=utf-8" || served.Body.String() != string(page) {
		t.Errorf("pageHandler(page) served %d %q %q, want 200 text/html; charset=utf-8 %q", served.Code, served.Header().Get("content-type"), served.Body.String(), page)
	}
	for _, none := range [][]byte{nil, {}} {
		served := httptest.NewRecorder()
		pageHandler(none).ServeHTTP(served, httptest.NewRequest(http.MethodGet, "/", nil))
		if served.Code != http.StatusInternalServerError {
			t.Errorf("pageHandler(%q) served %d %q, want 500", none, served.Code, served.Body.String())
		}
	}
}
