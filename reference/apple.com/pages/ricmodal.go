package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

// @external: The marketing pages' modal (ric-modal), the iPhone page's "Read more about
// Apple Trade In", opened (its button clicked once, at the first width; it
// stays open as the window narrows): the layer over the window and its
// scrim (its ::after: a dimming and a blur), the page held, the overlay
// centered in it, its corners (its content clipped round), its content's
// room, its close button (a circle in a 44px target) at rest, hovered,
// pressed and focused; every animation the click starts. It steps
// at the marketing pages' widths, 1069 and 735px. Read only.
func ricmodal() pagespec.Page {
	modal := "#trade-in-modal"
	SPACE := []string{"padding-top", "padding-right", "padding-bottom", "padding-left", "margin-top", "margin-right", "margin-bottom", "margin-left"}

	return pagespec.Page{
		URL:    "https://www.apple.com/iphone/",
		Widths: []int{1600, 1200, 1069, 1068, 900, 735, 734, 640, 390},
		Wait:   2500,
		Probes: []pagespec.Probe{
			{Name: "modal", Click: "button[data-modal-open=\"trade-in-modal\"]", Animations: modal, Select: modal, Props: []string{"position", "top", "left", "right", "bottom", "overflow-y", "z-index", "opacity", "display", "background-color"}, Box: true},
			{Name: "scrim", Select: modal, Pseudo: "::after", Props: slices.Concat([]string{"content", "position", "top", "left", "right", "bottom", "background-color", "background-image"}, blurProps, []string{"opacity", "z-index"}, motionProps)},
			{Name: "root", Select: "html", Props: []string{"overflow-y"}},
			{Name: "container", Select: modal + " .ric-modal-overlay-container", Props: slices.Concat(SPACE, []string{"display", "align-items", "justify-content", "min-height", "box-sizing"}), Box: true},
			{Name: "overlay", Select: modal + " .ric-modal-overlay", Props: slices.Concat(SPACE, []string{"width", "max-width", "border-top-left-radius", "border-bottom-right-radius", "overflow-x", "overflow-y", "position", "z-index", "opacity", "transform", "background-color"}, motionProps), Box: true, Position: true},
			{Name: "content", Select: modal + " .ric-modal-content-wrapper", Props: slices.Concat(SPACE, []string{"background-color", "color", "border-top-left-radius"}), Box: true, Position: true},
			{Name: "viewport", Select: modal + " .ric-modal-viewport-content", Props: SPACE, Box: true, Position: true},
			{Name: "close.wrapper", Select: modal + " .ric-modal-close-button-wrapper", Props: []string{"position", "top", "right", "left", "width", "height", "margin-left", "margin-right", "z-index", "display", "justify-content", "align-items", "order"}, Box: true, Position: true},
			{Name: "close", Select: modal + " .ric-modal-close-button", Props: slices.Concat([]string{"width", "height"}, SPACE, []string{"display", "align-items", "justify-content", "background-color", "color", "cursor", "border-top-width"}, motionProps), Box: true, Position: true},
			// @external: its circle (an element between the button and its svg) and the svg
			{Name: "close.icon", Select: modal + " .ric-modal-close-icon", Props: slices.Concat([]string{"width", "height", "display", "align-items", "position", "background-color", "color", "border-top-left-radius"}, motionProps), Box: true, Position: true},
			{Name: "close.svg", Select: modal + " .ric-modal-close-icon svg", Props: []string{"width", "height", "fill", "position"}, Box: true, Position: true},
			// @invariant: hovered, pressed and focused last: the still style that holds a state
			// cancels the page's animations, and taking it off starts them again
			{Name: "close.icon-states", Select: modal + " .ric-modal-close-icon", StateOn: modal + " .ric-modal-close-button", Props: []string{"background-color", "color", "outline-style", "outline-color", "outline-width", "outline-offset"}, States: []string{"hover", "active", "focus-visible"}},
		},
	}
}
