//go:build browser

package consolemenu

import (
	"strings"
	"testing"

	h "github.com/at-least/ciderui/internal/harness"
	asc "github.com/at-least/ciderui/reference/asc/results"
)

const (
	displayListVariant = "component-DisplayList-variant"
	desktopSidebar     = displayListVariant + "-pageScale-desktop-variant-sidebar"
	mobileSidebar      = displayListVariant + "-pageScale-mobile-variant-sidebar"
	fitted             = "the secondary label fitted to 0.76 (tokens.css, decision 21)"
	item               = `.cui-console-menu > a[href="#projects"]`
	current            = `.cui-console-menu > [aria-current="page"]`
)

func TestCases(t *testing.T) {
	h.Run(t, []h.Case{
		{
			Name:   "menu long label",
			HTML:   `<div class="w-48"><div class="cui-console-menu"><a class="cui-console-menu-item" href="#a"><span class="cui-console-menu-label">App Store Product Page Optimization</span></a></div></div>`,
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: ".cui-console-menu-label", Props: []string{"box-height"}, Golden: "a long label on two lines, whole, not cut with an ellipsis"},
			},
		},
		{
			Name:   "menu",
			HTML:   h.ReadExample("menu"),
			Widths: []int{1600, 1200, 640},
			Checks: []h.Check{
				{Target: ".cui-console-menu", Props: []string{"display"}, ASC: &h.ASC{Page: asc.AnalyticsPage, Probe: "menu"}},
				{Target: ".cui-console-menu", Props: []string{"flex-direction"}, Golden: "a column of its items"},
				{Target: item, Props: []string{"min-height", "padding-top", "padding-left", "border-top-left-radius", "column-gap", "font-size", "line-height", "font-weight"}, TB: []string{desktopSidebar + "-anatomy-Item-minHeight", desktopSidebar + "-anatomy-Item-paddingBlock", desktopSidebar + "-anatomy-Item-paddingInline", desktopSidebar + "-anatomy-Item-borderRadius", desktopSidebar + "-anatomy-Item-gap", desktopSidebar + "-anatomy-Item-variant-selected-none-anatomy-Label-textStyle-fontSize", desktopSidebar + "-anatomy-Item-variant-selected-none-anatomy-Label-textStyle-lineHeight", desktopSidebar + "-anatomy-Item-variant-selected-none-anatomy-Label-textStyle-fontWeight"}},
				{Target: item, Props: []string{"color"}, TB: []string{strings.Replace(displayListVariant, "-variant", "", 1) + "-anatomy-Item-variant-colorRole-neutral-effect-default-anatomy-Label-color"}},
				{Target: item, Props: []string{"background-color"}, Golden: "no ground at rest: transparent, where the toolkit writes its transparent white, oklch(1 0 0 / 0), the same nothing"},
				{Target: item, Props: []string{"background-color"}, State: []string{"hover"}, TB: []string{displayListVariant + "-variant-sidebar-anatomy-Item-variant-effect-hover-focus-off-selected-none-backgroundColor"}},
				{Target: item, Props: []string{"background-color"}, State: []string{"active"}, Golden: "pressed as hovered: the toolkit's pressed fill, oklch(42.6% 0.008 286 / 0.03), is no step of its palette"},
				{Target: current, Props: []string{"background-color", "font-weight"}, TB: []string{displayListVariant + "-variant-sidebar-anatomy-Item-variant-effect-default-focus-off-selected-fill-backgroundColor", desktopSidebar + "-anatomy-Item-variant-selected-fill-anatomy-Label-textStyle-fontWeight"}},
				{Target: ".cui-console-menu-title", Props: []string{"font-size", "line-height", "font-weight", "padding-top", "padding-bottom", "padding-left", "margin-top"}, TB: []string{desktopSidebar + "-anatomy-Heading-textStyle-fontSize", desktopSidebar + "-anatomy-Heading-textStyle-lineHeight", desktopSidebar + "-anatomy-Heading-textStyle-fontWeight", desktopSidebar + "-anatomy-Header-paddingBlockStart", desktopSidebar + "-anatomy-Header-paddingBlockEnd", desktopSidebar + "-anatomy-Header-paddingInline", displayListVariant + "-variant-sidebar-anatomy-groupGap-marginBlockEnd"}},
				{Target: ".cui-console-menu-title", Props: []string{"color"}, Golden: fitted},
				{Target: item + " .cui-console-menu-label", Props: []string{"white-space", "text-overflow", "overflow-wrap"}, Golden: "a long label wraps, whole: an ellipsis left two pages that begin alike unreadable apart"},
				{Target: ".cui-console-menu-rule", Props: []string{"margin-top", "margin-left", "background-color", "box-height"}, TB: []string{displayListVariant + "-variant-sidebar-anatomy-HR-marginBlock", desktopSidebar + "-anatomy-HR-marginInline", "color-role-neutral-border-secondary", "border-width-fine"}},
				{Target: ".cui-console-menu-icon", Props: []string{"box-width", "box-height"}, Golden: "its icon Lucide's, 20px in 24px (the toolkit's art's least width): the toolkit draws SF Symbols at its text's size"},
			},
		},
		{
			Name:   "menu phone",
			HTML:   h.ReadExample("menu"),
			Widths: []int{639, 390},
			Checks: []h.Check{
				{Target: item, Props: []string{"min-height", "padding-top", "padding-left", "border-top-left-radius", "font-size", "line-height"}, TB: []string{mobileSidebar + "-anatomy-Item-minHeight", mobileSidebar + "-anatomy-Item-paddingBlock", mobileSidebar + "-anatomy-Item-paddingInline", mobileSidebar + "-anatomy-Item-borderRadius", mobileSidebar + "-anatomy-Item-variant-selected-none-anatomy-Label-textStyle-fontSize", mobileSidebar + "-anatomy-Item-variant-selected-none-anatomy-Label-textStyle-lineHeight"}},
				{Target: ".cui-console-menu-title", Props: []string{"padding-left", "font-size", "line-height"}, Golden: "a heading lined up with its rows, in their size"},
			},
		},
		{
			Name:         "menu forced colors",
			HTML:         h.ReadExample("menu"),
			Widths:       []int{1200},
			ForcedColors: true,
			Checks: []h.Check{
				{Target: current, Props: []string{"background-color", "color"}, Golden: "the current page the theme's Highlight under HighlightText: forced colors drop the fill, and it read as the others"},
				{Target: item, Props: []string{"background-color"}, Golden: "an item that is not the current page has no fill of its own, forced colors or not"},
				{Target: ".cui-console-menu-rule", Props: []string{"background-color"}, Golden: "the rule CanvasText: forced colors drew its fill in the ground's color, at its alpha"},
			},
		},
		{
			Name:   "menu dark",
			HTML:   `<div class="cui-dark">` + h.ReadExample("menu") + `</div>`,
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: current, Props: []string{"background-color", "color"}, Golden: "the dark side derived (tokens.css, decision 18)"},
				{Target: ".cui-console-menu-rule", Props: []string{"background-color"}, Golden: "the dark side derived (tokens.css, decision 18)"},
			},
		},
	})
}
