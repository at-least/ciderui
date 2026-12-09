package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

// The field is given a value and its two buttons what apple.com's script gives them while it holds text (its
// _updateSearchFieldButtons: tabindex 0, no disabled, no aria-hidden) by `set`, so nothing is typed and no
// suggestion is asked for. Read only.
func searchText() pagespec.Page {
	space := []string{"padding-top", "padding-right", "padding-bottom", "padding-left", "margin-top", "margin-right", "margin-bottom", "margin-left"}
	fly := "#globalnav-submenu-search"
	wide := []int{1600, 1200, 900, 834}
	phone := []int{833, 390}
	input := fly + " .globalnav-searchfield-input"
	reset := fly + " .globalnav-searchfield-reset"
	submit := fly + " .globalnav-searchfield-submit"
	filled := []pagespec.Set{pagespec.SetValue(input, "iPhone")}
	for _, b := range []string{reset, submit} {
		filled = append(filled, pagespec.Attr(b, "tabindex", "0"), pagespec.NoAttr(b, "disabled"), pagespec.NoAttr(b, "aria-hidden"))
	}
	button := slices.Concat(space, []string{"width", "height", "position", "display", "align-items", "justify-content", "fill", "color", "background-color", "border-top-width", "cursor", "opacity", "visibility", "z-index", "order"}, motionProps)

	s := search()
	s.Probes = append(pick(s.Probes, "nav", "nav.phone"), []pagespec.Probe{
		{Name: "input", Set: filled, Select: input, Props: slices.Concat(typeProps, space, []string{"width", "height", "caret-color"}), Box: true, Position: true},
		{Name: "reset", Select: reset, Props: button, Box: true, Position: true},
		{Name: "reset.image", Select: reset + " .globalnav-image-regular svg", Props: []string{"width", "height", "fill", "display"}, Box: true, Position: true, Widths: wide},
		{Name: "reset.image-compact", Select: reset + " .globalnav-image-compact svg", Props: []string{"width", "height", "fill", "display"}, Box: true, Position: true, Widths: phone},
		{Name: "submit", Select: submit, Props: button, Box: true, Position: true},
		// hovered and focused last: the still style that holds a state cancels
		// the page's animations
		{Name: "reset.states", Select: reset, Props: slices.Concat([]string{"fill"}, focusProps), States: []string{"hover", "focus-visible"}},
		{Name: "submit.states", Select: submit, Props: slices.Concat([]string{"fill"}, focusProps), States: []string{"hover", "focus-visible"}},
	}...)
	return s
}
