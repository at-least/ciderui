package pages

import "github.com/at-least/ciderui/internal/pagespec"

// apple.com's script, having seen a touch on the bar, opens a tapped link's flyout in place of following the
// link. Read only.
func tapFlyout() pagespec.Page {
	return pagespec.Page{
		URL:    "https://www.apple.com/",
		Wait:   2500,
		Touch:  true,
		Widths: []int{1024},
		Probes: []pagespec.Probe{
			{Name: "link", Tap: "#globalnav .globalnav-link-mac", Select: "#globalnav .globalnav-link-mac", Props: []string{"color"}, Matches: []string{":hover", ":focus", ":focus-visible"}},
			{Name: "flyout", Select: "#globalnav-submenu-link-mac", Props: []string{"height", "visibility", "background-color"}, Box: true},
			{Name: "trigger", Select: "#globalnav-menubutton-link-mac", Props: []string{"display"}, Vars: []string{}, Box: true},
			{Name: "curtain", Select: "#globalnav-curtain", Props: []string{"opacity", "visibility"}},
			{Name: "page", Select: "link[rel=\"canonical\"]", Props: []string{}},
		},
	}
}
