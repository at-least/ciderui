// Command select: BROWSER=safari|chrome|chromium|firefox|ios go run ./reference/select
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
	"strings"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
	"github.com/at-least/ciderui/internal/xcuitest"
)

func main() {
	passed, err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		if errors.Is(err, probe.ErrNoBrowser) {
			os.Exit(2)
		}
		os.Exit(1)
	}
	if !passed {
		os.Exit(1)
	}
}

type drive uint8

const (
	pointer drive = iota
	keyboard
	simulator
)

func driveOf(browser string) drive {
	switch browser {
	case "ios":
		return simulator
	case "safari":
		return keyboard
	}
	return pointer
}

// the taps the simulator's test makes on each page, in order: each ends with the page sending a report
var simulatorSteps = []string{"Search", "type:mac", "More", "press:Explore"}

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

func run() (bool, error) {
	browser, err := probe.Browser(os.Getenv("BROWSER"))
	if err != nil {
		return false, err
	}
	d := driveOf(browser)
	reports := make(chan ojson.Value, len(simulatorSteps))
	raw, err := os.ReadFile(filepath.Join(kit.ReferenceDir("select"), "page.html"))
	if err != nil {
		return false, err
	}
	html := string(raw)
	server, origin, err := probe.ServeHandler(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method == http.MethodPost && req.RequestURI == "/report" {
			body, reqErr := io.ReadAll(req.Body)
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
		if strings.Contains(req.RequestURI, "plain") {
			w.Write([]byte(strings.Replace(html, `<html lang="en">`, `<html lang="en" class="plain">`, 1)))
			return
		}
		w.Write(raw)
	}))
	if err != nil {
		return false, err
	}
	defer server.Close()

	got := ojson.Object{}
	var label, tip string
	if d == simulator {
		// the same steps on each page, each on a simulator of its own
		onIOS := func(path string) (xcuitest.Result, ojson.Array, error) {
			result, tapErr := xcuitest.Taps(os.Environ(), origin+path, simulatorSteps)
			if tapErr != nil {
				fmt.Printf("reported before the failure: %s\n", ojson.Marshal(arrived(reports)))
				return xcuitest.Result{}, nil, tapErr
			}
			// the page shows `reported N` once the server answered its Nth POST, and the test
			// waits for that before its next tap: every report has landed by the time Taps returns
			return result, arrived(reports), nil
		}
		_, plain, plainErr := onIOS("/?plain")
		if plainErr != nil {
			return false, plainErr
		}
		got, err = put(got, []string{"plainOpened", "plainTyped", "plainMore", "plainExplore"}, plain)
		if err != nil {
			return false, err
		}
		result, bar, barErr := onIOS("/")
		if barErr != nil {
			return false, barErr
		}
		label, tip = result.Label, result.Tip
		got, err = put(got, []string{"opened", "typed", "more", "explore"}, bar)
		if err != nil {
			return false, err
		}
	} else {
		var page probe.Page
		page, err = probe.Open(browser, origin+"/?plain", nil)
		if err != nil {
			return false, err
		}
		label = page.Label()
		err = inBrowser(page, d, origin, &got)
		if cerr := page.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return false, err
		}
	}
	record := ojson.Object{{Key: "browser", Value: ojson.String(label)}, {Key: "date", Value: probe.Date()}}
	if tip != "" {
		record = record.With(ojson.Member{Key: "tip", Value: ojson.String(tip)})
	}
	if err = probe.Record(kit.ResultsDir("select"), browser+".json", record.With(got...)); err != nil {
		return false, err
	}

	parsed, err := js(got)
	if err != nil {
		return false, err
	}
	claims := claimsOf(d, parsed)
	how := ""
	if d == keyboard {
		how = " (the search button by its keyboard: Return)"
	}
	fmt.Println(label + how)
	pass := true
	for _, item := range claims {
		pass = pass && item.ok
		mark := "ok  "
		if !item.ok {
			mark = "FAIL"
		}
		fmt.Printf("%s %s\n", mark, item.name)
	}
	seen, _ := got.Get("rest").(ojson.Object)
	if len(seen) == 0 {
		seen, _ = got.Get("opened").(ojson.Object)
	}
	fmt.Printf("seen: [user-select, -webkit-user-select] %s; supported %s\n", string(ojson.MarshalCompact(seen.Get("userSelect"))), string(ojson.MarshalCompact(seen.Get("supports"))))
	if !pass {
		fmt.Println(string(ojson.Marshal(got)))
		fmt.Println("FAIL")
		return false, nil
	}
	fmt.Println("PASS")
	return true, nil
}

func put(dst ojson.Object, keys []string, values ojson.Array) (ojson.Object, error) {
	if len(values) != len(keys) {
		return nil, fmt.Errorf("reported %d values for %d keys (%s)", len(values), len(keys), strings.Join(keys, ", "))
	}
	out := dst
	for i, key := range keys {
		out = out.With(ojson.Member{Key: key, Value: values[i]})
	}
	return out, nil
}

func claimsOf(d drive, parsed any) []claim {
	if d == simulator {
		moved := true
		for _, row := range []any{at(parsed, "plainMore"), at(parsed, "more")} {
			moved = moved && at(row, "open") == false && at(row, "moreOpen") == true && at(row, "focus") != "input"
		}
		return []claim{
			{name: "the search button, tapped, opens its flyout, the focus on its field", ok: at(parsed, "opened", "open") == true && at(parsed, "opened", "focus") == "input"},
			{name: "XCUITest's keyboard types into the field (\"mac\"), the bar's user-select: none over it", ok: at(parsed, "typed", "value") == "mac"},
			{name: "the link's flyout's button, tapped, closes the search and opens its flyout, the field left", ok: moved},
			{name: "where the bar can be selected, a long press on the flyout's heading selects its text", ok: trim(at(parsed, "plainExplore", "selection")) == "Explore"},
			{name: "where it cannot, the same long press selects nothing", ok: at(parsed, "explore", "selection") == ""},
		}
	}
	bar := at(parsed, "rest", "userSelect", "bar", 0)
	if str, _ := bar.(string); str == "" {
		bar = at(parsed, "rest", "userSelect", "bar", 1)
	}
	has := func(key, text string) bool {
		sel, _ := at(parsed, key, "selection").(string)
		return strings.Contains(sel, text)
	}
	return []claim{
		{name: "the bar computes user-select: none (-webkit-user-select where the browser has no other)", ok: bar == "none"},
		{name: "where the bar can be selected, Select All on the page takes the bar's text with the page's", ok: has("plainAll", "Store") && has("plainAll", "Selectable")},
		{name: "where it cannot, Select All takes the page's text alone", ok: !has("all", "Store") && has("all", "Selectable")},
		{name: "where the bar can be selected, a double-click on a link's flyout's heading selects its text", ok: trim(at(parsed, "plainExplore", "selection")) == "Explore"},
		{name: "where it cannot, the same double-click selects nothing", ok: at(parsed, "more", "moreOpen") == true && at(parsed, "explore", "selection") == ""},
		{name: "the search button opens its flyout, the focus on its field", ok: at(parsed, "opened", "open") == true && at(parsed, "opened", "moreOpen") == false && at(parsed, "opened", "focus") == "input"},
		{name: "where the bar can be selected, a double-click on the search's heading selects its text", ok: trim(at(parsed, "plainHeading", "selection")) == "Shortcuts"},
		{name: "where it cannot, the same double-click selects nothing", ok: at(parsed, "heading", "selection") == ""},
		{name: "the field clicked, keys typed go into it (\"mac\")", ok: at(parsed, "focused", "focus") == "input" && at(parsed, "typed", "value") == "mac"},
		{name: "Select All (the command key and A) in the field selects its text whole", ok: number(at(parsed, "selectedAll", "fieldSelection", 0)) == 0 && number(at(parsed, "selectedAll", "fieldSelection", 1)) == 3},
	}
}

func readState(page probe.Page) (ojson.Value, error) {
	return page.Run("Promise.resolve(window.cuiState())")
}

func actAndWait(page probe.Page, act func() error, ms int) error {
	if err := act(); err != nil {
		return err
	}
	_, err := page.Run(probe.Wait(ms))
	return err
}

type step struct {
	key string
	act func() error
	ms  int
}

func recordStep(page probe.Page, out *ojson.Object, taken step) error {
	if err := actAndWait(page, taken.act, taken.ms); err != nil {
		return err
	}
	val, err := readState(page)
	if err != nil {
		return err
	}
	*out = out.With(ojson.Member{Key: taken.key, Value: val})
	return nil
}

func inBrowser(page probe.Page, d drive, origin string, got *ojson.Object) error {
	if err := page.Size(1440, 900); err != nil {
		return err
	}
	// a button: by Return in Safari, else clicked
	press := func(selector string) func() error {
		return func() error {
			if d == keyboard {
				if _, err := page.Run(fmt.Sprintf("Promise.resolve((document.querySelector('%s').focus(), true))", selector)); err != nil {
					return err
				}
				return page.Press("Enter")
			}
			return page.Click(selector)
		}
	}
	pressKey := func(chord string) func() error { return func() error { return page.Press(chord) } }
	dblclick := func(selector string) func() error { return func() error { return page.Dblclick(selector) } }
	clear := func() error {
		_, err := page.Run("Promise.resolve((getSelection().removeAllRanges(), true))")
		return err
	}
	if _, err := page.Run(probe.Wait(500)); err != nil {
		return err
	}
	// the bar selectable
	if err := recordStep(page, got, step{key: "plainAll", act: pressKey("ControlOrMeta+a"), ms: 300}); err != nil {
		return err
	}
	if err := clear(); err != nil {
		return err
	}
	if err := actAndWait(page, press("#more"), 600); err != nil {
		return err
	}
	if err := recordStep(page, got, step{key: "plainExplore", act: dblclick("#explore"), ms: 300}); err != nil {
		return err
	}
	if err := actAndWait(page, press("#search"), 600); err != nil {
		return err
	}
	if err := recordStep(page, got, step{key: "plainHeading", act: dblclick("#heading"), ms: 300}); err != nil {
		return err
	}
	// the bar not selectable
	if err := page.Go(origin + "/"); err != nil {
		return err
	}
	if _, err := page.Run(probe.Wait(500)); err != nil {
		return err
	}
	rest, err := readState(page)
	if err != nil {
		return err
	}
	*got = got.With(ojson.Member{Key: "rest", Value: rest})
	if err := recordStep(page, got, step{key: "all", act: pressKey("ControlOrMeta+a"), ms: 300}); err != nil {
		return err
	}
	if err := clear(); err != nil {
		return err
	}
	for _, taken := range []step{
		{"more", press("#more"), 600},
		{"explore", dblclick("#explore"), 300},
		{"opened", press("#search"), 600},
		{"heading", dblclick("#heading"), 300},
		{"focused", func() error { return page.Click("#input") }, 300},
		{"typed", func() error { return page.Type("mac") }, 300},
		{"selectedAll", pressKey("ControlOrMeta+a"), 300},
	} {
		if err := recordStep(page, got, taken); err != nil {
			return err
		}
	}
	return nil
}

// String.prototype.trim of a string; undefined (nil) where it is none,
// where JavaScript would have thrown
func trim(val any) any {
	str, ok := val.(string)
	if !ok {
		return nil
	}
	return strings.TrimSpace(str)
}

func js(val ojson.Value) (any, error) {
	var decoded any
	if val != nil {
		if err := json.Unmarshal(ojson.Marshal(val), &decoded); err != nil {
			return nil, err
		}
	}
	return decoded, nil
}

func at(val any, path ...any) any {
	for _, seg := range path {
		switch key := seg.(type) {
		case string:
			obj, _ := val.(map[string]any)
			val = obj[key]
		case int:
			arr, _ := val.([]any)
			if key < 0 || key >= len(arr) {
				return nil
			}
			val = arr[key]
		default:
			return nil
		}
	}
	return val
}

// NaN where val is no number, so every comparison with it is false, as
// with undefined in JavaScript
func number(val any) float64 {
	parsed, ok := val.(float64)
	if !ok {
		return math.NaN()
	}
	return parsed
}
