package pages

import "github.com/at-least/ciderui/internal/pagespec"

// What the tap (`tap`, not a forced :hover) leaves hovered is held against touch-home:nav.menutrigger
// (forced: 0.8 at rest, 1 hovered) and home:menu.trigger (the menu opened by a click, the pointer gone: 0.8).
// Read only.
func tapHome() pagespec.Page {
	TRIGGER := "#globalnav .globalnav-menutrigger-button"

	return pagespec.Page{
		URL:    home().URL,
		Wait:   2500,
		Touch:  true,
		Widths: []int{390},
		Probes: []pagespec.Probe{
			{Name: "menutrigger", Tap: TRIGGER, Select: TRIGGER, Props: []string{"color", "opacity"}, Matches: []string{":hover", ":active", ":focus", ":focus-visible"}},
			{Name: "root", Select: "html", Props: []string{"overflow-y"}},
		},
	}
}
