package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

// Signed out. A direction with no page is not drawn (`../../developer-forums/`, page 1's), so a middle page
// is read.
func forumsPager() pagespec.Page {
	NAV := "nav.pagination"
	BUTTON := slices.Concat(typeProps, boxProps, []string{"height", "display", "cursor", "text-decoration-line"})
	return pagespec.Page{
		URL:    "https://developer.apple.com/forums/latest?page=3",
		Wait:   3000,
		Widths: []int{1200, 390},
		Probes: []pagespec.Probe{
			{Name: "nav", Select: NAV, Props: boxProps, Box: true},
			{Name: "list", Select: NAV + " ol", Props: slices.Concat(flexProps, []string{"margin-left", "margin-right"}), Box: true},
			{Name: "first", Select: NAV + " a.first-page", Props: BUTTON, Box: true, States: []string{"hover", "active", "focus-visible"}},
			{Name: "previous", Select: NAV + " a.previous-page", Props: BUTTON, Box: true, States: []string{"hover", "active", "focus-visible"}},
			{Name: "previous.icon", Select: NAV + " a.previous-page sf-symbol", Props: []string{"width", "height", "font-size", "vertical-align"}, Box: true},
			{Name: "page", Select: NAV + " .page-number", Props: slices.Concat(typeProps, boxProps, []string{"display"}), Box: true},
			{Name: "next", Select: NAV + " a.next-page", Props: BUTTON, Box: true},
		},
	}
}
