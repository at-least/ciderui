//go:build browser

package consolebadge

import (
	"os"
	"testing"

	h "github.com/at-least/ciderui/internal/harness"
)

const (
	badgeVariant = "component-Badge-variant"
	fitted       = "its label fitted to 4.5:1 on the page, its tint and the gray (tokens.css, decision 21)"
)

var (
	colorRoles = []string{"neutral", "info", "success", "warning", "error"}
	md         = []string{badgeVariant + "-size-md-height", badgeVariant + "-size-md-paddingInline", badgeVariant + "-size-md-paddingInline", badgeVariant + "-controlShape-capsule-size-md-borderRadius", badgeVariant + "-size-md-textStyle-fontSize", badgeVariant + "-size-md-textStyle-lineHeight", badgeVariant + "-size-md-textStyle-fontWeight"}
	box        = []string{"box-height", "padding-left", "padding-right", "border-top-left-radius", "font-size", "line-height", "font-weight"}
)

func at(c string) string {
	if c == "neutral" {
		return ".cui-console-badge:not([data-color])"
	}
	return `.cui-console-badge[data-color="` + c + `"]`
}

func TestCases(t *testing.T) {
	badges := []h.Check{{Target: at("neutral"), Props: box, TB: md}}
	for _, c := range colorRoles {
		badges = append(badges, h.Check{Target: at(c), Props: []string{"background-color"}, TB: []string{badgeVariant + "-colorRole-" + c + "-variant-tinted-backgroundColor"}})
	}
	badges = append(badges,
		h.Check{Target: at("neutral"), Props: []string{"color"}, TB: []string{badgeVariant + "-colorRole-neutral-variant-tinted-color"}},
		h.Check{Target: at("error"), Props: []string{"color"}, Golden: "red-700: " + fitted},
	)
	for _, c := range []string{"info", "success", "warning"} {
		badges = append(badges, h.Check{Target: at(c), Props: []string{"color"}, Golden: c + ": " + fitted})
	}
	var dark []h.Check
	for _, c := range colorRoles {
		dark = append(dark, h.Check{Target: at(c), Props: []string{"background-color", "color"}, Golden: "the dark side derived (tokens.css, decision 18)"})
	}
	h.Run(t, []h.Case{
		{
			Name:   "badges",
			HTML:   h.Example("badges"),
			Widths: []int{1200, 390},
			Checks: badges,
		},
		{
			Name:         "badges forced colors",
			HTML:         h.Example("badges"),
			ForcedColors: true,
			Widths:       []int{1200},
			Checks: []h.Check{
				{Target: at("neutral"), Props: []string{"outline-style", "outline-width", "outline-offset"}, Golden: "in forced colors, which strip its tint, an outline holds the badge's pill"},
			},
		},
		{
			Name:   "badges dark",
			HTML:   `<div class="cui-dark">` + h.Example("badges") + `</div>`,
			Widths: []int{1200},
			Checks: dark,
		},
	})
}

func TestMain(m *testing.M) { os.Exit(h.Main(m)) }
