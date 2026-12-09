//go:build browser

package consolestatus

import (
	"testing"

	h "github.com/at-least/ciderui/internal/harness"
	asc "github.com/at-least/ciderui/reference/asc/results"
)

const (
	status = ".cui-console-status"
	mark   = ".cui-console-status-mark"
)

func TestCases(t *testing.T) {
	h.Run(t, []h.Case{
		{
			Name:   "statuses",
			HTML:   h.ReadExample("status"),
			Widths: []int{1200, 390},
			Checks: []h.Check{
				{Target: mark, Props: []string{"height", "margin-right"}, ASC: &h.ASC{Page: asc.Testflight, Probe: "status.icon"}},
				{Target: status, Props: []string{"font-size", "line-height"}, ASC: &h.ASC{Page: asc.Testflight, Probe: "status.word"}},
				{Target: status, Props: []string{"display", "align-items"}, Golden: "the mark and the word on one line, the mark centered on it"},
				{Target: status, Props: []string{"color"}, Golden: "the word in the console's label: App Store Connect's older look wrote rgb(51, 51, 51)"},
				{Target: mark, Props: []string{"box-width"}, Golden: "as wide as App Store Connect's 12px (an asc check reads no width: its text was SF)"},
				{Target: mark, Props: []string{"background-color", "border-top-left-radius"}, Golden: "the mark in the console's warning label, this example's color: it says look here (tokens.css, fitted to 4.5:1, decision 21; the other colors are the colors case, decision 75), a circle (App Store Connect's glyph's shape is unread)"},
			},
		},
		{
			Name:   "status detail",
			HTML:   h.ReadExample("detail"),
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: ".cui-console-status-detail", Props: []string{"font-size", "line-height", "margin-top"}, ASC: &h.ASC{Page: asc.Testflight, Probe: "status.line"}},
				{Target: ".cui-console-status-detail", Props: []string{"color", "padding-left"}, Golden: "the secondary label, 18px in: under the word, past the mark and its 6px"},
			},
		},
		{
			Name:   "status colors",
			HTML:   h.ReadExample("colors"),
			Widths: []int{1200},
			Checks: []h.Check{
				{Target: ".flex > :nth-child(1) " + mark, Props: []string{"background-color"}, Golden: "success: the console's success label (tokens.css), as the warning's is its role's label"},
				{Target: ".flex > :nth-child(2) " + mark, Props: []string{"background-color"}, Golden: "warning: the console's warning label, the color a status had alone before (tokens.css, fitted to 4.5:1, decision 21)"},
				{Target: ".flex > :nth-child(3) " + mark, Props: []string{"background-color"}, Golden: "error: the console's error label (tokens.css)"},
				{Target: ".flex > :nth-child(4) " + mark, Props: []string{"background-color"}, Golden: "info: the console's info label (tokens.css)"},
			},
		},
		{
			Name:         "statuses forced colors",
			HTML:         h.ReadExample("status"),
			Widths:       []int{1200},
			ForcedColors: true,
			Checks: []h.Check{
				{Target: mark, Props: []string{"background-color"}, Golden: "CanvasText: forced colors would drop the fill and the mark with it"},
			},
		},
		{
			Name:   "statuses dark",
			HTML:   `<div class="cui-dark">` + h.ReadExample("status") + `</div>`,
			Widths: []int{1200},
			Checks: []h.Check{{Target: mark, Props: []string{"background-color"}, Golden: "the dark side derived (tokens.css, decision 18)"}},
		},
	})
}
