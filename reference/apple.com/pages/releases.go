package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

func releases() pagespec.Page {
	entry := ".article-list-wrapper article.article"
	return pagespec.Page{
		URL:  "https://developer.apple.com/news/releases/",
		Wait: 3000,
		Probes: []pagespec.Probe{
			{Name: "page", Select: "body", Props: pageProps},
			{Name: "entry", Select: entry, Props: []string{"padding-top", "padding-bottom", "margin-top", "margin-bottom"}, Box: true},
			{Name: "entry.picture", Select: entry + " .article-image-container", Props: []string{"width", "padding-top", "padding-right", "padding-bottom", "padding-left"}, Box: true},
			{Name: "entry.image", Select: entry + " img.article-image", Props: []string{"width", "height", "border-top-left-radius"}, Box: true},
			{Name: "entry.content", Select: entry + " .article-content-container", Props: []string{"padding-top", "padding-right", "padding-bottom", "padding-left", "border-top-width", "border-top-style", "border-top-color"}, Box: true},
			{Name: "entry.title.link", Select: entry + " a.article-title", Props: slices.Concat(typeProps, linkProps), States: []string{"hover"}},
			{Name: "entry.title", Select: entry + " a.article-title h2", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom"}), Box: true},
			{Name: "entry.date", Select: entry + " p.article-date", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom"})},
			{Name: "entry.text", Select: entry + " .article-text", Props: slices.Concat(typeProps, []string{"margin-top"})},
			{Name: "entry.link", Select: entry + " .article-text a", Props: slices.Concat(typeProps, linkProps), States: []string{"hover"}},
			{Name: "entry.share", Select: entry + " button.social-icon", Props: slices.Concat(typeProps, []string{"width", "height", "margin-right"}), Box: true},
			{Name: "next", Select: entry + " ~ article.article .article-content-container", Props: []string{"padding-top", "margin-top", "border-top-width", "border-top-style", "border-top-color"}},
			{Name: "rss", Select: "a.rss-link", Props: slices.Concat(typeProps, []string{"width", "height"}), Box: true},
		},
	}
}
