//go:build browser

package consoletabs

import (
	"os"
	"testing"

	h "github.com/at-least/ciderui/internal/harness"
	asc "github.com/at-least/ciderui/reference/asc/results"
)

const (
	tabsToken = "component-Tabs"
	rest      = `.cui-console-tab[href="#issues"]`
)

var sizeProps = []string{"box-height", "min-width", "column-gap", "font-size", "line-height", "font-weight"}

// App Store Connect's version page draws its underlined tabs' labels gray, rgb(51, 51, 51)
// (asc version: tab.button.text), the current one marked by its rule alone: the toolkit's neutral tab
func underlinedColor(effect string) string {
	return tabsToken + "-variant-colorRole-neutral-variant-underlined-anatomy-Tab-variant-effect-" + effect + "-isActive-false-color"
}

func underlinedActiveColor(effect string) string {
	return tabsToken + "-variant-colorRole-neutral-variant-underlined-anatomy-Tab-variant-effect-" + effect + "-isActive-true-color"
}

func size(s string) []string {
	return []string{tabsToken + "-variant-controlSize-" + s + "-anatomy-Tab-height", tabsToken + "-variant-controlSize-" + s + "-anatomy-Tab-minWidth", tabsToken + "-variant-controlSize-" + s + "-anatomy-Tab-gap", tabsToken + "-variant-controlSize-" + s + "-textStyle-fontSize", tabsToken + "-variant-controlSize-" + s + "-textStyle-lineHeight", tabsToken + "-variant-controlSize-" + s + "-textStyle-fontWeight"}
}

func TestCases(t *testing.T) {
	h.Run(t, []h.Case{
		{
			Name:   "tabs",
			HTML:   h.Example("tabs"),
			Widths: []int{1600, 1200, 390},
			Checks: []h.Check{
				{Target: rest, Props: sizeProps, TB: size("md")},
				{Target: rest, Props: []string{"color", "padding-left", "padding-right"}, TB: []string{underlinedColor("default"), tabsToken + "-underlinedPaddingInline", tabsToken + "-underlinedPaddingInline"}},
				{Target: rest, Props: []string{"border-bottom-width", "border-bottom-style", "border-bottom-color"}, ASC: h.ASCProbe(asc.Version, "tab.button")},
				{Target: rest, Props: []string{"color"}, State: []string{"active"}, TB: []string{underlinedColor("press")}},
				{Target: rest, Props: h.Outline, State: []string{"focus-visible"}, Golden: "the tab focused from the keyboard, base.css's ring, as every control's (rule 9), where the toolkit draws 3px of the blue at 0.15; under 640px inside the tab, its row a scroller"},
				{Target: rest, Props: []string{"color"}, State: []string{"hover"}, Golden: "hovered, the gray button's hovered label (tokens.css's neutral label hovered), where the toolkit's tab hovers to oklch(23.8% 0 0 / 0.85): one hovered gray for a label"},
				{Target: ".cui-console-tabs", Props: []string{"column-gap", "border-bottom-width", "border-bottom-style", "border-bottom-color"}, TB: []string{tabsToken + "-variant-controlSize-md-variant-underlined-gap", tabsToken + "-underlinedFullWidthKeyline-width", tabsToken + "-underlinedFullWidthKeyline-style", tabsToken + "-underlinedFullWidthKeyline-color"}},
				{Target: `[aria-current="page"]`, Props: []string{"color", "border-bottom-width"}, TB: []string{underlinedActiveColor("default"), tabsToken + "-underlinedActiveBorderBottomWidth"}},
				{Target: `[aria-current="page"]`, Props: []string{"border-bottom-width", "border-bottom-style"}, ASC: h.ASCProbe(asc.Version, "tab.button.current")},
				{Target: `[aria-current="page"]`, Props: []string{"border-bottom-color"}, Golden: "the current tab's rule in its label's color, as App Store Connect's (asc version: tab.button.current, its label's rgb(51, 51, 51))"},
				{Target: `[aria-current="page"]`, Props: []string{"color"}, State: []string{"hover"}, TB: []string{underlinedActiveColor("hover")}},
				{Target: `[aria-current="page"]`, Props: []string{"color"}, State: []string{"active"}, TB: []string{underlinedActiveColor("press")}},
			},
		},
		{
			Name:   "tabs many on a phone",
			HTML:   h.Example("many"),
			Widths: []int{375},
			Checks: []h.Check{
				{Target: ".cui-console-tabs", Props: []string{"flex-wrap", "overflow-x", "box-height"}, Golden: "a phone: one row (no second hairline), scrolling sideways"},
				{Target: ".cui-console-tabs", Props: []string{"scrollbar-width"}, Golden: "no scrollbar: the tab clipped at the row's edge says more is there"},
				{Target: `.cui-console-tab[href="#settings"]`, Props: []string{"outline-offset"}, State: []string{"focus-visible"}, Golden: "its ring inside the tab, its own 2px in and flush with the edge, where the scroll box would clip one outside (reference/console/, claim 3)"},
				{Target: ".cui-console-tabs", Props: []string{"scroll-padding-left", "scroll-padding-right"}, Golden: "a focused tab is brought in whole: a browser's focus scrolls only a tab it judges out of view, and left one 3px in view where it was (reference/console/)"},
			},
		},
		{
			Name:   "tabs many wide",
			HTML:   h.Example("many"),
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: ".cui-console-tabs", Props: []string{"flex-wrap", "overflow-x"}, Golden: "wide, the bar as the toolkit draws it"},
			},
		},
		{
			Name:   "tabs not current",
			HTML:   `<div class="cui-console-tabs" aria-label="Report"><a class="cui-console-tab" href="#crashes" aria-current="false">Crashes</a></div>`,
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: `[aria-current="false"]`, Props: []string{"border-bottom-color"}, Golden: `aria-current="false" not the current one: no rule`},
			},
		},
		{
			Name:   "tabs underlined touch",
			HTML:   h.Example("many"),
			Touch:  true,
			Widths: []int{390},
			Checks: []h.Check{
				{Target: rest, Props: []string{"box-height", "min-width"}, Golden: "an underlined tab 44px each way at least on a touch screen, the HIG's 44pt (Accessibility, Mobility), in its scrolling row"},
				{Target: rest, Props: []string{"justify-content"}, Golden: "its label centered in the 44px tab"},
			},
		},
		{
			Name:         "tabs forced colors",
			HTML:         h.Example("tabs"),
			Widths:       []int{1200},
			ForcedColors: true,
			Checks: []h.Check{
				{Target: `.cui-console-tab[aria-current="page"]`, Props: []string{"border-bottom-color", "border-bottom-width"}, Golden: "the current tab's rule, in the forced text color"},
				{Target: rest, Props: []string{"border-bottom-color", "border-bottom-width"}, Golden: "the others' rule in the ground's color, its 2px kept: forced colors drew even the transparent rule in the text's color, every tab ruled as the current one"},
			},
		},
		{
			Name:   "tabs dark",
			HTML:   `<div class="cui-dark">` + h.Example("tabs") + `</div>`,
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: rest, Props: []string{"color"}, Golden: "the dark side derived (tokens.css, decision 18)"},
			},
		},
	})
}

func TestMain(m *testing.M) { os.Exit(h.Main(m)) }
