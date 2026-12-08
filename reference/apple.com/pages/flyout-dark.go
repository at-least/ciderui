package pages

import "github.com/at-least/ciderui/internal/pagespec"

// The Newsroom's dark nav opens no flyout (`globalnav-submenus-disabled` on its nav), so the dark page read
// is iPhone 18 Pro's.
func flyoutDark() pagespec.Page {
	s := flyout()
	s.URL = "https://www.apple.com/iphone-18-pro/"
	s.Widths = []int{1600}
	return s
}
