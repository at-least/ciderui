//go:build browser

// @invariant: The kit's rules that hold for every part, read off every example, not listed
// per part: a new part is held to them with no line of its own.
package rules

import (
	"fmt"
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
		css, err := kit.Shipped(set)
		if err != nil {
			t.Fatal(err)
		}
		check.Equal(t, set+": every :hover sits inside (hover: hover) (rule 5)", strings.Join(hoverOutsideItsQuery(css), " | "), "")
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
		examples, controls int
		texts              int
	)
	// @invariant: the bookkeeping after every example, in t.Cleanup: an example that
	// calls t.Parallel resumes once this function has returned
	t.Cleanup(func() {
		// @invariant: an exception nothing needs is a part let off for nothing
		var idle []string
		for _, c := range noRing {
			if !noRingUsed[c] {
				idle = append(idle, c)
			}
		}
		check.Equal(t, "every part that sets the ring aside still does", strings.Join(idle, " "), "")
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
	  return [...e.classList];
	})`, keyboardReachable)
				if err != nil {
					t.Fatal(err)
				}
				var classes [][]string
				if err := browser.Decode(v, &classes); err != nil {
					t.Fatal(err)
				}
				for i, own := range classes {
					mu.Lock()
					controls++
					mu.Unlock()
					var exempt []string
					for _, c := range noRing {
						if slices.Contains(own, c) {
							exempt = append(exempt, c)
						}
					}
					// @trap: both, as a keyboard's focus is: a field's :focus sets the ring aside
					got, err := page.Read(fmt.Sprintf(`[data-cui-control="%d"]`, i), harness.Outline, browser.ReadOptions{State: []string{"focus", "focus-visible"}})
					if err != nil {
						t.Fatal(err)
					}
					var off []string
					for _, prop := range harness.Outline {
						if got[prop] != ring[prop] {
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
					check.Equal(t, fmt.Sprintf("%s: control %d (%s)'s focus is base.css's one ring, apple.com's (rule 9)", name, i, control), strings.Join(off, " "), "")
				}
			})
		}
	}
}
