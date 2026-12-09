package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

// The store's form parts a bag is not needed to reach: its checkout's are not (a headless browser's Add to
// Bag is refused). Read only: nothing typed, nothing sent. Email is clicked on its label: the delivery's
// label covers its radio, which takes no click (the design's and the amount's radios still lie over their
// labels).
func giftcard() pagespec.Page {
	fields := ".rf-giftcard-delivery-section-fields"
	name := fields + " .form-textbox:first-child"
	email := fields + " .form-textbox:nth-child(2)"
	other := ".rf-choose-amount-dimensions > div:nth-child(4) .form-selector-input"
	prefix := ".rf-custom-input"
	amount := ".rf-choose-amount-dimensions > div:nth-child(2) .form-selector-input"
	edge := []string{"border-top-width", "border-top-style", "border-top-color", "border-right-width", "border-right-style", "border-right-color", "border-top-left-radius", "border-bottom-left-radius", "border-top-right-radius"}

	return pagespec.Page{
		URL:  "https://www.apple.com/shop/buy-giftcard/giftcard",
		Wait: 2500,
		Probes: []pagespec.Probe{
			// the first width alone, as the fields below: the choices after them enable them
			{Name: "button.disabled", Select: "button.button-block[disabled]", Props: []string{"background-color", "color", "opacity", "cursor", "border-top-color"}, Widths: []int{1600}},
			{Name: "section", Select: ".rf-giftcard-selection-group", Props: slices.Concat(boxProps, []string{"border-top-width", "border-top-style", "border-top-color"}), Box: true},
			{Name: "section.title", Select: ".rf-choose-amount-section-title", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom"})},
			{Name: "choose.type", Click: "input[name=dimensionGiftCardType][value=electronic] + label", Select: "input[name=dimensionGiftCardType][value=electronic]", Props: []string{"opacity"}},
			{Name: "field.disabled", Select: name + " .form-textbox-input", Props: slices.Concat(typeProps, []string{"background-color", "border-top-color", "border-top-width", "opacity", "cursor", "height"}), Widths: []int{1600}},
			{Name: "label.disabled", Select: name + " .form-textbox-label", Props: slices.Concat(typeProps, []string{"opacity"}), Widths: []int{1600}},
			{Name: "choose.design", Click: "input[name=dimensionGiftCardTheme]", Select: "input[name=dimensionGiftCardTheme]", Props: []string{"opacity"}},
			{Name: "choose.other", Click: other, Select: other, Props: []string{"opacity"}},
			// enabled while Other Amount is chosen: at the first width alone, $50 chosen after it
			{Name: "prefix", Select: prefix, Props: []string{"position", "display", "height"}, Box: true, Position: true, Widths: []int{1600}},
			{Name: "prefix.currency", Select: prefix + " .form-textbox-countrycode", Props: slices.Concat(typeProps, boxProps, edge, []string{"position", "top", "left", "width", "height", "display", "align-items", "justify-content", "background-color", "z-index"}), Box: true, Position: true, Widths: []int{1600}},
			{Name: "prefix.input", Select: prefix + " .form-textbox-input", Props: slices.Concat(typeProps, boxProps, edge, []string{"height", "background-color"}), Box: true, Position: true, States: []string{"focus"}, Widths: []int{1600}},
			{Name: "prefix.label", Select: prefix + " .form-textbox-label", Props: slices.Concat(typeProps, []string{"position", "top", "left", "padding-left"}), Box: true, Position: true, Widths: []int{1600}},
			{Name: "choose.amount", Click: amount, Select: amount, Props: []string{"opacity"}},
			// the first width alone: after it, the error below has the page's script mark the delivery fields
			// invalid (read so at 1200, 900 and 390px)
			{Name: "field", Select: name + " .form-textbox-input", Props: slices.Concat(typeProps, boxProps, []string{"height", "background-color", "border-top-color", "border-top-width"}), Box: true, Widths: []int{1600}},
			{Name: "error.focus", Click: email + " .form-textbox-input", Select: email + " .form-textbox-input", Props: []string{"opacity"}},
			{Name: "error", Blur: true, Select: email + " .form-textbox-input", Props: slices.Concat(typeProps, boxProps, []string{"height", "background-color", "border-top-color", "border-top-width"}, focusProps, motionProps), Box: true, Position: true, States: []string{"focus"}},
			{Name: "error.label", Select: email + " .form-textbox-label", Props: slices.Concat(typeProps, []string{"top", "left"}), Box: true, Position: true},
			{Name: "error.wrapper", Select: email + " .form-message-wrapper", Props: slices.Concat(boxProps, []string{"display", "align-items"}), Box: true, Position: true},
			{Name: "error.message", Select: email + " .form-message", Props: slices.Concat(typeProps, boxProps, []string{"display", "align-items"}), Box: true, Position: true},
			{Name: "error.icon", Select: email + " .form-message-wrapper", Pseudo: "::before", Props: []string{"content", "font-family", "font-size", "line-height", "width", "height", "padding-right", "margin-top", "color", "display", "position", "top"}},
		},
	}
}
