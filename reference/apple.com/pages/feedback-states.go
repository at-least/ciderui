package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

// Read only: nothing typed, nothing sent.
func feedbackStates() pagespec.Page {
	return pagespec.Page{
		URL:    "https://www.apple.com/feedback/iphone/",
		Widths: []int{1600, 390},
		Wait:   2500,
		Probes: []pagespec.Probe{
			{Name: "focused", Click: feedbackAREA, Select: feedbackWRAP, Props: slices.Concat(feedbackSPACE, feedbackEDGE, []string{"background-color", "outline-style", "height"}), Box: true, Widths: []int{1600}},
			{Name: "focused.input", Select: feedbackAREA, Props: slices.Concat(feedbackSPACE, []string{"height"}), Box: true, Position: true, Widths: []int{1600}},
			{Name: "focused.label", Select: feedbackLABEL, Props: slices.Concat(typeProps, []string{"top", "left"}), Box: true, Position: true, Widths: []int{1600}},
			{Name: "error", Blur: true, Select: feedbackWRAP, Props: slices.Concat(feedbackEDGE, []string{"background-color", "margin-bottom", "height"}), Box: true},
			{Name: "error.label", Select: feedbackLABEL, Props: slices.Concat(typeProps, []string{"top", "left"})},
			{Name: "error.wrapper", Select: feedbackBOXES + " > .form-message-wrapper", Props: slices.Concat(boxProps, []string{"display"}), Box: true, Position: true},
			{Name: "error.message", Select: feedbackBOXES + " .form-message", Props: typeProps},
		},
	}
}
