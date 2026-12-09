package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

// The flyout's markup is its script's, fetched (/shop/bag/flyout), an empty bag's. The pointer leaving the
// flyout closes it, so from 834px it moves into the flyout's room left of its content, 200px down, which
// hovers nothing and which the flyout holds before its markup has come (0.9s after the click: 174px tall at
// 0.3s); to 833px into the sheet below its links. The page is read with its locale banner above the nav (70px
// from 834px, 135px to 833px), so a box's top is the nav's top plus its own.
func bagFlyout() pagespec.Page {
	fly := "#globalnav-submenu-bag"
	linked := fly + " .ac-gn-bagview-nav-link-orders"
	space := []string{"padding-top", "padding-right", "padding-bottom", "padding-left", "margin-top", "margin-right", "margin-bottom", "margin-left"}
	item := slices.Concat([]string{"opacity", "transform", "transition-delay"}, motionProps)
	wide := []int{1600, 1200, 900, 834}
	phone := []int{833, 390}
	motions := "#globalnav, #globalnav-curtain"
	room := pagespec.At(100, 200)

	return pagespec.Page{
		URL:    "https://www.apple.com/",
		Widths: []int{1600, 1200, 900, 834, 833, 390},
		Wait:   2500,
		Probes: []pagespec.Probe{
			{Name: "nav", Click: "#globalnav-menubutton-link-bag", Pointer: room, Animations: motions, Select: "#globalnav", Props: slices.Concat([]string{"height", "position", "background-color"}, blurProps, []string{"z-index"}), Vars: []string{"--globalnav-background", "--globalnav-backdrop-filter"}, Box: true, Position: true, Widths: wide},
			{Name: "nav.phone", Click: "#globalnav-menubutton-link-bag", Pointer: pagespec.At(200, 850), Animations: motions, Select: "#globalnav", Props: slices.Concat([]string{"height", "position", "background-color"}, blurProps, []string{"z-index"}), Vars: []string{"--globalnav-background", "--globalnav-backdrop-filter"}, Box: true, Position: true, Widths: phone},
			{Name: "nav.content", Select: "#globalnav .globalnav-content", Props: slices.Concat([]string{"position", "z-index", "height", "background-color"}, blurProps), Box: true, Position: true},
			{Name: "root", Select: "html", Props: []string{"overflow-y"}},
			{Name: "body", Select: "body", Props: []string{"overflow-y"}},
			{Name: "link.bag", Select: "#globalnav-menubutton-link-bag", Props: slices.Concat([]string{"color", "opacity", "visibility"}, motionProps), Box: true, Position: true},
			{Name: "link.other", Select: "#globalnav .globalnav-link-mac", Props: []string{"color", "opacity", "visibility"}},
			{Name: "link.search", Select: "#globalnav .globalnav-link-search", Props: []string{"color", "opacity", "visibility"}},
			{Name: "menutrigger", Select: "#globalnav-menutrigger-button", Props: slices.Concat([]string{"color", "opacity", "visibility"}, motionProps), Box: true, Position: true, Widths: phone},
			{Name: "flyout", Select: fly, Props: slices.Concat([]string{"position", "top", "left", "right", "height", "max-height"}, space, []string{"background-color"}, blurProps, []string{"color", "overflow-y", "z-index", "visibility"}, motionProps), Vars: []string{"--r-globalnav-flyout-height", "--r-globalnav-flyout-rate"}, Box: true, Position: true},
			{Name: "flyout.scroll", Select: fly + " .globalnav-flyout-scroll-container", Props: slices.Concat([]string{"height", "max-height", "overflow-y"}, space), Box: true, Position: true},
			{Name: "flyout.content", Select: fly + " .globalnav-flyout-content", Props: slices.Concat([]string{"max-width"}, space, []string{"box-sizing"}), Box: true, Position: true},
			{Name: "bag", Select: fly + " .ac-gn-bagview-content", Props: space, Box: true, Position: true},
			{Name: "bag.header", Select: fly + " .ac-gn-bagview-header", Props: slices.Concat(typeProps, space, item), Box: true, Position: true},
			{Name: "bag.subheader", Select: fly + " .ac-gn-bagview-subheader", Props: slices.Concat(typeProps, space, item), Box: true, Position: true},
			{Name: "bag.nav", Select: fly + " .ac-gn-bagview-nav-item-wrapper", Props: space, Box: true, Position: true},
			{Name: "bag.nav-header", Select: fly + " .ac-gn-bagview-nav-item-header", Props: slices.Concat(typeProps, space, item), Box: true, Position: true},
			{Name: "bag.nav-list", Select: fly + " .ac-gn-bagview-nav-item-wrapper ul", Props: slices.Concat(space, []string{"list-style-type"}), Box: true, Position: true},
			{Name: "bag.nav-item", Select: fly + " .ac-gn-bagview-nav-item-orders", Props: slices.Concat(space, []string{"display"}, item), Box: true, Position: true},
			{Name: "bag.nav-item2", Select: fly + " .ac-gn-bagview-nav-item-yoursaves", Props: item, Box: true, Position: true},
			{Name: "bag.nav-item-last", Select: fly + " .ac-gn-bagview-nav-item-signIn", Props: item, Box: true, Position: true},
			{Name: "bag.nav-image", Select: linked + " .ac-gn-bagview-nav-image-container", Props: slices.Concat([]string{"position", "left", "top", "display"}, space), Box: true, Position: true},
			{Name: "bag.nav-image-regular", Select: linked + " .ac-gn-bagview-nav-image-regular svg", Props: []string{"width", "height", "fill", "color"}, Box: true, Position: true, Widths: wide},
			{Name: "bag.nav-path", Select: linked + " .ac-gn-bagview-nav-image-regular path", Props: []string{"fill"}, Widths: wide},
			{Name: "bag.nav-image-compact", Select: linked + " .ac-gn-bagview-nav-image-compact svg", Props: []string{"width", "height", "fill", "color"}, Box: true, Position: true, Widths: phone},
			{Name: "bag.nav-path-compact", Select: linked + " .ac-gn-bagview-nav-image-compact path", Props: []string{"fill"}, Widths: phone},
			{Name: "curtain", Select: "#globalnav-curtain", Props: slices.Concat([]string{"position", "top", "z-index", "background-color"}, blurProps, []string{"opacity", "visibility"}, motionProps), Box: true, Position: true},
			// the forced states last, as search.go's
			{Name: "bag.subheader-link", Select: fly + " .ac-gn-bagview-subheader a", Props: slices.Concat(typeProps, linkProps, focusProps), Box: true, Position: true, States: []string{"hover", "focus-visible"}},
			{Name: "bag.nav-link", Select: linked, Props: slices.Concat(typeProps, space, []string{"display", "align-items", "position", "text-decoration-line", "background-color", "border-top-left-radius"}, focusProps, motionProps), Box: true, Position: true, States: []string{"hover", "focus-visible"}},
			// hovered itself: apple.com's rule is the link's :hover and the text's, so the link's hover
			// forced alone leaves the text #333336
			{Name: "bag.nav-text", Select: linked + " .ac-gn-bagview-nav-text", Props: slices.Concat(typeProps, space, []string{"display"}, motionProps), Box: true, Position: true, States: []string{"hover"}},
			{Name: "bag.nav-icon", Select: linked + " .ac-gn-bagview-nav-image-regular svg", StateOn: linked, Props: slices.Concat([]string{"color", "fill"}, motionProps), States: []string{"hover"}, Widths: wide},
			{Name: "bag.nav-icon-compact", Select: linked + " .ac-gn-bagview-nav-image-compact svg", StateOn: linked, Props: slices.Concat([]string{"color", "fill"}, motionProps), States: []string{"hover"}, Widths: phone},
			// last: the pointer leaving for the curtain closes the flyout
			{Name: "left", HoverAt: pagespec.At(400, 800), Hovered: pagespec.For(1500), Animations: motions, Select: fly, Props: []string{"height", "visibility"}, Box: true, Widths: []int{834}},
			{Name: "left.button", Select: "#globalnav-menubutton-link-bag", Props: []string{"color"}, Widths: []int{834}},
		},
	}
}
