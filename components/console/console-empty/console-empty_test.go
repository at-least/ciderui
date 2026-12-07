//go:build browser

package consoleempty

import (
	"os"
	"slices"
	"strings"
	"testing"

	h "github.com/at-least/ciderui/internal/harness"
)

const emptyState = "component-EmptyState"

func headingStyle(size string) []string {
	var tb []string
	for _, prop := range []string{"fontSize", "lineHeight", "fontWeight"} {
		tb = append(tb, emptyState+"-variant-size-"+size+"-anatomy-Heading-textStyle-"+prop)
	}
	return tb
}

func captionStyle(size string) []string {
	var tb []string
	for _, prop := range []string{"fontSize", "lineHeight", "fontWeight"} {
		tb = append(tb, emptyState+"-variant-size-"+size+"-anatomy-Caption-textStyle-"+prop)
	}
	return tb
}

func sized(size string) []h.Check {
	suffix := strings.ToUpper(size[:1]) + size[1:]
	return []h.Check{
		{Target: ".cui-console-empty", Props: []string{"padding-top", "padding-bottom"}, TB: []string{emptyState + "-variant-size-" + size + "-paddingBlock", emptyState + "-variant-size-" + size + "-paddingBlock"}},
		{Target: ".cui-console-empty-title", Props: []string{"font-size", "line-height", "font-weight", "max-width", "margin-bottom", "color"}, TB: slices.Concat(headingStyle(size), []string{emptyState + "-maxInlineSize" + suffix, emptyState + "-variant-size-" + size + "-anatomy-Heading-marginBlockEnd", emptyState + "-anatomy-Heading-color"})},
		{Target: ".cui-console-empty-body", Props: []string{"font-size", "line-height", "font-weight", "max-width", "margin-bottom"}, TB: slices.Concat(captionStyle(size), []string{emptyState + "-maxInlineSize" + suffix, emptyState + "-variant-size-" + size + "-anatomy-Caption-marginBlockEnd"})},
		{Target: ".cui-console-empty-body", Props: []string{"color"}, Golden: "the secondary label fitted to 0.76 (tokens.css, decision 21)"},
	}
}

var icon = []h.Check{
	{Target: ".cui-console-empty-icon", Props: []string{"box-height", "margin-bottom"}, TB: []string{emptyState + "-variant-size-lg-anatomy-Art-fontSize", emptyState + "-variant-size-lg-anatomy-Art-marginBlockEnd"}},
	{Target: ".cui-console-empty-icon", Props: []string{"color"}, Golden: "the secondary label fitted to 0.76 (tokens.css, decision 21)"},
}

func TestCases(t *testing.T) {
	h.Run(t, []h.Case{
		{
			Name:   "empty small",
			HTML:   h.Example("small"),
			Widths: []int{1200},
			Checks: append(sized("sm"),
				h.Check{Target: ".cui-console-empty", Props: []string{"background-color", "border-top-left-radius"}, TB: []string{emptyState + "-variant-backed-on-backgroundColor", emptyState + "-borderRadius"}},
			),
		},
		{
			Name:   "empty large",
			HTML:   h.Example("large"),
			Widths: []int{1200, 390},
			Checks: append(append(sized("lg"), icon...),
				h.Check{Target: ".cui-console-empty", Props: []string{"background-color"}, Golden: "a whole page's: no fill, on the page's ground"},
				h.Check{Target: ".cui-console-empty", Props: []string{"flex-direction", "text-align", "align-items"}, Golden: "a column, centered"},
			),
		},
		{
			Name:   "empty dark",
			HTML:   `<div class="cui-dark">` + h.Example("small") + `</div>`,
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: ".cui-console-empty", Props: []string{"background-color", "color"}, Golden: "the dark side derived (tokens.css, decision 18)"},
			},
		},
	})
}

func TestMain(m *testing.M) { os.Exit(h.Main(m)) }
