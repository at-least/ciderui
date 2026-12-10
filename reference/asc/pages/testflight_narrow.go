package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/signedinspec"
)

// testflightNarrow is the builds page at a phone's width, where App Store Connect writes no table: each build is a
// row of its own (role row) holding its title over a rule and a description list of the columns' labels and values.
var testflightNarrow = func() signedinspec.Spec {
	row := "[role=grid] [role=row]"
	edges := []string{"border-top-width", "border-top-style", "border-top-color", "border-bottom-width", "border-bottom-style", "border-bottom-color"}
	return signedinspec.Spec{
		Path:  "/teams/<team>/apps/<app>/testflight/ios",
		Width: 390,
		Probes: []signedinspec.Probe{
			{Name: "grid", Select: "[role=grid]", Props: []string{"display"}, Box: true},
			{Name: "row", Select: row, Props: slices.Concat([]string{"display", "padding-top", "padding-right", "padding-bottom", "padding-left", "background-color"}, edges), Box: true},
			{Name: "title", Select: row + " h5", Props: slices.Concat(signedinspec.Type, []string{"margin-bottom"}), Box: true},
			{Name: "title.rule", Select: row + " h5", Pseudo: "::after", Props: []string{"content", "display", "height", "margin-top", "background-color"}},
			{Name: "title.link", Select: row + ` h5 span[class*="Link-sc"]`, Props: slices.Concat(signedinspec.Type, signedinspec.Link)},
			{Name: "list", Select: row + " dl", Props: []string{"display", "grid-template-columns", "column-gap", "row-gap", "align-items"}, Box: true},
			{Name: "label", Select: row + " dt", Props: slices.Concat(signedinspec.Type, []string{"text-transform", "text-align", "margin-top"}), Box: true},
			{Name: "value", Select: row + " dd", Props: slices.Concat(signedinspec.Type, []string{"text-align", "margin-top"}), Box: true},
			{Name: "value.text", Select: row + " dd p", Props: slices.Concat(signedinspec.Type, []string{"text-align"}), Box: true},
		},
	}
}()
