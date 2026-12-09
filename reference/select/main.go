// Command select: BROWSER=safari|chrome|chromium|firefox|ios go run ./reference/select
// MEASURED.md holds its claims and method.
package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
	"github.com/at-least/ciderui/internal/probecmd"
	"github.com/at-least/ciderui/internal/xcuitest"
)

func main() {
	repo, err := kit.FindRepo(".")
	if err != nil {
		os.Exit(probecmd.Finish(false, err))
	}
	held, err := run(repo, os.Getenv("BROWSER"))
	os.Exit(probecmd.Finish(held, err))
}

// each ends with the page sending a report
var simulatorSteps = []string{"Search", "type:mac", "More", "press:Explore"}

// browserName is BROWSER's value
func run(repo kit.Repo, browserName string) (bool, error) {
	browser, err := probe.Browser(browserName)
	if err != nil {
		return false, err
	}
	drive := probe.DriveOf(browser)
	reports := &probe.Reports{}
	raw, err := os.ReadFile(filepath.Join(repo.ReferenceDir("select"), "page.html"))
	if err != nil {
		return false, err
	}
	html := string(raw)
	mux := http.NewServeMux()
	mux.Handle("POST /report", reports)
	mux.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("content-type", "text/html; charset=utf-8")
		if strings.Contains(req.RequestURI, "plain") {
			w.Write([]byte(strings.Replace(html, `<html lang="en">`, `<html lang="en" class="plain">`, 1)))
			return
		}
		w.Write(raw)
	})
	server, origin, err := probe.ServeHandler(mux)
	if err != nil {
		return false, err
	}
	defer server.Close()

	got := ojson.Object{}
	var label, tip string
	if drive == probe.Simulator {
		onIOS := func(path string) (xcuitest.Result, ojson.Array, error) {
			result, tapErr := xcuitest.Taps(os.Environ(), repo, origin+path, simulatorSteps)
			if tapErr != nil {
				fmt.Printf("reported before the failure: %s\n", ojson.Marshal(reports.Take()))
				return xcuitest.Result{}, nil, tapErr
			}
			// the page shows `reported N` once the server answered its Nth POST, and the test
			// waits for that before its next tap: every report has landed by the time Taps returns
			return result, reports.Take(), nil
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
		page, err = probe.Open(browser, origin+"/?plain", &probe.Options{Safari: probe.FreshSafari})
		if err != nil {
			return false, err
		}
		label = page.Label()
		got, err = inBrowser(page, drive, origin)
		err = probecmd.CloseAfter(err, page)
		if err != nil {
			return false, err
		}
	}
	record := ojson.Object{{Key: "browser", Value: ojson.String(label)}, {Key: "date", Value: probe.Date()}}
	if tip != "" {
		record = record.With(ojson.Member{Key: "tip", Value: ojson.String(tip)})
	}
	if err = probe.Record(repo.ResultsDir("select"), browser+".json", record.With(got...)); err != nil {
		return false, err
	}
	how := ""
	if drive == probe.Safari {
		how = " (the search button by its keyboard: Return)"
	}
	fmt.Println(label + how)
	lines, held := probecmd.Lines("", claimsOf(drive, got))
	fmt.Print(lines)
	seen, _ := got.Get("rest").(ojson.Object)
	if len(seen) == 0 {
		seen, _ = got.Get("opened").(ojson.Object)
	}
	fmt.Printf("seen: [user-select, -webkit-user-select] %s; supported %s\n", string(ojson.MarshalCompact(seen.Get("userSelect"))), string(ojson.MarshalCompact(seen.Get("supports"))))
	if !held {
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

func claimsOf(drive probe.Drive, got ojson.Value) []probecmd.Claim {
	if drive == probe.Simulator {
		moved := true
		for _, row := range []ojson.Value{ojson.At(got, "plainMore"), ojson.At(got, "more")} {
			moved = moved && ojson.At(row, "open") == ojson.Bool(false) && ojson.At(row, "moreOpen") == ojson.Bool(true) && !ojson.Is(ojson.At(row, "focus"), "input")
		}
		return []probecmd.Claim{
			{Text: "the search button, tapped, opens its flyout, the focus on its field", OK: ojson.At(got, "opened", "open") == ojson.Bool(true) && ojson.Is(ojson.At(got, "opened", "focus"), "input")},
			{Text: "XCUITest's keyboard types into the field (\"mac\"), the bar's user-select: none over it", OK: ojson.Is(ojson.At(got, "typed", "value"), "mac")},
			{Text: "the link's flyout's button, tapped, closes the search and opens its flyout, the field left", OK: moved},
			{Text: "where the bar can be selected, a long press on the flyout's heading selects its text", OK: trimmedIs(ojson.At(got, "plainExplore", "selection"), "Explore")},
			{Text: "where it cannot, the same long press selects nothing", OK: ojson.Is(ojson.At(got, "explore", "selection"), "")},
		}
	}
	bar := ojson.At(got, "rest", "userSelect", "bar", 0)
	if text, _ := bar.(ojson.String); text == "" {
		bar = ojson.At(got, "rest", "userSelect", "bar", 1)
	}
	has := func(key, text string) bool {
		selection, _ := ojson.At(got, key, "selection").(ojson.String)
		return strings.Contains(string(selection), text)
	}
	return []probecmd.Claim{
		{Text: "the bar computes user-select: none (-webkit-user-select where the browser has no other)", OK: ojson.Is(bar, "none")},
		{Text: "where the bar can be selected, Select All on the page takes the bar's text with the page's", OK: has("plainAll", "Store") && has("plainAll", "Selectable")},
		{Text: "where it cannot, Select All takes the page's text alone", OK: !has("all", "Store") && has("all", "Selectable")},
		{Text: "where the bar can be selected, a double-click on a link's flyout's heading selects its text", OK: trimmedIs(ojson.At(got, "plainExplore", "selection"), "Explore")},
		{Text: "where it cannot, the same double-click selects nothing", OK: ojson.At(got, "more", "moreOpen") == ojson.Bool(true) && ojson.Is(ojson.At(got, "explore", "selection"), "")},
		{Text: "the search button opens its flyout, the focus on its field", OK: ojson.At(got, "opened", "open") == ojson.Bool(true) && ojson.At(got, "opened", "moreOpen") == ojson.Bool(false) && ojson.Is(ojson.At(got, "opened", "focus"), "input")},
		{Text: "where the bar can be selected, a double-click on the search's heading selects its text", OK: trimmedIs(ojson.At(got, "plainHeading", "selection"), "Shortcuts")},
		{Text: "where it cannot, the same double-click selects nothing", OK: ojson.Is(ojson.At(got, "heading", "selection"), "")},
		{Text: "the field clicked, keys typed go into it (\"mac\")", OK: ojson.Is(ojson.At(got, "focused", "focus"), "input") && ojson.Is(ojson.At(got, "typed", "value"), "mac")},
		{Text: "Select All (the command key and A) in the field selects its text whole", OK: ojson.Num(ojson.At(got, "selectedAll", "fieldSelection", 0)) == 0 && ojson.Num(ojson.At(got, "selectedAll", "fieldSelection", 1)) == 3},
	}
}

// a step acts where it has an act, waits ms where they are more than 0, then keeps the page's state under key
// where it has one
type step struct {
	key string
	act func() error
	ms  int
}

func inBrowser(page probe.Page, drive probe.Drive, origin string) (ojson.Object, error) {
	press := func(selector string) func() error {
		return func() error { return drive.Click(page, selector) }
	}
	pressKey := func(chord string) func() error { return func() error { return page.Press(chord) } }
	dblclick := func(selector string) func() error { return func() error { return page.Dblclick(selector) } }
	clear := func() error {
		_, err := page.Run("Promise.resolve((getSelection().removeAllRanges(), true))")
		return err
	}
	got := ojson.Object{}
	for _, taken := range []step{
		{key: "", act: func() error { return page.Size(1440, 900) }, ms: 500},
		{key: "plainAll", act: pressKey("ControlOrMeta+a"), ms: 300},
		{key: "", act: clear, ms: 0},
		{key: "", act: press("#more"), ms: 600},
		{key: "plainExplore", act: dblclick("#explore"), ms: 300},
		{key: "", act: press("#search"), ms: 600},
		{key: "plainHeading", act: dblclick("#heading"), ms: 300},
		{key: "", act: func() error { return page.Go(origin + "/") }, ms: 500},
		{key: "rest", act: nil, ms: 0},
		{key: "all", act: pressKey("ControlOrMeta+a"), ms: 300},
		{key: "", act: clear, ms: 0},
		{key: "more", act: press("#more"), ms: 600},
		{key: "explore", act: dblclick("#explore"), ms: 300},
		{key: "opened", act: press("#search"), ms: 600},
		{key: "heading", act: dblclick("#heading"), ms: 300},
		{key: "focused", act: func() error { return page.Click("#input") }, ms: 300},
		{key: "typed", act: func() error { return page.Type("mac") }, ms: 300},
		{key: "selectedAll", act: pressKey("ControlOrMeta+a"), ms: 300},
	} {
		if taken.act != nil {
			if err := taken.act(); err != nil {
				return nil, err
			}
		}
		if taken.ms > 0 {
			if _, err := page.Run(probe.Wait(taken.ms)); err != nil {
				return nil, err
			}
		}
		if taken.key != "" {
			state, err := page.Run("Promise.resolve(window.cuiState())")
			if err != nil {
				return nil, err
			}
			got = got.With(ojson.Member{Key: taken.key, Value: state})
		}
	}
	return got, nil
}

// String.prototype.trim of value is want; nothing that is no string is, where JavaScript would have thrown
func trimmedIs(value ojson.Value, want string) bool {
	text, ok := value.(ojson.String)
	return ok && strings.TrimSpace(string(text)) == want
}
