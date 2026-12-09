package pages

import (
	"slices"

	"github.com/at-least/ciderui/internal/pagespec"
)

func bag() pagespec.Page {
	states := []string{"hover", "active", "focus-visible"}
	return pagespec.Page{
		URL:  "https://www.apple.com/shop/bag",
		Wait: 2500,
		Probes: []pagespec.Probe{
			{Name: "page.body", Select: "body", Props: pageProps},
			{Name: "header", Select: ".rs-bag-header", Props: slices.Concat(typeProps, []string{"margin-bottom"})},
			{Name: "message", Select: ".rs-bagempty-message", Props: typeProps},
			{Name: "form-button", Select: ".rs-bagempty .form-button:not(.form-button-secondary)", Props: slices.Concat(typeProps, boxProps, textProps, []string{"width"}, focusProps, motionProps), Box: true, States: states},
			{Name: "form-button.disabled", Inject: "<button class=\"form-button\" disabled>Sign In</button>", Into: ".rs-bagempty-actions", Props: slices.Concat(typeProps, boxProps, textProps), Box: true, States: []string{"hover"}},
			{Name: "form-button.secondary", Select: ".rs-bagempty .form-button-secondary", Props: slices.Concat(typeProps, boxProps, []string{"width", "display"}, focusProps, motionProps), Box: true, States: states},
			{Name: "accordion.button", Select: ".rc-accordion-button", Props: slices.Concat(typeProps, boxProps, []string{"width"}), Box: true, States: []string{"hover"}},
			{Name: "accordion.item", Select: ".rc-accordion-item", Props: boxProps, Box: true},
			{Name: "ribbon", Select: ".ribbon-content-wrapper", Props: slices.Concat(typeProps, boxProps), Box: true},
		},
	}
}
