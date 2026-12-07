package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/pagespec"
	"github.com/at-least/ciderui/internal/probe"
	"github.com/at-least/ciderui/internal/refgen"
	"github.com/at-least/ciderui/reference/apple.com/pages"
	"github.com/mxschmitt/playwright-go"
)

// @invariant: in the frame: tag the probe's element and the one its states are forced on;
// its outerHTML's head, or null
const place = `async (probe) => {
  const y = probe.scroll ?? 0;
  if (window.scrollY !== y) {
    window.scrollTo(0, y);
    await new Promise(r => requestAnimationFrame(() => requestAnimationFrame(() => setTimeout(r, 900))));
  }
  if (probe.blur) document.activeElement?.blur();
  for (const step of probe.set ?? []) {
    const target = document.querySelector(step.selector);
    if (!target) return null;
    switch (step.kind) {
      case 'attr': target.setAttribute(step.name, step.value); break;
      case 'noAttr': target.removeAttribute(step.name); break;
      case 'value': target.value = step.value; break;
      case 'addClass': target.classList.add(step.value); break;
      default: throw new Error(` + "`unknown set kind: ${step.kind}`" + `);
    }
  }
  // @external: what a blur or a set moves (the page's script checking a field, a
  // label's transition) settled before it is read
  if (probe.blur || probe.set) await new Promise(r => requestAnimationFrame(() => requestAnimationFrame(() => setTimeout(r, 900))));
  const roots = (root) => [root, ...[...root.querySelectorAll('*')].filter(e => e.shadowRoot).flatMap(e => roots(e.shadowRoot))];
  for (const root of roots(document)) {
    root.querySelectorAll('[data-cui-probe]').forEach(e => e.removeAttribute('data-cui-probe'));
    root.querySelectorAll('[data-cui-state]').forEach(e => e.removeAttribute('data-cui-state'));
  }
  document.querySelectorAll('[data-cui-injected]').forEach(e => e.remove());
  let scope = document;
  let el;
  if (probe.inject) {
    const host = probe.into ? document.querySelector(probe.into) : document.body;
    if (!host) return null;
    const t = document.createElement('template');
    t.innerHTML = probe.inject.trim();
    const node = t.content.firstElementChild;
    node.setAttribute('data-cui-injected', '');
    host.append(node);
    scope = node;
    el = probe.select ? (node.matches(probe.select) ? node : node.querySelector(probe.select)) : node;
  } else {
    el = probe.select.split(' >>> ').reduce((root, part) => root && (root === document ? root : root.shadowRoot)?.querySelector(part), document);
  }
  if (!el) return null;
  const on = probe.stateOn ? scope.querySelector(probe.stateOn) ?? document.querySelector(probe.stateOn) : el;
  if (!on) return null;
  el.setAttribute('data-cui-probe', '');
  on.setAttribute('data-cui-state', '');
  // @external: without the probe's tags, and without query strings (the store's carry
  // session ids)
  return el.outerHTML.replace(/ data-cui-[a-z]+=""/g, '').replace(/(href|src|srcset)="([^"?]*)\?[^"]*"/g, '$1="$2?…"').slice(0, 240);
}`

var (
	pageText   = regexp.MustCompile(`>[^<]*`)
	pageWords  = regexp.MustCompile(` (aria-label|alt|title|placeholder)="[^"]+("|$)`)
	wordsMoved = ` ${1}="…${2}`
)

// @invariant: the head as a result records it, without the page's words: its text, and
// the values of the attributes that hold words (one the head cuts too), so a
// result says where a value was read, not what the page says
func strip(head string) string {
	return pageWords.ReplaceAllString(pageText.ReplaceAllString(head, ">"), wordsMoved)
}

// @invariant: in the frame: from now on, every 4ms, describe every animation not seen
// yet whose element is inside `within`
const watchAnimations = `(within) => {
  const seen = new Set();
  const t0 = performance.now();
  window.cuiAnimations = [];
  const name = (e) => ` + "`${e.tagName.toLowerCase()}${e.id ? '#' + e.id : ''}${[...e.classList].slice(0, 3).map(c => '.' + c).join('')}`" + `;
  const look = () => {
    for (const a of document.getAnimations()) {
      const target = a.effect?.target;
      if (seen.has(a) || !target?.closest?.(within)) continue;
      seen.add(a);
      const timing = a.effect.getTiming();
      const frames = a.effect.getKeyframes();
      const what = a.transitionProperty ?? a.animationName;
      const prop = Object.keys(frames[0] ?? {}).find(k => !['offset', 'computedOffset', 'easing', 'composite'].includes(k));
      window.cuiAnimations.push({
        kind: a.constructor.name, what, on: name(target), duration: timing.duration, delay: Math.round(timing.delay * 100) / 100, direction: timing.direction,
        // @external: a transition's timing is its effect's, an animation's its keyframes'
        easing: a.transitionProperty ? timing.easing : frames[0]?.easing,
        from: prop ? frames[0][prop] : null, to: prop ? frames.at(-1)[prop] : null,
        seen: Math.round(performance.now() - t0),
      });
    }
  };
  window.cuiWatch = setInterval(look, 4);
}`

const read = `(probe) => {
  // @external: in the document or a shadow root in it
  const walk = (root, s) => root.querySelector(s) ?? [...root.querySelectorAll('*')].filter(e => e.shadowRoot).map(e => walk(e.shadowRoot, s)).find(Boolean) ?? null;
  const el = walk(document, '[data-cui-probe]');
  const cs = getComputedStyle(el, probe.pseudo ?? null);
  const out = { styles: {} };
  for (const p of probe.props ?? []) out.styles[p] = cs.getPropertyValue(p);
  for (const v of probe.vars ?? []) out.styles[v] = cs.getPropertyValue(v).trim();
  for (const p of probe.image ?? []) {
    const m = cs.getPropertyValue(p).match(/^url\("data:image\/svg\+xml;base64,([A-Za-z0-9+/=]+)"\)$/);
    if (!m) throw new Error(` + "`${probe.name}: ${p} is not a base64 SVG`" + `);
    const svg = new DOMParser().parseFromString(atob(m[1]), 'image/svg+xml').documentElement;
    const paint = (e, a) => e.closest(` + "`[${a}]`" + `)?.getAttribute(a) ?? null;
    out.styles[p] = { viewBox: svg.getAttribute('viewBox'), shapes: [...svg.querySelectorAll('circle, ellipse, rect, path, polygon, polyline, line')].map(e => ({ shape: e.tagName, fill: paint(e, 'fill'), stroke: paint(e, 'stroke') })) };
  }
  if (probe.keyframes) {
    out.keyframes = {};
    for (const name of cs.animationName.split(',').map(n => n.trim()).filter(n => n !== 'none')) {
      let rule = null;
      for (const sheet of document.styleSheets) {
        // @external: a stylesheet from another origin cannot be read: the rule, if it is
        // there, stays not found, and the run fails
        let rules;
        try { rules = sheet.cssRules; } catch { continue; }
        rule = [...rules].find(r => r.type === CSSRule.KEYFRAMES_RULE && r.name === name) ?? rule;
      }
      out.keyframes[name] = rule && [...rule.cssRules].map(k => ({ at: k.keyText, style: k.style.cssText }));
    }
  }
  if (probe.sections) {
    const [section, attribute, row] = probe.sections;
    out.sections = [...el.querySelectorAll(section)].map(s => [s.getAttribute(attribute), s.querySelectorAll(row).length]);
  }
  if (probe.matches) out.matches = Object.fromEntries(probe.matches.map(s => [s, el.matches(s)]));
  if (probe.box) {
    const r = el.getBoundingClientRect();
    out.box = { width: r.width, height: r.height, ...(probe.position ? { top: r.top, left: r.left } : {}) };
  }
  return out;
}`

const settleFor = `(ms) => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(() => setTimeout(r, ms))))`

const still = `*, *::before, *::after { transition: none !important; }`

// @external: a document's style does not reach into a shadow root: one there too
const stillInShadow = `() => {
  const walk = (root, s) => root.querySelector(s) ?? [...root.querySelectorAll('*')].filter(e => e.shadowRoot).map(e => walk(e.shadowRoot, s)).find(Boolean) ?? null;
  const root = walk(document, '[data-cui-state]').getRootNode();
  if (root === document) return;
  const still = document.createElement('style');
  still.textContent = '*, *::before, *::after { transition: none !important; }';
  still.setAttribute('data-cui-still', '');
  root.append(still);
}`

// @invariant: the state's last change must land while transitions are still off, or
// it starts one that a later probe reads in flight: flush, then remove
const unstill = `() => {
  const walk = (root, s) => root.querySelector(s) ?? [...root.querySelectorAll('*')].filter(e => e.shadowRoot).map(e => walk(e.shadowRoot, s)).find(Boolean) ?? null;
  void document.body.offsetHeight;
  for (let still; (still = walk(document, '[data-cui-still]'));) still.remove();
}`

// @invariant: an in-page function's value crosses as the page's own JSON.stringify
// text, so an object keeps its keys' order; its argument crosses as JSON text
// (playwright-go's argument serializer panics on a map other than map[string]any)
func call(frame playwright.Frame, fn string, arg any) (ojson.Value, error) {
	b, err := json.Marshal(arg)
	if err != nil {
		return nil, err
	}
	v, err := frame.Evaluate(`async (arg) => { const v = await (`+fn+`)(JSON.parse(arg)); return v === undefined ? undefined : JSON.stringify(v); }`, string(b))
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, nil
	}
	s, ok := v.(string)
	if !ok {
		return nil, fmt.Errorf("the page gave %T, no JSON text", v)
	}
	return ojson.Parse([]byte(s))
}

type session struct {
	page playwright.Page
	cdp  playwright.CDPSession
}

func (s session) send(method string, params map[string]any) (map[string]any, error) {
	v, err := s.cdp.Send(method, params)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", method, err)
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s gave %T", method, v)
	}
	return m, nil
}

// @external: a DevTools node's attributes are its names and values in one list
func hasAttribute(n map[string]any, name string) bool {
	attrs, _ := n["attributes"].([]any)
	return slices.Contains(attrs, any(name))
}

func children(n map[string]any, keys []string) []map[string]any {
	var out []map[string]any
	for _, k := range keys {
		switch v := n[k].(type) {
		case []any:
			for _, c := range v {
				if m, ok := c.(map[string]any); ok {
					out = append(out, m)
				}
			}
		case map[string]any:
			out = append(out, v)
		}
	}
	return out
}

func find(n map[string]any, attribute string, keys []string) (map[string]any, bool) {
	if hasAttribute(n, attribute) {
		return n, true
	}
	for _, c := range children(n, keys) {
		if node, found := find(c, attribute, keys); found {
			return node, true
		}
	}
	return nil, false
}

// @external: the DevTools node of the element tagged data-cui-state in this frame: a
// frame's document is reached through its iframe in the page's whole tree
func (s session) stateNode(frame playwright.Frame) (any, error) {
	if frame == s.page.MainFrame() {
		doc, err := s.send("DOM.getDocument", map[string]any{"depth": 0})
		if err != nil {
			return nil, err
		}
		root, ok := doc["root"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("DOM.getDocument root gave %T", doc["root"])
		}
		q, err := s.send("DOM.querySelector", map[string]any{"nodeId": root["nodeId"], "selector": "[data-cui-state]"})
		if err != nil {
			return nil, err
		}
		if id, _ := q["nodeId"].(float64); id != 0 {
			return q["nodeId"], nil
		}
		// @external: in a shadow root, which DOM.querySelector does not enter
		whole, err := s.send("DOM.getDocument", map[string]any{"depth": -1, "pierce": true})
		if err != nil {
			return nil, err
		}
		wholeRoot, ok := whole["root"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("DOM.getDocument root gave %T", whole["root"])
		}
		if n, found := find(wholeRoot, "data-cui-state", []string{"children", "shadowRoots"}); found {
			return n["nodeId"], nil
		}
		return nil, nil
	}
	iframe, err := frame.FrameElement()
	if err != nil {
		return nil, err
	}
	if _, err = iframe.Evaluate(`e => e.setAttribute('data-cui-frame', '')`); err != nil {
		return nil, err
	}
	whole, err := s.send("DOM.getDocument", map[string]any{"depth": -1, "pierce": true})
	if err != nil {
		return nil, err
	}
	if _, err = iframe.Evaluate(`e => e.removeAttribute('data-cui-frame')`); err != nil {
		return nil, err
	}
	wholeRoot, ok := whole["root"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("DOM.getDocument root gave %T", whole["root"])
	}
	iframeNode, found := find(wholeRoot, "data-cui-frame", []string{"children", "contentDocument", "shadowRoots"})
	doc, ok := iframeNode["contentDocument"].(map[string]any)
	if !found || !ok {
		return nil, fmt.Errorf("the page's session does not reach the document of %s", frame.URL())
	}
	q, err := s.send("DOM.querySelector", map[string]any{"nodeId": doc["nodeId"], "selector": "[data-cui-state]"})
	if err != nil {
		return nil, err
	}
	return q["nodeId"], nil
}

func (s session) frameOf(probeSpec pagespec.Probe) (playwright.Frame, error) {
	if probeSpec.Frame == "" {
		return s.page.MainFrame(), nil
	}
	for _, f := range s.page.Frames() {
		if strings.Contains(f.URL(), probeSpec.Frame) {
			return f, nil
		}
	}
	return nil, fmt.Errorf("no frame whose URL holds %s", probeSpec.Frame)
}

type actionKind uint8

const (
	none actionKind = iota
	hover
	tap
	typing
	click
)

// @invariant: what a probe does to the page before it is read: target is the
// element's selector, at the point hovered or clicked in its place (nil: the
// target's own box), keys what is typed
type probeAction struct {
	kind   actionKind
	target string
	at     pagespec.Point
	keys   []string
	// @invariant: the first width the action is taken, where its animations are
	// watched and read
	first bool
}

// @external: a tap, typing or a click once, at the first width the probe is
// read: what it opens stays so as the window narrows; a hover at every width,
// and the first kind a probe names alone
func action(probeSpec pagespec.Probe, clicked, touch bool) (probeAction, error) {
	if probeSpec.Hover != "" || probeSpec.HoverAt != nil {
		if touch {
			return probeAction{kind: none, target: "", at: nil, keys: nil, first: false}, fmt.Errorf("%s: a hover on a touch spec", probeSpec.Name)
		}
		return probeAction{kind: hover, target: probeSpec.Hover, at: probeSpec.HoverAt, keys: nil, first: !clicked}, nil
	}
	if clicked {
		return probeAction{kind: none, target: "", at: nil, keys: nil, first: false}, nil
	}
	switch {
	case probeSpec.Tap != "":
		if !touch {
			return probeAction{kind: none, target: "", at: nil, keys: nil, first: false}, fmt.Errorf("%s: a tap on a spec that is not touch", probeSpec.Name)
		}
		return probeAction{kind: tap, target: probeSpec.Tap, at: nil, keys: nil, first: true}, nil
	case len(probeSpec.Type) > 0:
		return probeAction{kind: typing, target: "", at: nil, keys: probeSpec.Type, first: true}, nil
	case probeSpec.Click != "" || probeSpec.ClickAt != nil:
		return probeAction{kind: click, target: probeSpec.Click, at: probeSpec.ClickAt, keys: nil, first: true}, nil
	}
	return probeAction{kind: none, target: "", at: nil, keys: nil, first: false}, nil
}

func measure(name string) (int, error) {
	build, ok := pages.Specs[name]
	if !ok {
		return 0, fmt.Errorf("PAGE=%q names no spec in pages/", name)
	}
	spec := build().Resolved()
	page, err := probe.Open(spec.Browser, spec.URL, nil)
	if err != nil {
		return 0, err
	}
	result, nulls, err := measureOpen(page, spec)
	if cerr := page.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return 0, err
	}
	if err := refgen.WriteRecord(kit.ResultsDir("apple.com"), name, result); err != nil {
		return 0, err
	}
	widthLabels := make([]string, 0, len(spec.Widths))
	for _, width := range spec.Widths {
		widthLabels = append(widthLabels, strconv.Itoa(width))
	}
	fmt.Printf("%s: %d probes at %spx, %d null; %s; %s\n", name, len(spec.Probes), strings.Join(widthLabels, ", "), len(nulls), result.Get("browser"), result.Get("finalUrl"))
	return len(nulls), nil
}

func measureOpen(page probe.Page, spec pagespec.Page) (ojson.Object, []string, error) {
	pwPage := page.Playwright()
	if pwPage == nil {
		return nil, nil, fmt.Errorf("%s: measure needs Playwright's page", page.Label())
	}
	mainFrame := pwPage.MainFrame()
	reload := func() error {
		_, err := pwPage.Reload(playwright.PageReloadOptions{WaitUntil: playwright.WaitUntilStateLoad})
		return err
	}
	// @external: `colorScheme`: the page read in that scheme (prefers-color-scheme), from its load
	if spec.ColorScheme != "" {
		schemes := map[string]*playwright.ColorScheme{"dark": playwright.ColorSchemeDark, "light": playwright.ColorSchemeLight}
		scheme, ok := schemes[spec.ColorScheme]
		if !ok {
			return nil, nil, fmt.Errorf("colorScheme %q: dark or light", spec.ColorScheme)
		}
		if err := pwPage.EmulateMedia(playwright.PageEmulateMediaOptions{ColorScheme: scheme}); err != nil {
			return nil, nil, err
		}
		if err := reload(); err != nil {
			return nil, nil, err
		}
	}
	cdp, err := pwPage.Context().NewCDPSession(pwPage)
	if err != nil {
		return nil, nil, err
	}
	devTools := session{page: pwPage, cdp: cdp}
	// @external: `touch`: the page read on a touch screen, from its load
	if spec.Touch {
		if _, err = devTools.send("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5}); err != nil {
			return nil, nil, err
		}
		if err = reload(); err != nil {
			return nil, nil, err
		}
		var hoverable ojson.Value
		hoverable, err = call(mainFrame, `() => matchMedia('(hover: hover)').matches`, nil)
		if err != nil {
			return nil, nil, err
		}
		if hoverable == ojson.Bool(true) {
			return nil, nil, errors.New("(hover: hover) matches on the emulated touch screen")
		}
	}
	if _, err = devTools.send("DOM.enable", map[string]any{}); err != nil {
		return nil, nil, err
	}
	if _, err = devTools.send("CSS.enable", map[string]any{}); err != nil {
		return nil, nil, err
	}

	final, err := url.Parse(pwPage.URL())
	if err != nil {
		return nil, nil, err
	}
	path := final.EscapedPath()
	if path == "" {
		path = "/"
	}
	date := probe.Date()
	clicked := map[string]bool{}
	// @invariant: what a JavaScript object of width keys holds: integer keys in
	// ascending order, whatever order they were set in
	byWidth := map[int]ojson.Object{}
	var nulls []string
	var used []playwright.Frame
	settle := func() error {
		_, err := call(mainFrame, settleFor, 900)
		return err
	}
	pointer := func(probeSpec pagespec.Probe, width int) error {
		to := [2]float64{0, 899}
		if probeSpec.Pointer != nil {
			to = probeSpec.Pointer(width)
		}
		return pwPage.Mouse().Move(to[0], to[1])
	}
	if spec.Wait > 0 {
		pwPage.WaitForTimeout(float64(spec.Wait))
	}
	for _, width := range spec.Widths {
		if err := pwPage.SetViewportSize(width, 900); err != nil {
			return nil, nil, err
		}
		if _, err := call(mainFrame, settleFor, spec.Settle); err != nil {
			return nil, nil, err
		}
		got := ojson.Object{}
		for _, probeSpec := range spec.Probes {
			if len(probeSpec.Widths) > 0 && !slices.Contains(probeSpec.Widths, width) {
				continue
			}
			frame, err := devTools.frameOf(probeSpec)
			if err != nil {
				return nil, nil, err
			}
			act, err := action(probeSpec, clicked[probeSpec.Name], spec.Touch)
			if err != nil {
				return nil, nil, err
			}
			if act.first {
				clicked[probeSpec.Name] = true
			}
			watch := func() error {
				if act.first && probeSpec.Animations != "" {
					_, watchErr := call(frame, watchAnimations, probeSpec.Animations)
					return watchErr
				}
				return nil
			}
			switch act.kind {
			case hover:
				// @external: at every width: what the pointer opens a window's resize may close
				if err = watch(); err != nil {
					return nil, nil, err
				}
				// @invariant: a probe's scroll before the pointer moves, so what it hovers is in
				// the window (the read's own scroll then finds it there)
				if probeSpec.Scroll != 0 {
					if _, err = call(frame, `(y) => window.scrollTo(0, y)`, probeSpec.Scroll); err != nil {
						return nil, nil, err
					}
					if err = settle(); err != nil {
						return nil, nil, err
					}
				}
				var to [2]float64
				if act.at != nil {
					to = act.at(width)
				} else {
					r, boxErr := frame.Locator(act.target).First().BoundingBox()
					if boxErr != nil {
						return nil, nil, boxErr
					}
					if r == nil || r.Width == 0 || r.Height == 0 {
						return nil, nil, fmt.Errorf("%s: %s has no box to hover", probeSpec.Name, act.target)
					}
					to = [2]float64{r.X + r.Width/2, r.Y + r.Height/2}
				}
				if err = pwPage.Mouse().Move(to[0], to[1], playwright.MouseMoveOptions{Steps: playwright.Int(12)}); err != nil {
					return nil, nil, err
				}
				pwPage.WaitForTimeout(float64(probeSpec.Hovered))
				if probeSpec.Pointer != nil {
					to := probeSpec.Pointer(width)
					if err = pwPage.Mouse().Move(to[0], to[1], playwright.MouseMoveOptions{Steps: playwright.Int(6)}); err != nil {
						return nil, nil, err
					}
					if err = settle(); err != nil {
						return nil, nil, err
					}
				}
			case tap:
				if err = watch(); err != nil {
					return nil, nil, err
				}
				target := frame.Locator(act.target).First()
				if _, err = target.Evaluate(`e => e.scrollIntoView({ block: 'center' })`, nil); err != nil {
					return nil, nil, err
				}
				if err = settle(); err != nil {
					return nil, nil, err
				}
				r, boxErr := target.BoundingBox()
				if boxErr != nil {
					return nil, nil, boxErr
				}
				if r == nil || r.Width == 0 || r.Height == 0 {
					return nil, nil, fmt.Errorf("%s: %s has no box to tap", probeSpec.Name, act.target)
				}
				if _, err = devTools.send("Input.dispatchTouchEvent", map[string]any{"type": "touchStart", "touchPoints": []any{map[string]any{"x": r.X + r.Width/2, "y": r.Y + r.Height/2}}}); err != nil {
					return nil, nil, err
				}
				if _, err = devTools.send("Input.dispatchTouchEvent", map[string]any{"type": "touchEnd", "touchPoints": []any{}}); err != nil {
					return nil, nil, err
				}
				if err = settle(); err != nil {
					return nil, nil, err
				}
			case typing:
				if err = watch(); err != nil {
					return nil, nil, err
				}
				for _, key := range act.keys {
					if err = pwPage.Keyboard().Press(key); err != nil {
						return nil, nil, err
					}
					pwPage.WaitForTimeout(150)
				}
				pwPage.WaitForTimeout(float64(probeSpec.Typed))
			case click:
				if err = watch(); err != nil {
					return nil, nil, err
				}
				// @invariant: a point: the window clicked there (what a layer over the
				// element would take a click on it for)
				if act.at != nil {
					to := act.at(width)
					if err = pwPage.Mouse().Click(to[0], to[1]); err != nil {
						return nil, nil, err
					}
				} else if err = frame.Click(act.target); err != nil {
					return nil, nil, err
				}
				// @external: the pointer off what it clicked, which it would leave hovered, to the
				// window's bottom corner; or, once what the click opened has opened, to
				// `pointer`, a point inside it, which the pointer leaving would close
				// (moved at once, it lands beyond what is still growing)
				if probeSpec.Pointer != nil {
					if err = settle(); err != nil {
						return nil, nil, err
					}
				}
				if err = pointer(probeSpec, width); err != nil {
					return nil, nil, err
				}
				if probeSpec.Clicked != 0 {
					pwPage.WaitForTimeout(float64(probeSpec.Clicked))
				} else if err = settle(); err != nil {
					return nil, nil, err
				}
			case none:
			}
			if !slices.Contains(used, frame) {
				used = append(used, frame)
			}
			// @invariant: what the page is handed of the probe: its data, not its points
			html, err := call(frame, place, probeSpec)
			if err != nil {
				return nil, nil, err
			}
			if html == (ojson.Null{}) {
				got = got.With(ojson.Member{Key: probeSpec.Name, Value: ojson.Null{}})
				nulls = append(nulls, fmt.Sprintf("%d %s", width, probeSpec.Name))
				fmt.Printf("NULL %dpx %s: %s %s %s %s\n", width, probeSpec.Name, probeSpec.Select, probeSpec.Inject, probeSpec.Into, probeSpec.StateOn)
				continue
			}
			head, ok := html.(ojson.String)
			if !ok {
				return nil, nil, fmt.Errorf("%s: place gave %T", probeSpec.Name, html)
			}
			values, err := call(frame, read, probeSpec)
			if err != nil {
				return nil, nil, err
			}
			valuesObject, ok := values.(ojson.Object)
			if !ok {
				return nil, nil, fmt.Errorf("%s: read gave %T", probeSpec.Name, values)
			}
			entry := ojson.Object{{Key: "html", Value: ojson.String(strip(string(head)))}}.With(valuesObject...)
			if kf, ok := entry.Get("keyframes").(ojson.Object); ok {
				for _, m := range kf {
					if _, null := m.Value.(ojson.Null); null {
						nulls = append(nulls, fmt.Sprintf("%d %s @keyframes %s", width, probeSpec.Name, m.Key))
					}
				}
			}
			if act.first && probeSpec.Animations != "" {
				animations, err := call(frame, `() => { clearInterval(window.cuiWatch); return window.cuiAnimations; }`, nil)
				if err != nil {
					return nil, nil, err
				}
				entry = entry.With(ojson.Member{Key: "animations", Value: animations})
			}
			if len(probeSpec.States) > 0 {
				nodeID, err := devTools.stateNode(frame)
				if err != nil {
					return nil, nil, err
				}
				if id, _ := nodeID.(float64); id == 0 {
					return nil, nil, fmt.Errorf("%s: the DevTools session does not see the tagged element", probeSpec.Name)
				}
				tag, err := frame.AddStyleTag(playwright.FrameAddStyleTagOptions{Content: playwright.String(still)})
				if err != nil {
					return nil, nil, err
				}
				if _, err := tag.Evaluate(`e => e.setAttribute('data-cui-still', '')`); err != nil {
					return nil, nil, err
				}
				if _, err := call(frame, stillInShadow, nil); err != nil {
					return nil, nil, err
				}
				states := ojson.Object{}
				for _, state := range probeSpec.States {
					// @invariant: a state may be several at once: 'focus+focus-visible'
					var forced []any
					for _, c := range strings.Split(state, "+") {
						forced = append(forced, c)
					}
					if _, err := devTools.send("CSS.forcePseudoState", map[string]any{"nodeId": nodeID, "forcedPseudoClasses": forced}); err != nil {
						return nil, nil, err
					}
					v, err := call(frame, read, probeSpec)
					if err != nil {
						return nil, nil, err
					}
					o, ok := v.(ojson.Object)
					if !ok {
						return nil, nil, fmt.Errorf("%s: read gave %T", probeSpec.Name, v)
					}
					states = states.With(ojson.Member{Key: state, Value: o.Get("styles")})
					if _, err := devTools.send("CSS.forcePseudoState", map[string]any{"nodeId": nodeID, "forcedPseudoClasses": []any{}}); err != nil {
						return nil, nil, err
					}
				}
				entry = entry.With(ojson.Member{Key: "states", Value: states})
				if _, err := call(frame, unstill, nil); err != nil {
					return nil, nil, err
				}
			}
			got = got.With(ojson.Member{Key: probeSpec.Name, Value: entry})
		}
		byWidth[width] = got
		for _, f := range used {
			if _, err := call(f, `() => document.querySelectorAll('[data-cui-injected]').forEach(e => e.remove())`, nil); err != nil {
				return nil, nil, err
			}
		}
	}
	keys := make([]int, 0, len(byWidth))
	for w := range byWidth {
		keys = append(keys, w)
	}
	sort.Ints(keys)
	orderedWidths := ojson.Object{}
	for _, w := range keys {
		orderedWidths = append(orderedWidths, ojson.Member{Key: strconv.Itoa(w), Value: byWidth[w]})
	}
	return ojson.Object{
		{Key: "url", Value: ojson.String(spec.URL)},
		{Key: "finalUrl", Value: ojson.String(final.Scheme + "://" + final.Host + path)},
		{Key: "browser", Value: ojson.String(page.Label())},
		{Key: "date", Value: date},
		{Key: "widths", Value: orderedWidths},
	}, nulls, nil
}
