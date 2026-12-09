package probe

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/mxschmitt/playwright-go"
)

func TestSafariKeyActions(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want []map[string]any
	}{
		{
			name: "single ascii char",
			key:  "a",
			want: []map[string]any{
				{"type": "keyDown", "value": "a"},
				{"type": "keyUp", "value": "a"},
			},
		},
		{
			name: "single multibyte rune",
			key:  "é",
			want: []map[string]any{
				{"type": "keyDown", "value": "é"},
				{"type": "keyUp", "value": "é"},
			},
		},
		{
			name: "named key",
			key:  "Enter",
			want: []map[string]any{
				{"type": "keyDown", "value": ""},
				{"type": "keyUp", "value": ""},
			},
		},
		{
			name: "chord releases in reverse order",
			key:  "Alt+Tab",
			want: []map[string]any{
				{"type": "keyDown", "value": ""},
				{"type": "keyDown", "value": ""},
				{"type": "keyUp", "value": ""},
				{"type": "keyUp", "value": ""},
			},
		},
		{
			name: "chord with character",
			key:  "ControlOrMeta+a",
			want: []map[string]any{
				{"type": "keyDown", "value": ""},
				{"type": "keyDown", "value": "a"},
				{"type": "keyUp", "value": "a"},
				{"type": "keyUp", "value": ""},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := safariKeyActions(tc.key)
			if err != nil {
				t.Fatalf("safariKeyActions(%q) error = %v, want nil", tc.key, err)
			}
			if !sameActions(got, tc.want) {
				t.Errorf("safariKeyActions(%q) = %v, want %v", tc.key, got, tc.want)
			}
		})
	}
}

func TestSafariKeyActionsRefuseAKeyWithNoCodePoint(t *testing.T) {
	for _, key := range []string{"F13", "Alt+Unknown", ""} {
		if got, err := safariKeyActions(key); err == nil {
			t.Errorf("safariKeyActions(%q) = %v, want an error", key, got)
		}
	}
}

func TestSafariKeysAreWebDriverCodePoints(t *testing.T) {
	want := map[string]string{
		"Tab": "", "Enter": "", "Escape": "", "Alt": "",
		"Shift": "", "Meta": "", "ControlOrMeta": "",
	}
	if !maps.Equal(keys, want) {
		t.Errorf("keys = %q, want %q", keys, want)
	}
}

func TestSafariMoveActions(t *testing.T) {
	tests := []struct {
		name     string
		from     [2]float64
		to       [2]float64
		duration time.Duration
		want     []map[string]any
	}{
		{
			name:     "zero duration produces single jump",
			from:     [2]float64{10, 20},
			to:       [2]float64{100, 200},
			duration: 0,
			want: []map[string]any{
				{"type": "pointerMove", "duration": float64(0), "origin": "viewport", "x": float64(100), "y": float64(200)},
			},
		},
		{
			name:     "multi-step interpolation and rounding",
			from:     [2]float64{0, 0},
			to:       [2]float64{10, 5},
			duration: 32 * time.Millisecond,
			want: []map[string]any{
				{"type": "pointerMove", "duration": float64(16), "origin": "viewport", "x": float64(5), "y": float64(3)},
				{"type": "pointerMove", "duration": float64(16), "origin": "viewport", "x": float64(10), "y": float64(5)},
			},
		},
		{
			name:     "three steps at 48ms",
			from:     [2]float64{30, 60},
			to:       [2]float64{0, 0},
			duration: 48 * time.Millisecond,
			want: []map[string]any{
				{"type": "pointerMove", "duration": float64(16), "origin": "viewport", "x": float64(20), "y": float64(40)},
				{"type": "pointerMove", "duration": float64(16), "origin": "viewport", "x": float64(10), "y": float64(20)},
				{"type": "pointerMove", "duration": float64(16), "origin": "viewport", "x": float64(0), "y": float64(0)},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := safariMoveActions(tc.from, tc.to, tc.duration)
			if !sameActions(got, tc.want) {
				t.Errorf("safariMoveActions(%v, %v, %v) = %v, want %v", tc.from, tc.to, tc.duration, got, tc.want)
			}
		})
	}
}

func TestMoveSteps(t *testing.T) {
	cases := []struct {
		duration time.Duration
		want     int
	}{
		{duration: 0, want: 1},
		{duration: 7 * time.Millisecond, want: 1},
		{duration: 16 * time.Millisecond, want: 1},
		{duration: 24 * time.Millisecond, want: 2},
		{duration: 40 * time.Millisecond, want: 3},
		{duration: 100 * time.Millisecond, want: 6},
	}
	for _, tc := range cases {
		if got := moveSteps(tc.duration); got != tc.want {
			t.Errorf("moveSteps(%v) = %d, want %d", tc.duration, got, tc.want)
		}
	}
}

func TestDecodedGivesTheKeysInThePagesOrder(t *testing.T) {
	if got, err := decoded(nil); err != nil || got != nil {
		t.Errorf("decoded(nil) = (%v, %v), want (nil, nil)", got, err)
	}
	got, err := decoded(`{"b":1,"a":"ok"}`)
	if err != nil {
		t.Fatalf("decoded({\"b\":1,\"a\":\"ok\"}) error = %v, want nil", err)
	}
	obj, ok := got.(ojson.Object)
	if !ok {
		t.Fatalf("decoded({\"b\":1,\"a\":\"ok\"}) = %T, want ojson.Object: %v", got, got)
	}
	if got, want := memberKeys(obj), []string{"b", "a"}; !slices.Equal(got, want) {
		t.Errorf("decoded({\"b\":1,\"a\":\"ok\"}) keys = %v, want %v: %v", got, want, obj)
	}
}

func TestDecodedRefusesWhatIsNotJSONText(t *testing.T) {
	cases := []struct {
		name string
		raw  any
	}{
		{name: "a number", raw: 42},
		{name: "an unterminated object", raw: "{"},
	}
	for _, tc := range cases {
		if got, err := decoded(tc.raw); err == nil {
			t.Errorf("decoded(%v) = %v, want an error", tc.raw, got)
		}
	}
}

func TestWait(t *testing.T) {
	cases := []struct {
		ms   int
		want string
	}{
		{ms: 0, want: "new Promise(r => setTimeout(() => r(true), 0))"},
		{ms: 500, want: "new Promise(r => setTimeout(() => r(true), 500))"},
	}
	for _, tc := range cases {
		if got := Wait(tc.ms); got != tc.want {
			t.Errorf("Wait(%d) = %q, want %q", tc.ms, got, tc.want)
		}
	}
}

func TestBrowserRefusedWhenNoBrowserIsNamed(t *testing.T) {
	got, err := Browser("")
	if want := "BROWSER=safari|ios|chrome|chromium|firefox names the browser"; !errors.Is(err, ErrNoBrowser) || err.Error() != want || got != "" {
		t.Errorf("Browser(\"\") = (%q, %v), want (\"\", %q)", got, err, want)
	}
}

func TestBrowserGivesTheBrowserNamed(t *testing.T) {
	if got, err := Browser("chromium"); err != nil || got != "chromium" {
		t.Errorf("Browser(chromium) = (%q, %v), want (\"chromium\", nil)", got, err)
	}
}

func TestBrowserRefusesANameOpenHasNoBrowserFor(t *testing.T) {
	got, err := Browser("netscape")
	if want := "no browser netscape: safari, ios, chrome, chromium or firefox"; err == nil || err.Error() != want || errors.Is(err, ErrNoBrowser) || got != "" {
		t.Errorf("Browser(netscape) = (%q, %v), want (\"\", %q), no ErrNoBrowser", got, err, want)
	}
}

func TestBrowserRefusesANameOutsideTheCommandsOwnListingThem(t *testing.T) {
	cases := []struct {
		name  string
		takes []string
		want  string
	}{
		{name: "safari", takes: []string{"chromium"}, want: "no browser safari: chromium"},
		{name: "safari", takes: []string{"chromium", "ios"}, want: "no browser safari: chromium or ios"},
		{name: "safari", takes: []string{"chromium", "firefox", "ios"}, want: "no browser safari: chromium, firefox or ios"},
		{name: "netscape", takes: []string{"chromium", "chrome", "firefox", "ios"}, want: "no browser netscape: chromium, chrome, firefox or ios"},
	}
	for _, tc := range cases {
		got, err := Browser(tc.name, tc.takes...)
		if err == nil || err.Error() != tc.want || errors.Is(err, ErrNoBrowser) || got != "" {
			t.Errorf("Browser(%q, %q) = (%q, %v), want (\"\", %q)", tc.name, tc.takes, got, err, tc.want)
		}
	}
}

func TestBrowserGivesANameAmongTheCommandsOwn(t *testing.T) {
	if got, err := Browser("ios", "chromium", "ios"); err != nil || got != "ios" {
		t.Errorf("Browser(ios, chromium, ios) = (%q, %v), want (\"ios\", nil)", got, err)
	}
}

func TestBrowserWithNoneNamedListsTheCommandsOwn(t *testing.T) {
	cases := []struct {
		takes []string
		want  string
	}{
		{takes: []string{"chromium"}, want: "BROWSER=chromium names the browser"},
		{takes: []string{"chromium", "ios"}, want: "BROWSER=chromium|ios names the browser"},
		{takes: []string{"chromium", "firefox", "ios"}, want: "BROWSER=chromium|firefox|ios names the browser"},
	}
	for _, tc := range cases {
		got, err := Browser("", tc.takes...)
		if err == nil || err.Error() != tc.want || !errors.Is(err, ErrNoBrowser) || got != "" {
			t.Errorf("Browser(\"\", %q) = (%q, %v), want (\"\", %q), ErrNoBrowser", tc.takes, got, err, tc.want)
		}
	}
}

func TestLaunchRefusesABrowserPlaywrightHasNot(t *testing.T) {
	for _, name := range []string{"safari", "ios", "netscape"} {
		if _, err := Launch(name, false); err == nil || err.Error() != "probe: launch "+name+": no Playwright browser" {
			t.Errorf("Launch(%s) error = %v, want no Playwright browser", name, err)
		}
	}
}

func TestDriveOf(t *testing.T) {
	for _, tc := range []struct {
		browser string
		want    Drive
	}{{"ios", Simulator}, {"safari", Safari}, {"chrome", Playwright}, {"chromium", Playwright}, {"firefox", Playwright}} {
		if got := DriveOf(tc.browser); got != tc.want {
			t.Errorf("DriveOf(%q) = %d, want %d", tc.browser, got, tc.want)
		}
	}
}

type pageCalls struct {
	calls []string
}

func (p *pageCalls) Label() string { return "a page" }
func (p *pageCalls) Run(expr string) (ojson.Value, error) {
	p.calls = append(p.calls, "run "+expr)
	return nil, nil
}

func (p *pageCalls) Click(selector string) error {
	p.calls = append(p.calls, "click "+selector)
	return nil
}
func (p *pageCalls) Dblclick(selector string) error { return nil }
func (p *pageCalls) Press(key string) error         { p.calls = append(p.calls, "press "+key); return nil }
func (p *pageCalls) Type(text string) error         { return nil }
func (p *pageCalls) Move(x, y float64, duration time.Duration) error {
	return nil
}
func (p *pageCalls) Go(url string) error          { return nil }
func (p *pageCalls) Size(width, height int) error { return nil }
func (p *pageCalls) Shot() (string, error)        { return "", nil }
func (p *pageCalls) Close() error                 { return nil }
func (p *pageCalls) Playwright() playwright.Page  { return nil }

func TestDriveClick(t *testing.T) {
	for _, tc := range []struct {
		drive Drive
		named string
		want  []string
	}{
		{Playwright, "Playwright", []string{"click #button"}},
		{Safari, "Safari", []string{"run Promise.resolve((document.querySelector(\"#button\").focus(), true))", "press Enter"}},
		{Simulator, "Simulator", []string{"run Promise.resolve((document.querySelector(\"#button\").click(), true))"}},
	} {
		t.Run(tc.named, func(t *testing.T) {
			page := &pageCalls{}
			if err := tc.drive.Click(page, "#button"); err != nil {
				t.Errorf("Click(%s, #button) error = %v, want nil", tc.named, err)
			}
			if !slices.Equal(page.calls, tc.want) {
				t.Errorf("Click(%s, #button) made the page take %q, want %q", tc.named, page.calls, tc.want)
			}
		})
	}
}

func TestReportsKeepEveryReportInItsOrder(t *testing.T) {
	reports := &Reports{}
	if got := reports.Take(); string(ojson.MarshalCompact(got)) != "[]" {
		t.Errorf("Take() on reports holding none = %s, want []", ojson.MarshalCompact(got))
	}
	const steps = 5
	for i := range steps + 1 {
		reports.Add(ojson.Float(float64(i)))
	}
	want := ojson.Array{ojson.Float(0), ojson.Float(1), ojson.Float(2), ojson.Float(3), ojson.Float(4), ojson.Float(5)}
	if got := reports.Take(); !slices.Equal(got, want) {
		t.Errorf("Take() on reports holding one more than %d = %s, want %s", steps, ojson.MarshalCompact(got), ojson.MarshalCompact(want))
	}
	if got := reports.Take(); string(ojson.MarshalCompact(got)) != "[]" {
		t.Errorf("Take() on reports already taken from = %s, want []", ojson.MarshalCompact(got))
	}
}

func TestReportsNext(t *testing.T) {
	reports := &Reports{}
	began := time.Now()
	if got, ok := reports.Next(30 * time.Millisecond); ok || got != nil {
		t.Errorf("Next(30ms) on reports holding none = (%v, %v), want (nil, false)", got, ok)
	}
	if waited := time.Since(began); waited < 30*time.Millisecond {
		t.Errorf("Next(30ms) on reports holding none gave up after %s, want no sooner than 30ms", waited)
	}
	reports.Add(ojson.String("first"))
	reports.Add(ojson.String("second"))
	if got, ok := reports.Next(0); !ok || got != ojson.String("first") {
		t.Errorf("Next(0) on reports holding two = (%v, %v), want (%q, true)", got, ok, "first")
	}
	if got, ok := reports.Next(0); !ok || got != ojson.String("second") {
		t.Errorf("Next(0) again = (%v, %v), want (%q, true)", got, ok, "second")
	}
	go reports.Add(ojson.String("while it waits"))
	if got, ok := reports.Next(5 * time.Second); !ok || got != ojson.String("while it waits") {
		t.Errorf("Next(5s) on reports given one while waiting = (%v, %v), want (%q, true)", got, ok, "while it waits")
	}
	if got := reports.Take(); string(ojson.MarshalCompact(got)) != "[]" {
		t.Errorf("Take() after each report was taken = %s, want []", ojson.MarshalCompact(got))
	}
}

func TestReportsNextIsWokenByTheReportItWaitsFor(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		reports := &Reports{}
		taken := make(chan ojson.Value, 1)
		go func() {
			value, _ := reports.Next(time.Hour)
			taken <- value
		}()
		synctest.Wait()
		reports.Add(ojson.String("posted"))
		synctest.Wait()
		select {
		case value := <-taken:
			if value != ojson.String("posted") {
				t.Errorf("Next(an hour) given a report = %v, want %v", value, ojson.String("posted"))
			}
		default:
			t.Fatal("Next(an hour) is still waiting the moment after a report came, want it woken at once")
		}
	})
}

func TestReportsKeepTheJSONAPagePostsAndRefuseWhatIsNot(t *testing.T) {
	reports := &Reports{}
	for _, tc := range []struct {
		body string
		want int
	}{{`{"b":1,"a":2}`, http.StatusNoContent}, {`{"b":`, http.StatusBadRequest}} {
		answer := httptest.NewRecorder()
		reports.ServeHTTP(answer, httptest.NewRequest(http.MethodPost, "/report", strings.NewReader(tc.body)))
		if answer.Code != tc.want {
			t.Errorf("POST %s answered %d, want %d", tc.body, answer.Code, tc.want)
		}
	}
	if got := string(ojson.MarshalCompact(reports.Take())); got != `[{"b":1,"a":2}]` {
		t.Errorf("Take() after a report and a body that is no JSON = %s, want the report alone in its keys' order", got)
	}
}

func TestLockSafariRefusedWhileHeldNamingTheHolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "safari.lock")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
	owner := "pid 42 /src/ciderui/reference/scheme"
	if err := os.WriteFile(filepath.Join(dir, "owner"), []byte(owner+"\n"), 0o644); err != nil {
		t.Fatalf("write %s/owner: %v", dir, err)
	}
	_, err := lockSafari(dir, "pid 43 /src/ciderui/reference/console")
	if err == nil || !strings.Contains(err.Error(), owner+")") {
		t.Errorf("lockSafari(%s) under a held lock error = %v, want one naming %q", dir, err, owner)
	}
}

func TestLockSafariRefusalNamesTheHolderAndItsRemoval(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "safari.lock")
	unlock, err := lockSafari(dir, "pid 42 /src/ciderui/reference/scheme")
	if err != nil {
		t.Fatalf("lockSafari(%s) error = %v, want nil", dir, err)
	}
	t.Cleanup(func() {
		if unlockErr := unlock(); unlockErr != nil {
			t.Errorf("unlock() error = %v, want nil", unlockErr)
		}
	})
	_, second := lockSafari(dir, "pid 43 /src/ciderui/reference/console")
	if second == nil || !strings.Contains(second.Error(), "pid 42 /src/ciderui/reference/scheme") || !strings.Contains(second.Error(), "rm -r "+dir) {
		t.Errorf("a second lockSafari(%s) error = %v, want one naming the holder and rm -r %s", dir, second, dir)
	}
}

func TestUnlockRemovesTheLock(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "safari.lock")
	unlock, err := lockSafari(dir, "pid 42")
	if err != nil {
		t.Fatalf("lockSafari(%s) error = %v, want nil", dir, err)
	}
	if err = unlock(); err != nil {
		t.Fatalf("unlock() error = %v, want nil", err)
	}
	if _, statErr := os.Stat(dir); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("after unlock %s is still there (Stat error = %v)", dir, statErr)
	}
	if _, err = lockSafari(dir, "pid 43"); err != nil {
		t.Errorf("lockSafari(%s) after its unlock error = %v, want nil: the lock is free", dir, err)
	}
}

func TestLockSafariRefusedUnderAMissingDirectory(t *testing.T) {
	if _, err := lockSafari(filepath.Join(t.TempDir(), "under", "it"), "x"); err == nil {
		t.Errorf("lockSafari under a missing directory error = nil, want an error")
	}
}

func TestViaSafariDriverRefusedWhileLocked(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "safari.lock")
	unlock, err := lockSafari(dir, "pid 42 /src/ciderui/reference/scheme")
	if err != nil {
		t.Fatalf("lockSafari(%s) error = %v, want nil", dir, err)
	}
	t.Cleanup(func() {
		if unlockErr := unlock(); unlockErr != nil {
			t.Errorf("unlock() error = %v, want nil", unlockErr)
		}
	})
	_, err = viaSafariDriver(safariTarget{}, dir, "http://127.0.0.1:1/", FreshSafari)
	if err == nil || !strings.HasPrefix(err.Error(), "probe: ") || !strings.Contains(err.Error(), "pid 42 /src/ciderui/reference/scheme") || !strings.Contains(err.Error(), "rm -r "+dir) {
		t.Errorf("viaSafariDriver under a held lock error = %v, want probe's error naming the holder and rm -r %s", err, dir)
	}
}

func TestOpenRefusesABrowserItHasNoneFor(t *testing.T) {
	if _, err := Open("unknown", "http://127.0.0.1:1/", nil); err == nil || err.Error() != "no browser unknown: safari, ios, chrome, chromium or firefox" {
		t.Errorf("Open(unknown) error = %v, want the browsers Open has", err)
	}
}

func TestPlanSafari(t *testing.T) {
	cases := []struct {
		name      string
		simulator bool
		session   SafariSession
		want      safariPlan
	}{
		{name: "fresh", session: FreshSafari, want: safariPlan{quitFirst: true, retry: false}},
		{name: "reuse", session: ReuseSafari, want: safariPlan{quitFirst: false, retry: true}},
		{name: "simulator", simulator: true, want: safariPlan{quitFirst: false, retry: false}},
		{name: "simulator stated fresh", simulator: true, session: FreshSafari, want: safariPlan{quitFirst: false, retry: false}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := planSafari(tc.simulator, tc.session); got != tc.want {
				t.Errorf("planSafari(simulator=%v, session=%v) = %+v, want %+v", tc.simulator, tc.session, got, tc.want)
			}
		})
	}
}

func TestSafariCapabilities(t *testing.T) {
	cases := []struct {
		name   string
		target safariTarget
		want   map[string]any
	}{
		{name: "safari", target: safariTargetOf(Safari), want: map[string]any{"browserName": "safari"}},
		{name: "ios", target: safariTargetOf(Simulator), want: map[string]any{
			"browserName": "safari", "platformName": "iOS", "safari:useSimulator": true, "safari:deviceType": "iPhone", "safari:platformVersion": "27.2",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.target.capabilities(); !maps.Equal(got, tc.want) {
				t.Errorf("%+v.capabilities() = %v, want %v", tc.target, got, tc.want)
			}
		})
	}
}

func TestEvaluated(t *testing.T) {
	value, err := ojson.Parse([]byte(`{"a":[1,"x"],"b":null}`))
	if err != nil {
		t.Fatalf("ojson.Parse error = %v, want nil", err)
	}
	got, err := evaluated(value)
	if err != nil {
		t.Fatalf("evaluated(object) error = %v, want nil", err)
	}
	back, err := json.Marshal(got)
	if err != nil || string(back) != `{"a":[1,"x"],"b":null}` {
		t.Errorf("evaluated(object) = %s (%T), want the same JSON back (%v)", back, got, err)
	}
	if got, err = evaluated(ojson.Number("1")); err != nil || got != float64(1) {
		t.Errorf("evaluated(Number) = (%#v, %v), want (1, nil)", got, err)
	}
	if got, err = evaluated(nil); err != nil || got != nil {
		t.Errorf("evaluated(nil) = (%#v, %v), want (nil, nil)", got, err)
	}
	if got, err = evaluated(ojson.String("12")); err != nil || got != "12" {
		t.Errorf("evaluated(String) = (%#v, %v), want (\"12\", nil)", got, err)
	}
}

// the rows ask refused, which Open asks before it starts any browser, so a check that stops refusing launches none
func TestRefused(t *testing.T) {
	cases := []struct {
		name    string
		browser string
		options *Options
		want    string
	}{
		{name: "safari with page options", browser: "safari", options: &Options{Page: &playwright.BrowserNewPageOptions{}}, want: "no Playwright options in safari"},
		{name: "ios with page options", browser: "ios", options: &Options{Page: &playwright.BrowserNewPageOptions{}}, want: "no Playwright options in ios"},
		{name: "safari with ForcedColors", browser: "safari", options: &Options{ForcedColors: true}, want: "no Playwright options in safari"},
		{name: "ios with ForcedColors", browser: "ios", options: &Options{ForcedColors: true}, want: "no Playwright options in ios"},
		{name: "safari with Dark", browser: "safari", options: &Options{Dark: true}, want: "no Playwright options in safari"},
		{name: "safari with ReuseSafari", browser: "safari", options: &Options{Safari: ReuseSafari}, want: ""},
		{name: "safari with FreshSafari", browser: "safari", options: &Options{Safari: FreshSafari}, want: ""},
		{name: "safari with no options", browser: "safari", options: nil, want: "safari takes Options.Safari: FreshSafari or ReuseSafari"},
		{name: "safari with no Safari choice", browser: "safari", options: &Options{}, want: "safari takes Options.Safari: FreshSafari or ReuseSafari"},
		{name: "ios with ReuseSafari", browser: "ios", options: &Options{Safari: ReuseSafari}, want: "ReuseSafari applies only to safari, not ios"},
		{name: "firefox with ReuseSafari", browser: "firefox", options: &Options{Safari: ReuseSafari}, want: "ReuseSafari applies only to safari, not firefox"},
		{name: "ios with FreshSafari", browser: "ios", options: &Options{Safari: FreshSafari}, want: ""},
		{name: "firefox with FreshSafari", browser: "firefox", options: &Options{Safari: FreshSafari}, want: ""},
		{name: "chromium with everything Playwright's", browser: "chromium", options: &Options{Page: &playwright.BrowserNewPageOptions{}, ForcedColors: true, Dark: true}, want: ""},
		{name: "ios with no options", browser: "ios", options: nil, want: ""},
		{name: "chromium with no options", browser: "chromium", options: nil, want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := refused(tc.browser, tc.options)
			if got, want := errText(err), tc.want; got != want {
				t.Errorf("%s: error = %q, want %q", tc.name, got, want)
			}
		})
	}
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func mustPlan(t *testing.T, name string, options *Options) playwrightPlan {
	t.Helper()
	plan, err := planPlaywright(name, options)
	if err != nil {
		t.Fatalf("planPlaywright(%s): %v", name, err)
	}
	return plan
}

// each name's drive, and the engine and channel Launch and Open start for it
func TestBrowsersTable(t *testing.T) {
	for _, tc := range []struct {
		name            string
		drive           Drive
		engine, channel string
	}{
		{"chrome", Playwright, "chromium", "chrome"},
		{"chromium", Playwright, "chromium", ""},
		{"firefox", Playwright, "firefox", ""},
		{"safari", Safari, "", ""},
		{"ios", Simulator, "", ""},
	} {
		known, ok := browserNamed(tc.name)
		if want := (playwrightTarget{engine: tc.engine, channel: tc.channel}); !ok || known.drive != tc.drive || known.target != want {
			t.Errorf("browsers[%s] = (%+v, %v), want drive %d and %+v", tc.name, known, ok, tc.drive, want)
		}
	}
	if len(browsers) != 5 {
		t.Errorf("browsers holds %d names, want the five above", len(browsers))
	}
}

func TestPlanPlaywright(t *testing.T) {
	t.Run("chromium default", func(t *testing.T) {
		plan := mustPlan(t, "chromium", nil)
		if wantArgs := []string{"--font-render-hinting=none"}; !slices.Equal(plan.launch.Args, wantArgs) {
			t.Errorf("planPlaywright(chromium, nil).launch.Args = %v, want %v", plan.launch.Args, wantArgs)
		}
		if plan.page.Viewport == nil || *plan.page.Viewport != (playwright.Size{Width: 1440, Height: 900}) {
			t.Errorf("planPlaywright(chromium, nil).page.Viewport = %v, want 1440x900", plan.page.Viewport)
		}
		if plan.page.ForcedColors != nil {
			t.Errorf("planPlaywright(chromium, nil).page.ForcedColors = %v, want nil", plan.page.ForcedColors)
		}
		if plan.page.ColorScheme != nil {
			t.Errorf("planPlaywright(chromium, nil).page.ColorScheme = %v, want nil", plan.page.ColorScheme)
		}
	})

	t.Run("chromium forced dark", func(t *testing.T) {
		plan := mustPlan(t, "chromium", &Options{ForcedColors: true, Dark: true})
		if plan.page.ForcedColors == nil || *plan.page.ForcedColors != *playwright.ForcedColorsActive {
			t.Errorf("planPlaywright(chromium, forced dark).page.ForcedColors = %v, want %q", plan.page.ForcedColors, *playwright.ForcedColorsActive)
		}
		if plan.page.ColorScheme == nil || *plan.page.ColorScheme != *playwright.ColorSchemeDark {
			t.Errorf("planPlaywright(chromium, forced dark).page.ColorScheme = %v, want %q", plan.page.ColorScheme, *playwright.ColorSchemeDark)
		}
	})

	t.Run("chrome channel with forced colors", func(t *testing.T) {
		plan := mustPlan(t, "chrome", &Options{ForcedColors: true})
		if plan.launch.Channel == nil || *plan.launch.Channel != "chrome" {
			t.Errorf("planPlaywright(chrome).launch.Channel = %v, want %q", plan.launch.Channel, "chrome")
		}
		if plan.page.ForcedColors == nil || *plan.page.ForcedColors != *playwright.ForcedColorsActive {
			t.Errorf("planPlaywright(chrome, forced).page.ForcedColors = %v, want %q", plan.page.ForcedColors, *playwright.ForcedColorsActive)
		}
	})

	t.Run("firefox default is headless", func(t *testing.T) {
		plan := mustPlan(t, "firefox", nil)
		if plan.launch.Headless != nil {
			t.Errorf("planPlaywright(firefox, nil).launch.Headless = %v, want nil, Playwright's default", plan.launch.Headless)
		}
		if plan.launch.FirefoxUserPrefs != nil {
			t.Errorf("planPlaywright(firefox, nil).launch.FirefoxUserPrefs = %v, want nil", plan.launch.FirefoxUserPrefs)
		}
	})

	t.Run("firefox forced colors", func(t *testing.T) {
		plan := mustPlan(t, "firefox", &Options{ForcedColors: true})
		wantPrefs := map[string]any{"browser.display.document_color_use": 2}
		if !maps.Equal(plan.launch.FirefoxUserPrefs, wantPrefs) {
			t.Errorf("planPlaywright(firefox, forced).launch.FirefoxUserPrefs = %v, want %v", plan.launch.FirefoxUserPrefs, wantPrefs)
		}
		if plan.page.ForcedColors != nil {
			t.Errorf("planPlaywright(firefox, forced).page.ForcedColors = %v, want nil", plan.page.ForcedColors)
		}
	})

	t.Run("caller page options preserved without mutation", func(t *testing.T) {
		callerPage := &playwright.BrowserNewPageOptions{
			Viewport: &playwright.Size{Width: 390, Height: 844},
			HasTouch: playwright.Bool(true),
		}
		plan := mustPlan(t, "chromium", &Options{Page: callerPage, ForcedColors: true})
		if *plan.page.Viewport != (playwright.Size{Width: 390, Height: 844}) {
			t.Errorf("planPlaywright(custom viewport).page.Viewport = %v, want 390x844", plan.page.Viewport)
		}
		if plan.page.HasTouch == nil || !*plan.page.HasTouch {
			t.Errorf("planPlaywright(HasTouch).page.HasTouch = %v, want true", plan.page.HasTouch)
		}
		if callerPage.ForcedColors != nil {
			t.Errorf("callerPage.ForcedColors mutated to %v, want nil", callerPage.ForcedColors)
		}
	})
}

func TestServe(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"index.html": "<h1>hi</h1>",
		"style.css":  "body{}",
		"app.js":     "console.log(1)",
		"font.woff2": "font",
		"a.png":      "png",
		"a.svg":      "<svg/>",
		"feed.xml":   "<rss/>",
		"notes.txt":  "text",
		"data.json":  "{}",
		"data.bin":   "raw",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	server, origin, err := Serve(dir)
	if err != nil {
		t.Fatalf("Serve(%q) error = %v", dir, err)
	}
	defer server.Close()

	if !strings.HasPrefix(origin, "http://127.0.0.1:") || origin == "http://127.0.0.1:0" {
		t.Fatalf("Serve origin = %q, want http://127.0.0.1:<a port it took>", origin)
	}

	cases := []struct {
		path        string
		wantStatus  int
		wantType    string
		wantContent string
	}{
		{path: "/", wantStatus: http.StatusOK, wantType: "text/html; charset=utf-8", wantContent: "<h1>hi</h1>"},
		{path: "/style.css", wantStatus: http.StatusOK, wantType: "text/css", wantContent: "body{}"},
		{path: "/app.js", wantStatus: http.StatusOK, wantType: "text/javascript", wantContent: "console.log(1)"},
		{path: "/font.woff2", wantStatus: http.StatusOK, wantType: "font/woff2", wantContent: "font"},
		{path: "/a.png", wantStatus: http.StatusOK, wantType: "image/png", wantContent: "png"},
		{path: "/a.svg", wantStatus: http.StatusOK, wantType: "image/svg+xml", wantContent: "<svg/>"},
		{path: "/feed.xml", wantStatus: http.StatusOK, wantType: "application/xml", wantContent: "<rss/>"},
		{path: "/notes.txt", wantStatus: http.StatusOK, wantType: "text/plain", wantContent: "text"},
		{path: "/data.json", wantStatus: http.StatusOK, wantType: "application/json", wantContent: "{}"},
		{path: "/data.bin", wantStatus: http.StatusOK, wantType: "application/octet-stream", wantContent: "raw"},
		{path: "/missing.html", wantStatus: http.StatusNotFound},
	}

	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			res, err := http.Get(origin + tc.path)
			if err != nil {
				t.Fatalf("GET %s error = %v", tc.path, err)
			}
			body, err := io.ReadAll(res.Body)
			res.Body.Close()
			if err != nil {
				t.Fatalf("read %s error = %v", tc.path, err)
			}
			if res.StatusCode != tc.wantStatus {
				t.Errorf("GET %s status = %d, want %d", tc.path, res.StatusCode, tc.wantStatus)
			}
			if tc.wantType != "" {
				if gotType := res.Header.Get("content-type"); gotType != tc.wantType {
					t.Errorf("GET %s content-type = %q, want %q", tc.path, gotType, tc.wantType)
				}
				if string(body) != tc.wantContent {
					t.Errorf("GET %s body = %q, want %q", tc.path, string(body), tc.wantContent)
				}
			}
		})
	}
}

func TestServeHandlerAnswersWithTheHandler(t *testing.T) {
	asked := make(chan string, 8)
	server, origin, err := ServeHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked <- r.Method + " " + r.URL.RequestURI()
		w.Header().Set("content-type", "text/html; charset=utf-8")
		w.Write([]byte("<h1>in memory</h1>"))
	}))
	if err != nil {
		t.Fatalf("ServeHandler(a handler) error = %v", err)
	}
	defer server.Close()

	if !strings.HasPrefix(origin, "http://127.0.0.1:") || origin == "http://127.0.0.1:0" {
		t.Fatalf("ServeHandler origin = %q, want http://127.0.0.1:<a port it took>", origin)
	}
	res, err := http.Post(origin+"/?plain", "text/plain", strings.NewReader("a report"))
	if err != nil {
		t.Fatalf("POST %s/?plain error = %v", origin, err)
	}
	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		t.Fatalf("read the answer error = %v", err)
	}
	if res.StatusCode != http.StatusOK || res.Header.Get("content-type") != "text/html; charset=utf-8" || string(body) != "<h1>in memory</h1>" {
		t.Errorf("POST %s/?plain = %d %q %q, want 200, text/html; charset=utf-8 and %q", origin, res.StatusCode, res.Header.Get("content-type"), body, "<h1>in memory</h1>")
	}
	select {
	case got := <-asked:
		if want := "POST /?plain"; got != want {
			t.Errorf("the handler was asked %q, want %q", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Errorf("the handler was asked nothing, want %q", "POST /?plain")
	}

	if err := server.Close(); err != nil {
		t.Errorf("ServeHandler's server Close() error = %v, want nil", err)
	}
	if _, err := http.Get(origin + "/"); err == nil {
		t.Errorf("GET %s/ after Close answered, want the connection refused", origin)
	}
}

func TestDateIsJavaScriptsISOString(t *testing.T) {
	got := string(Date())
	if !regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$`).MatchString(got) {
		t.Fatalf("Date() = %q, want 2026-12-05T09:10:11.123Z's shape", got)
	}
	instant, err := time.Parse(time.RFC3339, got)
	if err != nil {
		t.Fatalf("Date() = %q is no instant: %v", got, err)
	}
	if apart := time.Since(instant); apart < 0 || apart > time.Minute {
		t.Errorf("Date() = %q, %s before now, want now in UTC to the minute", got, apart)
	}
}

func TestScriptCallsTheMethodOnTheElementSelected(t *testing.T) {
	for _, tc := range []struct {
		selector, call, want string
	}{
		{selector: "a[href]", call: "focus", want: `Promise.resolve((document.querySelector("a[href]").focus(), true))`},
		{selector: `input[name="q"]`, call: "scrollIntoView", want: `Promise.resolve((document.querySelector("input[name=\"q\"]").scrollIntoView(), true))`},
	} {
		page := &pageDouble{err: errors.New("the page is gone")}
		err := Script(page, tc.selector, tc.call)
		if got := page.expr; got != tc.want {
			t.Errorf("Script(%q, %q) ran %q, want %q", tc.selector, tc.call, got, tc.want)
		}
		if err == nil || err.Error() != "the page is gone" {
			t.Errorf("Script(%q, %q) error = %v, want the page's", tc.selector, tc.call, err)
		}
	}
}

func TestEvaluateCallsTheScriptWithItsArgumentAndGivesTheResultAsAny(t *testing.T) {
	answer, err := ojson.Parse([]byte(`{"a":[1,"x"]}`))
	if err != nil {
		t.Fatalf("ojson.Parse error = %v, want nil", err)
	}
	page := &pageDouble{answer: answer}
	got, err := Evaluate(page, "(x) => x + 1", 2)
	if err != nil {
		t.Fatalf("Evaluate((x) => x + 1, 2) error = %v, want nil", err)
	}
	if gotJSON, err := json.Marshal(got); err != nil || string(gotJSON) != `{"a":[1,"x"]}` {
		t.Errorf("Evaluate((x) => x + 1, 2) = %s (%v), want the object {\"a\":[1,\"x\"]}", gotJSON, err)
	}
	if want := `Promise.resolve().then(() => ((x) => x + 1)(...[2]))`; page.expr != want {
		t.Errorf("Evaluate((x) => x + 1, 2) ran %q, want %q", page.expr, want)
	}
}

func TestEvaluateFailsAnArgumentJSONCannotWrite(t *testing.T) {
	page := &pageDouble{}
	_, err := Evaluate(page, "(x) => x", func() {})
	if err == nil || !strings.HasPrefix(err.Error(), "probe: evaluate: ") || page.expr != "" {
		t.Errorf("Evaluate((x) => x, a function) = %v after asking the page %q, want probe's error and nothing asked", err, page.expr)
	}
}

func TestEvaluateFailsWithThePagesError(t *testing.T) {
	_, err := Evaluate(&pageDouble{err: errors.New("the page is gone")}, "(x) => x", 1)
	if err == nil || err.Error() != "probe: evaluate: the page is gone" {
		t.Errorf("Evaluate on a failing page error = %v, want probe: evaluate: the page is gone", err)
	}
}

func TestPlaywrightRunAsksThePageForTheExpressionsJSONText(t *testing.T) {
	double := &playwrightPageDouble{raw: `{"b":1,"a":2}`}
	got, err := (&playwrightPage{page: double}).Run("({b: 1, a: 2})")
	if err != nil {
		t.Fatalf("Run error = %v, want nil", err)
	}
	obj, ok := got.(ojson.Object)
	if !ok {
		t.Fatalf("Run = %T (%v), want ojson.Object", got, got)
	}
	if gotKeys, want := memberKeys(obj), []string{"b", "a"}; !slices.Equal(gotKeys, want) {
		t.Errorf("Run keys = %v, want %v", gotKeys, want)
	}
	if want := "(async () => { const v = await (({b: 1, a: 2})); return v === undefined ? undefined : JSON.stringify(v); })()"; double.expr != want {
		t.Errorf("Run asked the page %q, want %q", double.expr, want)
	}
}

func TestPlaywrightRunRefusesWhatIsNotJSONText(t *testing.T) {
	_, err := (&playwrightPage{page: &playwrightPageDouble{raw: 42}}).Run("1 + 1")
	if err == nil || err.Error() != "probe: the page gave int, no JSON text" {
		t.Errorf("Run with a number for an answer error = %v, want the page's type named", err)
	}
}

func TestPlaywrightRunFailsWithThePagesError(t *testing.T) {
	_, err := (&playwrightPage{page: &playwrightPageDouble{err: errors.New("Execution context was destroyed")}}).Run("1 + 1")
	if err == nil || err.Error() != "probe: run: Execution context was destroyed" {
		t.Errorf("Run on a failing page error = %v, want probe: run: Execution context was destroyed", err)
	}
}

func TestSafariWdGivesTheAnswersValue(t *testing.T) {
	page, driver := newDriverDouble(t, answer{body: `{"value":"ok"}`})
	got, err := page.wd("POST", "/session/sid/url", map[string]any{"url": "http://127.0.0.1:1/", "wait": true})
	if err != nil || string(got) != `"ok"` {
		t.Errorf("wd(POST /session/sid/url) = (%s, %v), want (`\"ok\"`, nil)", got, err)
	}
	want := []request{{method: "POST", path: "/session/sid/url", body: `{"url":"http://127.0.0.1:1/","wait":true}`}}
	if !sameRequests(driver.requests, want) {
		t.Errorf("wd's requests = %+v, want %+v", driver.requests, want)
	}
}

func TestSafariWdRefusesAStatusOutsideThe2xx(t *testing.T) {
	page, _ := newDriverDouble(t, answer{status: 404, body: `{"value":{"error":"invalid session id"}}`})
	_, err := page.wd("GET", "/session/sid/screenshot", nil)
	if err == nil || err.Error() != "GET /session/sid/screenshot: 404 {\"error\":\"invalid session id\"}" {
		t.Errorf("wd on a 404 error = %v, want the request, status and value named", err)
	}
}

func TestSafariWdFailsWithARequestThatIsNotAnswered(t *testing.T) {
	page, _ := newDriverDouble(t, answer{body: `not json`})
	if _, err := page.wd("POST", "/session/sid/url", nil); err == nil || !strings.HasPrefix(err.Error(), "POST /session/sid/url: ") {
		t.Errorf("wd on an answer that is not JSON error = %v, want one naming the request", err)
	}
	page, driver := newDriverDouble(t)
	driver.server.Close()
	if _, err := page.wd("POST", "/session/sid/url", nil); err == nil || !strings.HasPrefix(err.Error(), "POST /session/sid/url: ") {
		t.Errorf("wd with no driver error = %v, want one naming the request", err)
	}
}

func TestSafariRunPostsTheExpressionAsAnAsyncScript(t *testing.T) {
	page, driver := newDriverDouble(t, answer{body: `{"value":{"ok":true,"undef":false,"r":"{\"b\":1,\"a\":2}"}}`})
	got, err := page.Run("(async () => ({b: 1, a: 2}))()")
	if err != nil {
		t.Fatalf("Run error = %v, want nil", err)
	}
	obj, ok := got.(ojson.Object)
	if !ok {
		t.Fatalf("Run = %T (%v), want ojson.Object", got, got)
	}
	if got, want := memberKeys(obj), []string{"b", "a"}; !slices.Equal(got, want) {
		t.Errorf("Run keys = %v, want %v", got, want)
	}
	if len(driver.requests) != 1 || driver.requests[0].method != "POST" || driver.requests[0].path != "/session/sid/execute/async" {
		t.Fatalf("Run's requests = %+v, want one POST to /session/sid/execute/async", driver.requests)
	}
	var sent struct {
		Script string `json:"script"`
		Args   []any  `json:"args"`
	}
	if err := json.Unmarshal([]byte(driver.requests[0].body), &sent); err != nil {
		t.Fatalf("Run's request body %s is not JSON: %v", driver.requests[0].body, err)
	}
	if !strings.Contains(sent.Script, "(async () => ({b: 1, a: 2}))()") || !strings.HasPrefix(sent.Script, "const done = arguments[arguments.length - 1];") || !strings.Contains(sent.Script, ".then(r => done(") || !strings.Contains(sent.Script, "e: "+safariError+" }") {
		t.Errorf("Run sent the script %q, want the expression wrapped in a promise reporting to done", sent.Script)
	}
	if len(sent.Args) != 0 {
		t.Errorf("Run sent args %v, want none", sent.Args)
	}
}

func TestSafariReply(t *testing.T) {
	for _, tc := range []struct {
		name, raw, want, err string
	}{
		{name: "a value, its keys in the page's order", raw: `{"ok":true,"undef":false,"r":"{\"b\":1,\"a\":2}"}`, want: `{"b":1,"a":2}`},
		{name: "null", raw: `{"ok":true,"undef":false,"r":"null"}`, want: `null`},
		{name: "undefined", raw: `{"ok":true,"undef":true,"r":""}`, want: ""},
		{name: "a rejected script", raw: `{"ok":false,"e":"TypeError: x is not a function"}`, err: "TypeError: x is not a function"},
		{name: "a reply that is no object", raw: `"done"`, err: "json: cannot unmarshal string into Go value of type struct"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := safariReply(json.RawMessage(tc.raw))
			// an error is named by its start: json's names the whole struct after it
			if got := errText(err); !strings.HasPrefix(got, tc.err) || (got == "") != (tc.err == "") {
				t.Fatalf("safariReply(%s) error = %v, want one starting %q", tc.raw, err, tc.err)
			}
			if err != nil {
				return
			}
			if tc.want == "" {
				if got != nil {
					t.Errorf("safariReply(%s) = %v, want nil", tc.raw, got)
				}
				return
			}
			if got == nil || string(ojson.MarshalCompact(got)) != tc.want {
				t.Errorf("safariReply(%s) = %v, want %s", tc.raw, got, tc.want)
			}
		})
	}
}

func TestSafariClickFindsTheElementThenClicksIt(t *testing.T) {
	page, driver := newDriverDouble(t, answer{body: `{"value":{"element-6066-11e4-a52e-4f735466cecf":"E1"}}`}, answer{body: `{"value":{}}`})
	if err := page.Click("button.buy"); err != nil {
		t.Fatalf("Click(button.buy) error = %v, want nil", err)
	}
	want := []request{
		{method: "POST", path: "/session/sid/element", body: `{"using":"css selector","value":"button.buy"}`},
		{method: "POST", path: "/session/sid/element/E1/click", body: `{}`},
	}
	if !sameRequests(driver.requests, want) {
		t.Errorf("Click(button.buy) sent %+v, want %+v", driver.requests, want)
	}
}

func TestSafariClickRefusesASelectorNoElementMatches(t *testing.T) {
	page, driver := newDriverDouble(t, answer{body: `{"value":{}}`})
	err := page.Click("button.missing")
	if err == nil || err.Error() != "no element for button.missing" {
		t.Errorf("Click(button.missing) error = %v, want no element for button.missing", err)
	}
	if len(driver.requests) != 1 {
		t.Errorf("Click(button.missing) sent %+v, want the lookup alone", driver.requests)
	}
}

func TestSafariDblclickPressesTwiceAtTheElementsMiddle(t *testing.T) {
	page, driver := newDriverDouble(t, answer{body: `{"value":[51,101]}`}, answer{body: `{"value":{}}`})
	if err := page.Dblclick("button.buy"); err != nil {
		t.Fatalf("Dblclick(button.buy) error = %v, want nil", err)
	}
	if len(driver.requests) != 2 || driver.requests[0].path != "/session/sid/execute/sync" || !strings.Contains(driver.requests[0].body, `"args":["button.buy"]`) {
		t.Fatalf("Dblclick(button.buy) sent %+v, want the element's middle asked with the selector", driver.requests)
	}
	want := `{"actions":[{"type":"pointer","id":"mouse","parameters":{"pointerType":"mouse"},"actions":[` +
		`{"type":"pointerMove","duration":0,"origin":"viewport","x":51,"y":101},` +
		`{"type":"pointerDown","button":0},{"type":"pointerUp","button":0},{"type":"pointerDown","button":0},{"type":"pointerUp","button":0}]}]}`
	if !sameJSON(driver.requests[1].body, want) {
		t.Errorf("Dblclick(button.buy) sent %s to /actions, want a mouse's %s", driver.requests[1].body, want)
	}
	if page.pointer != [2]float64{51, 101} {
		t.Errorf("after Dblclick the pointer is at %v, want [51 101]", page.pointer)
	}
}

func TestSafariPressSendsTheKeysActions(t *testing.T) {
	page, driver := newDriverDouble(t, answer{body: `{"value":{}}`})
	if err := page.Press("Alt+Tab"); err != nil {
		t.Fatalf("Press(Alt+Tab) error = %v, want nil", err)
	}
	want := `{"actions":[{"type":"key","id":"keyboard","actions":[{"type":"keyDown","value":""},{"type":"keyDown","value":""},{"type":"keyUp","value":""},{"type":"keyUp","value":""}]}]}`
	if len(driver.requests) != 1 || driver.requests[0].path != "/session/sid/actions" || !sameJSON(driver.requests[0].body, want) {
		t.Errorf("Press(Alt+Tab) sent %+v, want POST /session/sid/actions with body %s", driver.requests, want)
	}
}

func TestSafariPressRefusesAKeyWithNoCodePoint(t *testing.T) {
	page, driver := newDriverDouble(t)
	if err := page.Press("F13"); err == nil || err.Error() != "no WebDriver key for F13" {
		t.Errorf("Press(F13) error = %v, want no WebDriver key for F13", err)
	}
	if len(driver.requests) != 0 {
		t.Errorf("Press(F13) sent %+v, want nothing", driver.requests)
	}
}

func TestSafariTypePressesEachCharacter(t *testing.T) {
	page, driver := newDriverDouble(t, answer{body: `{"value":{}}`})
	if err := page.Type("aé"); err != nil {
		t.Fatalf("Type(aé) error = %v, want nil", err)
	}
	want := `{"actions":[{"type":"key","id":"keyboard","actions":[{"type":"keyDown","value":"a"},{"type":"keyUp","value":"a"},{"type":"keyDown","value":"é"},{"type":"keyUp","value":"é"}]}]}`
	if len(driver.requests) != 1 || !sameJSON(driver.requests[0].body, want) {
		t.Errorf("Type(aé) sent %+v, want body %s", driver.requests, want)
	}
}

func TestSafariMoveIsRefusedOnTheSimulator(t *testing.T) {
	page, driver := newDriverDouble(t)
	page.simulator = true
	if err := page.Move(10, 20, 0); err == nil || err.Error() != "the simulator has no pointer to move" {
		t.Errorf("Move on the simulator error = %v, want the simulator has no pointer to move", err)
	}
	if len(driver.requests) != 0 {
		t.Errorf("Move on the simulator sent %+v, want nothing", driver.requests)
	}
}

func TestSafariMoveStepsFromWhereThePointerIs(t *testing.T) {
	page, driver := newDriverDouble(t, answer{body: `{"value":{}}`})
	page.pointer = [2]float64{10, 20}
	if err := page.Move(110, 220, 32*time.Millisecond); err != nil {
		t.Fatalf("Move(110, 220, 32ms) error = %v, want nil", err)
	}
	want := `{"actions":[{"type":"pointer","id":"mouse","parameters":{"pointerType":"mouse"},"actions":[{"type":"pointerMove","duration":16,"origin":"viewport","x":60,"y":120},{"type":"pointerMove","duration":16,"origin":"viewport","x":110,"y":220}]}]}`
	if len(driver.requests) != 1 || !sameJSON(driver.requests[0].body, want) {
		t.Errorf("Move(110, 220, 32ms) from (10, 20) sent %+v, want body %s", driver.requests, want)
	}
	if page.pointer != [2]float64{110, 220} {
		t.Errorf("after Move the pointer is at %v, want [110 220]", page.pointer)
	}
}

func TestSafariPageMethodsUseTheirWebDriverEndpoints(t *testing.T) {
	cases := []struct {
		name   string
		call   func(*safariPage) error
		answer answer
		want   request
	}{
		{name: "Go", call: func(p *safariPage) error { return p.Go("http://127.0.0.1:1/") }, answer: answer{body: `{"value":{}}`}, want: request{"POST", "/session/sid/url", `{"url":"http://127.0.0.1:1/"}`}},
		{name: "Size", call: func(p *safariPage) error { return p.Size(390, 844) }, answer: answer{body: `{"value":{}}`}, want: request{"POST", "/session/sid/window/rect", `{"height":844,"width":390}`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			page, driver := newDriverDouble(t, tc.answer)
			if err := tc.call(page); err != nil {
				t.Fatalf("%s error = %v, want nil", tc.name, err)
			}
			if !slices.Equal(driver.requests, []request{tc.want}) {
				t.Errorf("%s sent %+v, want %+v", tc.name, driver.requests, tc.want)
			}
		})
	}
}

func TestSafariShotGivesThePicturesBase64(t *testing.T) {
	page, driver := newDriverDouble(t, answer{body: `{"value":"aGVsbG8="}`})
	got, err := page.Shot()
	if err != nil || got != "aGVsbG8=" {
		t.Errorf("Shot() = (%q, %v), want (aGVsbG8=, nil)", got, err)
	}
	if want := []request{{"GET", "/session/sid/screenshot", ""}}; !sameRequests(driver.requests, want) {
		t.Errorf("Shot sent %+v, want %+v", driver.requests, want)
	}
}

func TestSafariOpenTakesTheSessionItsTimeoutsAndTheURL(t *testing.T) {
	page, driver := newDriverDouble(t,
		answer{body: `{"value":{"sessionId":"SID-7","capabilities":{"browserVersion":"26.0","platformName":"macOS","safari:platformVersion":"26.0.1"}}}`},
		answer{body: `{"value":{}}`},
		answer{body: `{"value":{}}`},
	)
	if err := page.open(map[string]any{"browserName": "safari"}, "http://127.0.0.1:1/"); err != nil {
		t.Fatalf("open(safari, http://127.0.0.1:1/) error = %v, want nil", err)
	}
	if page.id != "SID-7" {
		t.Errorf("after open the session id = %q, want SID-7", page.id)
	}
	if want := "safari 26.0 on macOS 26.0.1"; page.Label() != want {
		t.Errorf("after open Label() = %q, want %q", page.Label(), want)
	}
	want := []request{
		{"GET", "/status", ""},
		{"POST", "/session", `{"capabilities":{"alwaysMatch":{"browserName":"safari"}}}`},
		{"POST", "/session/SID-7/timeouts", `{"pageLoad":180000,"script":120000}`},
		{"POST", "/session/SID-7/url", `{"url":"http://127.0.0.1:1/"}`},
	}
	if !sameRequests(driver.requests, want) {
		t.Errorf("open sent %+v, want %+v", driver.requests, want)
	}
}

func TestSafariOpenFailsWithAnAnswerThatIsNoSession(t *testing.T) {
	page, _ := newDriverDouble(t, answer{body: `{"value":"not an object"}`})
	if err := page.open(map[string]any{"browserName": "safari"}, "http://127.0.0.1:1/"); err == nil {
		t.Errorf("open with a string for a session error = nil, want an error")
	}
}

// the test binary run as a process that only waits, so a driver or its caffeinate is started and ended without an
// outside program
func TestWaitingProcess(t *testing.T) {
	if os.Getenv("CIDERUI_WAITING_PROCESS") == "" {
		return
	}
	time.Sleep(time.Minute)
}

func waitingProcess() *exec.Cmd {
	cmd := exec.Command(os.Args[0], "-test.run=^TestWaitingProcess$")
	cmd.Env = append(os.Environ(), "CIDERUI_WAITING_PROCESS=1")
	return cmd
}

func processEnded(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return true
	}
	return errors.Is(process.Signal(syscall.Signal(0)), os.ErrProcessDone)
}

func TestStartDriverEndsTheDriverWhenAwakeFails(t *testing.T) {
	driver := waitingProcess()
	given, err := startDriver(driver, func(int) *exec.Cmd {
		return exec.Command("/nonexistent/caffeinate")
	})
	if err == nil || !strings.Contains(err.Error(), "probe: caffeinate: ") {
		t.Errorf("startDriver with an awake that cannot start error = %v, want probe: caffeinate: …", err)
	}
	if given != nil {
		t.Errorf("startDriver with an awake that cannot start gave a driver %s, want none", given.Path)
	}
	if driver.Process == nil {
		t.Fatal("the driver never started, so nothing shows it was ended")
	}
	if !processEnded(driver.Process.Pid) {
		t.Errorf("the driver started beside a caffeinate that failed (pid %d) is still running, want it ended", driver.Process.Pid)
	}
}

func TestStartDriverGivesTheDriverItStartedAndWakesWithItsPid(t *testing.T) {
	var awake *exec.Cmd
	var awakeFor int
	driver, err := startDriver(waitingProcess(), func(pid int) *exec.Cmd {
		awakeFor = pid
		awake = waitingProcess()
		return awake
	})
	if err != nil {
		t.Fatalf("startDriver error = %v, want nil", err)
	}
	if driver == nil || driver.Process == nil || awake == nil || awake.Process == nil {
		t.Fatalf("startDriver gave driver %v and started awake %v, want both running", driver, awake)
	}
	if awakeFor != driver.Process.Pid {
		t.Errorf("awake was built for pid %d, want the driver's %d", awakeFor, driver.Process.Pid)
	}
	if err := kill(driver); err != nil {
		t.Errorf("kill(the driver startDriver gave) error = %v, want nil", err)
	}
	if err := kill(awake); err != nil {
		t.Errorf("kill(the awake startDriver started) error = %v, want nil", err)
	}
}

func TestStopEndsTheDriverAPageHoldsOnceAndNoneItHoldsNot(t *testing.T) {
	none := &safariPage{unlock: func() error { return nil }}
	if err := none.stop(); err != nil {
		t.Errorf("stop() on a page holding no driver error = %v, want nil", err)
	}
	if err := none.Close(); err != nil {
		t.Errorf("Close() on a page holding no driver error = %v, want nil", err)
	}
	page := &safariPage{driver: waitingProcess()}
	if err := page.driver.Start(); err != nil {
		t.Fatalf("start the waiting process: %v", err)
	}
	pid := page.driver.Process.Pid
	if err := page.stop(); err != nil {
		t.Errorf("stop() on a page holding a driver error = %v, want nil", err)
	}
	if page.driver != nil {
		t.Errorf("after stop the page still holds a driver, want none")
	}
	if !processEnded(pid) {
		t.Errorf("the driver a page stopped (pid %d) is still running, want it ended", pid)
	}
	if err := page.stop(); err != nil {
		t.Errorf("a second stop() error = %v, want nil: the driver is no longer held", err)
	}
}

func TestSafariCloseDeletesTheSessionEndsTheDriverAndUnlocks(t *testing.T) {
	page, driver := newDriverDouble(t, answer{body: `{"value":{}}`})
	unlocked := false
	page.unlock = func() error {
		unlocked = true
		return nil
	}
	if err := page.Close(); err != nil {
		t.Fatalf("Close() error = %v, want nil", err)
	}
	if want := []request{{"DELETE", "/session/sid", ""}}; !sameRequests(driver.requests, want) {
		t.Errorf("Close sent %+v, want %+v", driver.requests, want)
	}
	if !unlocked {
		t.Error("Close left the Safari lock held, want it given up")
	}
}

func TestSafariGoFailsWithTheDriversRefusal(t *testing.T) {
	page, _ := newDriverDouble(t, answer{status: 500, body: `{"value":{"error":"unknown error"}}`})
	err := page.Go("https://nowhere.test/")
	if want := "POST /session/sid/url: 500 "; err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("Go(a page the driver refuses) error = %v, want one starting %q", err, want)
	}
}

func TestSafariCloseNamesTheSessionItCouldNotDeleteAndUnlocks(t *testing.T) {
	page, _ := newDriverDouble(t, answer{status: 404, body: `{"value":{"error":"invalid session id"}}`})
	unlocked := false
	page.unlock = func() error {
		unlocked = true
		return nil
	}
	err := page.Close()
	if want := "delete session: DELETE /session/sid: 404 "; err == nil || !strings.HasPrefix(err.Error(), want) || !unlocked {
		t.Errorf("Close(a session the driver will not delete) error = %v (lock given up: %t), want one starting %q and the lock given up", err, unlocked, want)
	}
}

func TestRecordWritesTheRecordUnderTheDirectoryNamed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results", "apple.com", "home.json")
	value, err := ojson.Parse([]byte(`{"b":1,"a":[true,null]}`))
	if err != nil {
		t.Fatalf("ojson.Parse error = %v", err)
	}
	if err := Record(filepath.Dir(path), filepath.Base(path), value); err != nil {
		t.Fatalf("Record(%s) error = %v, want nil", path, err)
	}
	if want := "{\n \"b\": 1,\n \"a\": [\n  true,\n  null\n ]\n}"; !slices.Equal(mustRead(t, path), []byte(want)) {
		t.Errorf("Record wrote %s, want %s", mustRead(t, path), want)
	}
}

// the expression runs in the Mac's JavaScriptCore, Safari's engine
func TestSafariErrorKeepsAMessageTheStackLacks(t *testing.T) {
	if _, err := exec.LookPath("osascript"); err != nil {
		t.Skip("no JavaScriptCore on this machine to run the expression in")
	}
	cases := []struct {
		name   string
		throws string
		want   string
	}{
		{name: "an Error whose stack lacks its message", throws: "(() => { throw new Error('unknown property nope'); })()", want: "Error: unknown property nope\n"},
		{name: "an Error whose stack holds its message", throws: "(() => { const e = new Error('twice'); e.stack = 'Error: twice\\n    at read'; throw e; })()", want: "Error: twice\n    at read"},
		{name: "a string thrown", throws: "(() => { throw 'x'; })()", want: "x"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			script := fmt.Sprintf("var asText = (e => %s); var e; try { %s } catch (caught) { e = caught; } JSON.stringify(asText(e));", safariError, tc.throws)
			out, err := exec.Command("osascript", "-l", "JavaScript", "-e", script).CombinedOutput()
			if err != nil {
				t.Fatalf("osascript: %v: %s", err, out)
			}
			var got string
			if err := json.Unmarshal(bytes.TrimSpace(out), &got); err != nil {
				t.Fatalf("osascript printed %q, want a JSON string: %v", out, err)
			}
			if tc.name == "an Error whose stack lacks its message" {
				if !strings.HasPrefix(got, tc.want) {
					t.Errorf("an Error whose stack lacks its message reads %q, want one opening %q", got, tc.want)
				}
			} else if got != tc.want {
				t.Errorf("%s reads %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}

func TestTouchScreenTurnsOnATouchScreen(t *testing.T) {
	session := &cdpDouble{}
	if _, err := TouchScreen(session); err != nil {
		t.Fatalf("TouchScreen error = %v, want nil", err)
	}
	want := []cdpRequest{{"Emulation.setTouchEmulationEnabled", `{"enabled":true,"maxTouchPoints":5}`}}
	if !sameCDPRequests(session.requests, want) {
		t.Errorf("TouchScreen sent %+v, want %+v", session.requests, want)
	}
}

func TestTapTouchesThePoint(t *testing.T) {
	session := &cdpDouble{}
	touch, err := TouchScreen(session)
	if err != nil {
		t.Fatalf("TouchScreen error = %v, want nil", err)
	}
	session.requests = nil
	if err := touch.Tap(195.5, 422); err != nil {
		t.Fatalf("Tap(195.5, 422) error = %v, want nil", err)
	}
	want := []cdpRequest{
		{"Input.dispatchTouchEvent", `{"touchPoints":[{"x":195.5,"y":422}],"type":"touchStart"}`},
		{"Input.dispatchTouchEvent", `{"touchPoints":[],"type":"touchEnd"}`},
	}
	if !sameCDPRequests(session.requests, want) {
		t.Errorf("Tap sent %+v, want %+v", session.requests, want)
	}
}

func TestTouchFunctionsFailNamingTheMethod(t *testing.T) {
	session := &cdpDouble{err: errors.New("target closed")}
	if touch, err := TouchScreen(session); err == nil || err.Error() != "Emulation.setTouchEmulationEnabled: target closed" || touch != nil {
		t.Errorf("TouchScreen on a closed target = (%v, %v), want no touch screen and the method named", touch, err)
	}
	session = &cdpDouble{err: errors.New("target closed")}
	if err := (&Touch{session: session}).Tap(1, 2); err == nil || err.Error() != "Input.dispatchTouchEvent: target closed" {
		t.Errorf("Tap on a closed target error = %v, want the method named", err)
	}
	if len(session.requests) != 1 {
		t.Errorf("Tap on a closed target sent %+v, want the touch's start alone", session.requests)
	}
}

type cdpDouble struct {
	playwright.CDPSession
	requests []cdpRequest
	err      error
}

type cdpRequest struct {
	method, params string
}

func (d *cdpDouble) Send(method string, params map[string]any) (any, error) {
	encoded, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	d.requests = append(d.requests, cdpRequest{method: method, params: string(encoded)})
	return map[string]any{}, d.err
}

func sameCDPRequests(got, want []cdpRequest) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i].method != want[i].method || !sameJSON(got[i].params, want[i].params) {
			return false
		}
	}
	return true
}

type pageDouble struct {
	expr   string
	answer ojson.Value
	err    error
}

func (p *pageDouble) Run(expr string) (ojson.Value, error) {
	p.expr = expr
	return p.answer, p.err
}
func (*pageDouble) Label() string         { return "double" }
func (*pageDouble) Click(string) error    { return nil }
func (*pageDouble) Dblclick(string) error { return nil }
func (*pageDouble) Press(string) error    { return nil }
func (*pageDouble) Type(string) error     { return nil }
func (*pageDouble) Move(float64, float64, time.Duration) error {
	return nil
}
func (*pageDouble) Go(string) error             { return nil }
func (*pageDouble) Size(int, int) error         { return nil }
func (*pageDouble) Shot() (string, error)       { return "", nil }
func (*pageDouble) Close() error                { return nil }
func (*pageDouble) Playwright() playwright.Page { return nil }

type playwrightPageDouble struct {
	playwright.Page
	expr  string
	raw   any
	err   error
	png   []byte
	calls []string
}

func (p *playwrightPageDouble) Evaluate(expression string, arg ...any) (any, error) {
	p.expr = expression
	return p.raw, p.err
}

func (p *playwrightPageDouble) Click(selector string, _ ...playwright.PageClickOptions) error {
	p.calls = append(p.calls, "click "+selector)
	return p.err
}

func (p *playwrightPageDouble) Dblclick(selector string, _ ...playwright.PageDblclickOptions) error {
	p.calls = append(p.calls, "dblclick "+selector)
	return p.err
}

func (p *playwrightPageDouble) SetViewportSize(width, height int) error {
	p.calls = append(p.calls, fmt.Sprintf("viewport %dx%d", width, height))
	return p.err
}

func (p *playwrightPageDouble) Screenshot(_ ...playwright.PageScreenshotOptions) ([]byte, error) {
	return p.png, p.err
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", path, err)
	}
	return data
}

func TestPlaywrightPageShotGivesThePictureAsBase64(t *testing.T) {
	double := &playwrightPageDouble{png: []byte("picture bytes")}
	got, err := (&playwrightPage{page: double}).Shot()
	if want := base64.StdEncoding.EncodeToString([]byte("picture bytes")); err != nil || got != want {
		t.Errorf("Shot() = (%q, %v), want (%q, nil)", got, err, want)
	}
}

func TestPlaywrightPageHandsPlaywrightItsClicks(t *testing.T) {
	double := &playwrightPageDouble{}
	page := &playwrightPage{page: double}
	for _, call := range []func() error{
		func() error { return page.Click("#button") },
		func() error { return page.Dblclick("#button") },
	} {
		if err := call(); err != nil {
			t.Fatalf("a call on the page error = %v, want nil", err)
		}
	}
	if want := []string{"click #button", "dblclick #button"}; !slices.Equal(double.calls, want) {
		t.Errorf("Click and Dblclick asked Playwright %q, want %q", double.calls, want)
	}
}

func TestPlaywrightPageSizeSetsTheViewport(t *testing.T) {
	double := &playwrightPageDouble{}
	if err := (&playwrightPage{page: double}).Size(390, 844); err != nil {
		t.Fatalf("Size(390, 844) error = %v, want nil", err)
	}
	if want := []string{"viewport 390x844"}; !slices.Equal(double.calls, want) {
		t.Errorf("Size(390, 844) asked Playwright %q, want %q", double.calls, want)
	}
}

func TestPlaywrightPageLabelNamesTheBrowserItWasOpenedWith(t *testing.T) {
	if got := (&playwrightPage{label: "chrome 154.0.0.0 on darwin"}).Label(); got != "chrome 154.0.0.0 on darwin" {
		t.Errorf("Label() = %q, want the label set at the open", got)
	}
}

type driverDouble struct {
	server   *httptest.Server
	requests []request
	answers  []answer
}

type request struct {
	method, path, body string
}

type answer struct {
	status int
	body   string
}

func newDriverDouble(t *testing.T, answers ...answer) (*safariPage, *driverDouble) {
	t.Helper()
	driver := &driverDouble{answers: answers}
	driver.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		body := []byte(nil)
		if len(raw) > 0 {
			var compact bytes.Buffer
			if err := json.Compact(&compact, raw); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			body = compact.Bytes()
		}
		driver.requests = append(driver.requests, request{r.Method, r.URL.Path, string(body)})
		if r.Method == "GET" && r.URL.Path == "/status" {
			if _, err := io.WriteString(w, `{"value":{"ready":true}}`); err != nil {
				return
			}
			return
		}
		if len(driver.answers) == 0 {
			http.Error(w, "no answer left", http.StatusBadGateway)
			return
		}
		next := driver.answers[0]
		driver.answers = driver.answers[1:]
		if next.status == 0 {
			next.status = http.StatusOK
		}
		w.Header().Set("content-type", "application/json")
		w.WriteHeader(next.status)
		if _, err := io.WriteString(w, next.body); err != nil {
			return
		}
	}))
	t.Cleanup(driver.server.Close)
	return &safariPage{base: driver.server.URL, client: driver.server.Client(), id: "sid"}, driver
}

// a map's keys come sorted from encoding/json, so a body is judged as the JSON it is
func sameJSON(got, want string) bool {
	if got == "" || want == "" {
		return got == want
	}
	var g, w any
	if json.Unmarshal([]byte(got), &g) != nil || json.Unmarshal([]byte(want), &w) != nil {
		return false
	}
	gotJSON, gotErr := json.Marshal(g)
	wantJSON, wantErr := json.Marshal(w)
	return gotErr == nil && wantErr == nil && string(gotJSON) == string(wantJSON)
}

func sameRequests(got, want []request) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i].method != want[i].method || got[i].path != want[i].path || !sameJSON(got[i].body, want[i].body) {
			return false
		}
	}
	return true
}

func sameActions(got, want []map[string]any) bool {
	return slices.EqualFunc(got, want, func(a, b map[string]any) bool { return maps.Equal(a, b) })
}

func memberKeys(obj ojson.Object) []string {
	keys := make([]string, len(obj))
	for i, member := range obj {
		keys[i] = member.Key
	}
	return keys
}

func TestPgrepFoundTellsNoProcessFromAFailedLook(t *testing.T) {
	exitOf := func(code string) error { return exec.Command("sh", "-c", "exit "+code).Run() }
	cases := []struct {
		name      string
		err       error
		wantFound bool
		wantErr   bool
	}{
		{name: "exit 0: found", err: nil, wantFound: true},
		{name: "exit 1: none", err: exitOf("1")},
		{name: "exit 2: could not look", err: exitOf("2"), wantErr: true},
		{name: "pgrep missing", err: exec.ErrNotFound, wantErr: true},
	}
	for _, tc := range cases {
		found, err := pgrepFound(tc.err)
		if found != tc.wantFound || (err != nil) != tc.wantErr {
			t.Errorf("%s: pgrepFound(%v) = (%t, %v), want found %t and an error %t", tc.name, tc.err, found, err, tc.wantFound, tc.wantErr)
		}
	}
}
