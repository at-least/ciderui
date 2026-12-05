// Command tap: BROWSER=chromium|chrome|firefox|ios go run ./reference/tap
// MEASURED.md holds its claims and method.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
	"github.com/at-least/ciderui/internal/xcuitest"
	"github.com/mxschmitt/playwright-go"
)

// @invariant: what is tapped, in order: its id (the DevTools protocol's taps) and its
// label (XCUITest's)
var steps = []struct{ id, label string }{{"plain", "Plain"}, {"gated", "Gated"}, {"elsewhere", "Elsewhere"}, {"menu-button", "Menu"}, {"menu-close", "Close"}}

func main() {
	pass, err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		if errors.Is(err, probe.ErrNoBrowser) {
			os.Exit(2)
		}
		os.Exit(1)
	}
	if !pass {
		os.Exit(1)
	}
}

// @invariant: what the page sent to /report, in the order it came
type reports struct {
	mu     sync.Mutex
	values ojson.Array
}

func (r *reports) all() ojson.Array {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append(ojson.Array{}, r.values...)
}

// @invariant: the page's report of the i-th tap
func (r *reports) reported(i int, id string) error {
	for attempt := 0; len(r.all()) < i+1; attempt++ {
		if attempt == 100 {
			return fmt.Errorf("no report 10s after tapping %s", id)
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil
}

type claim struct {
	name string
	ok   bool
}

func claimsOf(recorded []any) []claim {
	plain, gated, menu, closed := at(recorded, 0), at(recorded, 1), at(recorded, 3), at(recorded, 4)
	on := func(rep any, id string) []any {
		var events []any
		for _, event := range list(at(rep, "events")) {
			if at(event, "on") == id {
				events = append(events, event)
			}
		}
		return events
	}
	has := func(events []any, typ string, pointer ...string) bool {
		return slices.ContainsFunc(events, func(event any) bool {
			return at(event, "type") == typ && at(event, "trusted") == true && (len(pointer) == 0 || at(event, "pointer") == pointer[0])
		})
	}
	tapped := on(plain, "plain")
	mouse := true
	for _, eventType := range []string{"mouseover", "mousedown", "mouseup", "click"} {
		mouse = mouse && has(tapped, eventType)
	}
	noHover := true
	for _, rep := range recorded {
		noHover = noHover && at(rep, "media", "hover") != true && at(rep, "media", "coarse") == true
	}
	return []claim{
		{name: "a tap is a touch: its pointerdown and pointerup `touch` and trusted, then mouseover, mousedown, mouseup and a click on the button", ok: has(tapped, "pointerdown", "touch") && has(tapped, "pointerup", "touch") && mouse},
		{name: "the screen has no hover: (hover: hover) does not match, (pointer: coarse) does", ok: noHover},
		{name: "the tapped button is left hovered (:hover 800ms on), and a hover rule of its own shows there (apple.com's way: #0076df)", ok: truthy(at(plain, "plain", "hover")) && at(plain, "plain", "background") == "rgb(0, 118, 223)"},
		{name: "a hover behind (hover: hover) does not: the tapped button hovered, at its rest #0071e3 (ciderui's way)", ok: truthy(at(gated, "gated", "hover")) && at(gated, "gated", "background") == "rgb(0, 113, 227)"},
		{name: "no focus ring after a tap: :focus-visible on neither button", ok: !truthy(at(plain, "plain", "focusVisible")) && !truthy(at(gated, "gated", "focusVisible"))},
		{name: "the menu's button opens its popover by a tap", ok: at(menu, "after") == "menu-button" && at(menu, "menuOpen") == true},
		{name: "its close button, tapped, closes it", ok: at(closed, "after") == "menu-close" && at(closed, "menuOpen") == false},
	}
}

func run() (bool, error) {
	browser, err := probe.Browser()
	if err != nil {
		return false, err
	}
	html, err := os.ReadFile(filepath.Join(probe.Dir("tap"), "page.html"))
	if err != nil {
		return false, err
	}
	sent := &reports{mu: sync.Mutex{}, values: nil}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return false, err
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.RequestURI == "/report" {
			body, reqErr := io.ReadAll(r.Body)
			if reqErr != nil {
				http.Error(w, reqErr.Error(), http.StatusBadRequest)
				return
			}
			val, reqErr := ojson.Parse(body)
			if reqErr != nil {
				http.Error(w, reqErr.Error(), http.StatusBadRequest)
				return
			}
			sent.mu.Lock()
			sent.values = append(sent.values, val)
			sent.mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("content-type", "text/html; charset=utf-8")
		w.Write(html)
	})}
	var serving sync.WaitGroup
	serving.Add(1)
	go func() {
		defer serving.Done()
		if serveErr := server.Serve(listener); !errors.Is(serveErr, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, "serve:", serveErr)
		}
	}()
	defer func() {
		server.Close()
		serving.Wait()
	}()
	tcpAddr, isTCP := listener.Addr().(*net.TCPAddr)
	if !isTCP {
		return false, fmt.Errorf("listen addr: %T", listener.Addr())
	}
	url := fmt.Sprintf("http://127.0.0.1:%d/", tcpAddr.Port)

	var label, tip string
	switch browser {
	case "ios":
		var labels []string
		for _, step := range steps {
			labels = append(labels, step.label)
		}
		var result xcuitest.Result
		result, err = xcuitest.Taps(url, labels)
		if err != nil {
			return false, err
		}
		label, tip = result.Label, result.Tip
	case "firefox":
		label, err = viaTouchscreen(browser, url, sent)
	default:
		label, err = viaDevTools(browser, url, sent)
	}
	if err != nil {
		return false, err
	}
	all := sent.all()
	record := ojson.Object{{Key: "browser", Value: ojson.String(label)}, {Key: "date", Value: probe.Date()}}
	if tip != "" {
		record = record.With(ojson.Member{Key: "tip", Value: ojson.String(tip)})
	}
	if recErr := probe.Record("tap", browser+".json", record.With(ojson.Member{Key: "reports", Value: all})); recErr != nil {
		return false, recErr
	}

	parsedAll, err := js(all)
	if err != nil {
		return false, err
	}
	recorded := list(parsedAll)
	claims := claimsOf(recorded)
	fmt.Println(label)
	pass := true
	for _, item := range claims {
		pass = pass && item.ok
		mark := "ok  "
		if !item.ok {
			mark = "FAIL"
		}
		fmt.Printf("%s %s\n", mark, item.name)
	}
	// @invariant: what is recorded beside the claims: where the hover goes with the next tap,
	// and the focus a tap gives
	fmt.Printf("seen: the plain button tapped, focused %s; the gated one tapped, the plain one still hovered %s, the gated one focused %s; somewhere else tapped, the gated one still hovered %s\n",
		text(at(recorded, 0, "plain", "focus")), text(at(recorded, 1, "plain", "hover")), text(at(recorded, 1, "gated", "focus")), text(at(recorded, 2, "gated", "hover")))
	if !pass {
		fmt.Println(string(ojson.Marshal(all)))
		fmt.Println("FAIL")
		return false, nil
	}
	fmt.Println("PASS")
	return true, nil
}

func center(page playwright.Page, id string) (float64, float64, error) {
	box, err := page.Locator("#" + id).BoundingBox()
	if err != nil {
		return 0, 0, err
	}
	return box.X + box.Width/2, box.Y + box.Height/2, nil
}

func viaDevTools(browser, url string, sent *reports) (label string, err error) {
	page, err := probe.Open(browser, url, nil)
	if err != nil {
		return "", err
	}
	defer func() {
		if cerr := page.Close(); err == nil {
			err = cerr
		}
	}()
	pw := page.Playwright()
	if err = pw.SetViewportSize(390, 844); err != nil {
		return "", err
	}
	cdp, err := pw.Context().NewCDPSession(pw)
	if err != nil {
		return "", err
	}
	if _, err = cdp.Send("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5}); err != nil {
		return "", err
	}
	if _, err = pw.Reload(playwright.PageReloadOptions{WaitUntil: playwright.WaitUntilStateLoad}); err != nil {
		return "", err
	}
	for i, step := range steps {
		x, y, stepErr := center(pw, step.id)
		if stepErr != nil {
			return "", stepErr
		}
		// @trap: plain maps and []any down to the leaves: playwright-go's argument
		// serializer panics on any other map
		if _, stepErr = cdp.Send("Input.dispatchTouchEvent", map[string]any{"type": "touchStart", "touchPoints": []any{map[string]any{"x": x, "y": y}}}); stepErr != nil {
			return "", stepErr
		}
		if _, stepErr = cdp.Send("Input.dispatchTouchEvent", map[string]any{"type": "touchEnd", "touchPoints": []any{}}); stepErr != nil {
			return "", stepErr
		}
		if stepErr = sent.reported(i, step.id); stepErr != nil {
			return "", stepErr
		}
	}
	return page.Label() + ", the DevTools protocol's touch events", nil
}

func viaTouchscreen(browser, url string, sent *reports) (label string, err error) {
	page, err := probe.Open(browser, url, &probe.Options{
		Page: &playwright.BrowserNewPageOptions{Viewport: &playwright.Size{Width: 390, Height: 844}, HasTouch: playwright.Bool(true)},
	})
	if err != nil {
		return "", err
	}
	defer func() {
		if cerr := page.Close(); err == nil {
			err = cerr
		}
	}()
	pw := page.Playwright()
	for i, step := range steps {
		x, y, stepErr := center(pw, step.id)
		if stepErr != nil {
			return "", stepErr
		}
		// @trap: playwright-go's Touchscreen.Tap takes whole pixels where Node's took the
		// box's exact middle: rounded to the nearest
		if stepErr = pw.Touchscreen().Tap(int(math.Round(x)), int(math.Round(y))); stepErr != nil {
			return "", stepErr
		}
		if stepErr = sent.reported(i, step.id); stepErr != nil {
			return "", stepErr
		}
	}
	return page.Label() + ", Playwright's touchscreen taps", nil
}

func text(value any) string {
	switch value := value.(type) {
	case nil:
		return "undefined"
	case string:
		return value
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(encoded)
}

func truthy(value any) bool {
	switch value := value.(type) {
	case nil:
		return false
	case bool:
		return value
	case string:
		return value != ""
	case float64:
		return value != 0 && !math.IsNaN(value)
	}
	return true
}

func js(value ojson.Value) (any, error) {
	var decoded any
	if value != nil {
		if err := json.Unmarshal(ojson.Marshal(value), &decoded); err != nil {
			return nil, err
		}
	}
	return decoded, nil
}

func at(value any, path ...any) any {
	for _, step := range path {
		switch step := step.(type) {
		case string:
			obj, _ := value.(map[string]any)
			value = obj[step]
		case int:
			items, _ := value.([]any)
			if step < 0 || step >= len(items) {
				return nil
			}
			value = items[step]
		}
	}
	return value
}

func list(value any) []any {
	items, _ := value.([]any)
	return items
}
