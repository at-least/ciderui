//go:build browser

package consolecard

import (
	"slices"
	"testing"

	h "github.com/at-least/ciderui/internal/harness"
	asc "github.com/at-least/ciderui/reference/asc/results"
)

const card = ".cui-console-card"

var typeProps = []string{"font-size", "line-height", "font-weight", "letter-spacing"}

func TestCases(t *testing.T) {
	h.Run(t, []h.Case{
		{
			Name:   "card",
			HTML:   h.ReadExample("list"),
			Widths: []int{1600, 1200},
			Checks: []h.Check{
				{Target: card, Props: []string{"padding-top", "border-top-left-radius", "background-color", "overflow", "box-shadow", "border-top-width"}, ASC: &h.ASC{Page: asc.AnalyticsPage, Probe: "card"}},
				{Target: ".cui-console-card-title", Props: slices.Concat(typeProps, []string{"color"}), ASC: &h.ASC{Page: asc.Analytics, Probe: "card.title"}},
			},
		},
		{
			Name:   "card list",
			HTML:   h.ReadExample("list"),
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: ".cui-console-card-header", Props: []string{"display", "justify-content", "align-items", "column-gap"}, Golden: "a header: its title at its start, its link at its end, on the baseline, 0.75rem between them where the title runs long"},
			},
		},
		{
			Name:         "card forced colors",
			HTML:         h.ReadExample("list"),
			ForcedColors: true,
			Widths:       []int{1200},
			Checks: []h.Check{
				{Target: card, Props: []string{"outline-style", "outline-width", "outline-offset"}, Golden: "in forced colors, which strip its gray ground, an outline holds the card's edge"},
			},
		},
		{
			Name:   "card dark",
			HTML:   `<div class="cui-dark">` + h.ReadExample("list") + `</div>`,
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: card, Props: []string{"background-color"}, Golden: "the dark side derived: the toolkit's gray coolGray-50's dark step (tokens.css, decision 18)"},
			},
		},
	})
}
