//go:build browser

// The kit's rules that hold for every part, read off every example, not listed
// per part: a new part is held to them with no line of its own.
package rules

import (
	"fmt"
	"maps"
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

// rule 5: what (hover: hover) gates, a touch screen never matches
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

// rule 9's exception, read in its part's test: a site's text field draws its
// edge in the ring's place
var noRing = []string{"cui-field-input"}

// rule 9's moved rings: a control at an edge that clips draws the ring inside itself, its own width in
var ringInside = []string{".cui-console-sidebar-footer .cui-console-btn"}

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
    if (!e.matches('input:not([type=checkbox], [type=radio]), textarea, select') && ![...e.childNodes].some((n) => n.nodeType === Node.TEXT_NODE && n.textContent.trim())) continue;
    texts++;
    if (set === 'console') {
      if (cs.letterSpacing !== 'normal') spacing.push(label(e) + ': ' + cs.letterSpacing);
    } else if (/monospace\s*$/.test(cs.fontFamily)) {
      // the mono font is not the system font, whose tracking tokens.css fits:
      // code keeps its own spacing, as the console's does
      if (cs.letterSpacing !== 'normal') spacing.push(label(e) + ': mono at ' + cs.letterSpacing);
    } else {
      const size = parseFloat(cs.fontSize);
      // not "more than off": normal parses to NaN, which compares false either way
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

func TestEveryHoverRuleASetShipsSitsInsideAHoverQuery(t *testing.T) {
	repo := harness.Repo(t)
	for _, set := range kit.Sets {
		css, err := repo.Shipped(set.Name)
		if err != nil {
			t.Fatal(err)
		}
		check.Equal(t, set.Name+": every :hover sits inside (hover: hover) (rule 5)", strings.Join(hoverOutsideItsQuery(css), " | "), "")
	}
}

func TestEveryExamplesColorsHoldStillItsTextTracksAsFittedAndItsControlsDrawTheOneFocusRing(t *testing.T) {
	repo := harness.Repo(t)
	// map[string]any: playwright-go's argument serializer panics on any other
	// map type ("interface {} is map[string]float64, not map[string]interface {}")
	tracking := map[string]any{}
	for _, r := range table.CUITracking {
		tracking[strconv.Itoa(r.Size)] = r.Em
	}
	ring := map[string]string{}
	for _, prop := range harness.Outline {
		v, err := apple.Home.StateValue("button", 1200, "focus-visible", prop)
		if err != nil {
			t.Fatal(err)
		}
		ring[prop] = v
	}

	var (
		mu                 sync.Mutex
		exceptionsUsed     = map[string]bool{}
		examples, controls int
		texts              int
	)
	pool := browser.NewPool(t, repo, 4)
	// reuse one page per set per browser by swapping body (no example has a script) because page opens dominate runtime.
	pages := map[*browser.Browser]map[string]*browser.Page{}
	pageFor := func(t *testing.T, b *browser.Browser, set string) *browser.Page {
		t.Helper()
		mu.Lock()
		defer mu.Unlock()
		if p := pages[b][set]; p != nil {
			return p
		}
		css, err := repo.Shipped(set)
		if err != nil {
			t.Fatal(err)
		}
		page, err := b.Open(css, "", browser.Options{Width: browser.DefaultWidth, Height: browser.DefaultHeight})
		if err != nil {
			t.Fatal(err)
		}
		if pages[b] == nil {
			pages[b] = map[string]*browser.Page{}
		}
		pages[b][set] = page
		return page
	}
	parts, err := repo.Parts()
	if err != nil {
		t.Fatal(err)
	}
	// the examples run in parallel inside this group, which returns once each of them has ended
	t.Run("examples", func(t *testing.T) {
		for _, part := range parts {
			files, err := repo.ExampleFiles(part)
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range files {
				t.Run(part.Name+"/"+file, func(t *testing.T) {
					t.Parallel()
					if err := pool.Use(func(b *browser.Browser) error {
						page := pageFor(t, b, part.Set)
						name := part.Name + "/" + file
						html, err := repo.FramedExampleHTML(part, file)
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
						v, err := page.Page.Evaluate(`([selector, inside]) => [...document.body.querySelectorAll(selector)].map((e, i) => {
  e.setAttribute('data-cui-control', i);
  return { own: [...e.classList], inside: inside.find((s) => e.matches(s)) || '' };
})`, []any{keyboardReachable, ringInside})
						if err != nil {
							t.Fatal(err)
						}
						var stops []struct {
							Own    []string `json:"own"`
							Inside string   `json:"inside"`
						}
						if err := browser.Decode(v, &stops); err != nil {
							t.Fatal(err)
						}
						for i, tabStop := range stops {
							own := tabStop.Own
							mu.Lock()
							controls++
							mu.Unlock()
							var exempt []string
							for _, c := range noRing {
								if slices.Contains(own, c) {
									exempt = append(exempt, c)
								}
							}
							selector := fmt.Sprintf(`[data-cui-control="%d"]`, i)
							// both, as a keyboard's focus is: a field's :focus sets the ring aside
							got, err := page.Read(selector, harness.Outline, browser.ReadOptions{State: []string{"focus", "focus-visible"}})
							if err != nil {
								t.Fatal(err)
							}
							want := ring
							if tabStop.Inside != "" {
								want = maps.Clone(ring)
								want["outline-offset"] = "-" + ring["outline-width"]
								mu.Lock()
								exceptionsUsed[tabStop.Inside] = true
								mu.Unlock()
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
										exceptionsUsed[c] = true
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
						return nil
					}); err != nil {
						t.Fatal(err)
					}
				})
			}
		}
	})
	for _, opened := range pages {
		for _, page := range opened {
			if err := page.Close(); err != nil {
				t.Errorf("rules: page: %v", err)
			}
		}
	}
	// an exception nothing needs is a part let off for nothing
	var idle []string
	for _, c := range slices.Concat(noRing, ringInside) {
		if !exceptionsUsed[c] {
			idle = append(idle, c)
		}
	}
	check.Equal(t, "every part that sets the ring aside or draws it inside is still read in an example", strings.Join(idle, " "), "")
	// a rule read off nothing would pass having held nothing
	if examples == 0 || controls == 0 || texts == 0 {
		t.Errorf("the rules read %d examples, %d controls and %d texts, want some of each", examples, controls, texts)
	}
}
