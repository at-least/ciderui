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

	"github.com/at-least/ciderui/internal/ojson"
	"github.com/at-least/ciderui/internal/pagespec"
	"github.com/at-least/ciderui/internal/probe"
	"github.com/at-least/ciderui/reference/apple.com/pages"
	"github.com/mxschmitt/playwright-go"
)

// in the frame: tag the probe's element and the one its states are forced on;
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
  // what a blur or a set moves (the page's script checking a field, a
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
  // without the probe's tags, and without query strings (the store's carry
  // session ids)
  return el.outerHTML.replace(/ data-cui-[a-z]+=""/g, '').replace(/(href|src|srcset)="([^"?]*)\?[^"]*"/g, '$1="$2?…"').slice(0, 240);
}`

var (
	pageText   = regexp.MustCompile(`>[^<]*`)
	pageWords  = regexp.MustCompile(` (aria-label|alt|title|placeholder)="[^"]+("|$)`)
	wordsMoved = ` ${1}="…${2}`
)

// the head as a result records it, without the page's words: its text, and
// the values of the attributes that hold words (one the head cuts too), so a
// result says where a value was read, not what the page says
func strip(head string) string {
	return pageWords.ReplaceAllString(pageText.ReplaceAllString(head, ">"), wordsMoved)
}

// in the frame: from now on, every 4ms, describe every animation not seen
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
        // a transition's timing is its effect's, an animation's its keyframes'
        easing: a.transitionProperty ? timing.easing : frames[0]?.easing,
        from: prop ? frames[0][prop] : null, to: prop ? frames.at(-1)[prop] : null,
        seen: Math.round(performance.now() - t0),
      });
    }
  };
  window.cuiWatch = setInterval(look, 4);
}`

const read = `(probe) => {
  // in the document or a shadow root in it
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
        // a stylesheet from another origin cannot be read: the rule, if it is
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

// in the frame: the animations watched since watchAnimations, and the watch ended
const animationsWatched = `() => { clearInterval(window.cuiWatch); return window.cuiAnimations; }`

// in the frame: what probes injected, removed
const removeInjected = `() => document.querySelectorAll('[data-cui-injected]').forEach(e => e.remove())`

const settleFor = `(ms) => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(() => setTimeout(r, ms))))`

const still = `*, *::before, *::after { transition: none !important; }`

// a document's style does not reach into a shadow root: one there too
const stillInShadow = `() => {
  const walk = (root, s) => root.querySelector(s) ?? [...root.querySelectorAll('*')].filter(e => e.shadowRoot).map(e => walk(e.shadowRoot, s)).find(Boolean) ?? null;
  const root = walk(document, '[data-cui-state]').getRootNode();
  if (root === document) return;
  const still = document.createElement('style');
  still.textContent = '*, *::before, *::after { transition: none !important; }';
  still.setAttribute('data-cui-still', '');
  root.append(still);
}`

// the state's last change must land while transitions are still off, or
// it starts one that a later probe reads in flight: flush, then remove
const unstill = `() => {
  const walk = (root, s) => root.querySelector(s) ?? [...root.querySelectorAll('*')].filter(e => e.shadowRoot).map(e => walk(e.shadowRoot, s)).find(Boolean) ?? null;
  void document.body.offsetHeight;
  for (let still; (still = walk(document, '[data-cui-still]'));) still.remove();
}`

// an in-page function's value crosses as the page's own JSON.stringify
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

// a DevTools node's attributes are its names and values in one list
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

// the DevTools node of the element tagged data-cui-state in this frame: a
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
		// in a shadow root, which DOM.querySelector does not enter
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

// what a probe does to the page before it is read: target is the
// element's selector, at the point hovered or clicked in its place (nil: the
// target's own box), keys what is typed
type probeAction struct {
	kind   actionKind
	target string
	at     pagespec.Point
	keys   []string
	// the first width the action is taken, where its animations are
	// watched and read
	first bool
}

// action is what a probe does to the page before it is read: the first kind
// a probe names alone, a hover on a spec that is not touch and a tap on one
// that is
func action(probeSpec pagespec.Probe, touch bool) (probeAction, error) {
	if probeSpec.Hover != "" || probeSpec.HoverAt != nil {
		if touch {
			return probeAction{}, fmt.Errorf("%s: a hover on a touch spec", probeSpec.Name)
		}
		return probeAction{kind: hover, target: probeSpec.Hover, at: probeSpec.HoverAt, keys: nil, first: false}, nil
	}
	switch {
	case probeSpec.Tap != "":
		if !touch {
			return probeAction{}, fmt.Errorf("%s: a tap on a spec that is not touch", probeSpec.Name)
		}
		return probeAction{kind: tap, target: probeSpec.Tap, at: nil, keys: nil, first: false}, nil
	case len(probeSpec.Type) > 0:
		return probeAction{kind: typing, target: "", at: nil, keys: probeSpec.Type, first: false}, nil
	case probeSpec.Click != "" || probeSpec.ClickAt != nil:
		return probeAction{kind: click, target: probeSpec.Click, at: probeSpec.ClickAt, keys: nil, first: false}, nil
	}
	return probeAction{kind: none, target: "", at: nil, keys: nil, first: false}, nil
}

// atFirstWidth is the action at the first width of the run the probe is read
// at: its animations are watched and read there
func (a probeAction) atFirstWidth() probeAction {
	a.first = a.kind != none
	return a
}

// atLaterWidth is the action at a width after one that took it: what a tap,
// typing or a click opens stays so as the window narrows, so it is none; a
// hover is at every width, for what the pointer opens a window's resize may
// close
func (a probeAction) atLaterWidth() probeAction {
	if a.kind != hover {
		return probeAction{kind: none, target: "", at: nil, keys: nil, first: false}
	}
	a.first = false
	return a
}

// a probe that read nothing where the page was asked for it, or a keyframes
// rule it names that the page's stylesheets lack
type null struct {
	width int
	probe pagespec.Probe
	// the rule not found; empty where the probe itself read nothing
	keyframes string
}

// measurement is one page read at its widths
type measurement struct {
	name string
	spec pagespec.Page
	// what results/<name>.go is written from
	record ojson.Object
	nulls  []null
}

func measure(name string) (measurement, error) {
	build, ok := pages.Specs[name]
	if !ok {
		return measurement{}, fmt.Errorf("PAGE=%q names no spec in pages/", name)
	}
	spec := build().Resolved()
	page, err := probe.Open(spec.Browser, spec.URL, nil)
	if err != nil {
		return measurement{}, err
	}
	record, nulls, err := measureOpen(page, spec)
	if cerr := page.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return measurement{}, err
	}
	return measurement{name: name, spec: spec, record: record, nulls: nulls}, nil
}

// lines is what a run says: where the page was asked for each probe that read
// nothing, then the run's summary
func lines(m measurement) []string {
	var lines []string
	for _, n := range m.nulls {
		if n.keyframes == "" {
			lines = append(lines, fmt.Sprintf("NULL %dpx %s: %s %s %s %s", n.width, n.probe.Name, n.probe.Select, n.probe.Inject, n.probe.Into, n.probe.StateOn))
		}
	}
	widthLabels := make([]string, 0, len(m.spec.Widths))
	for _, width := range m.spec.Widths {
		widthLabels = append(widthLabels, strconv.Itoa(width))
	}
	return append(lines, fmt.Sprintf("%s: %d probes at %spx, %d null; %s; %s", m.name, len(m.spec.Probes), strings.Join(widthLabels, ", "), len(m.nulls), m.record.Get("browser"), m.record.Get("finalUrl")))
}

func measureOpen(page probe.Page, spec pagespec.Page) (ojson.Object, []null, error) {
	pwPage := page.Playwright()
	if pwPage == nil {
		return nil, nil, fmt.Errorf("%s: measure needs Playwright's page", page.Label())
	}
	devTools, err := prepare(pwPage, spec)
	if err != nil {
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
	r := reading{spec: spec, page: pwPage, mainFrame: pwPage.MainFrame(), devTools: devTools, taken: map[string]bool{}, frames: nil}
	if spec.Wait > 0 {
		pwPage.WaitForTimeout(float64(spec.Wait))
	}
	// what a JavaScript object of width keys holds: integer keys in
	// ascending order, whatever order they were set in
	byWidth := map[int]ojson.Object{}
	var nulls []null
	for _, width := range spec.Widths {
		got, found, err := r.atWidth(width)
		nulls = append(nulls, found...)
		if err != nil {
			return nil, nil, err
		}
		byWidth[width] = got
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

// prepare is the page's DevTools session, DOM and CSS on, on a page loaded
// as its spec has it read: in its color scheme, on a touch screen
func prepare(pwPage playwright.Page, spec pagespec.Page) (session, error) {
	reload := func() error {
		_, err := pwPage.Reload(playwright.PageReloadOptions{WaitUntil: playwright.WaitUntilStateLoad})
		return err
	}
	// `colorScheme`: the page read in that scheme (prefers-color-scheme), from its load
	if spec.ColorScheme != "" {
		schemes := map[string]*playwright.ColorScheme{"dark": playwright.ColorSchemeDark, "light": playwright.ColorSchemeLight}
		scheme, ok := schemes[spec.ColorScheme]
		if !ok {
			return session{}, fmt.Errorf("colorScheme %q: dark or light", spec.ColorScheme)
		}
		if err := pwPage.EmulateMedia(playwright.PageEmulateMediaOptions{ColorScheme: scheme}); err != nil {
			return session{}, err
		}
		if err := reload(); err != nil {
			return session{}, err
		}
	}
	cdp, err := pwPage.Context().NewCDPSession(pwPage)
	if err != nil {
		return session{}, err
	}
	devTools := session{page: pwPage, cdp: cdp}
	// `touch`: the page read on a touch screen, from its load
	if spec.Touch {
		if err = probe.TouchScreen(cdp); err != nil {
			return session{}, err
		}
		if err = reload(); err != nil {
			return session{}, err
		}
		var hoverable ojson.Value
		hoverable, err = call(pwPage.MainFrame(), `() => matchMedia('(hover: hover)').matches`, nil)
		if err != nil {
			return session{}, err
		}
		if hoverable == ojson.Bool(true) {
			return session{}, errors.New("(hover: hover) matches on the emulated touch screen")
		}
	}
	if _, err = devTools.send("DOM.enable", map[string]any{}); err != nil {
		return session{}, err
	}
	if _, err = devTools.send("CSS.enable", map[string]any{}); err != nil {
		return session{}, err
	}
	return devTools, nil
}

// reading is a page being read at its widths: its DevTools session, and what
// the probes before have left
type reading struct {
	spec      pagespec.Page
	page      playwright.Page
	mainFrame playwright.Frame
	devTools  session
	// the probes whose action is taken: one that opens what stays open is
	// taken at the first width alone
	taken map[string]bool
	// the frames read so far, which may hold markup a probe injected
	frames []playwright.Frame
}

// atWidth reads, the viewport width wide, each probe that width is one of
// those it is read at; what a probe injected is removed after
func (r *reading) atWidth(width int) (ojson.Object, []null, error) {
	if err := r.page.SetViewportSize(width, 900); err != nil {
		return nil, nil, err
	}
	if _, err := call(r.mainFrame, settleFor, r.spec.Settle); err != nil {
		return nil, nil, err
	}
	var got ojson.Object
	var nulls []null
	for _, probeSpec := range r.spec.Probes {
		if len(probeSpec.Widths) > 0 && !slices.Contains(probeSpec.Widths, width) {
			continue
		}
		frame, err := r.devTools.frameOf(probeSpec)
		if err != nil {
			return nil, nil, err
		}
		value, found, err := r.probe(frame, probeSpec, width)
		nulls = append(nulls, found...)
		if err != nil {
			return nil, nil, err
		}
		got = got.With(ojson.Member{Key: probeSpec.Name, Value: value})
	}
	for _, frame := range r.frames {
		if _, err := call(frame, removeInjected, nil); err != nil {
			return nil, nil, err
		}
	}
	return got, nulls, nil
}

// probe reads one probe at the width: its action is taken, it is placed and
// read, and read under each of its states forced
func (r *reading) probe(frame playwright.Frame, probeSpec pagespec.Probe, width int) (ojson.Value, []null, error) {
	act, err := action(probeSpec, r.spec.Touch)
	if err != nil {
		return nil, nil, err
	}
	if r.taken[probeSpec.Name] {
		act = act.atLaterWidth()
	} else {
		act = act.atFirstWidth()
	}
	if act.first {
		r.taken[probeSpec.Name] = true
	}
	watched := act.first && probeSpec.Animations != ""
	if err := r.perform(frame, probeSpec, act, width); err != nil {
		return nil, nil, err
	}
	if !slices.Contains(r.frames, frame) {
		r.frames = append(r.frames, frame)
	}
	return r.read(frame, probeSpec, width, watched)
}

// perform takes the probe's action; what it opens at the first width is
// watched for its animations from then on, where the probe names some
func (r *reading) perform(frame playwright.Frame, probeSpec pagespec.Probe, act probeAction, width int) error {
	if act.first && probeSpec.Animations != "" {
		if _, err := call(frame, watchAnimations, probeSpec.Animations); err != nil {
			return err
		}
	}
	settle := func() error {
		_, err := call(r.mainFrame, settleFor, 900)
		return err
	}
	switch act.kind {
	case hover:
		// a probe's scroll before the pointer moves, so what it hovers is in
		// the window (the read's own scroll then finds it there)
		if probeSpec.Scroll != 0 {
			if _, err := call(frame, `(y) => window.scrollTo(0, y)`, probeSpec.Scroll); err != nil {
				return err
			}
			if err := settle(); err != nil {
				return err
			}
		}
		var to [2]float64
		if act.at != nil {
			to = act.at(width)
		} else {
			box, err := frame.Locator(act.target).First().BoundingBox()
			if err != nil {
				return err
			}
			if box == nil || box.Width == 0 || box.Height == 0 {
				return fmt.Errorf("%s: %s has no box to hover", probeSpec.Name, act.target)
			}
			to = [2]float64{box.X + box.Width/2, box.Y + box.Height/2}
		}
		if err := r.page.Mouse().Move(to[0], to[1], playwright.MouseMoveOptions{Steps: playwright.Int(12)}); err != nil {
			return err
		}
		r.page.WaitForTimeout(float64(probeSpec.Hovered))
		if probeSpec.Pointer != nil {
			to := probeSpec.Pointer(width)
			if err := r.page.Mouse().Move(to[0], to[1], playwright.MouseMoveOptions{Steps: playwright.Int(6)}); err != nil {
				return err
			}
			if err := settle(); err != nil {
				return err
			}
		}
	case tap:
		target := frame.Locator(act.target).First()
		if _, err := target.Evaluate(`e => e.scrollIntoView({ block: 'center' })`, nil); err != nil {
			return err
		}
		if err := settle(); err != nil {
			return err
		}
		box, err := target.BoundingBox()
		if err != nil {
			return err
		}
		if box == nil || box.Width == 0 || box.Height == 0 {
			return fmt.Errorf("%s: %s has no box to tap", probeSpec.Name, act.target)
		}
		if err := probe.TouchTap(r.devTools.cdp, box.X+box.Width/2, box.Y+box.Height/2); err != nil {
			return err
		}
		if err := settle(); err != nil {
			return err
		}
	case typing:
		for _, key := range act.keys {
			if err := r.page.Keyboard().Press(key); err != nil {
				return err
			}
			r.page.WaitForTimeout(150)
		}
		r.page.WaitForTimeout(float64(probeSpec.Typed))
	case click:
		// a point: the window clicked there (what a layer over the
		// element would take a click on it for)
		if act.at != nil {
			to := act.at(width)
			if err := r.page.Mouse().Click(to[0], to[1]); err != nil {
				return err
			}
		} else if err := frame.Click(act.target); err != nil {
			return err
		}
		// the pointer off what it clicked, which it would leave hovered, to the
		// window's bottom corner; or, once what the click opened has opened, to
		// `pointer`, a point inside it, which the pointer leaving would close
		// (moved at once, it lands beyond what is still growing)
		if probeSpec.Pointer != nil {
			if err := settle(); err != nil {
				return err
			}
		}
		to := [2]float64{0, 899}
		if probeSpec.Pointer != nil {
			to = probeSpec.Pointer(width)
		}
		if err := r.page.Mouse().Move(to[0], to[1]); err != nil {
			return err
		}
		if probeSpec.AfterClick.Settles() {
			if err := settle(); err != nil {
				return err
			}
		} else {
			r.page.WaitForTimeout(float64(probeSpec.AfterClick.Ms()))
		}
	case none:
	}
	return nil
}

// read places the probe and reads it: what the record holds for it at the
// width, with what read nothing
func (r *reading) read(frame playwright.Frame, probeSpec pagespec.Probe, width int, watched bool) (ojson.Value, []null, error) {
	// what the page is handed of the probe: its data, not its points
	html, err := call(frame, place, probeSpec)
	if err != nil {
		return nil, nil, err
	}
	if html == (ojson.Null{}) {
		return ojson.Null{}, []null{{width: width, probe: probeSpec, keyframes: ""}}, nil
	}
	head, ok := html.(ojson.String)
	if !ok {
		return nil, nil, fmt.Errorf("%s: place gave %T", probeSpec.Name, html)
	}
	values, err := call(frame, read, probeSpec)
	if err != nil {
		return nil, nil, err
	}
	valueObject, ok := values.(ojson.Object)
	if !ok {
		return nil, nil, fmt.Errorf("%s: read gave %T", probeSpec.Name, values)
	}
	entry := ojson.Object{{Key: "html", Value: ojson.String(strip(string(head)))}}.With(valueObject...)
	var nulls []null
	for _, rule := range keyframeNulls(entry) {
		nulls = append(nulls, null{width: width, probe: probeSpec, keyframes: rule})
	}
	if watched {
		var animations ojson.Value
		if animations, err = call(frame, animationsWatched, nil); err != nil {
			return nil, nil, err
		}
		entry = entry.With(ojson.Member{Key: "animations", Value: animations})
	}
	if len(probeSpec.States) > 0 {
		if entry, err = r.forceStates(frame, probeSpec, entry); err != nil {
			return nil, nil, err
		}
	}
	return entry, nulls, nil
}

// keyframeNulls names each @keyframes rule the entry's keyframes hold as
// null: the page's stylesheets lack it
func keyframeNulls(entry ojson.Object) []string {
	rules, ok := entry.Get("keyframes").(ojson.Object)
	if !ok {
		return nil
	}
	var names []string
	for _, rule := range rules {
		if _, missing := rule.Value.(ojson.Null); missing {
			names = append(names, rule.Key)
		}
	}
	return names
}

// forceStates reads the probe under each of its states forced in turn,
// transitions off, and gives the entry with them as its `states`
func (r *reading) forceStates(frame playwright.Frame, probeSpec pagespec.Probe, entry ojson.Object) (ojson.Object, error) {
	nodeID, err := r.devTools.stateNode(frame)
	if err != nil {
		return nil, err
	}
	if id, _ := nodeID.(float64); id == 0 {
		return nil, fmt.Errorf("%s: the DevTools session does not see the tagged element", probeSpec.Name)
	}
	tag, err := frame.AddStyleTag(playwright.FrameAddStyleTagOptions{Content: playwright.String(still)})
	if err != nil {
		return nil, err
	}
	if _, err := tag.Evaluate(`e => e.setAttribute('data-cui-still', '')`); err != nil {
		return nil, err
	}
	if _, err := call(frame, stillInShadow, nil); err != nil {
		return nil, err
	}
	states := ojson.Object{}
	for _, state := range probeSpec.States {
		// a state may be several at once: 'focus+focus-visible'
		var forced []any
		for _, class := range strings.Split(state, "+") {
			forced = append(forced, class)
		}
		if _, err := r.devTools.send("CSS.forcePseudoState", map[string]any{"nodeId": nodeID, "forcedPseudoClasses": forced}); err != nil {
			return nil, err
		}
		value, err := call(frame, read, probeSpec)
		if err != nil {
			return nil, err
		}
		under, ok := value.(ojson.Object)
		if !ok {
			return nil, fmt.Errorf("%s: read gave %T", probeSpec.Name, value)
		}
		states = states.With(ojson.Member{Key: state, Value: under.Get("styles")})
		if _, err := r.devTools.send("CSS.forcePseudoState", map[string]any{"nodeId": nodeID, "forcedPseudoClasses": []any{}}); err != nil {
			return nil, err
		}
	}
	if _, err := call(frame, unstill, nil); err != nil {
		return nil, err
	}
	return entry.With(ojson.Member{Key: "states", Value: states}), nil
}
