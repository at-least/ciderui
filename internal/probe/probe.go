// Package probe runs reference probes across browsers:
//
//	safari    safaridriver over HTTP (requires "Allow remote automation"), on the Mac the command runs on: one probe at a time (safariLock), a running Safari quit first because Safari 27 rejects sessions in externally launched instances
//	ios       the iPhone simulator on its 27.2 runtime (the mini's, decision 67), via safaridriver
//	chrome    installed Google Chrome via Playwright
//	chromium  Playwright Chromium with --font-render-hinting=none (avoids whole-pixel glyph rounding on Linux)
//	firefox   Playwright Firefox headless, or in its window on Xvfb with ImageMagick import screenshots when Options.FirefoxHeaded is set (Playwright Firefox screenshots omit backdrop-filter)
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
	"time"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/mxschmitt/playwright-go"
)

// Page is a page open in one of the browsers.
type Page interface {
	// Label is the browser, its version and its platform.
	Label() string
	// Run is the value of a JavaScript expression that gives a promise, as the
	// page's JSON.stringify writes it; nil where it is undefined.
	Run(expr string) (ojson.Value, error)
	Click(selector string) error
	Dblclick(selector string) error
	// Press presses a key, or keys held together as Playwright writes them (Alt+Tab).
	Press(key string) error
	Type(text string) error
	Move(x, y float64, duration time.Duration) error
	Go(url string) error
	Size(width, height int) error
	// Shot is a picture of the page, base64 PNG.
	Shot() (string, error)
	Close() error
	// Playwright is Playwright's page, for a probe that resizes the viewport or forces
	// states; nil in Safari.
	Playwright() playwright.Page
}

// Script calls call() on the element selector names.
func Script(p Page, selector, call string) error {
	sel, err := json.Marshal(selector)
	if err != nil {
		return err
	}
	_, err = p.Run(fmt.Sprintf("Promise.resolve((document.querySelector(%s).%s(), true))", sel, call))
	return err
}

// Wait is an expression that waits ms milliseconds.
func Wait(ms int) string {
	return fmt.Sprintf("new Promise(r => setTimeout(() => r(true), %d))", ms)
}

// @external: Run appends ".then(…)" to its expression, so the script runs inside a promise, where a
// throw is a rejection
const asEvaluated = `Promise.resolve().then(() => (%s)(...%s))`

// Evaluate calls the function expression script with arg and gives its result as any, as
// Chromium's page gives a script's; undefined is nil.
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

// @invariant: the simulator's runtime is named, never left to safaridriver's selection: unpinned selection can pick
// unreachable runtimes. 27.2 is the mini's, the one machine the probes run on (decision 67)
const iosVersion = "27.2"

// Options configures Open.
type Options struct {
	// Page is Playwright's page options (a touch screen: HasTouch), for its browsers only.
	Page *playwright.BrowserNewPageOptions
	// ForcedColors enables forced-colors emulation in Chromium and Chrome and sets
	// browser.display.document_color_use=2 in Firefox.
	ForcedColors bool
	// Dark sets prefers-color-scheme: dark on Playwright pages.
	Dark bool
	// FirefoxHeaded runs Firefox in its window on Xvfb, its screenshots ImageMagick's import: for a
	// page whose backdrop-filter a picture must show, which Playwright's own screenshots omit.
	FirefoxHeaded bool
	// SafariStays quits no Safari: not a running one before the session (which then needs one automation
	// launched), nor the session's after it. A round of one session after another keeps its launches down
	// (measured 2026-12-03: a session in a running Safari takes 0.3 s, in one launched again 7 to 10 s).
	SafariStays bool
}

func hasPlaywrightOptions(options *Options) bool {
	return options != nil && (options.Page != nil || options.ForcedColors || options.Dark || options.FirefoxHeaded)
}

// Open opens url in the browser named; call Page.Close to stop the browser.
func Open(name, url string, options *Options) (Page, error) {
	if err := refused(name, options); err != nil {
		return nil, err
	}
	switch name {
	case "chrome":
		return viaPlaywright(playwrightTarget{engine: "chromium", channel: "chrome"}, url, options)
	case "chromium":
		return viaPlaywright(playwrightTarget{engine: "chromium", channel: ""}, url, options)
	case "firefox":
		return viaPlaywright(playwrightTarget{engine: "firefox", channel: ""}, url, options)
	case "safari":
		return viaSafariDriver(safariTarget{}, url, options)
	case "ios":
		return viaSafariDriver(safariTarget{simulator: true}, url, nil)
	}
	return nil, fmt.Errorf("no browser %s: safari, ios, chrome, chromium or firefox", name)
}

func refused(name string, options *Options) error {
	if options == nil {
		return nil
	}
	if hasPlaywrightOptions(options) && (name == "safari" || name == "ios") {
		return fmt.Errorf("no Playwright options in %s", name)
	}
	if options.FirefoxHeaded && name != "firefox" {
		return fmt.Errorf("FirefoxHeaded applies only to firefox, not %s", name)
	}
	if options.SafariStays && name != "safari" {
		return fmt.Errorf("SafariStays applies only to safari, not %s", name)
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

// Serve serves the built site in dir on 127.0.0.1:port, a directory's index.html for
// the directory; it returns once it listens along with its origin URL
// ("http://127.0.0.1:<port>"). Call Server.Close to stop serving.
func Serve(dir string, port int) (*http.Server, string, error) {
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	})}
	listener, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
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

// @invariant: the expression's value crosses as the page's own JSON.stringify text,
// so an object keeps its keys' order; undefined crosses as itself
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
	screen  *xvfb
}

type playwrightTarget struct {
	engine  string
	channel string
}

type playwrightPlan struct {
	launch  playwright.BrowserTypeLaunchOptions
	page    playwright.BrowserNewPageOptions
	useXvfb bool
}

func planPlaywright(target playwrightTarget, options *Options) playwrightPlan {
	var opts Options
	if options != nil {
		opts = *options
	}
	var launch playwright.BrowserTypeLaunchOptions
	useXvfb := false
	switch {
	case target.engine == "firefox":
		if opts.FirefoxHeaded {
			useXvfb = true
			launch.Headless = playwright.Bool(false)
		}
		if opts.ForcedColors {
			// @trap: the prefs a map[string]any: playwright-go's argument serializer panics on
			// another map
			launch.FirefoxUserPrefs = map[string]any{"browser.display.document_color_use": 2}
		}
	case target.channel != "":
		launch.Channel = playwright.String(target.channel)
	default:
		launch.Args = []string{"--font-render-hinting=none"}
	}
	var page playwright.BrowserNewPageOptions
	if opts.Page != nil {
		page = *opts.Page
	}
	if page.Viewport == nil {
		page.Viewport = &playwright.Size{Width: 1440, Height: 900}
	}
	if opts.ForcedColors && target.engine != "firefox" {
		page.ForcedColors = playwright.ForcedColorsActive
	}
	if opts.Dark {
		page.ColorScheme = playwright.ColorSchemeDark
	}
	return playwrightPlan{launch: launch, page: page, useXvfb: useXvfb}
}

func viaPlaywright(target playwrightTarget, url string, options *Options) (Page, error) {
	driver, err := playwright.Run(&playwright.RunOptions{SkipInstallBrowsers: true})
	if err != nil {
		return nil, fmt.Errorf("probe: playwright: %w", err)
	}
	plan := planPlaywright(target, options)
	var screen *xvfb
	if plan.useXvfb {
		if screen, err = startXvfb(); err != nil {
			return nil, errors.Join(err, driver.Stop())
		}
		plan.launch.Env = screen.env
	}
	browserType := driver.Chromium
	if target.engine == "firefox" {
		browserType = driver.Firefox
	}
	browser, err := browserType.Launch(plan.launch)
	if err != nil {
		screenErr := screen.close()
		return nil, errors.Join(fmt.Errorf("probe: launch %s: %w", target.engine, err), screenErr, driver.Stop())
	}
	opened := &playwrightPage{pw: driver, browser: browser, screen: screen}
	if opened.page, err = browser.NewPage(plan.page); err != nil {
		return nil, errors.Join(fmt.Errorf("probe: page: %w", err), opened.Close())
	}
	if err := opened.Go(url); err != nil {
		return nil, errors.Join(err, opened.Close())
	}
	name := target.engine
	if target.channel != "" {
		name = target.channel
	}
	opened.label = fmt.Sprintf("%s %s on %s", name, browser.Version(), platform())
	return opened, nil
}

// @external: Node's process.platform, which the records name: darwin, linux
func platform() string { return runtime.GOOS }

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
	if p.screen != nil {
		return p.screen.shot(p.page)
	}
	png, err := p.page.Screenshot()
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(png), nil
}

func (p *playwrightPage) Close() error {
	err := p.browser.Close()
	screenErr := p.screen.close()
	return errors.Join(err, screenErr, p.pw.Stop())
}

func (p *playwrightPage) Playwright() playwright.Page { return p.page }

// @external: a virtual X display of the run's own, on a number Xvfb finds free
// (-displayfd); shot crops the page out of the display's pixels, where Firefox says
// its page is (mozInnerScreenX, mozInnerScreenY)
type xvfb struct {
	server  *exec.Cmd
	display string
	env     map[string]string
}

func startXvfb() (*xvfb, error) {
	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	server := exec.Command("Xvfb", "-displayfd", "3", "-screen", "0", "2560x1600x24", "-nolisten", "tcp")
	server.ExtraFiles = []*os.File{writePipe}
	var log bytes.Buffer
	server.Stderr = &log
	if err := server.Start(); err != nil {
		readPipe.Close()
		writePipe.Close()
		return nil, fmt.Errorf("probe: %w", err)
	}
	writePipe.Close()
	number := make(chan string, 1)
	go func() {
		defer readPipe.Close()
		buf := make([]byte, 64)
		var out []byte
		for {
			count, readErr := readPipe.Read(buf)
			out = append(out, buf[:count]...)
			if bytes.Contains(out, []byte("\n")) || readErr != nil {
				number <- strings.TrimSpace(string(out))
				return
			}
		}
	}()
	select {
	case displayNum := <-number:
		if displayNum == "" {
			killErr := kill(server)
			return nil, errors.Join(fmt.Errorf("probe: Xvfb named no display: %s", log.String()), killErr)
		}
		// @external: Firefox on X, not on the desktop's Wayland
		env := map[string]string{"DISPLAY": ":" + displayNum, "GDK_BACKEND": "x11", "MOZ_ENABLE_WAYLAND": "0", "WAYLAND_DISPLAY": ""}
		for _, entry := range os.Environ() {
			key, value, _ := strings.Cut(entry, "=")
			if _, set := env[key]; !set {
				env[key] = value
			}
		}
		delete(env, "WAYLAND_DISPLAY")
		return &xvfb{server: server, display: ":" + displayNum, env: env}, nil
	case <-time.After(10 * time.Second):
		killErr := kill(server)
		<-number
		return nil, errors.Join(fmt.Errorf("probe: Xvfb named no display in 10s: %s", log.String()), killErr)
	}
}

func (x *xvfb) shot(page playwright.Page) (string, error) {
	raw, err := page.Evaluate(`() => [mozInnerScreenX, mozInnerScreenY, innerWidth, innerHeight].map((v) => Math.round(v * devicePixelRatio))`)
	if err != nil {
		return "", err
	}
	var rect [4]int
	encoded, err := json.Marshal(raw)
	if err != nil {
		return "", err
	}
	if err = json.Unmarshal(encoded, &rect); err != nil {
		return "", err
	}
	png, err := exec.Command("import", "-display", x.display, "-window", "root", "-crop", fmt.Sprintf("%dx%d+%d+%d", rect[2], rect[3], rect[0], rect[1]), "+repage", "png:-").Output()
	if err != nil {
		return "", fmt.Errorf("probe: import: %w", err)
	}
	return base64.StdEncoding.EncodeToString(png), nil
}

func (x *xvfb) close() error {
	if x == nil {
		return nil
	}
	return kill(x.server)
}

// @external: Wait after Kill reports the exit the kill caused (an *exec.ExitError), and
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

// @external: WebDriver's code points for the keys a probe presses (ControlOrMeta is
// Meta: safaridriver is the Mac's); a character is its own
var keys = map[string]string{"Tab": "", "Enter": "", "Escape": "", "Alt": "", "Shift": "", "Meta": "", "ControlOrMeta": ""}

// @external: one target of safaridriver: Safari on the Mac, or the iPhone simulator on its runtime
type safariTarget struct {
	simulator bool
}

func (t safariTarget) capabilities() map[string]any {
	if !t.simulator {
		return map[string]any{"browserName": "safari"}
	}
	return map[string]any{"browserName": "safari", "platformName": "iOS", "safari:useSimulator": true, "safari:deviceType": "iPhone", "safari:platformVersion": iosVersion}
}

type safariPage struct {
	label     string
	base, id  string
	client    *http.Client
	simulator bool
	launched  bool
	driver    *exec.Cmd
	unlock    func() error
	// @external: where the pointer is: WebDriver's starts at the window's corner
	pointer [2]float64
}

func safariRunning() bool { return exec.Command("pgrep", "-x", "Safari").Run() == nil }

// @trap: one Safari probe at a time on a host agents share: safaridriver listens on one port, and a
// run quits Safari first, which would end another run's session. A lock left by a run cut off names
// the run that made it; remove it with rm -r /tmp/ciderui-safari.lock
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

// @external: Safari 27 takes no session in a Safari it did not launch ("Safari was not launched for
// automation"): a running one is quit first, whoever launched it
func quitSafari() error {
	if !safariRunning() {
		return nil
	}
	if err := exec.Command("pkill", "-x", "Safari").Run(); err != nil {
		return err
	}
	for i := 0; safariRunning(); i++ {
		if i > 100 {
			return errors.New("Safari did not quit")
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil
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

// @invariant: safariQuits says whether Safari is quit before the session and after it: never the simulator's, which has no
// Safari on the Mac; never with stays.
func safariQuits(simulator, stays bool) bool {
	return !simulator && !stays
}

func retriesOpen(simulator, stays bool) bool {
	return stays && !simulator
}

func viaSafariDriver(target safariTarget, url string, options *Options) (Page, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	unlock, err := lockSafari(safariLock, fmt.Sprintf("pid %d %s", os.Getpid(), cwd))
	if err != nil {
		return nil, fmt.Errorf("probe: %w", err)
	}
	var stays bool
	if options != nil {
		stays = options.SafariStays
	}
	quit := safariQuits(target.simulator, stays)
	// @external: quit launched Safari on close so macOS automatic termination does not leave safaridriver hanging on RWIApplication.
	s := &safariPage{base: "http://localhost:" + strconv.Itoa(safariPort), client: http.DefaultClient, simulator: target.simulator, launched: quit, unlock: unlock}
	if quit {
		if err := quitSafari(); err != nil {
			return nil, errors.Join(err, unlock())
		}
	}
	if err := s.start(); err != nil {
		return nil, errors.Join(err, unlock())
	}
	capabilities := target.capabilities()
	if err := s.open(capabilities, url); err != nil {
		if !retriesOpen(target.simulator, stays) {
			return nil, errors.Join(err, s.Close())
		}
		// @trap: a Safari left by an earlier session can refuse a new one (measured 2026-12-04 on the mini: one that
		// lived through its screen going unseen answered "The session timed out while connecting to a Safari
		// instance"): it is quit, and the session asked once more
		first := errors.Join(err, kill(s.driver))
		if quitErr := quitSafari(); quitErr != nil {
			return nil, errors.Join(first, quitErr, s.Close())
		}
		if startErr := s.start(); startErr != nil {
			return nil, errors.Join(first, startErr, s.Close())
		}
		if err = s.open(capabilities, url); err != nil {
			return nil, errors.Join(first, err, s.Close())
		}
	}
	return s, nil
}

// @external: safaridriver listens on the WebDriver port, one on a host
const safariPort = 4473

// @external: start runs safaridriver, and caffeinate beside it: with the Mac's display asleep a Safari picture came
// back all black (on the air, 2026-11-07), and caffeinate keeps it awake as long as safaridriver runs
func (s *safariPage) start() error {
	s.driver = exec.Command("/usr/bin/safaridriver", "-p", strconv.Itoa(safariPort))
	s.driver.Stdout, s.driver.Stderr = os.Stdout, os.Stderr
	if err := s.driver.Start(); err != nil {
		return fmt.Errorf("probe: %w", err)
	}
	// @external: the caffeinate is not kept: started with -w on safaridriver's pid, it ends when the driver does
	awake := exec.Command("caffeinate", "-du", "-w", strconv.Itoa(s.driver.Process.Pid))
	if err := awake.Start(); err != nil {
		return fmt.Errorf("probe: caffeinate: %w", err)
	}
	return nil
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
	fmt.Println("capabilities:", string(session.Capabilities))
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

func (s *safariPage) Run(expr string) (ojson.Value, error) {
	script := "const done = arguments[arguments.length - 1];\n" + expr + ".then(r => done({ ok: true, undef: r === undefined, r: r === undefined ? '' : JSON.stringify(r) }), e => done({ ok: false, e: String((e && e.stack) || e) }));"
	raw, err := s.wd("POST", s.at("/execute/async"), map[string]any{"script": script, "args": []any{}})
	if err != nil {
		return nil, err
	}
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

// @external: two clicks at the element's middle, at once: the pointer jumps there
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

// @external: Safari 27 turns a timed pointer move into one jump, so move one step per frame.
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
	return png, json.Unmarshal(raw, &png)
}

func (s *safariPage) Close() error {
	var errs []error
	if s.id != "" {
		if _, err := s.wd("DELETE", "/session/"+s.id, nil); err != nil {
			errs = append(errs, fmt.Errorf("delete session: %w", err))
		}
	}
	if err := kill(s.driver); err != nil {
		errs = append(errs, err)
	}
	if s.launched && safariRunning() {
		if err := exec.Command("osascript", "-e", `quit app "Safari"`).Run(); err != nil {
			errs = append(errs, err)
		}
		for i := 0; safariRunning(); i++ {
			if i > 100 {
				errs = append(errs, errors.New("Safari did not quit"))
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	return errors.Join(append(errs, s.unlock())...)
}

func (s *safariPage) Playwright() playwright.Page { return nil }

// Date is now as JavaScript's toISOString writes it, the records' date.
func Date() ojson.String {
	return ojson.String(time.Now().UTC().Format("2006-01-02T15:04:05.000Z"))
}

// Dir is reference/<name>, the probe's own directory.
func Dir(name string) string { return filepath.Join(kit.Root, "reference", name) }

// Record writes reference/<name>/results/<file> as JSON.stringify(v, null, 1) wrote it.
func Record(name, file string, value ojson.Value) error {
	dir := filepath.Join(Dir(name), "results")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, file), ojson.Marshal(value), 0o644)
}

// ErrNoBrowser is returned by Browser when the BROWSER environment variable is unset or empty.
var ErrNoBrowser = errors.New("BROWSER=safari|ios|chrome|chromium|firefox names the browser")

// Browser is the browser BROWSER names, which a probe requires.
func Browser() (string, error) {
	browser := os.Getenv("BROWSER")
	if browser == "" {
		return "", ErrNoBrowser
	}
	return browser, nil
}
