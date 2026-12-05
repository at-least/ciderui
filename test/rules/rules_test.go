//go:build browser

// @invariant: The kit's rules that hold for every part, read off every example, not listed
// per part: a new part is held to them with no line of its own.
package rules

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/check"
	"github.com/at-least/ciderui/internal/harness"
	"github.com/at-least/ciderui/internal/kit"
	apple "github.com/at-least/ciderui/reference/apple.com/results"
	"github.com/at-least/ciderui/reference/tracking/table"
)

// @invariant: rule 5: what (hover: hover) gates, a touch screen never matches
// (internal/browser fails a touch page where it does)
func hoverOutsideItsQuery(text string) []string {
	var enclosing, found []string
	start := 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '{':
			prelude := strings.TrimSpace(text[start:i])
			enclosing = append(enclosing, prelude)
			if !strings.HasPrefix(prelude, "@") && strings.Contains(prelude, ":hover") && !slices.ContainsFunc(enclosing, func(p string) bool { return strings.Contains(p, "(hover:hover)") }) {
				found = append(found, prelude)
			}
			start = i + 1
		case '}':
			if len(enclosing) > 0 {
				enclosing = enclosing[:len(enclosing)-1]
			}
			start = i + 1
		case ';':
			start = i + 1
		}
	}
	return found
}

// @invariant: rule 9's exceptions, each read in its part's test: a text field draws its
// edge or halo in the ring's place
var noRing = []string{"cui-console-field-input", "cui-field-input"}

// @invariant: the console set's controls that keep apple.com's ring: the player's, over a
// picture that is dark on any page, where the halo is black in light (decision 28)
var keepsRing = []string{"cui-console-player-btn", "cui-console-player-text-btn", "cui-console-player-play", "cui-console-player-intro-play"}

// @external: read out of base.css, not spelled here, so the list has one copy
var haloRule = regexp.MustCompile(`(?s):is\(([^)]*)\):focus-visible\s*\{[^}]*outline: var\(--cui-focus-halo\)`)

// @invariant: one control base.css's halo rule selects: its class, and the element it must
// be where the rule names one (a menu choice is a button; a sidebar's item of the same class
// is a link, and keeps the ring)
type haloControl struct {
	Tag   string
	Class string
}

// @invariant: the console set's controls, base.css's own list, so a control the list and this
// test disagree on fails one of them
func haloControls(t *testing.T) []haloControl {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(kit.Root, "base.css"))
	if err != nil {
		t.Fatal(err)
	}
	match := haloRule.FindStringSubmatch(string(text))
	if match == nil {
		t.Fatal("base.css: no :is(...):focus-visible rule draws --cui-focus-halo")
	}
	var controls []haloControl
	for _, entry := range strings.Split(match[1], ",") {
		tag, class, _ := strings.Cut(strings.TrimSpace(entry), ".")
		controls = append(controls, haloControl{Tag: tag, Class: class})
	}
	return controls
}

// @invariant: one keyboard's stop in an example, as the rules read it: its element, its
// classes and the color scheme it sits in
type stop struct {
	Tag    string   `json:"tag"`
	Own    []string `json:"own"`
	Scheme string   `json:"scheme"`
}

// @invariant: a console example's stop draws the toolkit's halo when it carries one of
// base.css's controls as the element the rule names, or is a button or a summary that is none
// of the player's; every
// other stop, a link's or a scroller's, keeps apple.com's ring. A halo drawn on another
// element, a checkbox's box or a tab's pill, is read in its part's test.
func consoleHalo(s stop, controls []haloControl) bool {
	if slices.ContainsFunc(controls, func(c haloControl) bool { return (c.Tag == "" || c.Tag == s.Tag) && slices.Contains(s.Own, c.Class) }) {
		return true
	}
	return (s.Tag == "button" || s.Tag == "summary") && !slices.ContainsFunc(s.Own, func(c string) bool { return slices.Contains(keepsRing, c) })
}

// @invariant: the halo is read as the page ships it, not as this test spells it: an
// element beside a stop, the token as its outline, resolved in the stop's own color scheme
// and read once a scheme.
func haloAsShipped(page *browser.Page, selector, scheme string, halos map[string]map[string]string) (map[string]string, error) {
	if halo, ok := halos[scheme]; ok {
		return halo, nil
	}
	if _, err := page.Page.Evaluate(`(selector) => {
  const probe = document.createElement("i");
  probe.id = "cui-halo-probe";
  probe.style.outline = "var(--cui-focus-halo)";
  document.querySelector(selector).before(probe);
}`, selector); err != nil {
		return nil, err
	}
	halo, err := page.Read("#cui-halo-probe", harness.Outline, browser.ReadOptions{})
	if _, removeErr := page.Page.Evaluate(`() => document.querySelector("#cui-halo-probe").remove()`, nil); err == nil {
		err = removeErr
	}
	if err != nil {
		return nil, err
	}
	halos[scheme] = halo
	return halo, nil
}

const keyboardReachable = `a[href], button, input:not([type=hidden]), select, textarea, summary, [tabindex]:not([tabindex="-1"])`

const readTextAndMotion = `([set, tracking]) => {
  const label = (e) => e.tagName.toLowerCase() + (typeof e.className === 'string' && e.className ? '.' + e.className.trim().split(/\s+/).join('.') : '');
  const motion = [];
  const spacing = [];
  let texts = 0;
  for (const e of document.body.querySelectorAll('*')) {
    const cs = getComputedStyle(e);
    const durations = cs.transitionDuration.split(', ');
    cs.transitionProperty.split(', ').forEach((prop, i) => {
      if (!(parseFloat(durations[i % durations.length]) > 0 && /(^|-)color$|^background$|^all$|^fill$|^stroke$/.test(prop))) return;
      motion.push(label(e) + ': ' + prop);
    });
    if (!e.matches('input:not([type=checkbox], [type=radio], [type=range]), textarea, select') && ![...e.childNodes].some((n) => n.nodeType === Node.TEXT_NODE && n.textContent.trim())) continue;
    texts++;
    if (set === 'console') {
      if (cs.letterSpacing !== 'normal') spacing.push(label(e) + ': ' + cs.letterSpacing);
    } else if (/monospace\s*$/.test(cs.fontFamily)) {
      // @external: the mono font is not the system font, whose tracking tokens.css fits:
      // code keeps its own spacing, as the console's does
      if (cs.letterSpacing !== 'normal') spacing.push(label(e) + ': mono at ' + cs.letterSpacing);
    } else {
      const size = parseFloat(cs.fontSize);
      // @trap: not "more than off": normal parses to NaN, which compares false either way
      if (!(Math.abs(parseFloat(cs.letterSpacing) - size * tracking[size]) <= 0.001)) spacing.push(label(e) + ': ' + cs.fontSize + ' at ' + cs.letterSpacing);
    }
  }
  return { motion, spacing, texts };
}`

type found struct {
	Motion  []string `json:"motion"`
	Spacing []string `json:"spacing"`
	Texts   int      `json:"texts"`
}

func TestRules(t *testing.T) {
	for _, set := range kit.Sets {
		css, err := kit.Shipped(set.Name)
		if err != nil {
			t.Fatal(err)
		}
		check.Equal(t, set.Name+": every :hover sits inside (hover: hover) (rule 5)", strings.Join(hoverOutsideItsQuery(css), " | "), "")
	}
	// @external: map[string]any: playwright-go's argument serializer panics on any other
	// map type ("interface {} is map[string]float64, not map[string]interface {}")
	tracking := map[string]any{}
	for _, r := range table.CUITracking {
		tracking[strconv.Itoa(r.Size)] = r.Em
	}
	ring := map[string]string{}
	for _, prop := range harness.Outline {
		v, err := apple.Home.Value("button", 1200, prop, "focus-visible")
		if err != nil {
			t.Fatal(err)
		}
		ring[prop] = v
	}

	var (
		mu                 sync.Mutex
		noRingUsed         = map[string]bool{}
		haloUsed           = map[string]bool{}
		keepsRingUsed      = map[string]bool{}
		examples, controls int
		texts              int
	)
	// @invariant: the bookkeeping after every example, in t.Cleanup: an example that
	// calls t.Parallel resumes once this function has returned
	t.Cleanup(func() {
		// @invariant: an exception nothing needs is a part let off for nothing
		var idle []string
		var haloClasses []string
		for _, c := range haloControls(t) {
			haloClasses = append(haloClasses, c.Class)
		}
		for _, c := range slices.Concat(noRing, keepsRing, haloClasses) {
			used := noRingUsed
			if slices.Contains(keepsRing, c) {
				used = keepsRingUsed
			} else if !slices.Contains(noRing, c) {
				used = haloUsed
			}
			if !used[c] {
				idle = append(idle, c)
			}
		}
		check.Equal(t, "every part that sets the ring aside or keeps it, and every control base.css's halo lists, is still read in an example", strings.Join(idle, " "), "")
		// @trap: a rule read off nothing would pass having held nothing
		check.Equal(t, fmt.Sprintf("the rules read every example (%d), its controls (%d) and its text (%d)", examples, controls, texts), strconv.FormatBool(examples > 0 && controls > 0 && texts > 0), "true")
	})
	suite := t
	pool := browser.NewPool(t, 4)
	// @trap: reuse one page per set per browser by swapping body (no example has a script) because page opens dominate runtime.
	pages := map[*browser.Browser]map[string]*browser.Page{}
	pageFor := func(t *testing.T, b *browser.Browser, set string) *browser.Page {
		t.Helper()
		mu.Lock()
		defer mu.Unlock()
		if p := pages[b][set]; p != nil {
			return p
		}
		css, err := kit.Shipped(set)
		if err != nil {
			t.Fatal(err)
		}
		page, err := b.Open(css, "", browser.Options{Width: browser.DefaultWidth, Height: browser.DefaultHeight})
		if err != nil {
			t.Fatal(err)
		}
		// @invariant: the page is closed with the suite's test, after every example's,
		// and before the browser's (a later cleanup runs first): a browser the pool
		// holds outlives the example that opened a page on it
		suite.Cleanup(func() {
			mu.Lock()
			defer mu.Unlock()
			delete(pages[b], set)
			if err := page.Close(); err != nil {
				suite.Errorf("rules: page: %v", err)
			}
		})
		if pages[b] == nil {
			pages[b] = map[string]*browser.Page{}
		}
		pages[b][set] = page
		return page
	}
	parts, err := kit.Parts()
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range parts {
		files, err := kit.ExampleFiles(part)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			t.Run(part.Name+"/"+file, func(t *testing.T) {
				t.Parallel()
				b, err := pool.Take()
				if err != nil {
					t.Fatal(err)
				}
				defer pool.Give(b)
				page := pageFor(t, b, part.Set)
				name := part.Name + "/" + file
				html, err := kit.FramedExampleHTML(part, file)
				if err != nil {
					t.Fatal(err)
				}
				if _, evalErr := page.Page.Evaluate(`(html) => { document.body.innerHTML = html; }`, html); evalErr != nil {
					t.Fatal(evalErr)
				}
				mu.Lock()
				examples++
				mu.Unlock()
				for _, width := range []int{390, 900, 1200} {
					if resizeErr := page.Resize(width); resizeErr != nil {
						t.Fatal(resizeErr)
					}
					wv, evalErr := page.Page.Evaluate(readTextAndMotion, []any{part.Set, tracking})
					if evalErr != nil {
						t.Fatal(evalErr)
					}
					var f found
					if decodeErr := browser.Decode(wv, &f); decodeErr != nil {
						t.Fatal(decodeErr)
					}
					mu.Lock()
					texts += f.Texts
					mu.Unlock()
					check.Equal(t, fmt.Sprintf("%s at %dpx: no color moves (rule 10)", name, width), strings.Join(f.Motion, " | "), "")
					what := "each size its fitted letter-spacing (tokens.css)"
					if part.Set == "console" {
						what = "the font tracks itself"
					}
					check.Equal(t, fmt.Sprintf("%s at %dpx: %s", name, width, what), strings.Join(f.Spacing, " | "), "")
				}
				v, err := page.Page.Evaluate(`(selector) => [...document.body.querySelectorAll(selector)].map((e, i) => {
  e.setAttribute('data-cui-control', i);
  return { tag: e.tagName.toLowerCase(), own: [...e.classList], scheme: getComputedStyle(e).colorScheme };
})`, keyboardReachable)
				if err != nil {
					t.Fatal(err)
				}
				var stops []stop
				if err := browser.Decode(v, &stops); err != nil {
					t.Fatal(err)
				}
				haloClasses := haloControls(t)
				halos := map[string]map[string]string{}
				for i, s := range stops {
					mu.Lock()
					controls++
					mu.Unlock()
					own := s.Own
					var exempt []string
					for _, c := range noRing {
						if slices.Contains(own, c) {
							exempt = append(exempt, c)
						}
					}
					selector := fmt.Sprintf(`[data-cui-control="%d"]`, i)
					// @trap: both, as a keyboard's focus is: a field's :focus sets the ring aside
					got, err := page.Read(selector, harness.Outline, browser.ReadOptions{State: []string{"focus", "focus-visible"}})
					if err != nil {
						t.Fatal(err)
					}
					want, what := ring, "base.css's one ring, apple.com's (rule 9)"
					if part.Set == "console" {
						halo := consoleHalo(s, haloClasses)
						mu.Lock()
						for _, c := range own {
							if slices.Contains(keepsRing, c) {
								keepsRingUsed[c] = true
							}
							haloUsed[c] = haloUsed[c] || halo
						}
						mu.Unlock()
						if halo {
							want, err = haloAsShipped(page, selector, s.Scheme, halos)
							if err != nil {
								t.Fatal(err)
							}
							what = "the toolkit's halo, one token's value (rule 9, decision 68)"
						}
					}
					var off []string
					for _, prop := range harness.Outline {
						if got[prop] != want[prop] {
							off = append(off, prop+" "+got[prop])
						}
					}
					if len(exempt) > 0 {
						if len(off) > 0 {
							mu.Lock()
							for _, c := range exempt {
								noRingUsed[c] = true
							}
							mu.Unlock()
						}
						continue
					}
					control := "no class"
					if len(own) > 0 {
						control = "." + strings.Join(own, ".")
					}
					check.Equal(t, fmt.Sprintf("%s: control %d (%s)'s focus is %s", name, i, control, what), strings.Join(off, " "), "")
				}
			})
		}
	}
}
