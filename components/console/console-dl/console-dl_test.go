//go:build browser

package consoledl

import (
	"os"
	"slices"
	"testing"

	h "github.com/at-least/ciderui/internal/harness"
)

const dlToken = "component-DL"

var typeProps = []string{"font-size", "line-height", "font-weight"}

func dtStyle(scale string) []string {
	var names []string
	for _, prop := range []string{"fontSize", "lineHeight", "fontWeight"} {
		names = append(names, dlToken+"-anatomy-DT-variant-pageScale-"+scale+"-variant-muted-textStyle-"+prop)
	}
	return names
}

func ddStyle(scale string) []string {
	var names []string
	for _, prop := range []string{"fontSize", "lineHeight", "fontWeight"} {
		names = append(names, dlToken+"-anatomy-DD-variant-pageScale-"+scale+"-textStyle-"+prop)
	}
	return names
}

func TestCases(t *testing.T) {
	h.Run(t, []h.Case{
		{
			Name:   "dl",
			HTML:   h.Example("dl"),
			Widths: []int{1200, 640},
			Checks: []h.Check{
				{Target: ".cui-console-dl", Props: []string{"column-gap", "row-gap"}, TB: []string{dlToken + "-variant-orientation-horizontal-pageScale-desktop-columnGap", dlToken + "-variant-orientation-horizontal-pageScale-desktop-rowGap"}},
				{Target: "dt:first-of-type", Props: typeProps, TB: dtStyle("desktop")},
				{Target: "dd:first-of-type", Props: slices.Concat(typeProps, []string{"color"}), TB: slices.Concat(ddStyle("desktop"), []string{dlToken + "-anatomy-DD-color"})},
				{Target: "dt:first-of-type", Props: []string{"color"}, Golden: "the muted label, the secondary label at 0.76: the toolkit's 0.60 is 3.4:1 on white (tokens.css, decision 21)"},
				{Target: ".cui-console-dl", Props: []string{"grid-template-columns"}, Golden: "a label column as wide as its longest label, the values in the rest"},
				{Target: "dd:last-of-type", Props: []string{"overflow-wrap"}, Golden: "a value breaks anywhere it must: an id, a URL"},
			},
		},
		{
			Name:   "dl phone",
			HTML:   h.Example("dl"),
			Widths: []int{639, 390},
			Checks: []h.Check{
				{Target: ".cui-console-dl", Props: []string{"column-gap", "row-gap"}, TB: []string{dlToken + "-variant-orientation-horizontal-pageScale-mobile-columnGap", dlToken + "-variant-orientation-horizontal-pageScale-mobile-rowGap"}},
				{Target: "dt:first-of-type", Props: typeProps, TB: dtStyle("mobile")},
				{Target: "dd:first-of-type", Props: typeProps, TB: ddStyle("mobile")},
			},
		},
		{
			Name:   "dl dark",
			HTML:   `<div class="cui-dark">` + h.Example("dl") + `</div>`,
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: "dt:first-of-type", Props: []string{"color"}, Golden: "the dark side derived (tokens.css, decision 18)"},
				{Target: "dd:first-of-type", Props: []string{"color"}, Golden: "the dark side derived (tokens.css, decision 18)"},
			},
		},
	})
}

func TestMain(m *testing.M) { os.Exit(h.Main(m)) }
