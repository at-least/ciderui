// Command tap: BROWSER=chromium|chrome|firefox|ios go run ./reference/tap
// MEASURED.md holds its claims and method.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
	"github.com/at-least/ciderui/internal/xcuitest"
	"github.com/mxschmitt/playwright-go"
)

// what is tapped, in order: its id (the DevTools protocol's taps) and its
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

const reportWait = 10 * time.Second

func take(reports <-chan ojson.Value, wait time.Duration, id string) (ojson.Value, error) {
	select {
	case report := <-reports:
		return report, nil
	case <-time.After(wait):
		return nil, fmt.Errorf("no report %s after tapping %s", wait, id)
	}
}

// arrived takes each report the page has sent, waiting for none
func arrived(reports <-chan ojson.Value) ojson.Array {
	taken := ojson.Array{}
	for len(reports) > 0 {
		taken = append(taken, <-reports)
	}
	return taken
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
	browser, err := probe.Browser(os.Getenv("BROWSER"))
	if err != nil {
		return false, err
	}
	html, err := os.ReadFile(filepath.Join(kit.ReferenceDir("tap"), "page.html"))
	if err != nil {
		return false, err
	}
	reports := make(chan ojson.Value, len(steps))
	server, url, err := probe.ServeHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
			reports <- val
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("content-type", "text/html; charset=utf-8")
		w.Write(html)
	}))
	if err != nil {
		return false, err
	}
	defer server.Close()

	var label, tip string
	var recorded ojson.Array
	switch browser {
	case "ios":
		var labels []string
		for _, step := range steps {
			labels = append(labels, step.label)
		}
		var result xcuitest.Result
		result, err = xcuitest.Taps(os.Environ(), url, labels)
		if err != nil {
			return false, err
		}
		label, tip = result.Label, result.Tip
		recorded = arrived(reports)
	case "firefox":
		recorded, label, err = viaTouchscreen(browser, url, reports)
	default:
		recorded, label, err = viaDevTools(browser, url, reports)
	}
	if err != nil {
		return false, err
	}
	record := ojson.Object{{Key: "browser", Value: ojson.String(label)}, {Key: "date", Value: probe.Date()}}
	if tip != "" {
		record = record.With(ojson.Member{Key: "tip", Value: ojson.String(tip)})
	}
	if recErr := probe.Record(kit.ResultsDir("tap"), browser+".json", record.With(ojson.Member{Key: "reports", Value: recorded})); recErr != nil {
		return false, recErr
	}

	parsedAll, err := js(recorded)
	if err != nil {
		return false, err
	}
	decoded := list(parsedAll)
	claims := claimsOf(decoded)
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
	// what is recorded beside the claims: where the hover goes with the next tap,
	// and the focus a tap gives
	fmt.Printf("seen: the plain button tapped, focused %s; the gated one tapped, the plain one still hovered %s, the gated one focused %s; somewhere else tapped, the gated one still hovered %s\n",
		text(at(decoded, 0, "plain", "focus")), text(at(decoded, 1, "plain", "hover")), text(at(decoded, 1, "gated", "focus")), text(at(decoded, 2, "gated", "hover")))
	if !pass {
		fmt.Println(string(ojson.Marshal(recorded)))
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

func viaDevTools(browser, url string, reports <-chan ojson.Value) (recorded ojson.Array, label string, err error) {
	page, err := probe.Open(browser, url, nil)
	if err != nil {
		return nil, "", err
	}
	defer func() {
		if cerr := page.Close(); err == nil {
			err = cerr
		}
	}()
	pw := page.Playwright()
	if err = pw.SetViewportSize(390, 844); err != nil {
		return nil, "", err
	}
	cdp, err := pw.Context().NewCDPSession(pw)
	if err != nil {
		return nil, "", err
	}
	if err = probe.TouchScreen(cdp); err != nil {
		return nil, "", err
	}
	if _, err = pw.Reload(playwright.PageReloadOptions{WaitUntil: playwright.WaitUntilStateLoad}); err != nil {
		return nil, "", err
	}
	for _, step := range steps {
		x, y, stepErr := center(pw, step.id)
		if stepErr != nil {
			return nil, "", stepErr
		}
		if stepErr = probe.TouchTap(cdp, x, y); stepErr != nil {
			return nil, "", stepErr
		}
		report, stepErr := take(reports, reportWait, step.id)
		if stepErr != nil {
			return nil, "", stepErr
		}
		recorded = append(recorded, report)
	}
	return recorded, page.Label() + ", the DevTools protocol's touch events", nil
}

func viaTouchscreen(browser, url string, reports <-chan ojson.Value) (recorded ojson.Array, label string, err error) {
	page, err := probe.Open(browser, url, &probe.Options{
		Page: &playwright.BrowserNewPageOptions{Viewport: &playwright.Size{Width: 390, Height: 844}, HasTouch: playwright.Bool(true)},
	})
	if err != nil {
		return nil, "", err
	}
	defer func() {
		if cerr := page.Close(); err == nil {
			err = cerr
		}
	}()
	pw := page.Playwright()
	for _, step := range steps {
		x, y, stepErr := center(pw, step.id)
		if stepErr != nil {
			return nil, "", stepErr
		}
		// playwright-go's Touchscreen.Tap takes whole pixels where Node's took the
		// box's exact middle: rounded to the nearest
		if stepErr = pw.Touchscreen().Tap(int(math.Round(x)), int(math.Round(y))); stepErr != nil {
			return nil, "", stepErr
		}
		report, stepErr := take(reports, reportWait, step.id)
		if stepErr != nil {
			return nil, "", stepErr
		}
		recorded = append(recorded, report)
	}
	return recorded, page.Label() + ", Playwright's touchscreen taps", nil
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
