//go:build browser

// The system's settings a page must follow, read off every example as it
// ships, so a new part is held with no line of its own.
package settings

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/check"
	"github.com/at-least/ciderui/internal/harness"
	"github.com/at-least/ciderui/internal/kit"
	"github.com/mxschmitt/playwright-go"
)

type page struct {
	t    *testing.T
	repo kit.Repo
	*browser.Page
}

type openSpec struct {
	set, html string
}

func open(t *testing.T, b *browser.Browser, repo kit.Repo, spec openSpec, o browser.Options) page {
	t.Helper()
	css, err := repo.Shipped(spec.set)
	if err != nil {
		t.Fatal(err)
	}
	p, err := b.Open(css, spec.html, o)
	if err != nil {
		t.Fatal(err)
	}
	return page{t: t, repo: repo, Page: p}
}

func (p page) close() {
	if err := p.Close(); err != nil {
		p.t.Error(err)
	}
}

func (p page) eval(js string, arg any) any {
	p.t.Helper()
	v, err := p.Evaluate(js, arg)
	if err != nil {
		p.t.Fatal(err)
	}
	return v
}

type mediaFeature struct {
	name, value string
}

func (p page) emulate(f mediaFeature) {
	p.t.Helper()
	cdp, err := p.Page.Page.Context().NewCDPSession(p.Page.Page)
	if err != nil {
		p.t.Fatal(err)
	}
	if _, err = cdp.Send("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": f.name, "value": f.value}}}); err != nil {
		p.t.Fatal(err)
	}
	on, err := p.Matches("(" + f.name + ": " + f.value + ")")
	if err != nil {
		p.t.Fatal(err)
	}
	check.Equal(p.t, fmt.Sprintf("%s: %s is on (the control)", f.name, f.value), strconv.FormatBool(on), "true")
}

func (p page) show(part kit.Part, file string) {
	p.t.Helper()
	html, err := p.repo.FramedExampleHTML(part, file)
	if err != nil {
		p.t.Fatal(err)
	}
	p.eval(`(html) => { document.body.innerHTML = html; }`, html)
}

func (p page) colorOf(value string) string {
	p.t.Helper()
	res, ok := p.eval(`(v) => {
  const probe = document.createElement('i');
  probe.style.color = v;
  document.body.append(probe);
  const color = getComputedStyle(probe).color;
  probe.remove();
  return color;
}`, value).(string)
	if !ok {
		p.t.Fatalf("colorOf(%q): unexpected type", value)
	}
	return res
}

// Reduce Transparency: nothing blurs what is behind it, no ground lets it show.
// A tint or a dim is not a ground: under this alpha it colors what is behind on
// purpose. A mark too small to hold text is not one either. A field is near white
// on a page it is the same color as.
const (
	tint = 0.5
	mark = 24
)

// the field's ground allowed on a field's own box alone: the bar's translucent
// white is the same color, and its Reduce Transparency side read as a field's
const (
	fieldToken = "--cui-c-field"
	fieldOn    = ".cui-field-input, .cui-option-label"
)

const throughGround = `([tint, mark, field, fieldOn]) => [...document.body.querySelectorAll('*')].flatMap((e) => [null, '::before', '::after'].flatMap((pseudo) => {
  const cs = getComputedStyle(e, pseudo);
  const name = e.tagName.toLowerCase() + '.' + e.className + (pseudo ?? '');
  const alpha = Number(cs.backgroundColor.match(/, ([\d.]+)\)$/)?.[1] ?? cs.backgroundColor.match(/\/ ([\d.]+)\)$/)?.[1] ?? 1);
  return [
    ...(cs.backdropFilter !== 'none' ? [name + ' blurs'] : []),
    ...(alpha > tint && alpha < 1 && e.getBoundingClientRect().height >= mark && !(pseudo === null && e.matches(fieldOn) && cs.backgroundColor === field) ? [name + ' on ' + cs.backgroundColor] : []),
  ];
}))`

// Increase Contrast: secondary text and edges at the text's color
type slot struct {
	strong string
	names  []string
}

var contrast = []struct {
	set   string
	slots []slot
}{
	{"site", []slot{
		{"--cui-c-text", []string{"--cui-c-text-2", "--cui-c-text-3", "--cui-c-border", "--cui-c-divider"}},
		{"--cui-c-on-bar-hover", []string{"--cui-c-on-bar"}},
		{"--cui-c-on-footer-title", []string{"--cui-c-on-footer", "--cui-c-on-footer-link", "--cui-c-footer-separator"}},
	}},
	{"console", []slot{
		{"--cui-c-console-neutral-label-primary", []string{"--cui-c-console-neutral-label-secondary", "--cui-c-console-field-border", "--cui-c-console-neutral-border-secondary", "--cui-c-console-dialog-stroke"}},
	}},
}

func TestNothingShowsThroughAnExampleUnderReduceTransparency(t *testing.T) {
	repo := harness.Repo(t)
	b := browser.Launch(t, repo)
	parts, err := repo.Parts()
	if err != nil {
		t.Fatal(err)
	}
	for _, set := range kit.Sets {
		opened := open(t, b, repo, openSpec{set: set.Name, html: ""}, browser.Options{Width: browser.DefaultWidth, Height: browser.DefaultHeight})
		opened.emulate(mediaFeature{name: "prefers-reduced-transparency", value: "reduce"})
		field := opened.colorOf("var(" + fieldToken + ")")
		read := 0
		for _, width := range []int{1200, 390} {
			if resizeErr := opened.Resize(width); resizeErr != nil {
				t.Fatal(resizeErr)
			}
			for _, part := range parts {
				if part.Set != set.Name {
					continue
				}
				files, filesErr := repo.ExampleFiles(part)
				if filesErr != nil {
					t.Fatal(filesErr)
				}
				for _, file := range files {
					opened.show(part, file)
					var found []string
					if decodeErr := browser.Decode(opened.eval(throughGround, []any{tint, mark, field, fieldOn}), &found); decodeErr != nil {
						t.Fatal(decodeErr)
					}
					read++
					check.Equal(t, fmt.Sprintf("%s/%s at %dpx: nothing shows through under Reduce Transparency", part.Name, file, width), strings.Join(found, " | "), "")
				}
			}
		}
		if read == 0 {
			t.Errorf("%s: %d examples read, want every one of the set's", set.Name, read)
		}
		opened.close()
	}
}

func TestSecondaryTextAndEdgesTakeTheTextsColorUnderIncreaseContrast(t *testing.T) {
	repo := harness.Repo(t)
	b := browser.Launch(t, repo)
	for _, c := range contrast {
		p := open(t, b, repo, openSpec{set: c.set, html: ""}, browser.Options{Width: browser.DefaultWidth, Height: browser.DefaultHeight})
		for _, s := range c.slots {
			for _, name := range s.names {
				atRest := p.colorOf("var(" + name + ")")
				check.Hold(t, atRest != p.colorOf("var("+s.strong+")"), fmt.Sprintf("%s is %s at rest already, both %s: the control holds nothing", name, s.strong, atRest))
			}
		}
		p.emulate(mediaFeature{name: "prefers-contrast", value: "more"})
		for _, s := range c.slots {
			for _, name := range s.names {
				check.Equal(t, fmt.Sprintf("%s is %s under Increase Contrast", name, s.strong), p.colorOf("var("+name+")"), p.colorOf("var("+s.strong+")"))
			}
		}
		p.close()
	}
}

// no neutral text is under AAA's 7:1 in any example; a hue, on the text or under it, is an accent's, a
// link's or a status's, held to 4.5:1 (tokens.css)
func TestEveryExamplesNeutralTextStandsSevenToOneUnderIncreaseContrast(t *testing.T) {
	repo := harness.Repo(t)
	launched := browser.Launch(t, repo)
	parts, err := repo.Parts()
	if err != nil {
		t.Fatal(err)
	}
	axeDir, err := harness.Tools(t).FetchAxe()
	if err != nil {
		t.Fatal(err)
	}
	axe, err := os.ReadFile(filepath.Join(axeDir, "axe.min.js"))
	if err != nil {
		t.Fatal(err)
	}
	// enable Increase Contrast emulation on a reused page before swapping examples so no example triggers a contrast-change transition.
	pages := map[string]page{}
	read := 0
	defer func() {
		for _, p := range pages {
			p.close()
		}
	}()
	for _, part := range parts {
		files, err := repo.ExampleFiles(part)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			current, ok := pages[part.Set]
			if !ok {
				current = open(t, launched, repo, openSpec{set: part.Set, html: ""}, browser.Options{Width: browser.DefaultWidth, Height: browser.DefaultHeight})
				current.emulate(mediaFeature{name: "prefers-contrast", value: "more"})
				if _, err := current.Page.Page.AddScriptTag(playwright.PageAddScriptTagOptions{Content: playwright.String(string(axe))}); err != nil {
					t.Fatal(err)
				}
				pages[part.Set] = current
			}
			current.show(part, file)
			read++
			var found []struct {
				Target string `json:"target"`
				FG     string `json:"fg"`
				BG     string `json:"bg"`
			}
			// wait only for CSS transitions (not infinite animations like spinners, which hang) before axe reads.
			if err := browser.Decode(current.eval(`async () => {
  await Promise.all(document.getAnimations().filter((a) => a instanceof CSSTransition).map((a) => a.finished));
  const r = await axe.run(document, { runOnly: { type: 'rule', values: ['color-contrast-enhanced'] }, resultTypes: ['violations'] });
  return r.violations.flatMap((v) => v.nodes.map((n) => ({ target: n.target.join(' '), fg: n.any[0].data.fgColor, bg: n.any[0].data.bgColor })));
}`, nil), &found); err != nil {
				t.Fatal(err)
			}
			// axe's color-contrast-enhanced reports only AA-passing text below AAA (7:1), not failures below 4.5:1.
			var neutral []string
			for _, f := range found {
				if !hue(t, f.FG) && !hue(t, f.BG) {
					neutral = append(neutral, f.Target+" "+f.FG+" on "+f.BG)
				}
			}
			check.Equal(t, fmt.Sprintf("%s/%s: its neutral text 7:1 under Increase Contrast", part.Name, file), strings.Join(neutral, " | "), "")
		}
	}
	// a check of no example would pass having held nothing
	if read == 0 {
		t.Error("no example read under Increase Contrast, want every one")
	}
}

func TestTheConsoleFollowsTheSystemsAppearanceTheSiteSetStaysLightAndAClassSetsEither(t *testing.T) {
	repo := harness.Repo(t)
	const lightGround, darkGround = "rgb(255, 255, 255)", "rgb(0, 0, 0)"
	b := browser.Launch(t, repo)
	for _, tc := range []struct {
		what, set, rootClass string
		systemDark           bool
		want                 string
	}{
		{what: "the console, the system dark: dark", set: "console", rootClass: "", systemDark: true, want: darkGround},
		{what: "the console, the system light: light", set: "console", rootClass: "", systemDark: false, want: lightGround},
		{what: "the console with cui-light, the system dark: light", set: "console", rootClass: "cui-light", systemDark: true, want: lightGround},
		{what: "the console with cui-dark, the system light: dark", set: "console", rootClass: "cui-dark", systemDark: false, want: darkGround},
		{what: "the site set, the system dark: light", set: "site", rootClass: "", systemDark: true, want: lightGround},
		{what: "the site set with cui-dark, the system light: dark", set: "site", rootClass: "cui-dark", systemDark: false, want: darkGround},
	} {
		p := open(t, b, repo, openSpec{set: tc.set, html: "<i></i>"}, browser.Options{Width: browser.DefaultWidth, Height: browser.DefaultHeight, Dark: tc.systemDark})
		p.eval(`(c) => { if (c) document.documentElement.classList.add(c); }`, tc.rootClass)
		got, err := p.Read("body", []string{"background-color"}, browser.ReadOptions{})
		if err != nil {
			t.Fatal(err)
		}
		p.close()
		check.Equal(t, tc.what, got["background-color"], tc.want)
	}
}

func hue(t *testing.T, hex string) bool {
	t.Helper()
	var channels []int64
	for _, i := range []int{1, 3, 5} {
		v, err := strconv.ParseInt(hex[i:i+2], 16, 0)
		if err != nil {
			t.Fatalf("axe gave %q, no #rrggbb", hex)
		}
		channels = append(channels, v)
	}
	return slices.Max(channels)-slices.Min(channels) > 16
}
