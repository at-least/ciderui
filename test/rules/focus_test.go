//go:build browser

package rules

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/harness"
	"github.com/at-least/ciderui/internal/kit"
)

// WCAG 2's contrast ratio of two opaque sRGB colors, each channel 0 to 255
func contrast(a, b [3]float64) float64 {
	luminance := func(color [3]float64) float64 {
		sum := 0.0
		for i, weight := range [3]float64{0.2126, 0.7152, 0.0722} {
			channel := color[i] / 255
			if channel <= 0.04045 {
				channel /= 12.92
			} else {
				channel = math.Pow((channel+0.055)/1.055, 2.4)
			}
			sum += channel * weight
		}
		return sum
	}
	lighter, darker := luminance(a), luminance(b)
	if darker > lighter {
		lighter, darker = darker, lighter
	}
	return (lighter + 0.05) / (darker + 0.05)
}

func TestContrastIsTheLighterColorsLuminanceOverTheDarkers(t *testing.T) {
	white, black, gray := [3]float64{255, 255, 255}, [3]float64{0, 0, 0}, [3]float64{118, 118, 118}
	for _, tc := range []struct {
		a, b [3]float64
		want float64
	}{
		{a: white, b: black, want: 21},
		{a: black, b: white, want: 21},
		{a: gray, b: gray, want: 1},
		{a: gray, b: white, want: 4.54},
		{a: [3]float64{255, 0, 0}, b: white, want: 4},
		{a: [3]float64{0, 0, 255}, b: white, want: 8.59},
	} {
		if got := contrast(tc.a, tc.b); math.Abs(got-tc.want) > 0.005 {
			t.Errorf("contrast(%v, %v) = %.3f, want %.2f", tc.a, tc.b, got, tc.want)
		}
	}
}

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

type painted struct {
	Ground  [3]float64 `json:"ground"`
	Outline [3]float64 `json:"outline"`
	Fill    [3]float64 `json:"fill"`
}

// WCAG 2.2's 1.4.11 asks 3:1 of what shows a control's state against what is beside it
const focusContrast = 3

// the ring on a tinted banner on a dark card is under 3:1 (2.74:1 on the warning's tint, 2.94:1 on
// the success's): the accent is one color in both schemes, and no fitting of it is decided. Each
// entry fails once its ring stands 3:1, so the list holds only what is short.
var shortOnADarkCardsBanner = []string{
	"banner.html on card dark: a.cui-console-link",
	"banner.html on card dark: a.cui-console-btn[data-size=sm]",
	"colors.html on card dark: a.cui-console-link",
}

func TestEveryConsoleControlsFocusOutlineStandsThreeToOneOffItsGround(t *testing.T) {
	parts, err := kit.Parts()
	if err != nil {
		t.Fatal(err)
	}
	css, err := kit.Shipped("console")
	if err != nil {
		t.Fatal(err)
	}
	var surfaces []kit.Surface
	for _, set := range kit.Sets {
		if set.Name == "console" {
			surfaces = set.Surfaces
		}
	}
	var (
		mu    sync.Mutex
		short = map[string]bool{}
	)
	pool := browser.NewPool(t, 4)
	// the examples run in parallel inside this group, which returns once each of them has ended
	t.Run("examples", func(t *testing.T) {
		for _, part := range parts {
			if part.Set != "console" {
				continue
			}
			files, err := kit.ExampleFiles(part)
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range files {
				t.Run(part.Name+"/"+file, func(t *testing.T) {
					t.Parallel()
					html, err := kit.ExampleHTML(part, file)
					if err != nil {
						t.Fatal(err)
					}
					if err := pool.Use(func(b *browser.Browser) (err error) {
						page, err := b.Open(css, "", browser.Options{Width: browser.DefaultWidth, Height: browser.DefaultHeight})
						if err != nil {
							return err
						}
						defer func() { err = errors.Join(err, page.Close()) }()
						for _, surface := range surfaces {
							if _, err := page.Page.Evaluate(`(html) => { document.body.innerHTML = html; }`, surface.Open+html+surface.Close); err != nil {
								return err
							}
							// a phone's width too: there a row of tabs scrolls and the sidebar's button shows
							for _, width := range []int{390, browser.DefaultWidth} {
								if err := page.Resize(width); err != nil {
									return err
								}
								under, err := readFocusOutlines(t, page, file+" on "+surface.Name, width)
								if err != nil {
									return err
								}
								mu.Lock()
								for _, stop := range under {
									short[stop] = true
								}
								mu.Unlock()
							}
						}
						return nil
					}); err != nil {
						t.Fatal(err)
					}
				})
			}
		}
	})
	for _, known := range shortOnADarkCardsBanner {
		if !short[known] {
			t.Errorf("%s is listed as under %d:1 and no outline of it was read under it, want it off the list", known, focusContrast)
		}
	}
}

// readFocusOutlines fails t for each keyboard stop of the page whose focus outline is not drawn, is under
// 3:1 against its ground or is its own fill's color, and returns the stops shortOnADarkCardsBanner let off
func readFocusOutlines(t *testing.T, page *browser.Page, example string, width int) (short []string, err error) {
	t.Helper()
	where := fmt.Sprintf("%s at %dpx", example, width)
	marked, err := page.Page.Evaluate(markFocusStops, keyboardReachable)
	if err != nil {
		return nil, err
	}
	var stops []focusStop
	if err := browser.Decode(marked, &stops); err != nil {
		return nil, err
	}
	for i, s := range stops {
		if !s.TakesFocus {
			continue
		}
		outlined := fmt.Sprintf(`[data-cui-outlined="%d"]`, i)
		got, err := page.Read(outlined, append([]string{"background-color"}, harness.Outline...), browser.ReadOptions{State: []string{"focus", "focus-visible"}, On: fmt.Sprintf(`[data-cui-stop="%d"]`, i)})
		if err != nil {
			return nil, err
		}
		if got["outline-style"] == "none" || got["outline-width"] == "0px" {
			t.Errorf("%s: %s focused draws outline %s %s, want a line of some width", where, s.Name, got["outline-style"], got["outline-width"])
			continue
		}
		drawn, err := page.Page.Evaluate(paintFocusOutline, []any{outlined, got["outline-color"], got["background-color"], strings.HasPrefix(got["outline-offset"], "-")})
		if err != nil {
			return nil, err
		}
		var p painted
		if err := browser.Decode(drawn, &p); err != nil {
			return nil, err
		}
		ratio := contrast(p.Outline, p.Ground)
		t.Logf("%s: %s: outline rgb%v on rgb%v, %.2f:1", where, s.Name, p.Outline, p.Ground, ratio)
		if known := example + ": " + s.Name; ratio < focusContrast && slices.Contains(shortOnADarkCardsBanner, known) {
			short = append(short, known)
		} else if ratio < focusContrast {
			t.Errorf("%s: %s focused draws its outline rgb%v on rgb%v, %.2f:1, want at least %d:1", where, s.Name, p.Outline, p.Ground, ratio, focusContrast)
		}
		if p.Outline == p.Fill {
			t.Errorf("%s: %s focused draws its outline in its own fill, rgb%v, want another color", where, s.Name, p.Fill)
		}
	}
	return short, nil
}
