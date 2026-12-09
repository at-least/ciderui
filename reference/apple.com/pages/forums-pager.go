package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

// Signed out. A direction with no page is not drawn (`../../developer-forums/`, page 1's), so a middle page
// is read.
func forumsPager() pagespec.Page {
	nav := "nav.pagination"
	button := slices.Concat(typeProps, boxProps, []string{"height", "display", "cursor", "text-decoration-line"})
	return pagespec.Page{
		URL:    "https://developer.apple.com/forums/latest?page=3",
		Wait:   3000,
		Widths: []int{1200, 390},
		Probes: []pagespec.Probe{
			{Name: "nav", Select: nav, Props: boxProps, Box: true},
			{Name: "list", Select: nav + " ol", Props: slices.Concat(flexProps, []string{"margin-left", "margin-right"}), Box: true},
			{Name: "first", Select: nav + " a.first-page", Props: button, Box: true, States: []string{"hover", "active", "focus-visible"}},
			{Name: "previous", Select: nav + " a.previous-page", Props: button, Box: true, States: []string{"hover", "active", "focus-visible"}},
			{Name: "previous.icon", Select: nav + " a.previous-page sf-symbol", Props: []string{"width", "height", "font-size", "vertical-align"}, Box: true},
			{Name: "page", Select: nav + " .page-number", Props: slices.Concat(typeProps, boxProps, []string{"display"}), Box: true},
			{Name: "next", Select: nav + " a.next-page", Props: button, Box: true},
		},
	}
}
