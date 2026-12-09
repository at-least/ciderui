//go:build browser

package rules

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/harness"
	"github.com/at-least/ciderui/internal/kit"
)

// a stop no one sees, a checkbox's input at opacity 0, shows its focus on the element after it
const markFocusStops = `(selector) => [...document.body.querySelectorAll(selector)].map((e, i) => {
  let seen = true;
  for (let n = e; n; n = n.parentElement) seen = seen && getComputedStyle(n).opacity !== '0';
  const drawn = seen ? e : e.nextElementSibling;
  if (!drawn) throw new Error('a stop no one sees has no element after it to show its focus');
  e.setAttribute('data-cui-stop', i);
  drawn.setAttribute('data-cui-outlined', i);
  const said = ['data-variant', 'data-size', 'aria-current', 'aria-invalid'].filter((a) => e.hasAttribute(a)).map((a) => '[' + a + '=' + e.getAttribute(a) + ']');
  return { name: [e.tagName.toLowerCase(), ...e.classList].join('.') + said.join(''), takesFocus: !e.matches(':disabled') && e.getClientRects().length > 0 };
})`

// what a page draws is read off a canvas, which lays one color over another as the page does;
// an outline inside its element is drawn on the element's own fill
const paintFocusOutline = `([selector, outline, fill, inside]) => {
  const ctx = document.createElement('canvas').getContext('2d');
  const over = (layers) => {
    ctx.clearRect(0, 0, 1, 1);
    for (const color of layers) {
      ctx.fillStyle = color;
      ctx.fillRect(0, 0, 1, 1);
    }
    const [r, g, b, a] = ctx.getImageData(0, 0, 1, 1).data;
    if (a !== 255) throw new Error('no opaque ground under ' + selector);
    return [r, g, b];
  };
  const under = [];
  for (let n = document.querySelector(selector).parentElement; n; n = n.parentElement) under.unshift(getComputedStyle(n).backgroundColor);
  const ground = inside ? [...under, fill] : under;
  return { ground: over(ground), outline: over([...ground, outline]), fill: over([...under, fill]) };
}`

type focusStop struct {
	Name       string `json:"name"`
	TakesFocus bool   `json:"takesFocus"`
}

// readOutlines reads one console example's focused outlines on each surface at each width, on a page of its own
func readOutlines(b *browser.Browser, css, html, file string, surfaces []kit.Surface) (reads []outlineRead, err error) {
	page, err := b.Open(css, "", browser.Options{Width: browser.DefaultWidth, Height: browser.DefaultHeight})
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, page.Close()) }()
	for _, surface := range surfaces {
		if _, err := page.Evaluate(`(html) => { document.body.innerHTML = html; }`, surface.Open+html+surface.Close); err != nil {
			return nil, err
		}
		// a phone's width too: there a row of tabs scrolls and the sidebar's button shows
		for _, width := range []int{390, browser.DefaultWidth} {
			if err := page.Resize(width); err != nil {
				return nil, err
			}
			read, err := readFocusOutlines(page, file+" on "+surface.Name, width)
			if err != nil {
				return nil, err
			}
			reads = append(reads, read...)
		}
	}
	return reads, nil
}

func TestEveryConsoleControlsFocusOutlineStandsThreeToOneOffItsGround(t *testing.T) {
	repo := harness.Repo(t)
	parts, err := repo.Parts()
	if err != nil {
		t.Fatal(err)
	}
	css, err := repo.Shipped("console")
	if err != nil {
		t.Fatal(err)
	}
	var surfaces []kit.Surface
	for _, set := range kit.Sets {
		if set.Name == "console" {
			surfaces = set.Surfaces
		}
	}
	var console []kit.Part
	for _, part := range parts {
		if part.Set == "console" {
			console = append(console, part)
		}
	}
	examples, err := examplesOf(repo, console)
	if err != nil {
		t.Fatal(err)
	}
	// a worker writes an example's outlines at its index: the failures keep the examples' order
	reads := make([][]outlineRead, len(examples))
	pool := browser.NewPool(t, repo, workerCount, harness.InImage(t))
	if err := inTurns(pool, func(b *browser.Browser, worker int) error {
		for i := worker; i < len(examples); i += workerCount {
			item := examples[i]
			html, err := repo.ExampleHTML(item.part, item.file)
			if err != nil {
				return err
			}
			if reads[i], err = readOutlines(b, css, string(html), item.file, surfaces); err != nil {
				return fmt.Errorf("%s/%s: %w", item.part.Name, item.file, err)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	short := map[string]bool{}
	for _, example := range reads {
		for _, r := range example {
			if r.drawsALine() {
				t.Logf("%s at %dpx: %s: outline rgb%v on rgb%v, %.2f:1", r.example, r.width, r.stop, r.painted.Outline, r.painted.Ground, contrast(r.painted.Outline, r.painted.Ground))
			}
			failures, letOffAs := outlineVerdict(r, shortOnADarkCardsBanner)
			for _, failure := range failures {
				t.Error(failure)
			}
			if letOffAs != "" {
				short[letOffAs] = true
			}
		}
	}
	for _, known := range shortOnADarkCardsBanner {
		if !short[known] {
			t.Errorf("%s is listed as under %d:1 and no outline of it was read under it, want it off the list", known, focusContrast)
		}
	}
}

// readFocusOutlines marks the page's stops, focuses each that takes focus and reads its outline, painting it
// where it has a width
func readFocusOutlines(page *browser.Page, example string, width int) ([]outlineRead, error) {
	marked, err := page.Evaluate(markFocusStops, keyboardReachable)
	if err != nil {
		return nil, err
	}
	var stops []focusStop
	if err := browser.Decode(marked, &stops); err != nil {
		return nil, err
	}
	var reads []outlineRead
	for i, stop := range stops {
		if !stop.TakesFocus {
			continue
		}
		outlined := fmt.Sprintf(`[data-cui-outlined="%d"]`, i)
		got, err := page.Read(outlined, append([]string{"background-color"}, harness.Outline...), browser.ReadOptions{State: []string{"focus", "focus-visible"}, On: fmt.Sprintf(`[data-cui-stop="%d"]`, i)})
		if err != nil {
			return nil, err
		}
		read := outlineRead{example: example, width: width, stop: stop.Name, style: got["outline-style"], lineW: got["outline-width"], painted: painted{}}
		if read.drawsALine() {
			drawn, err := page.Evaluate(paintFocusOutline, []any{outlined, got["outline-color"], got["background-color"], strings.HasPrefix(got["outline-offset"], "-")})
			if err != nil {
				return nil, err
			}
			if err := browser.Decode(drawn, &read.painted); err != nil {
				return nil, err
			}
		}
		reads = append(reads, read)
	}
	return reads, nil
}
