//go:build browser

package page

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/at-least/ciderui/internal/browser"
	"github.com/at-least/ciderui/internal/check"
	"github.com/at-least/ciderui/internal/harness"
	"github.com/at-least/ciderui/internal/kit"
	"github.com/at-least/ciderui/internal/pinned"
	"github.com/at-least/ciderui/internal/reference"
	apple "github.com/at-least/ciderui/reference/apple.com/results"
)

const (
	html = `<p id="text">Text <strong id="strong">bold</strong> <b id="b">bold</b></p><p id="sans" class="font-sans">sans</p><button id="button">Buy</button>
<section id="dark" class="cui-dark dark:underline"><p id="in-dark" class="dark:underline">in a dark block</p>
  <div id="light" class="cui-light"><p id="in-light" class="dark:underline">light inside dark</p></div></section>
<p id="outside" class="dark:underline">outside</p><p id="moving" style="transition: color 1s 0.5s">moving</p><button id="plain" class="outline-none">Plain</button>
<p id="md" class="md:underline">md</p><p id="lg" class="lg:underline">lg</p><p id="xl" class="xl:underline">xl</p>
<style>@keyframes cui-test { to { opacity: 0.5; } }</style><p id="animated" style="animation: cui-test 1s infinite">animated</p><div id="smooth" style="scroll-behavior: smooth">smooth</div>
<div id="fixed" style="background-attachment: fixed">fixed</div><style>#pseudo::before { content: ""; transition: color 1s 0.5s; animation: cui-test 1s infinite; }</style><p id="pseudo">pseudo</p>`
	stack        = `-apple-system, BlinkMacSystemFont, Inter, "Helvetica Neue", Helvetica, Arial, "PingFang TC", "Noto Sans TC", "Noto Sans CJK TC", "Microsoft JhengHei", sans-serif`
	desktopWidth = 1200
)

var (
	light      = map[string]string{"color": "rgb(29, 29, 31)", "background-color": "rgb(255, 255, 255)"}
	dark       = map[string]string{"color": "rgb(245, 245, 247)", "background-color": "rgb(0, 0, 0)"}
	mozSmooth  = regexp.MustCompile(`(^|[}\s])body\{[^}]*-moz-osx-font-smoothing:grayscale`)
	minWidth   = regexp.MustCompile(`min-width:[^)]+`)
	divider    = map[string]string{"site": "--cui-c-divider", "console": "--cui-c-console-neutral-border-tertiary"}
	ownClasses = "text-body text-secondary text-error bg-page bg-alt border border-t border-border border-divider text-link animate-spin"
)

type setColor struct {
	id, classes, prop string
	token             map[string]string
}

var setColors = []setColor{
	{"body", "text-body", "color", map[string]string{"site": "--cui-c-text", "console": "--cui-c-console-neutral-label-primary"}},
	{"secondary", "text-secondary", "color", map[string]string{"site": "--cui-c-text-2", "console": "--cui-c-console-neutral-label-secondary"}},
	{"error", "text-error", "color", map[string]string{"site": "--cui-c-error", "console": "--cui-c-console-error-label-primary"}},
	{"page", "bg-page", "background-color", map[string]string{"site": "--cui-c-bg", "console": "--cui-c-console-neutral-background-primary"}},
	{"alt", "bg-alt", "background-color", map[string]string{"site": "--cui-c-bg-alt", "console": "--cui-c-console-card"}},
	{"edge", "border border-border", "border-top-color", map[string]string{"site": "--cui-c-border", "console": "--cui-c-console-field-border"}},
	{"bare", "border", "border-top-color", divider},
	{"top", "border-t", "border-top-color", divider},
	{"divider", "border border-divider", "border-top-color", divider},
	{"link", "text-link", "color", map[string]string{"site": "--cui-c-link", "console": "--cui-c-console-brand-label-primary"}},
}

type page struct {
	t *testing.T
	*browser.Page
}

type pageDoc struct {
	css, html string
}

func open(t *testing.T, b *browser.Browser, doc pageDoc, o browser.Options) page {
	t.Helper()
	p, err := b.Open(doc.css, doc.html, o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := p.Close(); err != nil {
			t.Error(err)
		}
	})
	return page{t: t, Page: p}
}

func (p page) read(selector string, props []string, o browser.ReadOptions) map[string]string {
	p.t.Helper()
	got, err := p.Read(selector, props, o)
	if err != nil {
		p.t.Fatal(err)
	}
	return got
}

type element struct {
	p        page
	selector string
}

func (p page) element(selector string) element {
	return element{p: p, selector: selector}
}

func (e element) value(name string) string {
	e.p.t.Helper()
	return e.p.read(e.selector, []string{name}, browser.ReadOptions{})[name]
}

func (p page) resize(width int) {
	p.t.Helper()
	if err := p.Resize(width); err != nil {
		p.t.Fatal(err)
	}
}

type appleProbe struct {
	t     *testing.T
	page  reference.Page
	probe string
	state string
}

func (a appleProbe) value(name string) string {
	a.t.Helper()
	var v string
	var err error
	if a.state == "" {
		v, err = a.page.Value(a.probe, desktopWidth, name)
	} else {
		v, err = a.page.StateValue(a.probe, desktopWidth, a.state, name)
	}
	if err != nil {
		a.t.Fatal(err)
	}
	return v
}

const kitClasses = "dark:underline outline-none md:underline lg:underline xl:underline bg-secondary bg-error text-alt bg-alt font-sans"

// memo compiles a sheet once for the package, on its first call: each compile is a Tailwind run. The repository
// and the tools are found before, so a test that fails finding them leaves the compile to the next
func memo(compile func(repo kit.Repo, tools *pinned.Cache) (string, error)) func(t *testing.T) string {
	var (
		once sync.Once
		css  string
		err  error
	)
	return func(t *testing.T) string {
		t.Helper()
		repo, tools := harness.Repo(t), harness.Tools(t)
		once.Do(func() { css, err = compile(repo, tools) })
		if err != nil {
			t.Fatal(err)
		}
		return css
	}
}

func compileKitSheet(repo kit.Repo, tools *pinned.Cache) (string, error) {
	return repo.Compile(tools, kit.Sheet{CSS: "@import \"index.css\";\n@import \"site.css\";", Classes: kitClasses, Sources: nil})
}

var kitSheet = memo(compileKitSheet)

func openKitPage(t *testing.T, b *browser.Browser, o browser.Options) page {
	t.Helper()
	return open(t, b, pageDoc{css: kitSheet(t), html: html}, o)
}

var desktop = browser.Options{Width: browser.DefaultWidth, Height: browser.DefaultHeight}

func TestTheBodyDrawsAppleComsTextInTheKitsStack(t *testing.T) {
	repo := harness.Repo(t)
	css := kitSheet(t)
	opened := open(t, browser.Launch(t, repo, harness.InImage(t)), pageDoc{css: css, html: html}, desktop)
	body := opened.read("body", []string{"font-size", "line-height", "font-weight", "color", "background-color", "-webkit-font-smoothing", "font-synthesis", "text-rendering", "letter-spacing", "font-family"}, browser.ReadOptions{})
	homeBody := appleProbe{t: t, page: apple.Home, probe: "page.body", state: ""}
	for _, prop := range []string{"font-size", "line-height", "font-weight", "color", "background-color", "-webkit-font-smoothing", "font-synthesis", "text-rendering"} {
		check.Equal(t, fmt.Sprintf("body %s is apple.com's home:page.body", prop), body[prop], homeBody.value(prop))
	}
	// Firefox's, on macOS: Chromium drops it, so the stylesheet is read
	check.Hold(t, mozSmooth.MatchString(css), "body declares no -moz-osx-font-smoothing: grayscale, which apple.com's stylesheets do")
	fitted := 17.0
	check.Within(t, "body letter-spacing is the 17px fitted value", body["letter-spacing"], check.Number(fitted*0.0029)+"px", 0.001)
	check.Equal(t, "body font-family is the stack", body["font-family"], stack)
	check.Equal(t, "font-sans is the stack, not Tailwind's", opened.element("#sans").value("font-family"), stack)
}

func TestStrongAndBAreAppleComsBoldWeight(t *testing.T) {
	repo := harness.Repo(t)
	opened := openKitPage(t, browser.Launch(t, repo, harness.InImage(t)), desktop)
	storeStrong := appleProbe{t: t, page: apple.Store, probe: "page.strong", state: ""}.value("font-weight")
	for _, id := range []string{"strong", "b"} {
		check.Equal(t, fmt.Sprintf("%s is apple.com's store:page.strong weight", id), opened.element("#"+id).value("font-weight"), storeStrong)
	}
}

func TestTheFocusRingIsAppleComsOnKeyboardFocusAloneAndAUtilityDropsIt(t *testing.T) {
	repo := harness.Repo(t)
	opened := openKitPage(t, browser.Launch(t, repo, harness.InImage(t)), desktop)
	ringProps := []string{"outline-style", "outline-color", "outline-width", "outline-offset"}
	ring := opened.read("#button", ringProps, browser.ReadOptions{State: []string{"focus-visible"}})
	homeFocus := appleProbe{t: t, page: apple.Home, probe: "button", state: "focus-visible"}
	for _, prop := range ringProps {
		check.Equal(t, fmt.Sprintf("the focus ring's %s is apple.com's home:button:focus-visible", prop), ring[prop], homeFocus.value(prop))
	}
	check.Equal(t, "no ring at rest", opened.element("#button").value("outline-style"), "none")
	check.Equal(t, "a utility on the element wins over base.css: outline-none drops the ring", opened.read("#plain", []string{"outline-style"}, browser.ReadOptions{State: []string{"focus-visible"}})["outline-style"], "none")
}

func TestACuiDarkOrCuiLightBlockDrawsItsOwnSchemesTextAndGround(t *testing.T) {
	repo := harness.Repo(t)
	opened := openKitPage(t, browser.Launch(t, repo, harness.InImage(t)), desktop)
	for _, block := range []struct {
		id, what, scheme string
		// a paragraph paints no ground of its own: only the blocks do
		ground bool
	}{
		{id: "text", what: "text on the page", scheme: "light", ground: false},
		{id: "dark", what: "a cui-dark block", scheme: "dark", ground: true},
		{id: "in-dark", what: "text in a cui-dark block", scheme: "dark", ground: false},
		{id: "light", what: "a cui-light block inside a dark one", scheme: "light", ground: true},
		{id: "in-light", what: "text in a cui-light block inside a dark one", scheme: "light", ground: false},
	} {
		want := light
		if block.scheme == "dark" {
			want = dark
		}
		got := opened.read("#"+block.id, []string{"color", "background-color"}, browser.ReadOptions{})
		check.Equal(t, fmt.Sprintf("%s: its color %s", block.what, block.scheme), got["color"], want["color"])
		if block.ground {
			check.Equal(t, fmt.Sprintf("%s: its ground %s", block.what, block.scheme), got["background-color"], want["background-color"])
		}
	}
}

func TestTheDarkVariantAppliesInACuiDarkBlockWhateverTheSystemsAppearance(t *testing.T) {
	repo := harness.Repo(t)
	b := browser.Launch(t, repo, harness.InImage(t))
	opened := openKitPage(t, b, desktop)
	for _, block := range []struct{ id, what, want string }{
		{"dark", "applies to the dark block itself", "underline"},
		{"in-dark", "applies in a dark block", "underline"},
		{"outside", "does not apply outside", "none"},
		{"in-light", "applies in a light block inside a dark one too: for what no token carries", "underline"},
	} {
		check.Equal(t, "dark: "+block.what, opened.element("#"+block.id).value("text-decoration-line"), block.want)
	}
	inDark := openKitPage(t, b, browser.Options{Width: browser.DefaultWidth, Height: browser.DefaultHeight, Dark: true})
	check.Equal(t, "dark: does not follow the OS's appearance", inDark.element("#outside").value("text-decoration-line"), "none")
}

func TestOfATextAndAGroundColorsNamesOnlyItsOwnKindIsAUtility(t *testing.T) {
	css := kitSheet(t)
	var utilities []string
	for _, u := range []string{"bg-alt", "bg-secondary", "bg-error", "text-alt"} {
		if strings.Contains(css, "."+u+"{") {
			utilities = append(utilities, u)
		}
	}
	check.Equal(t, "text- and bg- names apart: of bg-alt, bg-secondary, bg-error and text-alt, bg-alt alone a utility", strings.Join(utilities, " "), "bg-alt")
}

func TestTheBreakpointsAreAppleComsThreeAndNoOther(t *testing.T) {
	repo := harness.Repo(t)
	breakpoints := []struct {
		id        string
		below, at int
	}{{"md", 734, 735}, {"lg", 1068, 1069}, {"xl", 1440, 1441}}
	breakpointSheet, err := repo.CompileOwnSheet(harness.Tools(t), "sm:underline md:underline lg:underline xl:underline 2xl:underline")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, bp := range breakpoints {
		want = append(want, fmt.Sprintf("min-width:%dpx", bp.at))
	}
	check.Equal(t, "the kit's breakpoints alone: no sm: or 2xl:", strings.Join(minWidth.FindAllString(breakpointSheet, -1), " "), strings.Join(want, " "))
	opened := openKitPage(t, browser.Launch(t, repo, harness.InImage(t)), desktop)
	for _, bp := range breakpoints {
		opened.resize(bp.below)
		check.Equal(t, fmt.Sprintf("%s: not at %dpx", bp.id, bp.below), opened.element("#"+bp.id).value("text-decoration-line"), "none")
		opened.resize(bp.at)
		check.Equal(t, fmt.Sprintf("%s: from %dpx, apple.com's", bp.id, bp.at), opened.element("#"+bp.id).value("text-decoration-line"), "underline")
	}
}

func TestReducedMotionStillsEveryTransitionAndEndsEveryAnimationAtOnce(t *testing.T) {
	repo := harness.Repo(t)
	b := browser.Launch(t, repo, harness.InImage(t))
	check.Equal(t, "a transition moves without the preference", openKitPage(t, b, desktop).element("#moving").value("transition-duration"), "1s")
	opened := openKitPage(t, b, browser.Options{Width: browser.DefaultWidth, Height: browser.DefaultHeight, ReducedMotion: true})
	for _, drawn := range []struct{ moving, animated, pseudo, what string }{
		{"#moving", "#animated", "", "an element"},
		{"#pseudo", "#pseudo", "::before", "a pseudo-element"},
	} {
		transition := opened.read(drawn.moving, []string{"transition-duration", "transition-delay"}, browser.ReadOptions{Pseudo: drawn.pseudo})
		check.Equal(t, fmt.Sprintf("reduced motion stills %s's transition", drawn.what), transition["transition-duration"], "0s")
		check.Equal(t, fmt.Sprintf("reduced motion drops %s's transition delay", drawn.what), transition["transition-delay"], "0s")
		animation := opened.read(drawn.animated, []string{"animation-duration", "animation-delay", "animation-iteration-count"}, browser.ReadOptions{Pseudo: drawn.pseudo})
		for _, pw := range [][2]string{{"animation-duration", "0.001s"}, {"animation-delay", "-0.001s"}, {"animation-iteration-count", "1"}} {
			check.Equal(t, fmt.Sprintf("reduced motion ends %s's animation at once, once: %s", drawn.what, pw[0]), animation[pw[0]], pw[1])
		}
	}
	check.Equal(t, "reduced motion scrolls at once", opened.element("#smooth").value("scroll-behavior"), "auto")
	check.Equal(t, "reduced motion scrolls a fixed background with its page", opened.element("#fixed").value("background-attachment"), "scroll")
}

// a site's setup as README.md tells it
func openSetPage(t *testing.T, b *browser.Browser, repo kit.Repo, set, own, html string) page {
	t.Helper()
	shipped, err := repo.Shipped(set)
	if err != nil {
		t.Fatal(err)
	}
	opened := open(t, b, pageDoc{css: shipped, html: html}, browser.Options{Width: browser.DefaultWidth, Height: browser.DefaultHeight, ReducedMotion: true})
	if err := opened.AddStyle(own); err != nil {
		t.Fatal(err)
	}
	return opened
}

func compileOwnSheet(repo kit.Repo, tools *pinned.Cache) (string, error) {
	return repo.CompileOwnSheet(tools, ownClasses)
}

var ownSheet = memo(compileOwnSheet)

func TestASitesOwnUtilitiesDrawTheColorsOfTheSetItsPageLinks(t *testing.T) {
	repo := harness.Repo(t)
	own := ownSheet(t)
	b := browser.Launch(t, repo, harness.InImage(t))
	drawn := map[string]map[string]string{}
	for _, set := range kit.Sets {
		var html strings.Builder
		for _, c := range setColors {
			fmt.Fprintf(&html, `<p id="%s" class="%s">a</p><p id="%s-want" style="%s: var(%s); border-style: solid">a</p>`, c.id, c.classes, c.id, c.prop, c.token[set.Name])
		}
		html.WriteString(`<style>#bare-pseudo::before, #bare-pseudo::after { content: ""; display: block; border-top-width: 1px; border-top-style: solid; }</style><p id="bare-pseudo">a</p>`)
		drawn[set.Name] = map[string]string{}
		// dark too, on a page of its own: the console's link and accent share a light side
		for _, scheme := range []string{"light", "dark"} {
			opened := openSetPage(t, b, repo, set.Name, own, html.String())
			if scheme == "dark" {
				if _, err := opened.Evaluate(`() => document.documentElement.classList.add('cui-dark')`, nil); err != nil {
					t.Fatal(err)
				}
			}
			want := map[string]string{}
			for _, c := range setColors {
				got := opened.element("#" + c.id).value(c.prop)
				want[c.id] = opened.element("#" + c.id + "-want").value(c.prop)
				if scheme == "light" {
					drawn[set.Name][c.id] = got
				}
				check.Equal(t, fmt.Sprintf("%s, %s: a site's own %s draws %s", set.Name, scheme, c.classes, c.token[set.Name]), got, want[c.id])
			}
			for _, pseudo := range []string{"::before", "::after"} {
				check.Equal(t, fmt.Sprintf("%s, %s: a bare border on %s draws %s too", set.Name, scheme, pseudo, divider[set.Name]), opened.read("#bare-pseudo", []string{"border-top-color"}, browser.ReadOptions{Pseudo: pseudo})["border-top-color"], want["bare"])
			}
		}
	}
	// a set whose names drew the other set's colors would pass the checks above were
	// the two the same
	for _, apart := range []struct{ id, what string }{{"secondary", "text-secondary"}, {"bare", "a bare border"}} {
		site, console := drawn["site"][apart.id], drawn["console"][apart.id]
		check.Hold(t, site != console, fmt.Sprintf("the sets draw %s apart: both %s", apart.what, site))
	}
}

func TestUnderReducedMotionASpinnerStillTurnsAndAnotherAnimationEndsAtOnce(t *testing.T) {
	repo := harness.Repo(t)
	own := ownSheet(t)
	b := browser.Launch(t, repo, harness.InImage(t))
	const marks = `<span id="spinner" class="animate-spin">a</span><span id="still" style="animation: spin 1s infinite">a</span>
<style>#mark::before { content: ""; animation: spin 1s infinite; }</style><span id="mark">a</span>`
	turning := []string{"animation-duration", "animation-iteration-count"}
	for _, set := range kit.Sets {
		opened := openSetPage(t, b, repo, set.Name, own, marks)
		spinner := opened.read("#spinner", turning, browser.ReadOptions{})
		check.Equal(t, set.Name+": under reduced motion animate-spin still turns, its own duration", spinner["animation-duration"], "1s")
		check.Equal(t, set.Name+": under reduced motion animate-spin still turns, without end", spinner["animation-iteration-count"], "infinite")
		check.Equal(t, set.Name+": under reduced motion another animation still ends at once", opened.element("#still").value("animation-duration"), "0.001s")
		check.Equal(t, set.Name+": under reduced motion a ::before's animation ends at once too", opened.read("#mark", turning, browser.ReadOptions{Pseudo: "::before"})["animation-duration"], "0.001s")
	}
}
