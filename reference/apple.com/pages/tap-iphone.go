package pages

import "github.com/at-least/ciderui/internal/pagespec"

// What the tap (`tap`, not a forced :hover) leaves hovered is held against touch-iphone:paddle (forced:
// rgba(210, 210, 215, 0.64) at rest, rgba(223, 223, 227, 0.698) hovered). Read only.
func tapIphone() pagespec.Page {
	// the one touch-iphone:paddle reads, the first enabled
	paddle := "main .section-select .paddlenav-arrow-next"

	return pagespec.Page{
		URL:    iphone().URL,
		Wait:   2500,
		Touch:  true,
		Widths: []int{390},
		Probes: []pagespec.Probe{
			{Name: "gallery.current-before", Select: "main .section-select .gallery-item.current", Props: []string{"display"}},
			{Name: "paddle", Tap: paddle, Select: paddle, Props: []string{"background-color", "color", "border-top-color", "opacity"}, Matches: []string{":hover", ":active", ":focus", ":focus-visible"}},
			{Name: "gallery.current", Select: "main .section-select .gallery-item.current", Props: []string{"display"}},
		},
	}
}
