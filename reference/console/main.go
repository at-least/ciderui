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
	"fmt"
	"math"
	"net/http"
	"os"
	"strings"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/pinned"
	"github.com/at-least/ciderui/internal/probe"
	"github.com/at-least/ciderui/internal/probecmd"
)

// what measure read: each frame's reading by its id (the tabs' row, a content's column), and the tab focused in the
// tabs' frame
type measurements struct {
	frames map[string]ojson.Value
	focus  ojson.Value
}

type claimResult struct {
	name  string
	ok    bool
	value ojson.Value
}

func main() {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		os.Exit(probecmd.Finish(false, err))
	}
	repo, err := kit.FindRepo(".")
	if err != nil {
		os.Exit(probecmd.Finish(false, err))
	}
	held, err := run(repo, pinned.New(cacheDir, os.Environ(), http.DefaultClient), os.Getenv("BROWSER"), os.TempDir())
	os.Exit(probecmd.Finish(held, err))
}

func contentWindow(id string) string {
	return "document.getElementById(" + string(ojson.Marshal(ojson.String(id))) + ").contentWindow"
}

// browserName is BROWSER's value; the site is written in a directory of its own under tmp
func run(repo kit.Repo, tools *pinned.Cache, browserName, tmp string) (bool, error) {
	browser, err := probe.Browser(browserName)
	if err != nil {
		return false, err
	}
	return inOwnDir(tmp, func(site string) (bool, error) { return probeSite(repo, tools, browser, site) })
}

// inOwnDir gives use a new empty directory under parent no other run has, and removes it
// and what use left in it once use returns.
func inOwnDir(parent string, use func(dir string) (bool, error)) (held bool, err error) {
	dir, err := os.MkdirTemp(parent, "ciderui-console-")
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

func probeSite(repo kit.Repo, tools *pinned.Cache, browser, site string) (bool, error) {
	if err := writeSite(repo, tools, site); err != nil {
		return false, err
	}
	server, origin, err := probe.Serve(site)
	if err != nil {
		return false, err
	}
	defer server.Close()

	page, err := probe.Open(browser, origin+"/index.html", &probe.Options{Safari: probe.FreshSafari})
	if err != nil {
		return false, err
	}
	label := page.Label()
	fmt.Println(label)
	measured, err := measure(page)
	err = probecmd.CloseAfter(err, page)
	if err != nil {
		return false, err
	}
	results, err := evaluateClaims(measured)
	if err != nil {
		return false, err
	}

	claims := make([]probecmd.Claim, 0, len(results))
	for _, result := range results {
		claims = append(claims, probecmd.Claim{Text: result.name + " " + string(ojson.MarshalCompact(result.value)), OK: result.ok})
	}
	lines, _ := probecmd.Lines("", claims)
	fmt.Print(lines)
	got, fails := recordOf(browser, label, probe.Date(), results), failed(results)
	if err := probe.Record(repo.ResultsDir("console"), browser+".json", got); err != nil {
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

	measured := measurements{frames: map[string]ojson.Value{}, focus: nil}
	for _, f := range frames {
		switch f.page {
		case "tabs":
			row, err := page.Run(`(async () => {
    const w = ` + contentWindow(f.id()) + `;
    const bar = w.document.querySelector('.cui-console-tabs');
    return { wrap: w.getComputedStyle(bar).flexWrap, scrollHeight: bar.scrollHeight, clientHeight: bar.clientHeight, offsetHeight: bar.offsetHeight, scrollWidth: bar.scrollWidth, clientWidth: bar.clientWidth };
  })()`)
			if err != nil {
				return measurements{}, err
			}
			measured.frames[f.id()] = row
			focus, err := page.Run(`(async () => {
    const w = ` + contentWindow(f.id()) + `;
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
			measured.focus = focus
		case "content":
			column, err := page.Run(`(async () => {
      const w = ` + contentWindow(f.id()) + `;
      const c = w.document.querySelector('.cui-console-content');
      const s = w.document.querySelector('.cui-console-sidebar');
      const m = w.document.querySelector('.cui-console-content > main');
      const cs = w.getComputedStyle(c);
      const r = (e) => e.getBoundingClientRect();
      return { display: cs.display, columns: cs.gridTemplateColumns, contentLeft: r(c).left, contentWidth: r(c).width, sidebarLeft: r(s).left, sidebarWidth: r(s).width, mainLeft: r(m).left,
        header: w.getComputedStyle(s.querySelector('.cui-console-sidebar-header')).paddingInlineStart, body: w.getComputedStyle(s.querySelector('.cui-console-sidebar-body')).paddingInlineStart };
    })()`)
			if err != nil {
				return measurements{}, err
			}
			measured.frames[f.id()] = column
		}
	}
	return measured, nil
}

// each claim on the frame of the id it names: one the table lacks is an error, never a claim judged on nothing
func evaluateClaims(measured measurements) ([]claimResult, error) {
	reading := func(id string) (ojson.Value, error) {
		value, ok := measured.frames[id]
		if !ok {
			return nil, fmt.Errorf("the frames table has no %s", id)
		}
		return value, nil
	}
	row, err := reading("tabs-320")
	if err != nil {
		return nil, err
	}
	focusClaim, err := evaluateFocus(measured.focus)
	if err != nil {
		return nil, err
	}
	results := []claimResult{evaluateTabsRow(row), focusClaim}
	for _, column := range []struct {
		id    string
		judge func(ojson.Value) claimResult
	}{
		{id: "content-900", judge: evaluateContent900},
		{id: "content-1200", judge: evaluateContent1200},
		{id: "content-1920", judge: evaluateContent1920},
	} {
		content, err := reading(column.id)
		if err != nil {
			return nil, err
		}
		results = append(results, column.judge(content))
	}
	return results, nil
}

func evaluateTabsRow(row ojson.Value) claimResult {
	ok := ojson.Is(ojson.At(row, "wrap"), "nowrap") &&
		ojson.Num(ojson.At(row, "scrollHeight")) == ojson.Num(ojson.At(row, "clientHeight")) &&
		ojson.Num(ojson.At(row, "offsetHeight"))-ojson.Num(ojson.At(row, "clientHeight")) <= 1 &&
		ojson.Num(ojson.At(row, "scrollWidth")) > ojson.Num(ojson.At(row, "clientWidth"))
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
	tabStart := ojson.Num(ojson.At(focus, "tab", 0))
	tabEnd := ojson.Num(ojson.At(focus, "tab", 1))
	rowWidth := ojson.Num(ojson.At(focus, "row"))
	shown := math.Min(tabEnd, rowWidth) - math.Max(tabStart, 0)
	var shownValue ojson.Value = ojson.Null{}
	if !math.IsNaN(shown) && !math.IsInf(shown, 0) {
		shownValue = ojson.Float(shown)
	}
	focus = focus.With(ojson.Member{Key: "shown", Value: shownValue})
	held := ojson.Truthy(ojson.At(focus, "focused")) &&
		shown >= tabEnd-tabStart-1 &&
		(!ojson.Truthy(ojson.At(focus, "focusVisible")) || ojson.Is(ojson.At(focus, "outlineOffset"), "-2px"))
	return claimResult{
		name:  "3 a tab focused by script: brought in whole, its ring inside where :focus-visible matches",
		ok:    held,
		value: focus,
	}, nil
}

func evaluateContent900(content ojson.Value) claimResult {
	return claimResult{
		name:  "4 page column at 900: one column",
		ok:    !ojson.Is(ojson.At(content, "display"), "grid"),
		value: content,
	}
}

func evaluateContent1200(content ojson.Value) claimResult {
	ok := ojson.Is(ojson.At(content, "display"), "grid") &&
		ojson.Num(ojson.At(content, "sidebarLeft")) == 40 &&
		ojson.Num(ojson.At(content, "sidebarWidth")) == 225 &&
		ojson.Num(ojson.At(content, "mainLeft")) == 40+225+30 &&
		ojson.Is(ojson.At(content, "header"), "0px") &&
		ojson.Is(ojson.At(content, "body"), "0px")
	return claimResult{
		name:  "4 page column at 1200: the sidebar 225px, 40px in, the page 30px past it, no room at its sides",
		ok:    ok,
		value: content,
	}
}

func evaluateContent1920(content ojson.Value) claimResult {
	ok := ojson.Num(ojson.At(content, "contentLeft")) == 240 &&
		ojson.Num(ojson.At(content, "contentWidth")) == 1440 &&
		ojson.Num(ojson.At(content, "sidebarLeft")) == 280
	return claimResult{
		name:  "4 page column at 1920: 1440px, centered, the sidebar 240px in",
		ok:    ok,
		value: content,
	}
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
