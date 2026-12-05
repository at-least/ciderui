package probe

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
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
				{"type": "keyDown", "value": keys["Enter"]},
				{"type": "keyUp", "value": keys["Enter"]},
			},
		},
		{
			name: "chord releases in reverse order",
			key:  "Alt+Tab",
			want: []map[string]any{
				{"type": "keyDown", "value": keys["Alt"]},
				{"type": "keyDown", "value": keys["Tab"]},
				{"type": "keyUp", "value": keys["Tab"]},
				{"type": "keyUp", "value": keys["Alt"]},
			},
		},
		{
			name: "chord with character",
			key:  "ControlOrMeta+a",
			want: []map[string]any{
				{"type": "keyDown", "value": keys["ControlOrMeta"]},
				{"type": "keyDown", "value": "a"},
				{"type": "keyUp", "value": "a"},
				{"type": "keyUp", "value": keys["ControlOrMeta"]},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := safariKeyActions(tc.key)
			if err != nil {
				t.Fatalf("safariKeyActions(%q) error = %v, want nil", tc.key, err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("safariKeyActions(%q) len = %d, want %d: %v", tc.key, len(got), len(tc.want), got)
			}
			for i := range got {
				if !maps.Equal(got[i], tc.want[i]) {
					t.Errorf("safariKeyActions(%q)[%d] = %v, want %v", tc.key, i, got[i], tc.want[i])
				}
			}
		})
	}

	for _, bad := range []string{"F13", "Alt+Unknown", ""} {
		if got, err := safariKeyActions(bad); err == nil {
			t.Errorf("safariKeyActions(%q) = %v, want error", bad, got)
		}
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
			if len(got) != len(tc.want) {
				t.Fatalf("safariMoveActions(%v, %v, %v) len = %d, want %d", tc.from, tc.to, tc.duration, len(got), len(tc.want))
			}
			for i := range got {
				if !maps.Equal(got[i], tc.want[i]) {
					t.Errorf("safariMoveActions[%d] = %v, want %v", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestDecoded(t *testing.T) {
	gotNil, err := decoded(nil)
	if err != nil {
		t.Fatalf("decoded(nil) error = %v, want nil", err)
	}
	if gotNil != nil {
		t.Errorf("decoded(nil) = %v, want nil", gotNil)
	}

	gotObj, err := decoded(`{"b":1,"a":"ok"}`)
	if err != nil {
		t.Fatalf("decoded(object) error = %v, want nil", err)
	}
	obj, ok := gotObj.(ojson.Object)
	if !ok {
		t.Fatalf("decoded(object) type = %T, want ojson.Object", gotObj)
	}
	if len(obj) != 2 || obj[0].Key != "b" || obj[1].Key != "a" {
		t.Errorf("decoded(object) = %v, want keys [b, a] in order", obj)
	}

	if _, err := decoded(42); err == nil {
		t.Errorf("decoded(42) error = nil, want error")
	}
	if _, err := decoded("{"); err == nil {
		t.Errorf("decoded({) error = nil, want error")
	}
}

func TestWait(t *testing.T) {
	tests := []struct {
		ms   int
		want string
	}{
		{ms: 0, want: "new Promise(r => setTimeout(() => r(true), 0))"},
		{ms: 500, want: "new Promise(r => setTimeout(() => r(true), 500))"},
	}
	for _, tc := range tests {
		if got := Wait(tc.ms); got != tc.want {
			t.Errorf("Wait(%d) = %q, want %q", tc.ms, got, tc.want)
		}
	}
}

func TestBrowser(t *testing.T) {
	t.Setenv("BROWSER", "")
	if got, err := Browser(); !errors.Is(err, ErrNoBrowser) {
		t.Errorf("Browser() with empty env = (%q, %v), want ErrNoBrowser", got, err)
	}

	t.Setenv("BROWSER", "chromium")
	got, err := Browser()
	if err != nil {
		t.Fatalf("Browser() error = %v, want nil", err)
	}
	if got != "chromium" {
		t.Errorf("Browser() = %q, want %q", got, "chromium")
	}
}

// @invariant: one Safari probe at a time on a host agents share: a second run fails naming the first
func TestLockSafari(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "safari.lock")
	unlock, err := lockSafari(dir, "pid 42 /src/ciderui/reference/scheme")
	if err != nil {
		t.Fatalf("lockSafari(%s) error = %v, want nil", dir, err)
	}
	_, second := lockSafari(dir, "pid 43 /src/ciderui/reference/console")
	if second == nil || !strings.Contains(second.Error(), "pid 42 /src/ciderui/reference/scheme") || !strings.Contains(second.Error(), "rm -r "+dir) {
		t.Errorf("a second lockSafari(%s) error = %v, want one naming the holder and rm -r %s", dir, second, dir)
	}
	err = unlock()
	if err != nil {
		t.Fatalf("unlock() error = %v, want nil", err)
	}
	if _, statErr := os.Stat(dir); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("after unlock %s is still there (Stat error = %v)", dir, statErr)
	}
	unlock, err = lockSafari(dir, "pid 43")
	if err != nil {
		t.Fatalf("lockSafari(%s) after its unlock error = %v, want nil", dir, err)
	}
	err = unlock()
	if err != nil {
		t.Errorf("unlock() error = %v, want nil", err)
	}
	if _, err := lockSafari(filepath.Join(dir, "under", "it"), "x"); err == nil {
		t.Errorf("lockSafari under a missing directory error = nil, want an error")
	}
}

// @invariant: Open takes the lock for a Safari probe: with it taken, Safari is refused and the holder named.
// It holds the real lock for a moment, so a probe started beside it is refused
func TestOpenSafariRefusedWhileLocked(t *testing.T) {
	if _, err := exec.LookPath("safaridriver"); err != nil {
		t.Skip("no safaridriver on this machine")
	}
	unlock, err := lockSafari(safariLock, "pid 42 /src/ciderui/reference/scheme")
	if err != nil {
		t.Skipf("another Safari probe holds the lock, so Open would be refused for that alone: %v", err)
	}
	t.Cleanup(func() {
		if unlockErr := unlock(); unlockErr != nil {
			t.Errorf("unlock() error = %v, want nil", unlockErr)
		}
	})
	_, err = Open("safari", "http://127.0.0.1:1/", nil)
	if err == nil || !strings.Contains(err.Error(), "pid 42 /src/ciderui/reference/scheme") || !strings.Contains(err.Error(), "rm -r "+safariLock) {
		t.Errorf("Open(safari) under a held lock error = %v, want one naming the holder and rm -r %s", err, safariLock)
	}
}

// @invariant: with SafariStays no Safari is quit, before a session or after it; the simulator's never
func TestSafariQuits(t *testing.T) {
	cases := []struct {
		name             string
		simulator, stays bool
		want             bool
	}{
		{name: "default", want: true},
		{name: "stays", stays: true},
		{name: "simulator", simulator: true},
		{name: "simulator, stays", simulator: true, stays: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := safariQuits(tc.simulator, tc.stays); got != tc.want {
				t.Errorf("safariQuits(simulator=%v, stays=%v) = %v, want %v", tc.simulator, tc.stays, got, tc.want)
			}
		})
	}
}

// @invariant: a failed session is asked once more where Safari stays, never the simulator's
func TestRetriesOpen(t *testing.T) {
	cases := []struct {
		name             string
		simulator, stays bool
		want             bool
	}{
		{name: "stays", stays: true, want: true},
		{name: "default"},
		{name: "simulator", simulator: true},
		{name: "simulator, stays", simulator: true, stays: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := retriesOpen(tc.simulator, tc.stays); got != tc.want {
				t.Errorf("retriesOpen(simulator=%v, stays=%v) = %v, want %v", tc.simulator, tc.stays, got, tc.want)
			}
		})
	}
}

// @invariant: a script's result comes as any, its JSON decoded, a number as a float64; an undefined one as nil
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

// @invariant: an option under the wrong browser is refused. The rows ask refused, which Open asks before it starts
// any browser, so a check that stops refusing launches none
func TestOpenValidation(t *testing.T) {
	if _, err := Open("unknown", "http://127.0.0.1/", nil); err == nil {
		t.Errorf("Open(unknown) error = nil, want error")
	}
	playwrightOnly := []*Options{
		{Page: &playwright.BrowserNewPageOptions{}},
		{ForcedColors: true},
		{Dark: true},
		{FirefoxHeaded: true},
	}
	for _, opts := range playwrightOnly {
		for _, name := range []string{"safari", "ios"} {
			if err := refused(name, opts); err == nil {
				t.Errorf("refused(%q, %+v) error = nil, want error", name, *opts)
			}
		}
	}
	for _, name := range []string{"chromium", "chrome"} {
		if err := refused(name, &Options{FirefoxHeaded: true}); err == nil {
			t.Errorf("refused(%q, FirefoxHeaded) error = nil, want error", name)
		}
	}
}

// @invariant: SafariStays belongs to safari alone, as FirefoxHeaded to firefox: each is refused under another browser
func TestRefused(t *testing.T) {
	cases := []struct {
		name    string
		options *Options
		want    string
	}{
		{name: "ios", options: &Options{SafariStays: true}, want: "SafariStays applies only to safari, not ios"},
		{name: "firefox", options: &Options{SafariStays: true}, want: "SafariStays applies only to safari, not firefox"},
		{name: "safari", options: &Options{SafariStays: true}, want: ""},
		{name: "chromium", options: &Options{FirefoxHeaded: true}, want: "FirefoxHeaded applies only to firefox, not chromium"},
		{name: "firefox", options: &Options{FirefoxHeaded: true}, want: ""},
		{name: "ios", options: nil, want: ""},
	}
	for _, tc := range cases {
		err := refused(tc.name, tc.options)
		if got, want := errText(err), tc.want; got != want {
			t.Errorf("refused(%q, %+v) error = %q, want %q", tc.name, tc.options, got, want)
		}
	}
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestPlanPlaywright(t *testing.T) {
	t.Run("chromium default", func(t *testing.T) {
		plan := planPlaywright(playwrightTarget{engine: "chromium", channel: ""}, nil)
		if plan.useXvfb {
			t.Errorf("planPlaywright(chromium, nil).useXvfb = true, want false")
		}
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
		plan := planPlaywright(playwrightTarget{engine: "chromium", channel: ""}, &Options{ForcedColors: true, Dark: true})
		if plan.page.ForcedColors == nil || *plan.page.ForcedColors != *playwright.ForcedColorsActive {
			t.Errorf("planPlaywright(chromium, forced dark).page.ForcedColors = %v, want %q", plan.page.ForcedColors, *playwright.ForcedColorsActive)
		}
		if plan.page.ColorScheme == nil || *plan.page.ColorScheme != *playwright.ColorSchemeDark {
			t.Errorf("planPlaywright(chromium, forced dark).page.ColorScheme = %v, want %q", plan.page.ColorScheme, *playwright.ColorSchemeDark)
		}
	})

	t.Run("chrome channel with forced colors", func(t *testing.T) {
		plan := planPlaywright(playwrightTarget{engine: "chromium", channel: "chrome"}, &Options{ForcedColors: true})
		if plan.launch.Channel == nil || *plan.launch.Channel != "chrome" {
			t.Errorf("planPlaywright(chrome).launch.Channel = %v, want %q", plan.launch.Channel, "chrome")
		}
		if plan.page.ForcedColors == nil || *plan.page.ForcedColors != *playwright.ForcedColorsActive {
			t.Errorf("planPlaywright(chrome, forced).page.ForcedColors = %v, want %q", plan.page.ForcedColors, *playwright.ForcedColorsActive)
		}
	})

	t.Run("firefox default is headless", func(t *testing.T) {
		plan := planPlaywright(playwrightTarget{engine: "firefox", channel: ""}, nil)
		if plan.useXvfb {
			t.Errorf("planPlaywright(firefox, nil).useXvfb = true, want false")
		}
		if plan.launch.Headless != nil {
			t.Errorf("planPlaywright(firefox, nil).launch.Headless = %v, want nil, Playwright's default", plan.launch.Headless)
		}
		if plan.launch.FirefoxUserPrefs != nil {
			t.Errorf("planPlaywright(firefox, nil).launch.FirefoxUserPrefs = %v, want nil", plan.launch.FirefoxUserPrefs)
		}
	})

	t.Run("firefox headed on Xvfb forced colors", func(t *testing.T) {
		plan := planPlaywright(playwrightTarget{engine: "firefox", channel: ""}, &Options{FirefoxHeaded: true, ForcedColors: true})
		if !plan.useXvfb {
			t.Errorf("planPlaywright(firefox, headed).useXvfb = false, want true")
		}
		if plan.launch.Headless == nil || *plan.launch.Headless {
			t.Errorf("planPlaywright(firefox, headed).launch.Headless = %v, want false", plan.launch.Headless)
		}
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
		plan := planPlaywright(playwrightTarget{engine: "chromium", channel: ""}, &Options{Page: callerPage, ForcedColors: true})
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
		"data.bin":   "raw",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	server, origin, err := Serve(dir, 0)
	if err != nil {
		t.Fatalf("Serve(%q, 0) error = %v", dir, err)
	}
	defer server.Close()

	if !strings.HasPrefix(origin, "http://127.0.0.1:") {
		t.Fatalf("Serve origin = %q, want http://127.0.0.1:<port>", origin)
	}

	cases := []struct {
		path        string
		wantStatus  int
		wantType    string
		wantContent string
	}{
		{path: "/", wantStatus: http.StatusOK, wantType: "text/html; charset=utf-8", wantContent: "<h1>hi</h1>"},
		{path: "/style.css", wantStatus: http.StatusOK, wantType: "text/css", wantContent: "body{}"},
		{path: "/data.bin", wantStatus: http.StatusOK, wantType: "application/octet-stream", wantContent: "raw"},
		{path: "/missing.html", wantStatus: http.StatusNotFound},
	}

	for _, tc := range cases {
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
	}
}
