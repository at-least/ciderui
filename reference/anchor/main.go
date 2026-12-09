// Command anchor: go run ./reference/anchor: where apple.com lands a footnote's note under its sticky local
// nav, and what puts it there (MEASURED.md). The result is results/apple.json; it records what each page
// does, and fails only where a page has no mark, note or nav to read.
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
	"github.com/at-least/ciderui/internal/probecmd"
)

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
	repo, err := kit.FindRepo(".")
	if err != nil {
		os.Exit(probecmd.Finish(false, err))
	}
	held, err := run(repo)
	if err == nil && !held {
		fmt.Println("FAIL a page had no footnote mark, note or local nav to read (results/apple.json)")
	}
	os.Exit(probecmd.Finish(held, err))
}

func quote(raw string) string { return string(ojson.Marshal(ojson.String(raw))) }

func text(value ojson.Value) string {
	switch typed := value.(type) {
	case ojson.String:
		return string(typed)
	case ojson.Number:
		if parsed := ojson.Num(typed); !math.IsNaN(parsed) {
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

// formatSummary writes the landing read under key, "<page> at <width>"
func formatSummary(key string, entry ojson.Object) string {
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
	return fmt.Sprintf("%spx (%s, %s, %spx): the note %s, its top %spx, the nav's foot %spx; scroll-margin-top %s before the click, %s after (inline: %s; set by %s; %s sheets unreadable); the root's scroll-padding-top %s",
		key, text(nav.Get("id")), text(nav.Get("position")), text(nav.Get("height")), text(entry.Get("lands")), text(entry.Get("note")), text(nav.Get("bottom")),
		text(entry.Get("noteScrollMarginTopBefore")), text(entry.Get("noteScrollMarginTop")), inline, setBy, text(matched.Get("unreadable")), text(entry.Get("rootScrollPaddingTop")))
}

// landings are got's members a page's landing was read into: all but the browser's label and a page with no mark,
// note or nav to read
func landings(got ojson.Object) (read, unread []ojson.Member) {
	for _, member := range got {
		if member.Key == "browser" {
			continue
		}
		entry, _ := member.Value.(ojson.Object)
		if _, lands := entry.Get("lands").(ojson.String); lands {
			read = append(read, member)
		} else {
			unread = append(unread, member)
		}
	}
	return read, unread
}

// held: every page had a footnote mark, note and nav to read
func held(got ojson.Object) bool {
	_, unread := landings(got)
	return len(unread) == 0
}

// summaries is a line for each landing read, in the order read
func summaries(got ojson.Object) []string {
	read, _ := landings(got)
	lines := make([]string, 0, len(read))
	for _, member := range read {
		entry, _ := member.Value.(ojson.Object)
		lines = append(lines, formatSummary(member.Key, entry))
	}
	return lines
}

func run(repo kit.Repo) (bool, error) {
	page, err := probe.Open("chromium", "https://www.apple.com/", nil)
	if err != nil {
		return false, err
	}
	got, err := readPages(page)
	err = probecmd.CloseAfter(err, page)
	for _, line := range summaries(got) {
		fmt.Println(line)
	}
	if err != nil {
		return false, err
	}
	record := ojson.Object{{Key: "date", Value: probe.Date()}}.With(got...)
	if err := probe.Record(repo.ResultsDir("anchor"), "apple.json", record); err != nil {
		return false, err
	}
	return held(got), nil
}

// readPages reads where each page lands its first footnote's note at each width, under "<page> at <width>", after
// the browser's label; what it read before an error comes back with the error
func readPages(page probe.Page) (ojson.Object, error) {
	got := ojson.Object{{Key: "browser", Value: ojson.String(page.Label())}}
	set := func(field string, value ojson.Value) { got = got.With(ojson.Member{Key: field, Value: value}) }
	for _, name := range []string{"iphone-18-pro", "macbook-air", "airpods-pro"} {
		for _, width := range []int{1440, 390} {
			key := fmt.Sprintf("%s at %d", name, width)
			if err := page.Size(width, 900); err != nil {
				return got, err
			}
			if err := page.Go("https://www.apple.com/" + name + "/"); err != nil {
				return got, err
			}
			if _, err := page.Run(probe.Wait(3000)); err != nil {
				return got, err
			}
			hrefValue, err := page.Run(`Promise.resolve((() => {
        const a = [...document.querySelectorAll('a[href^="#footnote"]')].find((a) => a.getBoundingClientRect().width > 0);
        if (!a) return null;
        a.setAttribute('data-probe-mark', '');
        return a.getAttribute('href');
      })())`)
			if err != nil {
				return got, err
			}
			href, isString := hrefValue.(ojson.String)
			if !isString || href == "" {
				set(key, ojson.Object{{Key: "mark", Value: ojson.Null{}}})
				continue
			}
			id := strings.TrimPrefix(string(href), "#")
			before, err := page.Run(fmt.Sprintf("Promise.resolve(getComputedStyle(document.getElementById(%s)).scrollMarginTop)", quote(id)))
			if err != nil {
				return got, err
			}
			if _, err = page.Run("Promise.resolve((scrollTo(0, 2000), true))"); err != nil {
				return got, err
			}
			if _, err = page.Run(probe.Wait(800)); err != nil {
				return got, err
			}
			if err = page.Click("[data-probe-mark]"); err != nil {
				return got, err
			}
			if _, err = page.Run(probe.Wait(2000)); err != nil {
				return got, err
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
				return got, err
			}
			entry, _ := raw.(ojson.Object)
			if _, isNumber := entry.Get("note").(ojson.Number); !isNumber {
				set(key, entry)
				continue
			}
			entry = entry.With(ojson.Member{Key: "noteScrollMarginTopBefore", Value: before})
			nav, _ := entry.Get("nav").(ojson.Object)
			lands := landingVerdict(ojson.Num(entry.Get("note")), ojson.Num(nav.Get("bottom")), entry.Get("end") == ojson.Bool(true))
			set(key, entry.With(ojson.Member{Key: "lands", Value: ojson.String(lands)}))
		}
	}
	return got, nil
}
