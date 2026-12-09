package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

// Opened by a click at the first width of each of the nav's layouts: it stays open as the window narrows
// within one, and closes where the nav changes, at 833px. The pointer leaving it for the curtain closes it,
// so once open the pointer moves into it below its links (200, 430; 200, 850 on the sheet), where it hovers
// none. The page is read with its locale banner above the nav (#ac-localeswitcher, for a reader outside the
// U.S.: 70px from 834px, 135px to 833px), so a box's top is the nav's top plus its own.
func search() pagespec.Page {
	space := []string{"padding-top", "padding-right", "padding-bottom", "padding-left", "margin-top", "margin-right", "margin-bottom", "margin-left"}
	fly := "#globalnav-submenu-search"
	wide := []int{1600, 1200, 900, 834}
	phone := []int{833, 390}
	nav := slices.Concat([]string{"height", "position", "background-color"}, blurProps)
	navVars := []string{"--globalnav-background", "--globalnav-backdrop-filter"}

	return pagespec.Page{
		URL:    "https://www.apple.com/",
		Widths: []int{1600, 1200, 900, 834, 833, 390},
		Wait:   2500,
		Probes: []pagespec.Probe{
			{Name: "nav", Click: "#globalnav-menubutton-link-search", Pointer: pagespec.At(200, 430), Animations: "#globalnav", Select: "#globalnav", Props: nav, Vars: navVars, Box: true, Position: true, Widths: wide},
			{Name: "nav.phone", Click: "#globalnav-menubutton-link-search", Pointer: pagespec.At(200, 850), Animations: "#globalnav", Select: "#globalnav", Props: nav, Vars: navVars, Box: true, Position: true, Widths: phone},
			{Name: "content", Select: "#globalnav .globalnav-content", Props: slices.Concat([]string{"position", "top", "height", "background-color"}, blurProps, []string{"z-index"}, motionProps), Box: true, Position: true},
			{Name: "root", Select: "html", Props: []string{"overflow-y"}},
			{Name: "body", Select: "body", Props: []string{"overflow-y"}},
			{Name: "search", Select: "#globalnav-menubutton-link-search", Props: slices.Concat([]string{"opacity", "visibility", "color"}, motionProps), Box: true, Position: true},
			{Name: "flyout", Select: fly, Props: slices.Concat([]string{"position", "top", "left", "right", "height", "max-height", "background-color", "color", "overflow-y", "z-index"}, motionProps), Box: true, Position: true},
			{Name: "flyout.scroll", Select: fly + " .globalnav-flyout-scroll-container", Props: slices.Concat([]string{"height", "max-height", "overflow-y"}, space), Box: true, Position: true},
			{Name: "flyout.content", Select: fly + " .globalnav-flyout-content", Props: slices.Concat([]string{"max-width"}, space), Box: true, Position: true},
			{Name: "field", Select: fly + " .globalnav-searchfield", Props: slices.Concat(space, []string{"height"}), Box: true, Position: true},
			{Name: "field.wrapper", Select: fly + " .globalnav-searchfield-wrapper", Props: slices.Concat(animationProps, []string{"opacity", "transform"}), Keyframes: true},
			{Name: "field.input", Select: fly + " .globalnav-searchfield-input", Props: slices.Concat(typeProps, space, []string{"height", "background-color", "border-top-width", "border-top-style", "border-top-left-radius", "outline-style", "caret-color", "text-overflow", "-webkit-appearance", "appearance"}), Box: true, Position: true},
			{Name: "field.placeholder", Select: fly + " .globalnav-searchfield-input", Pseudo: "::placeholder", Props: []string{"color", "font-weight", "opacity"}},
			{Name: "field.submit", Select: fly + " .globalnav-searchfield-submit", Props: slices.Concat(space, []string{"width", "height", "position", "left", "top", "color", "fill", "background-color", "border-top-width", "cursor"}, motionProps), Box: true, Position: true},
			{Name: "field.submit-image", Select: fly + " .globalnav-searchfield-submit .globalnav-image-regular svg", Props: []string{"width", "height", "fill"}, Box: true, Position: true, Widths: wide},
			{Name: "field.submit-compact", Select: fly + " .globalnav-searchfield-submit .globalnav-image-compact svg", Props: []string{"width", "height", "fill"}, Box: true, Position: true, Widths: phone},
			{Name: "field.reset", Select: fly + " .globalnav-searchfield-reset", Props: slices.Concat([]string{"opacity", "visibility", "width", "height"}, motionProps), Box: true, Position: true},
			{Name: "results", Select: fly + " .globalnav-searchresults", Props: space, Box: true, Position: true},
			{Name: "results.header", Select: fly + " .globalnav-searchresults-header", Props: slices.Concat(typeProps, space, animationProps, []string{"opacity", "transform"}), Keyframes: true, Box: true, Position: true},
			{Name: "results.list", Select: fly + " .globalnav-searchresults-list", Props: slices.Concat(space, []string{"list-style-type"}), Box: true, Position: true},
			{Name: "results.item", Select: fly + " .globalnav-searchresults-list-item:first-child", Props: slices.Concat(space, []string{"display"}), Box: true, Position: true},
			{Name: "results.item2", Select: fly + " .globalnav-searchresults-list-item:nth-child(2)", Props: space, Box: true, Position: true},
			{Name: "results.icon", Select: fly + " .globalnav-searchresults-list-icon", Props: slices.Concat(space, []string{"display", "color"}), Box: true, Position: true},
			{Name: "results.icon-compact", Select: fly + " .globalnav-searchresults-list-icon .globalnav-image-compact svg", Props: []string{"width", "height", "fill"}, Box: true, Position: true, Widths: phone},
			{Name: "results.text", Select: fly + " .globalnav-searchresults-list-text", Props: slices.Concat(typeProps, space), Box: true, Position: true},
			{Name: "curtain", Select: "#globalnav-curtain", Props: slices.Concat([]string{"position", "top", "z-index", "background-color"}, blurProps, []string{"opacity", "visibility"}, motionProps), Box: true, Position: true},
			// the forced states last: the still style that holds them cancels the
			// page's animations, and taking it off starts them again, from the rows'
			// first frame (4px up and transparent), which a probe read after them
			// reads (the link's own rest is read before its states)
			{Name: "results.link", Select: fly + " .globalnav-searchresults-list-link", Props: slices.Concat(typeProps, space, []string{"display", "align-items", "text-decoration-line", "background-color", "border-top-left-radius"}, focusProps, motionProps), Box: true, Position: true, States: []string{"hover", "focus-visible"}},
			{Name: "field.focus", Select: fly + " .globalnav-searchfield-input", Props: focusProps, States: []string{"focus-visible", "focus"}},
			{Name: "results.icon-image", Select: fly + " .globalnav-searchresults-list-icon .globalnav-image-regular svg", StateOn: fly + " .globalnav-searchresults-list-link", Props: slices.Concat([]string{"width", "height", "fill"}, motionProps), Box: true, Position: true, Widths: wide, States: []string{"hover"}},
		},
	}
}
