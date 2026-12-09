//go:build browser

package consolemenu

import (
	"testing"

	h "github.com/at-least/ciderui/internal/harness"
	asc "github.com/at-least/ciderui/reference/asc/results"
)

const (
	menu      = "component-DisplayList-variant-pageScale"
	fitted    = "the secondary label fitted to 0.76 (tokens.css, decision 21): the toolkit's 0.60 is 3.4:1 on white"
	current   = `.cui-console-menu > [aria-current="page"]`
	groupItem = `.cui-console-menu > a[href="#sources"]`
	plain     = `.cui-console-menu > a[href="#shop"]`
)

var (
	desktop = []int{1600, 1200, 640}
	phone   = []int{639, 390}
	item    = []string{"box-height", "background-color", "border-top-left-radius", "padding-left", "padding-right"}
	label   = []string{"font-size", "line-height", "font-weight", "letter-spacing", "color"}
)

func TestCases(t *testing.T) {
	h.Run(t, []h.Case{
		{
			Name:   "menu long label",
			HTML:   `<div class="w-48"><nav class="cui-console-menu" aria-label="Analytics"><a class="cui-console-menu-item" href="#a"><span class="cui-console-menu-label">App Store Product Page Optimization</span></a></nav></div>`,
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: ".cui-console-menu-label", Props: []string{"box-height"}, Golden: "a long label on two lines, whole, not cut with an ellipsis"},
			},
		},
		{
			Name:   "menu",
			HTML:   h.Example("menu"),
			Widths: desktop,
			Checks: []h.Check{
				{Target: current, Props: item, ASC: &h.ASC{Page: asc.Analytics, Probe: "menu.current"}},
				{Target: current + " .cui-console-menu-label", Props: label, ASC: &h.ASC{Page: asc.Analytics, Probe: "menu.current.label"}},
				{Target: groupItem, Props: []string{"box-height", "border-top-left-radius", "padding-right"}, ASC: &h.ASC{Page: asc.Analytics, Probe: "menu.item"}},
				{Target: groupItem, Props: []string{"background-color"}, Golden: "no ground at rest: transparent, where the toolkit writes its transparent white, oklch(1 0 0 / 0), the same nothing"},
				{Target: groupItem + " .cui-console-menu-label", Props: label, ASC: &h.ASC{Page: asc.Analytics, Probe: "menu.item.label"}},
				{Target: ".cui-console-menu-rule", Props: []string{"box-height", "background-color", "margin-top", "margin-bottom", "margin-left", "margin-right"}, ASC: &h.ASC{Page: asc.Analytics, Probe: "menu.rule"}},
				{Target: plain, Props: []string{"background-color"}, State: []string{"hover"}, ASC: &h.ASC{Page: asc.HoverMenu, Probe: "menu.item"}},
				{Target: plain + " .cui-console-menu-label", Props: []string{"color", "font-weight"}, State: []string{"hover"}, On: plain, ASC: &h.ASC{Page: asc.HoverMenu, Probe: "menu.item.label"}},
				{Target: ".cui-console-menu-title", Props: []string{"font-size", "line-height", "font-weight", "padding-top", "padding-bottom", "padding-left"}, TB: []string{menu + "-desktop-variant-menu-anatomy-Heading-textStyle-fontSize", menu + "-desktop-variant-menu-anatomy-Heading-textStyle-lineHeight", menu + "-desktop-variant-menu-anatomy-Heading-textStyle-fontWeight", menu + "-desktop-variant-menu-anatomy-Header-paddingBlockStart", menu + "-desktop-variant-menu-anatomy-Header-paddingBlockEnd", menu + "-desktop-variant-menu-anatomy-Header-paddingInline"}},
				{Target: current, Props: []string{"column-gap"}, TB: []string{menu + "-desktop-variant-menu-anatomy-Item-gap"}},
				{Target: current + " .cui-console-menu-icon", Props: []string{"box-width", "margin-left"}, TB: []string{"component-DisplayList-variant-variant-menu-anatomy-artStackWithSFSymbol-width", "component-DisplayList-variant-variant-menu-anatomy-ArtStack-anatomy-SFSymbol-marginInlineOffset"}},
				{Target: current + " .cui-console-menu-icon", Props: []string{"color"}, Golden: fitted},
				{Target: ".cui-console-menu-title", Props: []string{"color"}, Golden: fitted},
				{Target: plain, Props: []string{"background-color"}, State: []string{"active"}, Golden: "pressed as hovered: the toolkit's pressed fill, oklch(55.4% 0.012 286 / 0.08), is no step of its palette, so it has no dark side to derive"},
				{Target: ".cui-console-menu", Props: []string{"display"}, ASC: &h.ASC{Page: asc.AnalyticsPage, Probe: "menu"}},
				{Target: ".cui-console-menu", Props: []string{"flex-direction"}, Golden: "a column of its items"},
				{Target: groupItem + " .cui-console-menu-label", Props: []string{"white-space", "text-overflow", "overflow-wrap"}, Golden: "a long label wraps, whole: an ellipsis left two pages that begin alike unreadable apart"},
			},
		},
		{
			Name:   "menu phone",
			HTML:   h.Example("menu"),
			Widths: phone,
			Checks: []h.Check{
				{Target: current, Props: []string{"padding-top", "padding-left", "border-top-left-radius", "column-gap"}, TB: []string{menu + "-mobile-variant-menu-anatomy-Item-paddingBlock", menu + "-mobile-variant-menu-anatomy-Item-paddingInline", menu + "-mobile-variant-menu-anatomy-Item-borderRadius", menu + "-mobile-variant-menu-anatomy-Item-gap"}},
				{Target: current + " .cui-console-menu-label", Props: []string{"font-size", "line-height", "font-weight"}, TB: []string{menu + "-mobile-variant-menu-anatomy-Label-textStyle-fontSize", menu + "-mobile-variant-menu-anatomy-Label-textStyle-lineHeight", menu + "-mobile-variant-menu-anatomy-Label-textStyle-fontWeight"}},
				{Target: ".cui-console-menu-title", Props: []string{"font-size", "line-height", "font-weight", "padding-top", "padding-bottom", "padding-left"}, TB: []string{menu + "-mobile-variant-menu-anatomy-Heading-textStyle-fontSize", menu + "-mobile-variant-menu-anatomy-Heading-textStyle-lineHeight", menu + "-mobile-variant-menu-anatomy-Heading-textStyle-fontWeight", menu + "-mobile-variant-menu-anatomy-Header-paddingBlockStart", menu + "-mobile-variant-menu-anatomy-Header-paddingBlockEnd", menu + "-mobile-variant-menu-anatomy-Header-paddingInline"}},
				{Target: ".cui-console-menu-rule", Props: []string{"margin-left", "margin-right"}, TB: []string{menu + "-mobile-variant-menu-anatomy-HR-marginInline", menu + "-mobile-variant-menu-anatomy-HR-marginInline"}},
				{Target: current, Props: []string{"box-height"}, Golden: "the toolkit's mobile item, its padding round its line"},
				{Target: groupItem, Props: []string{"padding-left"}, Golden: "a group's items 48px in on a phone too: the toolkit names no mobile value, the analytics page's is read at 1920px"},
			},
		},
		{
			Name:   "menu touch",
			HTML:   h.Example("menu"),
			Touch:  true,
			Widths: []int{390},
			Checks: []h.Check{
				{Target: plain, Props: []string{"box-height", "border-top-left-radius"}, Golden: "an item 44px tall on a touch screen, the HIG's 44pt (Accessibility, Mobility), a pill's corners half of it"},
			},
		},
		{
			Name:         "menu forced colors",
			HTML:         h.Example("menu"),
			Widths:       []int{1200},
			ForcedColors: true,
			Checks: []h.Check{
				{Target: current, Props: []string{"background-color", "color"}, Golden: "the current page the theme's Highlight under HighlightText: forced colors drop the fill, and it read as the others"},
				{Target: plain, Props: []string{"background-color"}, Golden: "a choice that is not the current one has no fill of its own, forced colors or not"},
				{Target: ".cui-console-menu-rule", Props: []string{"background-color"}, Golden: "the rule CanvasText: forced colors drew its fill in the ground's color, at its alpha"},
			},
		},
		{
			Name:   "menu dark",
			HTML:   `<div class="cui-dark">` + h.Example("menu") + `</div>`,
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: current, Props: []string{"background-color", "color"}, Golden: "the dark side derived (tokens.css, decision 18)"},
				{Target: ".cui-console-menu-rule", Props: []string{"background-color"}, Golden: "the dark side derived (tokens.css, decision 18)"},
			},
		},
	})
}
