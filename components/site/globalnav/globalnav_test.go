//go:build browser

package globalnav

import (
	"slices"
	"testing"

	h "github.com/at-least/ciderui/internal/harness"
	"github.com/at-least/ciderui/internal/reference"
	apple "github.com/at-least/ciderui/reference/apple.com/results"
)

const (
	list     = ".cui-globalnav-list"
	wordmark = ".cui-globalnav-wordmark"
	button   = ".cui-globalnav-open"
	closeX   = ".cui-globalnav-close"
	link     = list + " > li:nth-child(3) > .cui-globalnav-link"
	link2    = list + " > li:nth-child(4) > .cui-globalnav-link"
	name     = "the site's name in the kit's type, cui-body-reduced's at 600: apple.com's bar draws its logo, no name (the one site's bar wrote this type)"
	clear    = "an in-page target (the skip link's #main) lands below the bar: the page's scroll padding is the bar's height"
	rows     = "shown with the sheet, where apple.com's fade in 240ms from 200ms (home:menu.row, home:menu.open's animations): a phone's menu is read at once (DESIGN.md decision 25)"
	post     = list + " > li:nth-child(6) > .cui-globalnav-link"
	asLink   = "a POST item (sign out) is a <button>, drawn as the link: each value equal to the link's beside it"
)

func appleAt(page reference.Page, probe string, at map[int]int) *h.Apple {
	return &h.Apple{Page: page, Probe: probe, State: "", At: at, As: nil}
}

func TestCases(t *testing.T) {
	nav := h.ReadExample("globalnav")
	dark := h.Replace(nav, `class="cui-globalnav"`, `class="cui-globalnav cui-dark"`)
	desktop := []int{1600, 1200, 900}
	flex := []string{"display", "flex-direction", "flex-wrap", "align-items", "justify-content"}
	inline := []string{"padding-left", "padding-right"}
	closePaths := []string{closeX + " path:first-child", closeX + " path:last-child"}
	// apple.com reads its menu's button at 900 and 390px alone
	triggerAt := map[int]int{1600: 900, 1200: 900}
	// apple.com's phone bar draws its ground on its content, ciderui's on the
	// nav at every width: the same ground, apple.com's at 900px
	groundAt := map[int]int{390: 900}
	typeProps := []string{"font-size", "line-height", "font-weight", "letter-spacing"}
	// a page longer than the window, so the bar has somewhere to stay
	scrolled := nav + `<div style="height: 2000px"></div><p id="target">Target</p><div style="height: 2000px"></div><a class="to" href="#target">To</a>`
	stays := h.Check{Target: ".cui-globalnav", Props: []string{"position", "top", "z-index", "box-top"}, Golden: "the bar stays at the top as the page scrolls, over it (DESIGN.md rule 6's exception)"}
	postNav := h.ReadExample("post")
	buttonsOwn := []string{"font-family", "font-style", "text-align", "vertical-align", "border-top-width", "border-left-width", "background-color", "cursor", "margin-top", "margin-left", "box-sizing", "box-top", "opacity"}
	menuOwn := slices.Concat(slices.DeleteFunc(slices.Clone(buttonsOwn), func(prop string) bool { return prop == "box-top" }), []string{"box-left", "box-width"})

	h.Run(t, []h.Case{
		{
			Name:   "post-bar",
			HTML:   postNav,
			Widths: desktop,
			Checks: []h.Check{
				{Target: post, Props: []string{"font-size", "line-height", "font-weight", "color"}, Apple: &h.Apple{Page: apple.Home, Probe: "nav.link"}},
				{Target: post, State: []string{"hover"}, Props: []string{"color"}, Apple: &h.Apple{Page: apple.Home, Probe: "nav.link", State: "hover"}},
				{Target: post, Props: slices.Concat(flex, inline, []string{"box-height", "text-decoration-line"}), Apple: &h.Apple{Page: apple.Home, Probe: "nav.link-box"}},
				{Target: link, Props: buttonsOwn, Golden: asLink},
				{Target: post, Props: buttonsOwn, Golden: asLink},
			},
		},
		{
			Name:          "post-menu",
			HTML:          postNav,
			Click:         []string{button},
			Widths:        []int{390},
			Height:        900,
			ReducedMotion: true,
			Checks: []h.Check{
				{Target: post, Props: slices.Concat([]string{"font-size", "line-height", "font-weight", "color", "display"}, h.Padding, []string{"box-height"}), Apple: &h.Apple{Page: apple.Home, Probe: "menu.link"}},
				{Target: post, State: []string{"hover"}, Props: []string{"color"}, Apple: &h.Apple{Page: apple.Home, Probe: "menu.link", State: "hover"}},
				{Target: link2, Props: menuOwn, Golden: asLink},
				{Target: post, Props: menuOwn, Golden: asLink},
			},
		},
		{
			Name:   "bar",
			HTML:   nav,
			Widths: desktop,
			Checks: []h.Check{
				{Target: ".cui-globalnav", Props: []string{"box-height", "background-color", "backdrop-filter"}, Apple: &h.Apple{Page: apple.Home, Probe: "nav"}},
				{Target: ".cui-globalnav-content", Props: slices.Concat([]string{"max-width"}, inline), Apple: &h.Apple{Page: apple.Home, Probe: "nav.content"}},
				{Target: list, Props: slices.Concat(flex, []string{"margin-left", "margin-right", "box-height"}), Apple: &h.Apple{Page: apple.Home, Probe: "nav.list"}},
				{Target: link, Props: []string{"font-size", "line-height", "font-weight", "color"}, Apple: &h.Apple{Page: apple.Home, Probe: "nav.link"}},
				{Target: link, State: []string{"hover"}, Props: []string{"color"}, Apple: &h.Apple{Page: apple.Home, Probe: "nav.link", State: "hover"}},
				{Target: link, Props: slices.Concat(flex, inline, []string{"box-height", "text-decoration-line"}), Apple: &h.Apple{Page: apple.Home, Probe: "nav.link-box"}},
				{Target: wordmark, Props: slices.Concat(flex, inline, []string{"box-height", "box-left", "color"}), Apple: &h.Apple{Page: apple.Home, Probe: "nav.logo"}},
				{Target: wordmark, State: []string{"hover"}, Props: []string{"color"}, Apple: &h.Apple{Page: apple.Home, Probe: "nav.logo", State: "hover"}},
				{Target: wordmark, Props: typeProps, Golden: name},
				{Target: button, Props: []string{"box-height"}, Apple: appleAt(apple.Home, "nav.menutrigger", triggerAt)},
			},
		},
		{
			Name:   "phone",
			HTML:   nav,
			Widths: []int{390},
			Checks: []h.Check{
				{Target: ".cui-globalnav", Props: []string{"box-height"}, Apple: &h.Apple{Page: apple.Home, Probe: "nav"}},
				{Target: ".cui-globalnav", Props: []string{"background-color", "backdrop-filter"}, Apple: appleAt(apple.Home, "nav", groundAt)},
				{Target: ".cui-globalnav-content", Props: slices.Concat([]string{"max-width"}, inline), Apple: &h.Apple{Page: apple.Home, Probe: "nav.content"}},
				{Target: list, Props: []string{"box-height"}, Apple: &h.Apple{Page: apple.Home, Probe: "nav.list"}},
				{Target: wordmark, Props: slices.Concat(flex, inline, []string{"box-height", "box-left", "color"}), Apple: &h.Apple{Page: apple.Home, Probe: "nav.logo"}},
				{Target: wordmark, Props: typeProps, Golden: name},
				{Target: button, Props: slices.Concat(flex, []string{"box-height", "box-left", "color", "opacity", "cursor"}), Apple: &h.Apple{Page: apple.Home, Probe: "nav.menutrigger"}},
				{Target: button, State: []string{"hover"}, Props: []string{"opacity"}, Apple: &h.Apple{Page: apple.Home, Probe: "nav.menutrigger", State: "hover"}},
				{Target: button + " path:first-child", Props: []string{"stroke-width"}, Apple: &h.Apple{Page: apple.Home, Probe: "nav.menutrigger-bread"}},
				{Target: list + " > li:nth-child(2)", Props: []string{"box-height"}, Golden: "the close button is the opened menu's"},
				{Target: link, Props: []string{"box-height"}, Golden: "to 833px the links are the menu's rows, not the bar's: apple.com's bar holds the logo, the search, the bag and the button"},
			},
		},
		{
			Name:   "select",
			HTML:   nav,
			Widths: []int{1600, 390},
			Checks: []h.Check{
				{Target: ".cui-globalnav", Props: []string{"user-select"}, Apple: &h.Apple{Page: apple.NavSelect, Probe: "nav"}},
				{Target: list, Props: []string{"user-select"}, Apple: &h.Apple{Page: apple.NavSelect, Probe: "list"}},
				{Target: wordmark, Props: []string{"user-select"}, Apple: &h.Apple{Page: apple.NavSelect, Probe: "logo"}},
				{Target: button, Props: []string{"user-select"}, Apple: appleAt(apple.NavSelect, "menutrigger", map[int]int{1600: 390})},
			},
		},
		{
			Name:          "menu-zh-hant",
			HTML:          `<div lang="zh-Hant">` + nav + `</div>`,
			Click:         []string{button},
			Widths:        []int{390},
			Height:        900,
			ReducedMotion: true,
			Checks:        []h.Check{{Target: link2, Props: []string{"line-height", "letter-spacing"}, Apple: &h.Apple{Page: apple.HomeTw, Probe: "menu.link"}}},
		},
		{
			Name:          "nav boundary",
			HTML:          nav,
			Widths:        []int{833, 834},
			ReducedMotion: true,
			Checks: []h.Check{
				{Target: link, Props: []string{"box-height"}, Golden: "the nav's own step at 834px, apple.com's measured width (DESIGN.md): to 833px a link is the menu's row, hidden in the bar; from 834px the bar's row, 44px"},
			},
		},
		{
			Name:          "menu",
			HTML:          nav,
			Click:         []string{button},
			Widths:        []int{390},
			Height:        900,
			ReducedMotion: true,
			Checks: slices.Concat([]h.Check{
				{Target: ".cui-globalnav", Props: []string{"box-height"}, Apple: &h.Apple{Page: apple.Home, Probe: "menu.open"}},
				{Target: list, Props: []string{"background-color", "box-top", "box-left", "box-height"}, Apple: &h.Apple{Page: apple.Home, Probe: "menu.content"}},
				{Target: list, Props: []string{"padding-bottom"}, Apple: &h.Apple{Page: apple.Home, Probe: "menu.list"}},
				{Target: link, Props: []string{"padding-top", "box-top", "box-height"}, Apple: &h.Apple{Page: apple.Home, Probe: "menu.link-first"}},
				{Target: link2, Props: slices.Concat([]string{"font-size", "line-height", "font-weight", "color", "display"}, h.Padding, []string{"box-top", "box-height"}), Apple: &h.Apple{Page: apple.Home, Probe: "menu.link"}},
				{Target: link2, State: []string{"hover"}, Props: []string{"color"}, Apple: &h.Apple{Page: apple.Home, Probe: "menu.link", State: "hover"}},
				// apple.com fades the links themselves; ciderui their items
				{Target: list + " > li:nth-child(1)", Props: []string{"opacity", "visibility"}, Apple: &h.Apple{Page: apple.Home, Probe: "menu.logo"}},
				{Target: closeX, Props: []string{"color", "opacity", "box-height", "box-left", "box-top"}, Apple: &h.Apple{Page: apple.Home, Probe: "menu.trigger"}},
				{Target: closeX, Props: []string{"box-width"}, Golden: "apple.com's 48px square, where the menu's button is (home:nav.menutrigger at 390px)"},
			}, xLines(closePaths), []h.Check{
				{Target: "html", Props: []string{"overflow-y"}, Apple: &h.Apple{Page: apple.Home, Probe: "menu.root"}},
			}),
		},
		{
			Name:   "menu-motion",
			HTML:   nav,
			Click:  []string{button},
			Widths: []int{390},
			Height: 900,
			Checks: []h.Check{
				{Target: list + " > li:nth-child(1)", Props: slices.Concat(h.Motion, []string{"transition-delay"}), Apple: &h.Apple{Page: apple.Home, Probe: "menu.logo"}},
				{Target: list + " > li:nth-child(3)", Props: []string{"transition-duration", "animation-name", "animation-duration", "animation-delay"}, Golden: rows},
				{Target: list, Props: h.Motion, Golden: "apple.com's ground and height in 450ms (home:menu.open's animations; its computed transition names its ground alone, its height's declared in a state between)"},
				{Target: closePaths[0], Props: h.Motion, Golden: "apple.com's lines turn in 0.24s (their SVG animation, reference/icons/)"},
			},
		},
		{
			Name:          "menu-closed",
			HTML:          nav,
			Click:         []string{button, closeX},
			Widths:        []int{390},
			Height:        900,
			ReducedMotion: true,
			Checks: []h.Check{
				{Target: list, Props: []string{"box-height"}, Apple: &h.Apple{Page: apple.Home, Probe: "nav.list"}},
				{Target: list, Props: []string{"position", "background-color"}, Golden: "closed, the bar's row again (reference/popover/)"},
				{Target: "html", Props: []string{"overflow-y"}, Golden: "the page scrolls again"},
				{Target: link, Props: []string{"box-height"}, Golden: "the links are the menu's again"},
				{Target: button, Props: []string{"focused"}, Golden: "the X closes it, the focus back on the menu's button (reference/popover/)"},
			},
		},
		{
			Name:       "menu-closed-at-once",
			HTML:       nav,
			Click:      []string{button, closeX},
			Widths:     []int{390},
			Height:     900,
			FirstFrame: true,
			Checks: []h.Check{
				{Target: list, Props: []string{"position", "box-height"}, Golden: "closed at once, out of the top layer (apple.com's runs its motion back)"},
			},
		},
		{
			Name:          "menu-tab-out",
			HTML:          nav + `<a class="after" href="#after">After</a>`,
			Click:         []string{button},
			Widths:        []int{390},
			Height:        900,
			Press:         []string{"Tab", "Tab", "Tab", "Tab", "Tab"},
			ReducedMotion: true,
			Checks: []h.Check{
				{Target: ".after", Props: []string{"focused"}, Golden: "Tab past its last link leaves it for the page: no script holds the focus in it (apple.com's does)"},
			},
		},
		{
			Name:          "menu-widened",
			HTML:          nav,
			Click:         []string{button},
			Widths:        []int{390, 900, 1600},
			ReducedMotion: true,
			Checks: []h.Check{
				{Target: list, Props: []string{"width", "left", "right"}, Golden: "the menu fills the window: the browser places a popover at its content's width"},
				{Target: link2, Props: []string{"font-size", "box-top"}, Golden: "opened, the menu is a sheet at any width: its rows"},
				{Target: closeX, Props: []string{"box-height", "opacity"}, Golden: "opened, the menu is a sheet at any width: its close button"},
			},
		},
		{
			Name:       "menu-start",
			HTML:       nav,
			Click:      []string{button},
			Widths:     []int{390},
			Height:     900,
			FirstFrame: true,
			Checks: []h.Check{
				{Target: list + " > li:nth-child(3)", Props: []string{"opacity", "transform"}, Golden: rows},
				{Target: list, Props: []string{"box-height", "background-color"}, Golden: "a departure at the reveal's start: apple.com's sheet grows from the bar's 48px and its white ground (home:menu.open's animations); ciderui's grows from its content's height, transparent — this Chromium ignores a popover's @starting-style where the element renders closed (the bar's logo lives in its list), and the bar is not restructured for the first frames of a reveal (measured in the browser, 2026-11-07)"},
			},
		},
		{
			Name:          "menu-focus",
			HTML:          nav,
			Click:         []string{button},
			Widths:        []int{390},
			Height:        900,
			ReducedMotion: true,
			Checks: []h.Check{
				{Target: closeX, Props: []string{"focused"}, Golden: "opened, the focus is on the X (autofocus; reference/popover/): the menu's button beside the list, as a popover opened by a button inside it holds the focus on that button"},
			},
		},
		{
			Name:          "menu-tab",
			HTML:          nav,
			Click:         []string{button},
			Widths:        []int{390},
			Height:        900,
			Press:         []string{"Tab"},
			ReducedMotion: true,
			Checks: []h.Check{
				{Target: link, Props: []string{"focused"}, Golden: "Tab goes from the X to the first link, not back to a button (reference/popover/): the X second in the list, after the wordmark"},
			},
		},
		{
			Name:          "menu-escape",
			HTML:          nav,
			Click:         []string{button},
			Widths:        []int{390},
			Height:        900,
			Press:         []string{"Escape"},
			ReducedMotion: true,
			Checks: []h.Check{
				{Target: list, Props: []string{"position"}, Golden: "Escape closes it"},
				{Target: button, Props: []string{"focused"}, Golden: "the focus back on the menu's button (reference/popover/)"},
			},
		},
		{
			Name: "dark",
			HTML: dark,
			Checks: []h.Check{
				{Target: ".cui-globalnav", Props: []string{"background-color", "backdrop-filter"}, Apple: appleAt(apple.Newsroom, "nav", groundAt)},
				{Target: button, Props: []string{"color", "opacity"}, Apple: appleAt(apple.Newsroom, "nav.menutrigger", triggerAt)},
				{Target: button, State: []string{"hover"}, Props: []string{"opacity"}, Apple: &h.Apple{Page: apple.Newsroom, Probe: "nav.menutrigger", State: "hover", At: triggerAt, As: nil}},
			},
		},
		{
			Name:   "dark-links",
			HTML:   dark,
			Widths: desktop,
			Checks: []h.Check{
				{Target: link, Props: []string{"color"}, Apple: &h.Apple{Page: apple.Newsroom, Probe: "nav.link"}},
				{Target: link, State: []string{"hover"}, Props: []string{"color"}, Apple: &h.Apple{Page: apple.Newsroom, Probe: "nav.link", State: "hover"}},
			},
		},
		{
			Name:          "dark-menu",
			HTML:          dark,
			Click:         []string{button},
			Widths:        []int{390},
			Height:        900,
			ReducedMotion: true,
			Checks: []h.Check{
				{Target: list, Props: []string{"background-color"}, Apple: &h.Apple{Page: apple.Newsroom, Probe: "menu.content"}},
				{Target: link2, Props: []string{"color"}, Apple: &h.Apple{Page: apple.Newsroom, Probe: "menu.link"}},
				{Target: link2, State: []string{"hover"}, Props: []string{"color"}, Apple: &h.Apple{Page: apple.Newsroom, Probe: "menu.link", State: "hover"}},
				{Target: closeX, Props: []string{"color", "opacity"}, Apple: &h.Apple{Page: apple.Newsroom, Probe: "menu.trigger"}},
			},
		},
		{
			Name:   "sticky-phone",
			HTML:   scrolled,
			Widths: []int{390},
			Click:  []string{".to"},
			Checks: []h.Check{stays, {Target: "#target", Props: []string{"box-top"}, Golden: clear}},
		},
		{
			Name:   "sticky-bar",
			HTML:   scrolled,
			Widths: []int{1200},
			Click:  []string{".to"},
			Checks: []h.Check{stays, {Target: "#target", Props: []string{"box-top"}, Golden: clear}},
		},
	})
}

func xLines(closePaths []string) []h.Check {
	checks := make([]h.Check, 0, len(closePaths))
	for _, target := range closePaths {
		checks = append(checks, h.Check{Target: target, Props: []string{"box-x", "box-y", "box-width", "box-height"}, Golden: "apple.com's X: its lines from (3.5, 3.5) to (15, 15) and from (3.5, 15) to (15, 3.5), the end of its animation (reference/icons/)"})
	}
	return checks
}
