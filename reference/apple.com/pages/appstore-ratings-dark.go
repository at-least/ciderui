package pages

import "github.com/at-least/ciderui/internal/pagespec"

// The App Store's web page follows the system's appearance.
func appstoreRatingsDark() pagespec.Page {
	s := appstoreRatings()
	s.ColorScheme = "dark"
	s.Widths = []int{1200, 390}
	return s
}
