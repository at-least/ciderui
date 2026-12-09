package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

func appstoreRatings() pagespec.Page {
	row := ".numbers__star-graph__row"
	return pagespec.Page{
		URL:  "https://apps.apple.com/us/app/pages/id361309726",
		Wait: 3000,
		Probes: []pagespec.Probe{
			{Name: "graph", Select: ".numbers__star-graph", Props: slices.Concat(flexProps, []string{"grid-template-columns", "width"}), Box: true},
			{Name: "row", Select: row, Props: slices.Concat(boxProps, flexProps, []string{"grid-template-columns", "height"}), Box: true},
			{Name: "track", Select: row + "__bar", Props: slices.Concat(boxProps, []string{"height", "width", "border-bottom-left-radius", "overflow", "margin-left"}), Box: true},
			{Name: "fill", Select: row + "__bar__foreground", Props: []string{"background-color", "height", "width", "border-top-left-radius", "border-top-right-radius"}, Box: true},
		},
	}
}
