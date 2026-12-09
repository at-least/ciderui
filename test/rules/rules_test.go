//go:build browser

// The kit's rules that hold for every part, read off every example, not listed
// per part: a new part is held to them with no line of its own.
package rules

import (
	"errors"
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

// what one example drew: its text and motion at each width of readWidths, then its stops
type exampleRead struct {
	name   string
	set    string
	widths []found
	stops  []tabStop
}

var readWidths = []int{390, 900, 1200}

const workerCount = 4

// inTurns runs turn on one browser of pool for each of workerCount workers and waits for every one
func inTurns(pool *browser.Pool, turn func(b *browser.Browser, worker int) error) error {
	errs := make([]error, workerCount)
	var workers sync.WaitGroup
	for worker := range workerCount {
		workers.Go(func() {
			errs[worker] = pool.Use(func(b *browser.Browser) error { return turn(b, worker) })
		})
	}
	workers.Wait()
	return errors.Join(errs...)
}

type example struct {
	part kit.Part
	file string
}

func examplesOf(repo kit.Repo, parts []kit.Part) ([]example, error) {
	var examples []example
	for _, part := range parts {
		files, err := repo.ExampleFiles(part)
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			examples = append(examples, example{part: part, file: file})
		}
	}
	return examples, nil
}

// a page swaps one example's body for the next (no example has a script): page opens dominate the run
func readExample(repo kit.Repo, page *browser.Page, item example, tracking map[string]any) (exampleRead, error) {
	read := exampleRead{name: item.part.Name + "/" + item.file, set: item.part.Set, widths: nil, stops: nil}
	html, err := repo.FramedExampleHTML(item.part, item.file)
	if err != nil {
		return read, err
	}
	if _, err = page.Evaluate(`(html) => { document.body.innerHTML = html; }`, html); err != nil {
		return read, err
	}
	var raw any
	for _, width := range readWidths {
		if err = page.Resize(width); err != nil {
			return read, err
		}
		if raw, err = page.Evaluate(readTextAndMotion, []any{item.part.Set, tracking}); err != nil {
			return read, err
		}
		var f found
		if err = browser.Decode(raw, &f); err != nil {
			return read, err
		}
		read.widths = append(read.widths, f)
	}
	if raw, err = page.Evaluate(`([selector, inside]) => [...document.body.querySelectorAll(selector)].map((e, i) => {
  e.setAttribute('data-cui-control', i);
  return { own: [...e.classList], inside: inside.find((s) => e.matches(s)) || '' };
})`, []any{keyboardReachable, ringInside}); err != nil {
		return read, err
	}
	if err = browser.Decode(raw, &read.stops); err != nil {
		return read, err
	}
	for i := range read.stops {
		// both, as a keyboard's focus is: a field's :focus sets the ring aside
		if read.stops[i].focused, err = page.Read(fmt.Sprintf(`[data-cui-control="%d"]`, i), harness.Outline, browser.ReadOptions{State: []string{"focus", "focus-visible"}}); err != nil {
			return read, err
		}
	}
	return read, nil
}

func openSetPage(repo kit.Repo, b *browser.Browser, set string) (*browser.Page, error) {
	css, err := repo.Shipped(set)
	if err != nil {
		return nil, err
	}
	return b.Open(css, "", browser.Options{Width: browser.DefaultWidth, Height: browser.DefaultHeight})
}

// every workerCount-th example from the worker's own index, on a page of its own per set: a page draws the same
// examples in the same order in every run
func readTurn(repo kit.Repo, b *browser.Browser, worker int, examples []example, tracking map[string]any, reads []exampleRead) (err error) {
	pages := map[string]*browser.Page{}
	defer func() {
		for _, page := range pages {
			err = errors.Join(err, page.Close())
		}
	}()
	for i := worker; i < len(examples); i += workerCount {
		item := examples[i]
		page := pages[item.part.Set]
		if page == nil {
			if page, err = openSetPage(repo, b, item.part.Set); err != nil {
				return fmt.Errorf("%s/%s: %w", item.part.Name, item.file, err)
			}
			pages[item.part.Set] = page
		}
		if reads[i], err = readExample(repo, page, item, tracking); err != nil {
			return fmt.Errorf("%s/%s: %w", item.part.Name, item.file, err)
		}
	}
	return nil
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
	parts, err := repo.Parts()
	if err != nil {
		t.Fatal(err)
	}
	examples, err := examplesOf(repo, parts)
	if err != nil {
		t.Fatal(err)
	}
	// a worker writes an example's reading at its index: the failures keep the examples' order
	reads := make([]exampleRead, len(examples))
	pool := browser.NewPool(t, repo, workerCount, harness.InImage(t))
	if err := inTurns(pool, func(b *browser.Browser, worker int) error {
		return readTurn(repo, b, worker, examples, tracking, reads)
	}); err != nil {
		t.Fatal(err)
	}

	used := map[string]bool{}
	controls, texts := 0, 0
	for _, read := range reads {
		for w, f := range read.widths {
			texts += f.Texts
			check.Equal(t, fmt.Sprintf("%s at %dpx: no color moves (rule 10)", read.name, readWidths[w]), strings.Join(f.Motion, " | "), "")
			what := "each size its fitted letter-spacing (tokens.css)"
			if read.set == "console" {
				what = "the font tracks itself"
			}
			check.Equal(t, fmt.Sprintf("%s at %dpx: %s", read.name, readWidths[w], what), strings.Join(f.Spacing, " | "), "")
		}
		for i, stop := range read.stops {
			controls++
			off, usedHere := focusVerdict(stop, ring)
			for _, c := range usedHere {
				used[c] = true
			}
			control := "no class"
			if len(stop.Own) > 0 {
				control = "." + strings.Join(stop.Own, ".")
			}
			check.Equal(t, fmt.Sprintf("%s: control %d (%s)'s focus is base.css's one ring, apple.com's (rule 9)", read.name, i, control), strings.Join(off, " "), "")
		}
	}
	// an exception nothing needs is a part let off for nothing
	check.Equal(t, "every part that sets the ring aside or draws it inside is still read in an example", strings.Join(idleExceptions(used), " "), "")
	// a rule read off nothing would pass having held nothing
	if len(reads) == 0 || controls == 0 || texts == 0 {
		t.Errorf("the rules read %d examples, %d controls and %d texts, want some of each", len(reads), controls, texts)
	}
}
