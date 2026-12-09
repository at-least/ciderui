package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

// The buy page's choices are picked once, at the first width: its size, color and capacity by their labels,
// which are over their inputs; Add a trade-in by its input, which is over its label. Read only: nothing
// chosen in the page's own dropdown, nothing sent.
func tradein() pagespec.Page {
	section := ".rf-tradeupinline-form-section"
	dropdown := section + " .form-dropdown:not([data-cui-injected])"
	chosen := "<div class=\"form-dropdown\"><label class=\"form-dropdown-label\" for=\"cui-dropdown\">Choose your model</label><select id=\"cui-dropdown\" name=\"cui-dropdown\" class=\"form-dropdown-select\"><option>iPhone 17 Pro</option></select><span class=\"form-dropdown-chevron\" aria-hidden=\"true\"></span></div>"
	edge := []string{"border-top-width", "border-top-style", "border-top-color", "border-top-left-radius"}

	return pagespec.Page{
		URL:  "https://www.apple.com/shop/buy-iphone/iphone-18-pro",
		Wait: 2500,
		Probes: []pagespec.Probe{
			{Name: "choose.size", Click: "input[name=dimensionScreensize] + label", Select: "input[name=dimensionScreensize]", Props: []string{"opacity"}},
			{Name: "choose.color", Click: "input[name=dimensionColor] + label", Select: "input[name=dimensionColor]", Props: []string{"opacity"}},
			{Name: "choose.capacity", Click: "input[name=dimensionCapacity] + label", Select: "input[name=dimensionCapacity]", Props: []string{"opacity"}},
			{Name: "choose.tradein", Click: "input[name=tradeupinline][value=tradeIn]", Select: "input[name=tradeupinline][value=tradeIn]", Props: []string{"opacity"}},
			{Name: "dropdown", Select: dropdown, Props: []string{"position", "display", "height", "margin-bottom", "color-scheme"}, Box: true, Position: true},
			{Name: "dropdown.select", Select: dropdown + " .form-dropdown-select", Props: slices.Concat(typeProps, boxProps, edge, []string{"height", "box-sizing", "background-color", "appearance", "-webkit-appearance", "cursor", "text-overflow"}, focusProps, motionProps), Box: true, Position: true, States: []string{"hover", "focus", "focus-visible"}},
			{Name: "dropdown.label", Select: dropdown + " .form-dropdown-label", Props: slices.Concat(typeProps, []string{"position", "top", "left", "right", "pointer-events", "white-space", "overflow-x", "text-overflow"}, motionProps), Box: true, Position: true},
			{Name: "dropdown.chevron", Select: dropdown + " .form-dropdown-chevron", Props: []string{"position", "top", "right", "width", "height", "background-size", "background-position-x", "background-position-y", "background-repeat", "pointer-events", "opacity"}, Box: true, Position: true},
			{Name: "dropdown.chosen", Inject: chosen, Into: section, Select: ".form-dropdown-select", Props: slices.Concat(typeProps, boxProps, []string{"height"})},
			{Name: "dropdown.chosen-label", Inject: chosen, Into: section, Select: ".form-dropdown-label", Props: slices.Concat(typeProps, []string{"top", "left"})},
		},
	}
}
