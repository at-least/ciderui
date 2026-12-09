package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

func bagFlyoutDark() pagespec.Page {
	fly := "#globalnav-submenu-bag"
	linked := fly + " .ac-gn-bagview-nav-link-orders"

	return pagespec.Page{
		URL:    "https://www.apple.com/iphone-18-pro/",
		Widths: []int{1600, 390},
		Wait:   2500,
		Probes: []pagespec.Probe{
			{Name: "nav", Click: "#globalnav-menubutton-link-bag", Pointer: pagespec.At(100, 200), Select: "#globalnav", Props: slices.Concat([]string{"background-color"}, blurProps), Widths: []int{1600}},
			{Name: "nav.phone", Click: "#globalnav-menubutton-link-bag", Pointer: pagespec.At(200, 850), Select: "#globalnav", Props: slices.Concat([]string{"background-color"}, blurProps), Widths: []int{390}},
			{Name: "nav.content", Select: "#globalnav .globalnav-content", Props: slices.Concat([]string{"background-color"}, blurProps)},
			{Name: "link.bag", Select: "#globalnav-menubutton-link-bag", Props: []string{"color", "opacity"}},
			{Name: "menutrigger", Select: "#globalnav-menutrigger-button", Props: []string{"color", "opacity"}, Widths: []int{390}},
			{Name: "flyout", Select: fly, Props: slices.Concat([]string{"background-color"}, blurProps, []string{"color"})},
			{Name: "bag.header", Select: fly + " .ac-gn-bagview-header", Props: typeProps},
			{Name: "bag.subheader", Select: fly + " .ac-gn-bagview-subheader", Props: typeProps},
			{Name: "bag.nav-header", Select: fly + " .ac-gn-bagview-nav-item-header", Props: typeProps},
			{Name: "curtain", Select: "#globalnav-curtain", Props: slices.Concat([]string{"background-color"}, blurProps, []string{"opacity", "visibility"})},
			{Name: "bag.subheader-link", Select: fly + " .ac-gn-bagview-subheader a", Props: slices.Concat(typeProps, linkProps, focusProps), States: []string{"hover", "focus-visible"}},
			{Name: "bag.nav-link", Select: linked, Props: slices.Concat(typeProps, []string{"background-color"}, focusProps), States: []string{"hover", "focus-visible"}},
			{Name: "bag.nav-text", Select: linked + " .ac-gn-bagview-nav-text", Props: []string{"color"}, States: []string{"hover"}},
			{Name: "bag.nav-icon", Select: linked + " .ac-gn-bagview-nav-image-regular svg", StateOn: linked, Props: []string{"color", "fill"}, States: []string{"hover"}, Widths: []int{1600}},
			{Name: "bag.nav-icon-compact", Select: linked + " .ac-gn-bagview-nav-image-compact svg", StateOn: linked, Props: []string{"color", "fill"}, States: []string{"hover"}, Widths: []int{390}},
		},
	}
}
