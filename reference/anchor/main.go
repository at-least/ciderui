// Command anchor: go run ./reference/anchor: where apple.com lands a footnote's note
// under its sticky local nav, and what puts it there. Three pages in Playwright's
// Chromium (internal/probe), at 1440 by 900 and at 390 by 900: iPhone 18 Pro's,
// whose local nav is a newer one (nav#localnav, 72px), and MacBook Air's and AirPods
// Pro's, whose local nav is the older one (#ac-localnav, 52px, 48px to 833px). Each
// scrolled 2000px down, its first footnote mark with a box (a link to #footnote-…)
// clicked, and read 2s on: the note's top against the nav's foot, the page at its
// end or not, the root's scroll-padding-top, the note's scroll-margin-top before the
// click and after (its inline style too: what a script sets), and the rules in the
// page's stylesheets that set it on the note (their selector, value and sheet; a
// sheet the page cannot read, another origin's, counted). The result is
// results/apple.json; it records what each page does, and fails only where a page
// has no mark, note or nav to read.
package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/probe"
)

// the rules that set the note's scroll-margin-top, through grouping rules
// (@media, @supports, @layer)
const rules = `(note) => {
  const found = [];
  let unreadable = 0;
  const walk = (rules, sheet) => {
    for (const rule of rules) {
      if (rule.selectorText && rule.style.scrollMarginTop && note.matches(rule.selectorText)) found.push({ selector: rule.selectorText, value: rule.style.scrollMarginTop, sheet });
      if (rule.cssRules) walk(rule.cssRules, sheet);
    }
  };
  for (const s of document.styleSheets) {
    let rules;
    try { rules = s.cssRules; } catch { unreadable++; continue; }
    walk(rules, s.href ?? '(inline)');
  }
  return { found, unreadable };
}`

func main() {
	ok, err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if !ok {
		fmt.Println("FAIL a page had no footnote mark, note or local nav to read (results/apple.json)")
		os.Exit(1)
	}
}

func quote(raw string) string { return string(ojson.Marshal(ojson.String(raw))) }

func number(value ojson.Value) float64 {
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

func text(value ojson.Value) string {
	switch typed := value.(type) {
	case ojson.String:
		return string(typed)
	case ojson.Number:
		if parsed := number(typed); !math.IsNaN(parsed) {
			return string(ojson.Float(parsed))
		}
		return string(typed)
	case ojson.Bool:
		return strconv.FormatBool(bool(typed))
	case nil:
		return "undefined"
	case ojson.Null:
		return "null"
	}
	return string(ojson.Marshal(value))
}

func landingVerdict(noteTop, navBottom float64, atPageEnd bool) string {
	switch {
	case math.Abs(noteTop-navBottom) <= 1:
		return "at the nav's foot"
	case noteTop < navBottom:
		return "under the nav"
	case atPageEnd:
		return "below the nav, the page at its end"
	default:
		return "below the nav"
	}
}

func formatSummary(name string, width int, entry ojson.Object) string {
	nav, _ := entry.Get("nav").(ojson.Object)
	matched, _ := entry.Get("rules").(ojson.Object)
	matchedRules, _ := matched.Get("found").(ojson.Array)
	var declarations []string
	for _, item := range matchedRules {
		rule, _ := item.(ojson.Object)
		declarations = append(declarations, fmt.Sprintf("%s { %s }", text(rule.Get("selector")), text(rule.Get("value"))))
	}
	setBy := strings.Join(declarations, ", ")
	if setBy == "" {
		setBy = "no readable rule"
	}
	inline := text(entry.Get("noteInlineScrollMarginTop"))
	if inline == "" {
		inline = "none"
	}
	return fmt.Sprintf("%s at %dpx (%s, %s, %spx): the note %s, its top %spx, the nav's foot %spx; scroll-margin-top %s before the click, %s after (inline: %s; set by %s; %s sheets unreadable); the root's scroll-padding-top %s",
		name, width, text(nav.Get("id")), text(nav.Get("position")), text(nav.Get("height")), text(entry.Get("lands")), text(entry.Get("note")), text(nav.Get("bottom")),
		text(entry.Get("noteScrollMarginTopBefore")), text(entry.Get("noteScrollMarginTop")), inline, setBy, text(matched.Get("unreadable")), text(entry.Get("rootScrollPaddingTop")))
}

func run() (bool, error) {
	pages := []string{"iphone-18-pro", "macbook-air", "airpods-pro"}
	got := ojson.Object{}
	set := func(field string, value ojson.Value) { got = got.With(ojson.Member{Key: field, Value: value}) }
	ok := true
	page, openErr := probe.Open("chromium", "https://www.apple.com/", nil)
	if openErr != nil {
		return false, openErr
	}
	err := func() error {
		set("browser", ojson.String(page.Label()))
		for _, name := range pages {
			for _, width := range []int{1440, 390} {
				var err error
				key := fmt.Sprintf("%s at %d", name, width)
				if err = page.Size(width, 900); err != nil {
					return err
				}
				if err = page.Go("https://www.apple.com/" + name + "/"); err != nil {
					return err
				}
				if _, err = page.Run(probe.Wait(3000)); err != nil {
					return err
				}
				hrefValue, err := page.Run(`Promise.resolve((() => {
        const a = [...document.querySelectorAll('a[href^="#footnote"]')].find((a) => a.getBoundingClientRect().width > 0);
        if (!a) return null;
        a.setAttribute('data-probe-mark', '');
        return a.getAttribute('href');
      })())`)
				if err != nil {
					return err
				}
				href, isString := hrefValue.(ojson.String)
				if !isString || href == "" {
					set(key, ojson.Object{{Key: "mark", Value: ojson.Null{}}})
					ok = false
					continue
				}
				id := strings.TrimPrefix(string(href), "#")
				before, err := page.Run(fmt.Sprintf("Promise.resolve(getComputedStyle(document.getElementById(%s)).scrollMarginTop)", quote(id)))
				if err != nil {
					return err
				}
				if _, err = page.Run("Promise.resolve((scrollTo(0, 2000), true))"); err != nil {
					return err
				}
				if _, err = page.Run(probe.Wait(800)); err != nil {
					return err
				}
				if err = page.Click("[data-probe-mark]"); err != nil {
					return err
				}
				if _, err = page.Run(probe.Wait(2000)); err != nil {
					return err
				}
				raw, err := page.Run(fmt.Sprintf(`Promise.resolve((() => {
        const note = document.getElementById(%s);
        const nav = document.querySelector('#ac-localnav, nav#localnav');
        if (!note || !nav) return { note: Boolean(note), nav: Boolean(nav) };
        return {
          href: %s,
          hash: location.hash,
          nav: { id: nav.id, position: getComputedStyle(nav).position, height: nav.getBoundingClientRect().height, bottom: +nav.getBoundingClientRect().bottom.toFixed(2) },
          note: +note.getBoundingClientRect().top.toFixed(2),
          end: scrollY >= document.documentElement.scrollHeight - innerHeight - 1,
          rootScrollPaddingTop: getComputedStyle(document.documentElement).scrollPaddingTop,
          noteScrollMarginTop: getComputedStyle(note).scrollMarginTop,
          noteInlineScrollMarginTop: note.style.scrollMarginTop,
          rules: (%s)(note),
        };
      })())`, quote(id), quote(string(href)), rules))
				if err != nil {
					return err
				}
				entry, _ := raw.(ojson.Object)
				if _, isNumber := entry.Get("note").(ojson.Number); !isNumber {
					set(key, entry)
					ok = false
					continue
				}
				entry = entry.With(ojson.Member{Key: "noteScrollMarginTopBefore", Value: before})
				nav, _ := entry.Get("nav").(ojson.Object)
				lands := landingVerdict(number(entry.Get("note")), number(nav.Get("bottom")), entry.Get("end") == ojson.Bool(true))
				entry = entry.With(ojson.Member{Key: "lands", Value: ojson.String(lands)})
				set(key, entry)
				fmt.Println(formatSummary(name, width, entry))
			}
		}
		return nil
	}()
	if closeErr := page.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return false, err
	}
	record := ojson.Object{{Key: "date", Value: probe.Date()}}.With(got...)
	if err := probe.Record(kit.ResultsDir("anchor"), "apple.json", record); err != nil {
		return false, err
	}
	return ok, nil
}
