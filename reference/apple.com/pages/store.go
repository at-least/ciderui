package pages

import (
	"slices"
	"strings"

	"github.com/at-least/ciderui/internal/pagespec"
)

func store() pagespec.Page {
	ladder := []string{
		"headline-super", "headline-elevated", "headline", "headline-reduced", "headline-standalone", "eyebrow-super",
		"eyebrow-elevated", "eyebrow", "eyebrow-reduced", "intro-elevated", "intro", "body", "body-tight", "body-reduced",
		"body-reduced-tight", "caption", "label", "callout", "tout", "quote", "quote-reduced", "manifesto",
	}
	buttonClasses := []string{
		"", "button-secondary", "button-neutral", "button-secondary-neutral", "button-super", "button-elevated",
		"button-reduced", "button-block", "button-light", "button-dark",
	}
	states := []string{"hover", "active", "focus-visible"}
	buttonName := func(c string) string {
		if c == "" {
			return "button"
		}
		return "button." + strings.Replace(c, "button-", "", 1)
	}
	var types, buttons, disabled []pagespec.Probe
	for _, c := range ladder {
		types = append(types, pagespec.Probe{Name: "type.t-" + c, Inject: `<p class="t-` + c + `">Sample text</p>`, Into: ".rs-page-content, main, body", Props: typeProps})
	}
	for _, c := range buttonClasses {
		buttons = append(buttons, pagespec.Probe{Name: buttonName(c), Inject: `<a href="#" class="button ` + c + `">Buy</a>`, Into: ".rs-page-content, main, body", Props: slices.Concat(typeProps, boxProps, textProps, []string{"width"}, focusProps, motionProps), Box: true, States: states})
	}
	for _, c := range []string{"", "button-secondary", "button-neutral"} {
		disabled = append(disabled, pagespec.Probe{Name: buttonName(c) + ".disabled", Inject: `<button class="button ` + c + `" disabled>Buy</button>`, Into: ".rs-page-content, main, body", Props: slices.Concat(typeProps, boxProps, textProps), Box: true, States: []string{"hover"}})
	}
	light := ".rf-ccard-40.rf-card-msgtag-orange:not(.rf-ccard-darkbg):not(.rf-ccard-withvideo)"
	dark := ".rf-ccard-40.rf-ccard-darkbg.rf-card-msgtag-orange:not(.rf-ccard-withvideo)"
	plain := ".rf-ccard:not([class*=\"msgtag\"]):not(.rf-ccard-darkbg):not(.rf-ccard-withvideo)"
	shelf := ".rs-cardsshelf:has(.rf-ccard-40)"
	return pagespec.Page{
		URL: "https://www.apple.com/store",
		Probes: slices.Concat([]pagespec.Probe{
			{Name: "type.none", Inject: "<p>Sample text</p>", Into: ".rs-page-content, main, body", Props: typeProps},
		}, types, buttons,
			disabled, []pagespec.Probe{
				{Name: "page.body", Select: "body", Props: pageProps},
				{Name: "page.strong", Select: "main strong, main b, .rs-page-content strong, body strong", Props: typeProps},
				{Name: "header", Select: "h1.rs-shop-header", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom"})},
				{Name: "header.tagline", Select: ".rs-shop-header + *, .rs-shop-subheader", Props: typeProps},
				{Name: "quicklink", Select: ".rs-quicklinks-button", Props: slices.Concat(typeProps, boxProps), Box: true, States: []string{"hover"}},
				{Name: "quicklinks", Select: ".rs-quicklinks", Props: []string{"margin-left", "margin-right", "padding-top", "padding-bottom"}, Box: true, Position: true},
				{Name: "quicklinks.title", Select: ".rs-quicklinks-title", Props: slices.Concat(typeProps, []string{"margin-left", "margin-right", "padding-bottom", "margin-top", "margin-bottom"}), Box: true},
				{Name: "quicklinks.list", Select: ".rs-quicklinks-list", Props: []string{"display", "flex-wrap", "padding-top", "padding-right", "padding-bottom", "padding-left", "margin-top"}, Box: true},
				{Name: "quicklinks.item", Select: ".rs-quicklinks-item", Props: []string{"display", "padding-top", "padding-right", "padding-bottom", "padding-left"}, Box: true},
				{Name: "quicklinks.item-second", Select: ".rs-quicklinks-item:nth-child(2)", Props: []string{"display"}, Box: true, Position: true},
				{Name: "productnav.title", Select: ".rf-productnav-card-title", Props: slices.Concat(typeProps, []string{"display", "text-align"})},
				{Name: "productnav.image", Select: ".rf-productnav-card-image img", Props: []string{"width", "height"}, Box: true},
				{Name: "productnav", Select: ".rs-productnav-cardsshelf", Props: []string{"padding-top", "padding-bottom"}, Box: true},
				{Name: "productnav.crop", Select: ".rs-productnav-cardsshelf .rf-cards-scroller-crop", Props: []string{"height", "padding-bottom"}, Box: true},
				{Name: "productnav.card", Select: ".rs-productnav-cardsshelf .rf-cards-scroller-itemview", Props: []string{"margin-right", "transform"}, Box: true, Position: true},
				{Name: "productnav.card-second", Select: ".rs-productnav-cardsshelf [data-core-scroller-item]:nth-child(2) .rf-cards-scroller-itemview", Props: []string{"transform"}, Box: true, Position: true},
				{Name: "productnav.content", Select: ".rs-productnav-cardsshelf .rf-productnav-card-content", Props: []string{"padding-top", "padding-right", "padding-bottom", "padding-left"}, Box: true},
				{Name: "productnav.image-box", Select: ".rs-productnav-cardsshelf .rf-productnav-card-image", Props: []string{"padding-bottom", "text-align"}, Box: true},
				{Name: "shelf", Select: shelf, Props: []string{"padding-top", "padding-bottom", "position", "background-color"}, Box: true},
				{Name: "shelf.header", Select: shelf + " .rs-cards-shelf-header", Props: []string{"margin-left", "margin-right", "padding-top", "padding-bottom"}, Box: true, Position: true},
				{Name: "shelf.mainheader", Select: shelf + " .rs-cards-shelf-mainheader", Props: slices.Concat(typeProps, []string{"display", "margin-top", "margin-bottom"})},
				{Name: "shelf.subheader", Select: shelf + " .rs-cards-shelf-secondaryheader", Props: slices.Concat(typeProps, []string{"display"})},
				{Name: "shelf.crop", Select: shelf + " .rf-cards-scroller-crop", Props: []string{"overflow-x", "overflow-y", "padding-bottom", "height"}, Box: true},
				{Name: "shelf.scroller", Select: shelf + " .rf-cards-scroller-content", Props: []string{"overflow-x", "overflow-y", "scroll-snap-type", "overscroll-behavior-x"}, Box: true},
				{Name: "shelf.platter", Select: shelf + " .rf-cards-scroller-platter", Props: []string{"display", "padding-top", "padding-bottom"}, Box: true},
				{Name: "shelf.item", Select: shelf + " [data-core-scroller-item]", Props: []string{"scroll-snap-align", "scroll-snap-stop"}, Box: true},
				{Name: "shelf.card", Select: shelf + " .rf-cards-scroller-itemview", Props: []string{"margin-right", "transform"}, Box: true, Position: true},
				{Name: "shelf.card-second", Select: shelf + " [data-core-scroller-item]:nth-child(2) .rf-cards-scroller-itemview", Props: []string{"transform"}, Box: true, Position: true},
				{Name: "shelf.card-last", Select: shelf + " [data-core-scroller-item]:last-child .rf-cards-scroller-itemview", Props: []string{"margin-right", "padding-right", "transform"}, Box: true},
				// a dark card's plain eyebrow is read on a copy the probe adds with apple.com's classes: no
				// dark card on the page has one
				{Name: "card", Select: light + " .rf-ccard-content", Props: slices.Concat(boxProps, []string{"transform", "overflow", "display", "flex-direction", "position", "color", "cursor"}, motionProps), Box: true, States: []string{"hover", "focus-within"}},
				{Name: "card.dark", Select: dark + " .rf-ccard-content", Props: slices.Concat(boxProps, []string{"transform", "overflow"}), Box: true, States: []string{"hover"}},
				{Name: "card.media", Select: light + " .rf-ccard-img-full", Props: []string{"display", "object-fit", "position"}, Box: true, Widths: []int{1600, 1200, 900}},
				{Name: "card.info", Select: light + " .rf-ccard-content-info", Props: []string{"padding-top", "padding-right", "padding-bottom", "padding-left", "position"}, Box: true, Position: true},
				{Name: "card.tag", Select: light + " .rf-ccard-content-header-eyebrow", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom", "padding-top", "padding-bottom", "text-transform"})},
				{Name: "card.eyebrow", Select: plain + " .rf-ccard-content-header-eyebrow", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom", "padding-top", "padding-bottom", "text-transform"})},
				{Name: "card.header", Select: light + " .rf-ccard-content-header", Props: slices.Concat(typeProps, []string{"margin-top", "margin-bottom", "padding-top", "padding-bottom"})},
				{Name: "card.header-first", Select: ".rf-ccard-content-info > .rf-ccard-content-header:first-child", Props: slices.Concat(typeProps, []string{"padding-top"})},
				{Name: "card.link", Select: light + " .rf-ccard-content-headerlink", Props: slices.Concat(typeProps, []string{"display"}, linkProps, []string{"cursor"}), States: []string{"hover"}},
				{Name: "card.desc", Select: light + " .rf-ccard-content-desc", Props: slices.Concat(typeProps, []string{"margin-top", "padding-top", "padding-bottom"})},
				{Name: "card.description", Select: light + " .rf-ccard-content-desccontent", Props: slices.Concat(typeProps, []string{"display", "padding-top", "padding-bottom"})},
				{Name: "card.price", Select: light + " .rf-ccard-content-descprice", Props: typeProps},
				{Name: "card.dark-tag", Select: dark + " .rf-ccard-content-header-eyebrow", Props: []string{"color"}},
				{Name: "card.dark-eyebrow", Inject: "<div class=\"rf-ccard rf-ccard-40 rf-ccard-darkbg rf-card-bgblack\"><div class=\"rf-ccard-content\"><div class=\"rf-ccard-content-info\"><h3 class=\"rf-ccard-content-header-eyebrow\">Apple Specialist</h3></div></div></div>", Into: ".rs-page-content, main, body", Select: ".rf-ccard-content-header-eyebrow", Props: []string{"color"}},
				{Name: "card.dark-header", Select: dark + " .rf-ccard-content-header", Props: []string{"color"}},
				{Name: "card.dark-link", Select: dark + " .rf-ccard-content-headerlink", Props: []string{"color"}},
				{Name: "card.dark-desc", Select: dark + " .rf-ccard-content-desc", Props: []string{"color"}},
				{Name: "card.dark-price", Select: dark + " .rf-ccard-content-descprice", Props: []string{"color"}},
				{Name: "shelf.paddle", Select: shelf + " .paddlenav-arrow-next", Props: slices.Concat(boxProps, []string{"width", "height", "color", "opacity", "transform", "position", "top", "right"}, motionProps), Box: true, Position: true, States: []string{"hover", "active"}},
				{Name: "shelf.paddle-previous", Select: shelf + " .paddlenav-arrow-previous", Props: slices.Concat([]string{"opacity", "transform", "position", "left", "top", "margin-top"}, motionProps), Box: true, Position: true},
				{Name: "shelf.paddles", Select: shelf + " .rf-cards-scroller", Props: []string{"position"}, Box: true, Position: true},
			}),
	}
}
