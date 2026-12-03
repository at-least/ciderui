package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

// @external: Apple Developer Forums' post list (`/forums/latest`), signed out: a row's
// title, excerpt, tags and stats, and the list's rule.
// The site draws one list for a wide window (`.desktop-view`) and another to its
// phone width (`.mobile-view`), each hidden at the other's widths.
func forumsList() pagespec.Page {
	desktop := ".content-list-wrapper.desktop-view article.article-entry"
	mobile := ".content-list-wrapper.mobile-view article.article-entry"
	CLAMP := []string{"display", "-webkit-line-clamp", "-webkit-box-orient", "overflow", "text-overflow", "white-space"}
	return pagespec.Page{
		URL:    "https://developer.apple.com/forums/latest",
		Wait:   3000,
		Widths: []int{1600, 1200, 900, 735, 734, 390},
		Probes: []pagespec.Probe{
			{Name: "page", Select: "body", Props: pageProps},
			{Name: "title", Select: "h1.overview-title", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom"}), Box: true},
			{Name: "list", Select: ".content-list-wrapper.desktop-view", Props: slices.Concat(boxProps, []string{"display", "width"}), Box: true},
			{Name: "row", Select: desktop, Props: slices.Concat(boxProps, flexProps, []string{"grid-template-columns"}), Box: true, States: []string{"hover"}},
			{Name: "row.second", Select: desktop + " + article.article-entry", Props: boxProps, Box: true},
			{Name: "row.summary", Select: desktop + " .article-summary", Props: slices.Concat(boxProps, flexProps, []string{"flex-grow", "flex-basis", "width"}), Box: true},
			{Name: "row.title", Select: desktop + " a.post-title", Props: slices.Concat(typeProps, linkProps), States: []string{"hover", "focus-visible"}},
			{Name: "row.title.text", Select: desktop + " a.post-title span.underline", Props: slices.Concat(typeProps, linkProps), States: []string{"hover"}, StateOn: desktop + " a.post-title"},
			{Name: "row.excerpt", Select: desktop + " .excerpt", Props: slices.Concat(typeProps, CLAMP, []string{"margin-top", "padding-top"}), Box: true},
			{Name: "row.chiclets", Select: desktop + " .chiclets", Props: slices.Concat(flexProps, []string{"margin-top", "padding-top"}), Box: true},
			{Name: "row.tag", Select: desktop + " a.tag", Props: slices.Concat(typeProps, boxProps, []string{"text-transform"}), Box: true, States: []string{"hover"}},
			{Name: "row.stats", Select: desktop + " .article-stats", Props: slices.Concat(boxProps, flexProps, []string{"width", "flex-shrink", "grid-template-columns"}), Box: true},
			{Name: "row.stat", Select: desktop + " .stat-item.replies", Props: slices.Concat(typeProps, []string{"text-align", "width", "font-variant-numeric"}), Box: true},
			{Name: "row.time", Select: desktop + " .stat-item.timestamp", Props: slices.Concat(typeProps, []string{"text-align", "width"}), Box: true},
			{Name: "mrow", Select: mobile, Props: slices.Concat(boxProps, flexProps), Box: true, Widths: []int{734, 390}},
			{Name: "mrow.title", Select: mobile + " a.post-title", Props: typeProps, Widths: []int{734, 390}},
			{Name: "mrow.excerpt", Select: mobile + " .excerpt", Props: slices.Concat(typeProps, CLAMP, []string{"margin-top"}), Box: true, Widths: []int{734, 390}},
			{Name: "mrow.stats", Select: mobile + " dl.mobile-stats", Props: slices.Concat(boxProps, flexProps), Box: true, Widths: []int{734, 390}},
			{Name: "mrow.stat", Select: mobile + " dd.mobile-icon.replies", Props: slices.Concat(typeProps, []string{"margin-left", "padding-left"}), Box: true, Widths: []int{734, 390}},
		},
	}
}
