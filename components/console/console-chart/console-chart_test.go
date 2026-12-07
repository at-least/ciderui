//go:build browser

package consolechart

import (
	"os"
	"testing"

	h "github.com/at-least/ciderui/internal/harness"
	asc "github.com/at-least/ciderui/reference/asc/results"
)

const chart = ".cui-console-chart"

func TestCases(t *testing.T) {
	h.Run(t, []h.Case{
		{
			Name:   "chart",
			HTML:   h.Example("chart"),
			Widths: []int{1200, 390},
			Checks: []h.Check{
				{Target: chart + "-grid", Props: []string{"stroke-width"}, ASC: h.ASCProbe(asc.Analytics, "chart.grid")},
				{Target: chart + "-scale", Props: []string{"font-size", "font-weight"}, ASC: h.ASCProbe(asc.Analytics, "chart.y")},
				{Target: chart + "-axis", Props: []string{"font-size", "font-weight"}, ASC: h.ASCProbe(asc.Analytics, "chart.x")},
				{Target: chart + "-grid", Props: []string{"stroke"}, Golden: "the tertiary hairline, where App Store Connect's is rgb(214, 214, 214)"},
				{Target: chart + "-grid line:nth-child(2)", Props: []string{"box-y"}, Golden: "the kit's gridlines where its scale labels them, the plot's top and middle: the middle one under the half scale"},
				{Target: chart + "-scale", Props: []string{"color", "background-color", "right", "top"}, Golden: "the fitted secondary label (App Store Connect's rgb(136, 136, 136) is 3.5:1 on white, decision 21) on the ground, at the plot's trailing top (the HIG keeps the leading edge clean)"},
				{Target: chart + `-scale[data-at="half"]`, Props: []string{"box-top"}, Golden: "the half scale on the middle gridline"},
				{Target: chart + "-axis", Props: []string{"color", "margin-top", "justify-content"}, Golden: "the first and last labels at the plot's ends, 6px under it, the fitted secondary label"},
				{Target: chart + "-mark", Props: []string{"stroke", "stroke-width"}, Golden: "a 1px line of the ground round each mark: stacked marks stand apart (the HIG's Color)"},
				{Target: chart + "-mark", Props: []string{"fill"}, Golden: "the class owns its color: the toolkit's theme blue (tokens.css, decision 18), never a fill of the page's — a consumer once filled its bars with the site set's blue"},
				{Target: chart + "-svg", Props: []string{"box-height", "display"}, Golden: "its height the page's, the svg's 140"},
				{Target: chart + "-svg", Props: []string{"box-width"}, Golden: "as wide as its plot"},
				{Target: chart + "-svg", Props: []string{"position"}, Golden: "positioned, after the grid: its marks paint over the gridlines"},
				{Target: chart + "-grid", Props: []string{"overflow-y"}, Golden: "the top gridline drawn whole: at y 0, half its stroke is above the plot"},
			},
		},
		{
			Name:   "chart hover",
			HTML:   h.Example("chart"),
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: chart + "-bar:last-of-type " + chart + "-mark", Props: []string{"opacity"}, State: []string{"hover"}, On: chart + "-bar:last-of-type", Golden: "the only cue naming the bar under the pointer, at once: no date pill to read (ASC's chart hover), no motion (the HIG's feedback)"},
			},
		},
		{
			Name:   "chart in a card",
			HTML:   `<div class="cui-console-page"><div class="cui-console-card">` + h.Example("chart") + `</div></div>`,
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: chart + "-svg", Props: []string{"overflow-y"}, Golden: "a mark on the edge of the plot is not clipped"},
				{Target: chart + "-mark", Props: []string{"stroke"}, Golden: "in a card, the line round a mark is the card's ground"},
				{Target: chart + "-scale", Props: []string{"background-color"}, Golden: "in a card, the scale on the card's ground"},
			},
		},
		{
			Name:   "chart empty",
			HTML:   h.Example("empty"),
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: chart + "-empty", Props: []string{"font-size", "color", "box-top", "box-height", "align-items", "justify-content"}, Golden: "centered on the plot, 13px, the secondary label"},
			},
		},
		{
			Name:   "chart dark",
			HTML:   `<div class="cui-dark">` + h.Example("chart") + `</div>`,
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: chart + "-grid", Props: []string{"stroke"}, Golden: "the dark side derived (tokens.css, decision 18)"},
				{Target: chart + "-scale", Props: []string{"color", "background-color"}, Golden: "the dark side derived (tokens.css, decision 18)"},
				{Target: chart + "-mark", Props: []string{"fill"}, Golden: "the dark side derived (tokens.css, decision 18)"},
			},
		},
	})
}

func TestMain(m *testing.M) { os.Exit(h.Main(m)) }
