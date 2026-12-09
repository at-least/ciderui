// Command tap: BROWSER=chromium|chrome|firefox|ios go run ./reference/tap
// MEASURED.md holds its claims and method.
package main

import (
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
	"github.com/at-least/ciderui/internal/probecmd"
	"github.com/at-least/ciderui/internal/xcuitest"
	"github.com/mxschmitt/playwright-go"
)

// what is tapped, in order: its id (the DevTools protocol's taps) and its
// label (XCUITest's)
var steps = []struct{ id, label string }{{"plain", "Plain"}, {"gated", "Gated"}, {"elsewhere", "Elsewhere"}, {"menu-button", "Menu"}, {"menu-close", "Close"}}

func main() {
	repo, err := kit.FindRepo(".")
	if err != nil {
		os.Exit(probecmd.Finish(false, err))
	}
	held, err := run(repo, os.Getenv("BROWSER"))
	os.Exit(probecmd.Finish(held, err))
}

const reportWait = 10 * time.Second

func take(reports *probe.Reports, wait time.Duration, id string) (ojson.Value, error) {
	report, ok := reports.Next(wait)
	if !ok {
		return nil, fmt.Errorf("no report %s after tapping %s", wait, id)
	}
	return report, nil
}

// reportAfter is the report the page posted after the tap on id; nil where none came
func reportAfter(reports ojson.Value, id string) ojson.Value {
	all, _ := reports.(ojson.Array)
	for _, report := range all {
		if ojson.Is(ojson.At(report, "after"), id) {
			return report
		}
	}
	return nil
}

func claimsOf(reports ojson.Value) []probecmd.Claim {
	plain, gated, menu, closed := reportAfter(reports, "plain"), reportAfter(reports, "gated"), reportAfter(reports, "menu-button"), reportAfter(reports, "menu-close")
	on := func(report ojson.Value, id string) []ojson.Value {
		var events []ojson.Value
		all, _ := ojson.At(report, "events").(ojson.Array)
		for _, event := range all {
			if ojson.Is(ojson.At(event, "on"), id) {
				events = append(events, event)
			}
		}
		return events
	}
	has := func(events []ojson.Value, typ string, pointer ...string) bool {
		return slices.ContainsFunc(events, func(event ojson.Value) bool {
			return ojson.Is(ojson.At(event, "type"), typ) && ojson.At(event, "trusted") == ojson.Bool(true) && (len(pointer) == 0 || ojson.Is(ojson.At(event, "pointer"), pointer[0]))
		})
	}
	tapped := on(plain, "plain")
	mouse := true
	for _, eventType := range []string{"mouseover", "mousedown", "mouseup", "click"} {
		mouse = mouse && has(tapped, eventType)
	}
	all, _ := reports.(ojson.Array)
	noHover := len(all) > 0
	for _, report := range all {
		noHover = noHover && ojson.At(report, "media", "hover") != ojson.Bool(true) && ojson.At(report, "media", "coarse") == ojson.Bool(true)
	}
	return []probecmd.Claim{
		{Text: "a tap is a touch: its pointerdown and pointerup `touch` and trusted, then mouseover, mousedown, mouseup and a click on the button", OK: has(tapped, "pointerdown", "touch") && has(tapped, "pointerup", "touch") && mouse},
		{Text: "the screen has no hover: (hover: hover) does not match, (pointer: coarse) does", OK: noHover},
		{Text: "the tapped button is left hovered (:hover 800ms on), and a hover rule of its own shows there (apple.com's way: #0076df)", OK: ojson.Truthy(ojson.At(plain, "plain", "hover")) && ojson.Is(ojson.At(plain, "plain", "background"), "rgb(0, 118, 223)")},
		{Text: "a hover behind (hover: hover) does not: the tapped button hovered, at its rest #0071e3 (ciderui's way)", OK: ojson.Truthy(ojson.At(gated, "gated", "hover")) && ojson.Is(ojson.At(gated, "gated", "background"), "rgb(0, 113, 227)")},
		{Text: "no focus ring after a tap: :focus-visible on neither button", OK: plain != nil && gated != nil && !ojson.Truthy(ojson.At(plain, "plain", "focusVisible")) && !ojson.Truthy(ojson.At(gated, "gated", "focusVisible"))},
		{Text: "the menu's button opens its popover by a tap", OK: ojson.At(menu, "menuOpen") == ojson.Bool(true)},
		{Text: "its close button, tapped, closes it", OK: ojson.At(closed, "menuOpen") == ojson.Bool(false)},
	}
}

// browserName is BROWSER's value
func run(repo kit.Repo, browserName string) (bool, error) {
	browser, err := probe.Browser(browserName, "chromium", "chrome", "firefox", "ios")
	if err != nil {
		return false, err
	}
	html, err := os.ReadFile(filepath.Join(repo.ReferenceDir("tap"), "page.html"))
	if err != nil {
		return false, err
	}
	reports := &probe.Reports{}
	mux := http.NewServeMux()
	mux.Handle("POST /report", reports)
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("content-type", "text/html; charset=utf-8")
		w.Write(html)
	})
	server, url, err := probe.ServeHandler(mux)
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
		result, err = xcuitest.Taps(os.Environ(), repo, url, labels)
		if err != nil {
			return false, err
		}
		label, tip = result.Label, result.Tip
		recorded = reports.Take()
	case "firefox":
		recorded, label, err = viaTouchscreen(browser, url, reports)
	default: // chromium and chrome, the rest Browser took
		recorded, label, err = viaDevTools(browser, url, reports)
	}
	if err != nil {
		return false, err
	}
	record := ojson.Object{{Key: "browser", Value: ojson.String(label)}, {Key: "date", Value: probe.Date()}}
	if tip != "" {
		record = record.With(ojson.Member{Key: "tip", Value: ojson.String(tip)})
	}
	if recErr := probe.Record(repo.ResultsDir("tap"), browser+".json", record.With(ojson.Member{Key: "reports", Value: recorded})); recErr != nil {
		return false, recErr
	}

	fmt.Println(label)
	lines, held := probecmd.Lines("", claimsOf(recorded))
	fmt.Print(lines)
	plain, gated, elsewhere := reportAfter(recorded, "plain"), reportAfter(recorded, "gated"), reportAfter(recorded, "elsewhere")
	fmt.Printf("seen: the plain button tapped, focused %s; the gated one tapped, the plain one still hovered %s, the gated one focused %s; somewhere else tapped, the gated one still hovered %s\n",
		text(ojson.At(plain, "plain", "focus")), text(ojson.At(gated, "plain", "hover")), text(ojson.At(gated, "gated", "focus")), text(ojson.At(elsewhere, "gated", "hover")))
	if !held {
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

func viaDevTools(browser, url string, reports *probe.Reports) (recorded ojson.Array, label string, err error) {
	page, err := probe.Open(browser, url, nil)
	if err != nil {
		return nil, "", err
	}
	defer func() { err = probecmd.CloseAfter(err, page) }()
	pwPage := page.Playwright()
	if err = pwPage.SetViewportSize(390, 844); err != nil {
		return nil, "", err
	}
	cdp, err := pwPage.Context().NewCDPSession(pwPage)
	if err != nil {
		return nil, "", err
	}
	touch, err := probe.TouchScreen(cdp)
	if err != nil {
		return nil, "", err
	}
	if _, err = pwPage.Reload(playwright.PageReloadOptions{WaitUntil: playwright.WaitUntilStateLoad}); err != nil {
		return nil, "", err
	}
	for _, step := range steps {
		x, y, stepErr := center(pwPage, step.id)
		if stepErr != nil {
			return nil, "", stepErr
		}
		if stepErr = touch.Tap(x, y); stepErr != nil {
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

func viaTouchscreen(browser, url string, reports *probe.Reports) (recorded ojson.Array, label string, err error) {
	page, err := probe.Open(browser, url, &probe.Options{
		Page: &playwright.BrowserNewPageOptions{Viewport: &playwright.Size{Width: 390, Height: 844}, HasTouch: playwright.Bool(true)},
	})
	if err != nil {
		return nil, "", err
	}
	defer func() { err = probecmd.CloseAfter(err, page) }()
	pwPage := page.Playwright()
	for _, step := range steps {
		x, y, stepErr := center(pwPage, step.id)
		if stepErr != nil {
			return nil, "", stepErr
		}
		// playwright-go's Touchscreen.Tap takes whole pixels
		if stepErr = pwPage.Touchscreen().Tap(int(math.Round(x)), int(math.Round(y))); stepErr != nil {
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

// text is value as the page would print it, undefined where it is none
func text(value ojson.Value) string {
	switch value := value.(type) {
	case nil, ojson.Null:
		return "undefined"
	case ojson.String:
		return string(value)
	}
	return string(ojson.MarshalCompact(value))
}
