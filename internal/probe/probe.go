// Package probe runs reference probes across browsers. safaridriver requires Safari's "Allow remote automation";
// Firefox's screenshots omit backdrop-filter.
package probe

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/mxschmitt/playwright-go"
)

type Page interface {
	Label() string
	// Run is the value of a JavaScript expression that gives a promise, as the
	// page's JSON.stringify writes it; nil where it is undefined.
	Run(expr string) (ojson.Value, error)
	Click(selector string) error
	Dblclick(selector string) error
	Press(key string) error
	Type(text string) error
	Move(x, y float64, duration time.Duration) error
	Go(url string) error
	// Size sizes the viewport on Playwright's browsers and the whole window in Safari, whose
	// toolbar then leaves the page shorter than height.
	Size(width, height int) error
	Shot() (string, error)
	Close() error
	// Playwright is nil in Safari.
	Playwright() playwright.Page
}

func Script(page Page, selector, call string) error {
	sel, err := json.Marshal(selector)
	if err != nil {
		return err
	}
	_, err = page.Run(fmt.Sprintf("Promise.resolve((document.querySelector(%s).%s(), true))", sel, call))
	return err
}

func Wait(ms int) string {
	return fmt.Sprintf("new Promise(r => setTimeout(() => r(true), %d))", ms)
}

// Run appends ".then(…)" to its expression, so the script runs inside a promise, where a
// throw is a rejection
const asEvaluated = `Promise.resolve().then(() => (%s)(...%s))`

func Evaluate(page Page, script string, arg any) (any, error) {
	encoded, err := json.Marshal([]any{arg})
	if err != nil {
		return nil, fmt.Errorf("probe: evaluate: %w", err)
	}
	value, err := page.Run(fmt.Sprintf(asEvaluated, script, encoded))
	if err != nil {
		return nil, fmt.Errorf("probe: evaluate: %w", err)
	}
	return evaluated(value)
}

func evaluated(value ojson.Value) (any, error) {
	if value == nil {
		return nil, nil
	}
	var out any
	if err := json.Unmarshal(ojson.MarshalCompact(value), &out); err != nil {
		return nil, fmt.Errorf("probe: evaluate: %w", err)
	}
	return out, nil
}

// the simulator's runtime is named: left to safaridriver's selection it can pick an unreachable one. 27.2 is the
// mini's, the one machine the probes run on (decision 67)
const IOSVersion = "27.2"

type Options struct {
	// Page is Playwright's own page settings; with no Viewport the page is defaultViewport's
	Page         *playwright.BrowserNewPageOptions
	ForcedColors bool
	Dark         bool
	// Safari is what a safari session does with a Safari already running; Open refuses safari without it
	Safari SafariSession
}

// SafariSession is what a session in Safari on the Mac does with a Safari already running. Its zero value is no
// choice, and Open refuses it for safari: a session quits the user's Safari only where its caller says so.
type SafariSession uint8

const (
	_ SafariSession = iota
	// FreshSafari quits a running Safari before the session, so a probe measures in a fresh one, and quits the one
	// it launched on Close. Stated for any browser, it applies where the browser is safari.
	FreshSafari
	// ReuseSafari uses a Safari already running, or the one safaridriver launches where none runs, and leaves it
	// running after Close: a session in a running Safari takes 0.3 s, in one launched again 7 to 10 s (measured).
	// A running Safari that refuses the session is quit, and the session asked once more of one launched for it.
	ReuseSafari
)

func hasPlaywrightOptions(options *Options) bool {
	return options != nil && (options.Page != nil || options.ForcedColors || options.Dark)
}

type browser struct {
	name   string
	drive  Drive
	target playwrightTarget
}

// the browsers by the name a command's BROWSER gives, in the order a message lists them: how a probe drives each,
// and Playwright's engine and channel
var browsers = []browser{
	{name: "safari", drive: Safari, target: playwrightTarget{}},
	{name: "ios", drive: Simulator, target: playwrightTarget{}},
	{name: "chrome", drive: Playwright, target: playwrightTarget{engine: "chromium", channel: "chrome"}},
	{name: "chromium", drive: Playwright, target: playwrightTarget{engine: "chromium", channel: ""}},
	{name: "firefox", drive: Playwright, target: playwrightTarget{engine: "firefox", channel: ""}},
}

func browserNamed(name string) (browser, bool) {
	at := slices.IndexFunc(browsers, func(known browser) bool { return known.name == name })
	if at < 0 {
		return browser{}, false
	}
	return browsers[at], true
}

// Open opens url in the browser named. A Safari or simulator session runs safaridriver, its output on this
// process's stdout and stderr.
func Open(name, url string, options *Options) (Page, error) {
	if _, err := Browser(name); err != nil {
		return nil, err
	}
	if err := refused(name, options); err != nil {
		return nil, err
	}
	switch drive := DriveOf(name); drive {
	case Safari, Simulator:
		var session SafariSession
		if options != nil {
			session = options.Safari
		}
		return viaSafariDriver(safariTargetOf(drive), safariLock, url, session)
	case Playwright:
		return viaPlaywright(name, url, options)
	}
	panic("unreachable: Browser refused a name with no drive")
}

func refused(name string, options *Options) error {
	var opts Options
	if options != nil {
		opts = *options
	}
	if hasPlaywrightOptions(&opts) && (name == "safari" || name == "ios") {
		return fmt.Errorf("no Playwright options in %s", name)
	}
	if opts.Safari == 0 && name == "safari" {
		return errors.New("safari takes Options.Safari: FreshSafari or ReuseSafari")
	}
	if opts.Safari == ReuseSafari && name != "safari" {
		return fmt.Errorf("ReuseSafari applies only to safari, not %s", name)
	}
	return nil
}

var serveContentTypes = map[string]string{
	".html":  "text/html; charset=utf-8",
	".css":   "text/css",
	".js":    "text/javascript",
	".woff2": "font/woff2",
	".png":   "image/png",
	".svg":   "image/svg+xml",
	".xml":   "application/xml",
	".txt":   "text/plain",
	".json":  "application/json",
}

func Serve(dir string) (*http.Server, string, error) {
	return ServeHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Join(dir, filepath.FromSlash(r.URL.Path))
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			path = filepath.Join(path, "index.html")
		}
		body, err := os.ReadFile(path)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		contentType, ok := serveContentTypes[filepath.Ext(path)]
		if !ok {
			contentType = "application/octet-stream"
		}
		w.Header().Set("content-type", contentType)
		w.Write(body)
	}))
}

// ServeHandler serves on a port of its own until the caller closes the returned server, which ends the goroutine
// serving it.
func ServeHandler(handler http.Handler) (*http.Server, string, error) {
	server := &http.Server{Handler: handler}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, "", fmt.Errorf("probe: serve: %w", err)
	}
	go func() {
		if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, "probe: serve:", err)
		}
	}()
	return server, "http://" + listener.Addr().String(), nil
}

// kept without a bound: a page goes on once its post is answered, so the handler adding a report never waits on
// the reader
type Reports struct {
	mu     sync.Mutex
	values ojson.Array
	wake   chan struct{}
}

func (r *Reports) Add(value ojson.Value) {
	r.mu.Lock()
	r.values = append(r.values, value)
	wake := r.signal()
	r.mu.Unlock()
	select {
	case wake <- struct{}{}:
	default:
	}
}

// ServeHTTP keeps the JSON a page POSTs: 204 once kept, 400 for a body that is no JSON
func (r *Reports) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	body, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	value, err := ojson.Parse(body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	r.Add(value)
	w.WriteHeader(http.StatusNoContent)
}

// Take gives every report not yet taken, in the order they came
func (r *Reports) Take() ojson.Array {
	r.mu.Lock()
	defer r.mu.Unlock()
	taken := r.values
	r.values = nil
	return taken
}

// Next gives the first report not yet taken, waiting up to wait for one; false where none came
func (r *Reports) Next(wait time.Duration) (ojson.Value, bool) {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	for {
		if value, ok := r.first(); ok {
			return value, true
		}
		r.mu.Lock()
		wake := r.signal()
		r.mu.Unlock()
		select {
		case <-wake:
		case <-timer.C:
			return r.first()
		}
	}
}

func (r *Reports) first() (ojson.Value, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.values) == 0 {
		return nil, false
	}
	value := r.values[0]
	r.values = r.values[1:]
	return value, true
}

// signal is the reader's wake, made where none was; the caller holds the lock
func (r *Reports) signal() chan struct{} {
	if r.wake == nil {
		r.wake = make(chan struct{}, 1)
	}
	return r.wake
}

const asJSON = `(async () => { const v = await (%s); return v === undefined ? undefined : JSON.stringify(v); })()`

func decoded(raw any) (ojson.Value, error) {
	if raw == nil {
		return nil, nil
	}
	text, ok := raw.(string)
	if !ok {
		return nil, fmt.Errorf("probe: the page gave %T, no JSON text", raw)
	}
	return ojson.Parse([]byte(text))
}

type playwrightPage struct {
	label   string
	pw      *playwright.Playwright
	browser playwright.Browser
	page    playwright.Page
}

type playwrightTarget struct {
	engine  string
	channel string
}

type playwrightPlan struct {
	target playwrightTarget
	launch playwright.BrowserTypeLaunchOptions
	page   playwright.BrowserNewPageOptions
}

// planPlaywright is how Launch and Open start the browser named and open its page
func planPlaywright(name string, options *Options) (playwrightPlan, error) {
	known, ok := browserNamed(name)
	if !ok || known.drive != Playwright {
		return playwrightPlan{}, fmt.Errorf("probe: launch %s: no Playwright browser", name)
	}
	target := known.target
	var opts Options
	if options != nil {
		opts = *options
	}
	var launch playwright.BrowserTypeLaunchOptions
	switch {
	case target.engine == "firefox":
		if opts.ForcedColors {
			// the prefs a map[string]any: playwright-go's argument serializer panics on
			// another map
			launch.FirefoxUserPrefs = map[string]any{"browser.display.document_color_use": 2}
		}
	case target.channel != "":
		launch.Channel = playwright.String(target.channel)
	default:
		// without it Chromium on Linux rounds each glyph's advance to a whole pixel
		launch.Args = []string{"--font-render-hinting=none"}
	}
	var page playwright.BrowserNewPageOptions
	if opts.Page != nil {
		page = *opts.Page
	}
	if page.Viewport == nil {
		page.Viewport = defaultViewport()
	}
	if opts.ForcedColors && target.engine != "firefox" {
		page.ForcedColors = playwright.ForcedColorsActive
	}
	if opts.Dark {
		page.ColorScheme = playwright.ColorSchemeDark
	}
	return playwrightPlan{target: target, launch: launch, page: page}, nil
}

// the viewport of a Playwright page whose Options.Page names none
func defaultViewport() *playwright.Size { return &playwright.Size{Width: 1440, Height: 900} }

// Launched is a Playwright browser and the driver it runs in: the caller closes Browser, then stops Driver.
type Launched struct {
	Driver  *playwright.Playwright
	Browser playwright.Browser
}

// Launch starts Playwright's driver and the browser named, chrome, chromium or firefox, as Open does. forcedColors
// changes Firefox's launch alone: Chromium forces colors in a page's options, which the caller sets.
func Launch(name string, forcedColors bool) (Launched, error) {
	plan, err := planPlaywright(name, &Options{ForcedColors: forcedColors})
	if err != nil {
		return Launched{}, err
	}
	return launch(plan)
}

func launch(plan playwrightPlan) (Launched, error) {
	driver, err := playwright.Run(&playwright.RunOptions{SkipInstallBrowsers: true})
	if err != nil {
		return Launched{}, fmt.Errorf("probe: playwright: %w", err)
	}
	browserType := driver.Chromium
	if plan.target.engine == "firefox" {
		browserType = driver.Firefox
	}
	browser, err := browserType.Launch(plan.launch)
	if err != nil {
		return Launched{}, errors.Join(fmt.Errorf("probe: launch %s: %w", plan.target.engine, err), driver.Stop())
	}
	return Launched{Driver: driver, Browser: browser}, nil
}

func viaPlaywright(name, url string, options *Options) (Page, error) {
	plan, err := planPlaywright(name, options)
	if err != nil {
		return nil, err
	}
	launched, err := launch(plan)
	if err != nil {
		return nil, err
	}
	browser := launched.Browser
	opened := &playwrightPage{pw: launched.Driver, browser: browser}
	if opened.page, err = browser.NewPage(plan.page); err != nil {
		return nil, errors.Join(fmt.Errorf("probe: page: %w", err), opened.Close())
	}
	if err := opened.Go(url); err != nil {
		return nil, errors.Join(err, opened.Close())
	}
	// runtime.GOOS is Node's process.platform, which the records name: darwin, linux
	opened.label = fmt.Sprintf("%s %s on %s", name, browser.Version(), runtime.GOOS)
	return opened, nil
}

func (p *playwrightPage) Label() string { return p.label }

func (p *playwrightPage) Run(expr string) (ojson.Value, error) {
	raw, err := p.page.Evaluate(fmt.Sprintf(asJSON, expr))
	if err != nil {
		return nil, fmt.Errorf("probe: run: %w", err)
	}
	return decoded(raw)
}

func (p *playwrightPage) Click(selector string) error    { return p.page.Click(selector) }
func (p *playwrightPage) Dblclick(selector string) error { return p.page.Dblclick(selector) }
func (p *playwrightPage) Press(key string) error         { return p.page.Keyboard().Press(key) }
func (p *playwrightPage) Type(text string) error         { return p.page.Keyboard().Type(text) }

func moveSteps(duration time.Duration) int {
	ms := float64(duration.Milliseconds())
	return int(math.Max(1, math.Floor(ms/16+0.5)))
}

func (p *playwrightPage) Move(x, y float64, duration time.Duration) error {
	return p.page.Mouse().Move(x, y, playwright.MouseMoveOptions{Steps: playwright.Int(moveSteps(duration))})
}

func (p *playwrightPage) Go(url string) error {
	_, err := p.page.Goto(url, playwright.PageGotoOptions{WaitUntil: playwright.WaitUntilStateLoad, Timeout: playwright.Float(120000)})
	if err != nil {
		return fmt.Errorf("probe: go %s: %w", url, err)
	}
	return nil
}

func (p *playwrightPage) Size(width, height int) error { return p.page.SetViewportSize(width, height) }

func (p *playwrightPage) Shot() (string, error) {
	png, err := p.page.Screenshot()
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(png), nil
}

func (p *playwrightPage) Close() error {
	return errors.Join(p.browser.Close(), p.pw.Stop())
}

func (p *playwrightPage) Playwright() playwright.Page { return p.page }

// Wait after Kill reports the exit the kill caused (an *exec.ExitError), and
// Kill of a process already gone os.ErrProcessDone: neither is a failure, and Wait reaps
// the process either way
func kill(cmd *exec.Cmd) error {
	var errs []error
	if err := cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		errs = append(errs, fmt.Errorf("kill %s: %w", cmd.Path, err))
	}
	var exit *exec.ExitError
	if err := cmd.Wait(); err != nil && !errors.As(err, &exit) {
		errs = append(errs, fmt.Errorf("wait %s: %w", cmd.Path, err))
	}
	return errors.Join(errs...)
}

// WebDriver's code points for the keys a probe presses (ControlOrMeta is
// Meta: safaridriver is the Mac's); a character is its own
var keys = map[string]string{"Tab": "", "Enter": "", "Escape": "", "Alt": "", "Shift": "", "Meta": "", "ControlOrMeta": ""}

type safariTarget struct {
	simulator bool
}

func safariTargetOf(drive Drive) safariTarget { return safariTarget{simulator: drive == Simulator} }

func (t safariTarget) capabilities() map[string]any {
	if !t.simulator {
		return map[string]any{"browserName": "safari"}
	}
	return map[string]any{"browserName": "safari", "platformName": "iOS", "safari:useSimulator": true, "safari:deviceType": "iPhone", "safari:platformVersion": IOSVersion}
}

type safariPage struct {
	label     string
	base, id  string
	client    *http.Client
	simulator bool
	launched  bool
	driver    *exec.Cmd
	unlock    func() error
	// where the pointer is: WebDriver's starts at the window's corner
	pointer [2]float64
}

func safariRunning() (bool, error) { return pgrepFound(exec.Command("pgrep", "-x", "Safari").Run()) }

// pgrepFound reads pgrep's exit: 0 found a process, 1 found none, anything else (pgrep missing, a bad pattern)
// could not look
func pgrepFound(err error) (bool, error) {
	if err == nil {
		return true, nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return false, nil
	}
	return false, fmt.Errorf("pgrep Safari: %w", err)
}

// one Safari probe at a time on a host agents share: safaridriver listens on one port, and a run quits Safari
// first, which would end another run's session
const safariLock = "/tmp/ciderui-safari.lock"

func lockSafari(dir, owner string) (func() error, error) {
	if err := os.Mkdir(dir, 0o755); err != nil {
		if !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
		holder := "its owner file unreadable"
		if who, err := os.ReadFile(filepath.Join(dir, "owner")); err == nil {
			holder = string(bytes.TrimSpace(who))
		}
		return nil, fmt.Errorf("%s is held by another Safari probe (%s); a lock left by a run cut off is removed with rm -r %s", dir, holder, dir)
	}
	if err := os.WriteFile(filepath.Join(dir, "owner"), []byte(owner), 0o644); err != nil {
		return nil, errors.Join(err, os.Remove(dir))
	}
	return func() error { return os.RemoveAll(dir) }, nil
}

// Safari 27 takes no session in a Safari it did not launch ("Safari was not launched for
// automation"): a running one is quit first, whoever launched it
func quitSafari() error {
	if running, err := safariRunning(); err != nil || !running {
		return err
	}
	if err := exec.Command("pkill", "-x", "Safari").Run(); err != nil {
		return err
	}
	return waitSafariGone()
}

// waitSafariGone waits up to 10 s for Safari, told to quit, to be gone
func waitSafariGone() error {
	for i := 0; ; i++ {
		running, err := safariRunning()
		if err != nil || !running {
			return err
		}
		if i > 100 {
			return errors.New("Safari did not quit")
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func (s *safariPage) wd(method, path string, body any) (json.RawMessage, error) {
	var in io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		in = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(method, s.base+path, in)
	if err != nil {
		return nil, err
	}
	req.Header.Set("content-type", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer res.Body.Close()
	var out struct {
		Value json.RawMessage `json:"value"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("%s %s: %w", method, path, err)
	}
	if res.StatusCode/100 != 2 {
		return nil, fmt.Errorf("%s %s: %d %s", method, path, res.StatusCode, out.Value)
	}
	return out.Value, nil
}

// safariPlan is what a session does with Safari: quitFirst quits a running one before the session, so a probe
// measures in a fresh Safari; retry quits one that refused the session and asks once more, for a reused Safari
type safariPlan struct {
	quitFirst, retry bool
}

func planSafari(simulator bool, session SafariSession) safariPlan {
	reuse := session == ReuseSafari
	return safariPlan{quitFirst: !simulator && !reuse, retry: reuse}
}

func viaSafariDriver(target safariTarget, lockDir, url string, session SafariSession) (Page, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	unlock, err := lockSafari(lockDir, fmt.Sprintf("pid %d %s", os.Getpid(), cwd))
	if err != nil {
		return nil, fmt.Errorf("probe: %w", err)
	}
	plan := planSafari(target.simulator, session)
	if plan.quitFirst {
		if quitErr := quitSafari(); quitErr != nil {
			return nil, errors.Join(quitErr, unlock())
		}
	}
	driver, err := startSafariDriver()
	if err != nil {
		return nil, errors.Join(err, unlock())
	}
	// quit launched Safari on close so macOS automatic termination does not leave safaridriver hanging on RWIApplication.
	opened := &safariPage{base: "http://localhost:" + strconv.Itoa(safariPort), client: http.DefaultClient, simulator: target.simulator, launched: plan.quitFirst, unlock: unlock, driver: driver}
	capabilities := target.capabilities()
	err = opened.open(capabilities, url)
	if err == nil {
		return opened, nil
	}
	if !plan.retry {
		return nil, errors.Join(err, opened.Close())
	}
	// a Safari left by an earlier session can refuse a new one (measured on the mini: one that lived through its
	// screen going unseen answered "The session timed out while connecting to a Safari instance"): it is quit, and the
	// session asked once more
	first := errors.Join(err, opened.stop())
	if quitErr := quitSafari(); quitErr != nil {
		return nil, errors.Join(first, quitErr, opened.Close())
	}
	if opened.driver, err = startSafariDriver(); err != nil {
		return nil, errors.Join(first, err, opened.Close())
	}
	if err = opened.open(capabilities, url); err != nil {
		return nil, errors.Join(first, err, opened.Close())
	}
	return opened, nil
}

// safaridriver listens on the WebDriver port, one on a host
const safariPort = 4473

func startSafariDriver() (*exec.Cmd, error) {
	driver := exec.Command("/usr/bin/safaridriver", "-p", strconv.Itoa(safariPort))
	driver.Stdout, driver.Stderr = os.Stdout, os.Stderr
	return startDriver(driver, func(pid int) *exec.Cmd {
		return exec.Command("caffeinate", "-du", "-w", strconv.Itoa(pid))
	})
}

// with the Mac's display asleep a Safari picture came back all black: caffeinate keeps it awake as long as the
// driver runs, and is not waited for (caffeinate -w ends when the driver does)
func startDriver(driver *exec.Cmd, awake func(pid int) *exec.Cmd) (*exec.Cmd, error) {
	if err := driver.Start(); err != nil {
		return nil, fmt.Errorf("probe: %w", err)
	}
	if err := awake(driver.Process.Pid).Start(); err != nil {
		return nil, errors.Join(fmt.Errorf("probe: caffeinate: %w", err), kill(driver))
	}
	return driver, nil
}

func (s *safariPage) open(capabilities map[string]any, url string) error {
	for i := 0; ; i++ {
		res, err := s.client.Get(s.base + "/status")
		if err == nil {
			res.Body.Close()
			break
		}
		if i > 100 {
			return errors.New("safaridriver did not start")
		}
		time.Sleep(100 * time.Millisecond)
	}
	raw, err := s.wd("POST", "/session", map[string]any{"capabilities": map[string]any{"alwaysMatch": capabilities}})
	if err != nil {
		return err
	}
	var session struct {
		SessionID    string          `json:"sessionId"`
		Capabilities json.RawMessage `json:"capabilities"`
	}
	if err = json.Unmarshal(raw, &session); err != nil {
		return err
	}
	s.id = session.SessionID
	var caps struct {
		BrowserVersion  string `json:"browserVersion"`
		PlatformName    string `json:"platformName"`
		PlatformVersion string `json:"safari:platformVersion"`
	}
	if err = json.Unmarshal(session.Capabilities, &caps); err != nil {
		return err
	}
	s.label = strings.TrimSpace(fmt.Sprintf("safari %s on %s %s", caps.BrowserVersion, caps.PlatformName, caps.PlatformVersion))
	if _, err = s.wd("POST", s.at("/timeouts"), map[string]any{"script": 120000, "pageLoad": 180000}); err != nil {
		return err
	}
	return s.Go(url)
}

func (s *safariPage) at(path string) string { return "/session/" + s.id + path }

func (s *safariPage) Label() string { return s.label }

// Safari's Error.stack names its functions and never its message (measured on macOS 27.2's
// JavaScriptCore: a thrown Error's stack reads "global code@", its message lost): a message the
// stack lacks is put before it, where Chromium's stack holds it
const safariError = `e instanceof Error && e.stack && !e.stack.includes(e.message) ? String(e) + '\n' + e.stack : String((e && e.stack) || e)`

func (s *safariPage) Run(expr string) (ojson.Value, error) {
	script := "const done = arguments[arguments.length - 1];\n" + expr + ".then(r => done({ ok: true, undef: r === undefined, r: r === undefined ? '' : JSON.stringify(r) }), e => done({ ok: false, e: " + safariError + " }));"
	raw, err := s.wd("POST", s.at("/execute/async"), map[string]any{"script": script, "args": []any{}})
	if err != nil {
		return nil, err
	}
	return safariReply(raw)
}

// safariReply is the value of the reply Run's script gives done: its JSON text, nil where it was undefined, and the
// page's error where the promise was rejected
func safariReply(raw json.RawMessage) (ojson.Value, error) {
	var out struct {
		OK    bool   `json:"ok"`
		Undef bool   `json:"undef"`
		R     string `json:"r"`
		E     string `json:"e"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if !out.OK {
		return nil, errors.New(out.E)
	}
	if out.Undef {
		return nil, nil
	}
	return ojson.Parse([]byte(out.R))
}

func (s *safariPage) Click(selector string) error {
	raw, err := s.wd("POST", s.at("/element"), map[string]any{"using": "css selector", "value": selector})
	if err != nil {
		return err
	}
	var el map[string]string
	if err = json.Unmarshal(raw, &el); err != nil {
		return err
	}
	for _, ref := range el {
		_, err = s.wd("POST", s.at("/element/"+ref+"/click"), map[string]any{})
		return err
	}
	return fmt.Errorf("no element for %s", selector)
}

func (s *safariPage) pointerActions(actions []map[string]any) error {
	_, err := s.wd("POST", s.at("/actions"), map[string]any{"actions": []any{map[string]any{"type": "pointer", "id": "mouse", "parameters": map[string]any{"pointerType": "mouse"}, "actions": actions}}})
	return err
}

// Safari 27 takes two clicks at the element's middle, at once: the pointer jumps there
func (s *safariPage) Dblclick(selector string) error {
	raw, err := s.wd("POST", s.at("/execute/sync"), map[string]any{"script": "const r = document.querySelector(arguments[0]).getBoundingClientRect(); return [Math.round(r.left + r.width / 2), Math.round(r.top + r.height / 2)];", "args": []any{selector}})
	if err != nil {
		return err
	}
	var xy [2]float64
	if err := json.Unmarshal(raw, &xy); err != nil {
		return err
	}
	actions := []map[string]any{{"type": "pointerMove", "duration": 0, "origin": "viewport", "x": xy[0], "y": xy[1]}}
	for range 2 {
		actions = append(actions, map[string]any{"type": "pointerDown", "button": 0}, map[string]any{"type": "pointerUp", "button": 0})
	}
	if err := s.pointerActions(actions); err != nil {
		return err
	}
	s.pointer = xy
	return nil
}

func (s *safariPage) keyActions(actions []map[string]any) error {
	_, err := s.wd("POST", s.at("/actions"), map[string]any{"actions": []any{map[string]any{"type": "key", "id": "keyboard", "actions": actions}}})
	return err
}

func safariKeyActions(key string) ([]map[string]any, error) {
	var values []string
	for part := range strings.SplitSeq(key, "+") {
		if len([]rune(part)) == 1 {
			values = append(values, part)
			continue
		}
		code, ok := keys[part]
		if !ok {
			return nil, fmt.Errorf("no WebDriver key for %s", part)
		}
		values = append(values, code)
	}
	actions := make([]map[string]any, 0, len(values)*2)
	for _, value := range values {
		actions = append(actions, map[string]any{"type": "keyDown", "value": value})
	}
	for _, value := range slices.Backward(values) {
		actions = append(actions, map[string]any{"type": "keyUp", "value": value})
	}
	return actions, nil
}

func (s *safariPage) Press(key string) error {
	actions, err := safariKeyActions(key)
	if err != nil {
		return err
	}
	return s.keyActions(actions)
}

func (s *safariPage) Type(text string) error {
	var actions []map[string]any
	for _, ch := range text {
		actions = append(actions, map[string]any{"type": "keyDown", "value": string(ch)}, map[string]any{"type": "keyUp", "value": string(ch)})
	}
	return s.keyActions(actions)
}

func safariMoveActions(from, to [2]float64, duration time.Duration) []map[string]any {
	ms := float64(duration.Milliseconds())
	steps := moveSteps(duration)
	actions := make([]map[string]any, 0, steps)
	for i := range steps {
		frac := float64(i+1) / float64(steps)
		actions = append(actions, map[string]any{
			"type": "pointerMove", "duration": math.Floor(ms/float64(steps) + 0.5), "origin": "viewport",
			"x": math.Floor(from[0] + (to[0]-from[0])*frac + 0.5), "y": math.Floor(from[1] + (to[1]-from[1])*frac + 0.5),
		})
	}
	return actions
}

// Safari 27 turns a timed pointer move into one jump, so move one step per frame.
func (s *safariPage) Move(x, y float64, duration time.Duration) error {
	if s.simulator {
		return errors.New("the simulator has no pointer to move")
	}
	to := [2]float64{x, y}
	if err := s.pointerActions(safariMoveActions(s.pointer, to, duration)); err != nil {
		return err
	}
	s.pointer = to
	return nil
}

func (s *safariPage) Go(url string) error {
	_, err := s.wd("POST", s.at("/url"), map[string]any{"url": url})
	return err
}

func (s *safariPage) Size(width, height int) error {
	_, err := s.wd("POST", s.at("/window/rect"), map[string]any{"width": width, "height": height})
	return err
}

func (s *safariPage) Shot() (string, error) {
	raw, err := s.wd("GET", s.at("/screenshot"), nil)
	if err != nil {
		return "", err
	}
	var png string
	if err := json.Unmarshal(raw, &png); err != nil {
		return "", err
	}
	return png, nil
}

func (s *safariPage) Close() error {
	var errs []error
	if s.id != "" {
		if _, err := s.wd("DELETE", "/session/"+s.id, nil); err != nil {
			errs = append(errs, fmt.Errorf("delete session: %w", err))
		}
	}
	if err := s.stop(); err != nil {
		errs = append(errs, err)
	}
	if s.launched {
		if running, err := safariRunning(); err != nil {
			errs = append(errs, err)
		} else if running {
			if err := exec.Command("osascript", "-e", `quit app "Safari"`).Run(); err != nil {
				errs = append(errs, err)
			}
			if err := waitSafariGone(); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(append(errs, s.unlock())...)
}

func (s *safariPage) stop() error {
	if s.driver == nil {
		return nil
	}
	err := kill(s.driver)
	s.driver = nil
	return err
}

func (s *safariPage) Playwright() playwright.Page { return nil }

func Date() ojson.String {
	return ojson.String(time.Now().UTC().Format("2006-01-02T15:04:05.000Z"))
}

func Record(dir, file string, value ojson.Value) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, file), ojson.Marshal(value), 0o644)
}

// Touch is the touch screen TouchScreen made of a page
type Touch struct {
	session playwright.CDPSession
}

// TouchScreen makes the page of the DevTools session a touch screen: (hover: none) matches, which an emulated hover
// media feature does not make in Chromium
func TouchScreen(session playwright.CDPSession) (*Touch, error) {
	// the params a map[string]any: playwright-go's argument serializer panics on another map
	if _, err := session.Send("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5}); err != nil {
		return nil, fmt.Errorf("Emulation.setTouchEmulationEnabled: %w", err)
	}
	return &Touch{session: session}, nil
}

// Tap is a touch screen's touch, which Playwright's mouse cannot send
func (t *Touch) Tap(x, y float64) error {
	// plain maps and []any down to the leaves: playwright-go's argument serializer panics on any
	// other map
	if _, err := t.session.Send("Input.dispatchTouchEvent", map[string]any{"type": "touchStart", "touchPoints": []any{map[string]any{"x": x, "y": y}}}); err != nil {
		return fmt.Errorf("Input.dispatchTouchEvent: %w", err)
	}
	if _, err := t.session.Send("Input.dispatchTouchEvent", map[string]any{"type": "touchEnd", "touchPoints": []any{}}); err != nil {
		return fmt.Errorf("Input.dispatchTouchEvent: %w", err)
	}
	return nil
}

type Drive uint8

const (
	Playwright Drive = iota
	Safari
	Simulator
)

// DriveOf is how a probe drives the browser named, a name Browser gave
func DriveOf(name string) Drive {
	known, _ := browserNamed(name)
	return known.drive
}

// on the simulator WebDriver's taps never click, so the page's own script does (XCUITest's taps, reference/tap
// and reference/select, are no Click)
func (d Drive) Click(page Page, selector string) error {
	switch d {
	case Simulator:
		return Script(page, selector, "click")
	case Safari:
		if err := Script(page, selector, "focus"); err != nil {
			return err
		}
		return page.Press("Enter")
	case Playwright:
	}
	return page.Click(selector)
}

var ErrNoBrowser = errors.New("no browser named")

// noBrowser is ErrNoBrowser saying the browsers the command takes
type noBrowser struct{ takes []string }

func (e noBrowser) Error() string {
	return "BROWSER=" + strings.Join(e.takes, "|") + " names the browser"
}

func (e noBrowser) Unwrap() error { return ErrNoBrowser }

// Browser gives the name back where it is one of takes and a browser Open has; with no takes, any browser Open has.
// None named is ErrNoBrowser. Each refusal lists takes.
func Browser(name string, takes ...string) (string, error) {
	if len(takes) == 0 {
		for _, known := range browsers {
			takes = append(takes, known.name)
		}
	}
	if name == "" {
		return "", noBrowser{takes: takes}
	}
	if _, ok := browserNamed(name); !ok || !slices.Contains(takes, name) {
		return "", fmt.Errorf("no browser %s: %s", name, oneOf(takes))
	}
	return name, nil
}

// oneOf is "a", "a or b", "a, b or c"
func oneOf(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}
