package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

// A press release (Apple TV 4K, 2026-10-13). What is a press release's alone (the dateline, the share sheet,
// the downloads, the press contacts, About Apple) is not read.
func newsroomArticle() pagespec.Page {
	column := []string{"width", "max-width", "margin-left", "margin-right", "padding-left", "padding-right"}
	space := []string{"margin-top", "margin-bottom", "padding-top", "padding-bottom"}
	wrap := []string{"overflow-wrap", "word-break", "hyphens", "white-space"}

	return pagespec.Page{
		URL:    "https://www.apple.com/newsroom/2026/10/apple-unveils-the-new-apple-tv-4k/",
		Widths: []int{1600, 1200, 1069, 1068, 900, 735, 734, 390},
		Probes: []pagespec.Probe{
			{Name: "page.body", Select: "body", Props: pageProps},
			{Name: "column.header", Select: ".article-header .component-content", Props: column, Box: true},
			{Name: "column.copy", Select: ".pagebody .component-content", Props: column, Box: true},
			{Name: "column.text", Select: ".pagebody .component-content > .pagebody-copy", Props: column, Box: true},
			{Name: "column.figure", Select: ".pagebody", Props: column, Box: true},
			{Name: "localnav", Select: "#ac-localnav", Props: []string{"height", "position", "top", "z-index"}, Box: true},
			{Name: "localnav.background", Select: "#ac-localnav .ac-ln-background", Props: slices.Concat([]string{"background-color"}, blurProps)},
			{Name: "localnav.content", Select: "#ac-localnav .ac-ln-content", Props: []string{"max-width", "padding-left", "padding-right"}, Box: true},
			{Name: "localnav.title", Select: "#ac-localnav .ac-ln-title a", Props: slices.Concat(typeProps, linkProps), States: []string{"hover"}},
			{Name: "header", Select: ".article-header", Props: space, Box: true},
			{Name: "header.eyebrow", Select: ".article-header .category.component", Props: space, Box: true},
			{Name: "header.headline", Select: ".article-header .pagetitle.component", Props: space, Box: true},
			{Name: "header.subhead", Select: ".article-header .article-subhead.component", Props: space, Box: true},
			{Name: "eyebrow", Select: ".category-eyebrow", Props: slices.Concat(boxProps, flexProps)},
			{Name: "eyebrow.category", Select: ".category-eyebrow__category", Props: slices.Concat(typeProps, textProps, []string{"text-transform"})},
			{Name: "eyebrow.date", Select: ".category-eyebrow__date", Props: slices.Concat(typeProps, textProps, []string{"margin-top"})},
			{Name: "headline", Select: "h1.hero-headline", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom", "text-align"}, wrap)},
			{Name: "subhead", Select: ".article-subhead .component-content", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom"}, wrap)},
			{Name: "figure", Select: "figure.image-fullbleed", Props: slices.Concat(column, []string{"margin-top", "margin-bottom"}), Box: true},
			{Name: "figure.img", Select: "figure.image-fullbleed img.picture-image", Props: []string{"max-width", "border-top-left-radius"}, Box: true},
			{Name: "figure.caption", Select: "figure.image-fullbleed .image-caption", Props: slices.Concat(typeProps, space, []string{"text-align"}, wrap)},
			{Name: "figure.description", Select: "figure.image-fullbleed .image-description", Props: slices.Concat(column, []string{"margin-top"}), Box: true},
			{Name: "figure.inline", Select: "figure.image-inline", Props: slices.Concat(column, []string{"margin-top", "margin-bottom"}), Box: true},
			{Name: "copy", Select: ".pagebody .component-content > .pagebody-copy", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom"}, wrap)},
			{Name: "copy.p", Inject: "<p>Sample text</p>", Into: ".pagebody .component-content", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom"})},
			{Name: "copy.link", Select: ".pagebody-copy a", Props: slices.Concat(typeProps, linkProps, wrap), States: []string{"hover"}},
			{Name: "copy.sup", Select: ".pagebody-copy sup", Props: slices.Concat(typeProps, []string{"font-feature-settings", "vertical-align", "position", "top"})},
			{Name: "copy.strong", Select: ".pagebody-small .pagebody-copy li strong", Props: typeProps},
			{Name: "h2", Select: "h2.pagebody-header", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom"}, wrap)},
			{Name: "h2.strong", Select: "h2.pagebody-header strong", Props: typeProps},
			{Name: "list", Select: ".pagebody-small .pagebody-copy ul", Props: []string{"margin-top", "margin-bottom", "padding-left", "list-style-type", "list-style-position", "margin-left"}},
			{Name: "list.li", Select: ".pagebody-small .pagebody-copy li", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom"})},
			{Name: "list.link", Select: ".pagebody-small .pagebody-copy li a", Props: slices.Concat(typeProps, linkProps), States: []string{"hover"}},
			{Name: "footnotes", Select: ".sosumi", Props: slices.Concat(space, []string{"border-top-width", "border-top-style", "border-top-color"})},
			{Name: "footnotes.ol", Select: ".sosumi ol", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom", "padding-left", "list-style-type", "margin-left"})},
			{Name: "footnotes.li", Select: ".sosumi li", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom"}, wrap)},
			{Name: "footnotes.link", Select: ".sosumi li a", Props: slices.Concat(typeProps, linkProps), States: []string{"hover"}},
			{Name: "related.heading", Select: ".article-list__heading", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom", "text-align"})},
			{Name: "related.list", Select: ".article-list", Props: slices.Concat(space, column), Box: true},
			{Name: "related.item", Select: ".article-list__item", Props: slices.Concat(boxProps, []string{"border-bottom-width"}), Box: true},
			{Name: "related.link", Select: ".article-list__item__link", Props: slices.Concat(flexProps, linkProps, []string{"cursor"}), Box: true, States: []string{"hover"}},
			{Name: "related.img", Select: ".article-list__item__img-wrapper", Props: slices.Concat(boxProps, []string{"width", "height", "flex-shrink"}), Box: true},
			{Name: "related.category", Select: ".article-list__item__category", Props: slices.Concat(typeProps, textProps, []string{"text-transform", "margin-bottom"})},
			{Name: "related.title", Select: ".article-list__item__title", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom"}, linkProps), States: []string{"hover"}},
			{Name: "related.date", Select: ".article-list__item__date", Props: slices.Concat(typeProps, []string{"margin-top"})},
			{Name: "footertile", Select: ".footertile", Props: []string{"margin-top", "margin-bottom"}},
		},
	}
}
