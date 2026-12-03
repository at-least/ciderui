package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
)

func TestModes(t *testing.T) {
	want := []mode{
		{name: "chromium", browser: "chromium", options: probe.Options{}},
		{name: "chromium-forced", browser: "chromium", options: probe.Options{ForcedColors: true}},
		{name: "chromium-forced-dark", browser: "chromium", options: probe.Options{ForcedColors: true, Dark: true}},
		{name: "firefox", browser: "firefox", options: probe.Options{FirefoxHeadless: true}},
		{name: "firefox-forced", browser: "firefox", options: probe.Options{FirefoxHeadless: true, ForcedColors: true}},
	}
	if !slices.Equal(modes, want) {
		t.Errorf("modes = %+v, want %+v", modes, want)
	}
}

func TestBuildPage(t *testing.T) {
	got := string(buildPage("body{color:red}", "  <span>off</span>\n", "\t<span>on</span> "))
	want := "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><style>body{color:red}</style></head><body>" +
		"<div style=\"padding: 24px\">\n" +
		"<div id=\"opt\" style=\"display: flex; gap: 16px; width: 700px\"><span>off</span><span>on</span></div>\n" +
		"</div></body></html>\n"
	if got != want {
		t.Errorf("buildPage() =\n%q\nwant:\n%q", got, want)
	}
}

func TestPicturePixel(t *testing.T) {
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

func TestParseForcedAndBrowser(t *testing.T) {
	forced, browser, err := parseForcedAndBrowser(ojson.Object{
		{Key: "forced", Value: ojson.Bool(true)},
		{Key: "browser", Value: ojson.String("Chrome/151.0")},
	})
	if err != nil {
		t.Fatalf("parsePageInfo() unexpected error: %v", err)
	}
	if !forced {
		t.Errorf("forced = %v, want true", forced)
	}
	if browser != "Chrome/151.0" {
		t.Errorf("browser = %q, want %q", browser, "Chrome/151.0")
	}

	errCases := []struct {
		name    string
		raw     ojson.Value
		wantSub string
	}{
		{name: "non-object", raw: ojson.String("bad"), wantSub: "the page gave ojson.String"},
		{name: "missing forced", raw: ojson.Object{{Key: "browser", Value: ojson.String("Firefox/153.0")}}, wantSub: "no forced-colors match"},
		{name: "missing browser", raw: ojson.Object{{Key: "forced", Value: ojson.Bool(false)}}, wantSub: "no browser in the user agent"},
	}
	for _, tc := range errCases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, parseErr := parseForcedAndBrowser(tc.raw)
			if parseErr == nil || !strings.Contains(parseErr.Error(), tc.wantSub) {
				t.Errorf("parsePageInfo(%#v) err = %v, want substring %q", tc.raw, parseErr, tc.wantSub)
			}
		})
	}
}

func TestMeasurementRecord(t *testing.T) {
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

func TestEvaluateClaims(t *testing.T) {
	cases := []struct {
		name       string
		wantForced bool
		meas       measurement
		want       []claim
	}{
		{
			name:       "unforced passing",
			wantForced: false,
			meas: measurement{
				forced:  false,
				browser: "Chrome/151.0",
				options: [2]string{"rgb(200,200,200)", "rgb(0,113,227)"},
			},
			want: []claim{
				{text: "forced colors not matched (the control)", ok: true},
				{text: "the checked option drawn unlike the unchecked one (the control)", ok: true},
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
			want: []claim{
				{text: "forced colors matched (the control)", ok: false},
				{text: "the checked option drawn unlike the unchecked one (the control)", ok: false},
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

func TestFormatReport(t *testing.T) {
	gotText, gotPass := formatReport("chromium-forced", "Chrome/151.0", []claim{
		{text: "forced colors matched (the control)", ok: true},
		{text: "the checked option drawn unlike the unchecked one (the control)", ok: false},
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

	_, allPass := formatReport("chromium", "Chrome/151.0", []claim{
		{text: "forced colors not matched (the control)", ok: true},
	})
	if !allPass {
		t.Errorf("pass = %v, want true", allPass)
	}
}
