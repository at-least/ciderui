package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/signedinspec"
)

var button = signedinspec.Spec{
	Path:  "/apps/<app>/analytics/acquisition/sources",
	Width: 1920,
	Probes: []signedinspec.Probe{
		{Name: "button", Select: `button[class*="rt-Button--variant--gray"]`, Props: slices.Concat(signedinspec.Type, signedinspec.Box, signedinspec.Text, []string{"height", "column-gap", "border-top-right-radius", "border-bottom-left-radius", "outline-style", "transition-property", "transition-duration"}), Box: true},
	},
}
