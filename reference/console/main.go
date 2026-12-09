// Command console: BROWSER=safari|ios|chrome|chromium|firefox go run ./reference/console
// Do the console parts their tests (internal/harness) hold in Chromium do the same in
// this browser? It builds the pages into a temporary directory of this run's own
// (build.go), removed when the run ends, served on
// 127.0.0.1 (the browsers: internal/probe). Each part in a frame of a
// set width (index.html), so its media queries read the frame's width in every
// browser, a phone's below the window's least width in Safari:
//  1. the tabs' phone row (320: six tabs overflow it in every font) is one
//     row that scrolls sideways, none of its height a scrollbar's;
//  2. not read: the tabs' edge fade, removed by decision 40 (its runs are
//     MEASURED.md's);
//  3. the row's last tab, its start a sliver inside the row (Linux's Inter:
//     3px), focused by script: brought in whole (within 1px), its ring inside
//     the tab where :focus-visible matches;
//  4. the page column: one column at 900; at 1200 the sidebar's 225px
//     column 30px before the page, 40px in, its header and body with no room
//     at their sides; at 1920 the column 1440px wide, centered (240px in);
//
// The result is results/<browser>.json; exits 1 if a claim does not hold.
package main

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/pinned"
	"github.com/at-least/ciderui/internal/probe"
)

type measurements struct {
	tabsRow     ojson.Value
	focus       ojson.Value
	content900  ojson.Value
	content1200 ojson.Value
	content1920 ojson.Value
}

type claimResult struct {
	name  string
	ok    bool
	value ojson.Value
}

func main() {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	allHeld, err := run(pinned.New(cacheDir, os.Environ(), http.DefaultClient))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		if errors.Is(err, probe.ErrNoBrowser) {
			os.Exit(2)
		}
		os.Exit(1)
	}
	if !allHeld {
		os.Exit(1)
	}
}

func contentWindow(id string) string {
	return "document.getElementById(" + string(ojson.Marshal(ojson.String(id))) + ").contentWindow"
}

func run(tools *pinned.Cache) (bool, error) {
	browser, err := probe.Browser(os.Getenv("BROWSER"))
	if err != nil {
		return false, err
	}
	return inOwnDir(func(site string) (bool, error) { return probeSite(tools, browser, site) })
}

// inOwnDir gives use a new empty directory no other run has, and removes it
// and what use left in it once use returns.
func inOwnDir(use func(dir string) (bool, error)) (held bool, err error) {
	dir, err := os.MkdirTemp("", "ciderui-console-")
	if err != nil {
		return false, err
	}
	defer func() {
		if removeErr := os.RemoveAll(dir); err == nil && removeErr != nil {
			held, err = false, removeErr
		}
	}()
	return use(dir)
}

func probeSite(tools *pinned.Cache, browser, site string) (bool, error) {
	if err := writeSite(tools, site); err != nil {
		return false, err
	}
	server, origin, err := probe.Serve(site)
	if err != nil {
		return false, err
	}
	defer server.Close()

	page, err := probe.Open(browser, origin+"/index.html", nil)
	if err != nil {
		return false, err
	}
	label := page.Label()
	fmt.Println(label)
	measured, err := measure(page)
	err = closeAfter(page, err)
	if err != nil {
		return false, err
	}
	results, err := evaluateClaims(measured)
	if err != nil {
		return false, err
	}

	for _, result := range results {
		mark := "ok  "
		if !result.ok {
			mark = "FAIL"
		}
		fmt.Printf("%s %s %s\n", mark, result.name, string(ojson.MarshalCompact(result.value)))
	}
	got, fails := recordOf(browser, label, probe.Date(), results), failed(results)
	if err := probe.Record(kit.ResultsDir("console"), browser+".json", got); err != nil {
		return false, err
	}
	if len(fails) > 0 {
		fmt.Printf("%d failed: %s\n", len(fails), strings.Join(fails, "; "))
		return false, nil
	}
	fmt.Println("all held")
	return true, nil
}

func measure(page probe.Page) (measurements, error) {
	if _, err := page.Run(`(async () => {
    for (const f of document.querySelectorAll('iframe')) {
      if (f.contentDocument?.readyState !== 'complete') await new Promise((r) => f.addEventListener('load', r, { once: true }));
      await f.contentDocument.fonts.ready;
      await Promise.all([...f.contentDocument.images].map((i) => i.decode()));
    }
    return true;
  })()`); err != nil {
		return measurements{}, err
	}

	tabs, _ := frameOf(frames, "tabs", 320)
	tabsRow, err := page.Run(`(async () => {
    const w = ` + contentWindow(tabs.id()) + `;
    const bar = w.document.querySelector('.cui-console-tabs');
    return { wrap: w.getComputedStyle(bar).flexWrap, scrollHeight: bar.scrollHeight, clientHeight: bar.clientHeight, offsetHeight: bar.offsetHeight, scrollWidth: bar.scrollWidth, clientWidth: bar.clientWidth };
  })()`)
	if err != nil {
		return measurements{}, err
	}

	focusValue, err := page.Run(`(async () => {
    const w = ` + contentWindow(tabs.id()) + `;
    const bar = w.document.querySelector('.cui-console-tabs');
    bar.scrollLeft = 0;
    const tab = bar.querySelector('[href="#settings"]');
    tab.focus();
    // read once the row has not moved for 200ms: a focus's scroll may land
    // after the next frame
    for (let last = -1, still = performance.now(); performance.now() - still < 200;) {
      await new Promise((r) => requestAnimationFrame(r));
      if (bar.scrollLeft !== last) [last, still] = [bar.scrollLeft, performance.now()];
    }
    const t = tab.getBoundingClientRect();
    const b = bar.getBoundingClientRect();
    return { focused: w.document.activeElement === tab, focusVisible: tab.matches(':focus-visible'), outlineOffset: w.getComputedStyle(tab).outlineOffset, scrollLeft: bar.scrollLeft, tab: [t.left - b.left, t.right - b.left], row: b.width };
  })()`)
	if err != nil {
		return measurements{}, err
	}

	content := map[int]ojson.Value{}
	for _, f := range frames {
		if f.page != "content" {
			continue
		}
		val, runErr := page.Run(`(async () => {
      const w = ` + contentWindow(f.id()) + `;
      const c = w.document.querySelector('.cui-console-content');
      const s = w.document.querySelector('.cui-console-sidebar');
      const m = w.document.querySelector('.cui-console-content > main');
      const cs = w.getComputedStyle(c);
      const r = (e) => e.getBoundingClientRect();
      return { display: cs.display, columns: cs.gridTemplateColumns, contentLeft: r(c).left, contentWidth: r(c).width, sidebarLeft: r(s).left, sidebarWidth: r(s).width, mainLeft: r(m).left,
        header: w.getComputedStyle(s.querySelector('.cui-console-sidebar-header')).paddingInlineStart, body: w.getComputedStyle(s.querySelector('.cui-console-sidebar-body')).paddingInlineStart };
    })()`)
		if runErr != nil {
			return measurements{}, runErr
		}
		content[f.width] = val
	}

	return measurements{
		tabsRow:     tabsRow,
		focus:       focusValue,
		content900:  content[900],
		content1200: content[1200],
		content1920: content[1920],
	}, nil
}

func evaluateClaims(measured measurements) ([]claimResult, error) {
	focusClaim, err := evaluateFocus(measured.focus)
	if err != nil {
		return nil, err
	}
	return []claimResult{
		evaluateTabsRow(measured.tabsRow),
		focusClaim,
		evaluateContent900(measured.content900),
		evaluateContent1200(measured.content1200),
		evaluateContent1920(measured.content1920),
	}, nil
}

func evaluateTabsRow(row ojson.Value) claimResult {
	ok := isString(get(row, "wrap"), "nowrap") &&
		numberValue(get(row, "scrollHeight")) == numberValue(get(row, "clientHeight")) &&
		numberValue(get(row, "offsetHeight"))-numberValue(get(row, "clientHeight")) <= 1 &&
		numberValue(get(row, "scrollWidth")) > numberValue(get(row, "clientWidth"))
	return claimResult{
		name:  "1 tabs one row, scrolling sideways",
		ok:    ok,
		value: row,
	}
}

func evaluateFocus(focusValue ojson.Value) (claimResult, error) {
	focus, ok := focusValue.(ojson.Object)
	if !ok {
		return claimResult{}, fmt.Errorf("the focus read gave %T", focusValue)
	}
	tabStart := numberValue(get(focus, "tab", 0))
	tabEnd := numberValue(get(focus, "tab", 1))
	rowWidth := numberValue(get(focus, "row"))
	shown := math.Min(tabEnd, rowWidth) - math.Max(tabStart, 0)
	var shownValue ojson.Value = ojson.Null{}
	if !math.IsNaN(shown) && !math.IsInf(shown, 0) {
		shownValue = ojson.Float(shown)
	}
	focus = focus.With(ojson.Member{Key: "shown", Value: shownValue})
	held := truthy(get(focus, "focused")) &&
		shown >= tabEnd-tabStart-1 &&
		(!truthy(get(focus, "focusVisible")) || isString(get(focus, "outlineOffset"), "-2px"))
	return claimResult{
		name:  "3 a tab focused by script: brought in whole, its ring inside where :focus-visible matches",
		ok:    held,
		value: focus,
	}, nil
}

func evaluateContent900(content ojson.Value) claimResult {
	return claimResult{
		name:  "4 page column at 900: one column",
		ok:    !isString(get(content, "display"), "grid"),
		value: content,
	}
}

func evaluateContent1200(content ojson.Value) claimResult {
	ok := isString(get(content, "display"), "grid") &&
		numberValue(get(content, "sidebarLeft")) == 40 &&
		numberValue(get(content, "sidebarWidth")) == 225 &&
		numberValue(get(content, "mainLeft")) == 40+225+30 &&
		isString(get(content, "header"), "0px") &&
		isString(get(content, "body"), "0px")
	return claimResult{
		name:  "4 page column at 1200: the sidebar 225px, 40px in, the page 30px past it, no room at its sides",
		ok:    ok,
		value: content,
	}
}

func evaluateContent1920(content ojson.Value) claimResult {
	ok := numberValue(get(content, "contentLeft")) == 240 &&
		numberValue(get(content, "contentWidth")) == 1440 &&
		numberValue(get(content, "sidebarLeft")) == 280
	return claimResult{
		name:  "4 page column at 1920: 1440px, centered, the sidebar 240px in",
		ok:    ok,
		value: content,
	}
}

func closeAfter(page probe.Page, err error) error {
	if closeErr := page.Close(); err == nil {
		err = closeErr
	}
	return err
}

func get(value ojson.Value, path ...any) ojson.Value {
	for _, step := range path {
		switch key := step.(type) {
		case string:
			obj, ok := value.(ojson.Object)
			if !ok {
				return nil
			}
			value = obj.Get(key)
		case int:
			arr, ok := value.(ojson.Array)
			if !ok || key < 0 || key >= len(arr) {
				return nil
			}
			value = arr[key]
		}
	}
	return value
}

// a number's value; NaN for anything else, so a comparison with what is not
// a number fails as JavaScript's with undefined does
func numberValue(value ojson.Value) float64 {
	raw, ok := value.(ojson.Number)
	if !ok {
		return math.NaN()
	}
	parsed, err := strconv.ParseFloat(string(raw), 64)
	if err != nil {
		return math.NaN()
	}
	return parsed
}

func isString(value ojson.Value, want string) bool {
	have, ok := value.(ojson.String)
	return ok && string(have) == want
}

func truthy(value ojson.Value) bool {
	switch typed := value.(type) {
	case ojson.Bool:
		return bool(typed)
	case ojson.Number:
		parsed := numberValue(typed)
		return parsed != 0 && !math.IsNaN(parsed)
	case ojson.String:
		return typed != ""
	case ojson.Object, ojson.Array:
		return true
	}
	return false
}

func recordOf(browser, label string, date ojson.String, results []claimResult) ojson.Object {
	claims := ojson.Object{}
	for _, result := range results {
		claims = claims.With(ojson.Member{
			Key: result.name,
			Value: ojson.Object{
				{Key: "ok", Value: ojson.Bool(result.ok)},
				{Key: "value", Value: result.value},
			},
		})
	}
	return ojson.Object{
		{Key: "browser", Value: ojson.String(browser)},
		{Key: "date", Value: date},
		{Key: "claims", Value: claims},
		{Key: "label", Value: ojson.String(label)},
	}
}

func failed(results []claimResult) []string {
	var names []string
	for _, result := range results {
		if !result.ok {
			names = append(names, result.name)
		}
	}
	return names
}
